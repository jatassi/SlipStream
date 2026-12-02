package relaying

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/binary"
	"io"
	"net"
	"slices"
	"testing"
	"testing/synctest"
	"time"
)

// clientHello is the first record a TLS client sends for name, none
// when name is empty.
func clientHello(t testing.TB, name string) []byte {
	t.Helper()
	c, s := net.Pipe()
	go func() {
		_ = tls.Client(c, &tls.Config{ServerName: name, InsecureSkipVerify: true}).HandshakeContext(context.Background()) //nolint:gosec // never completes; only its ClientHello is read
	}()
	defer func() { _ = s.Close(); _ = c.Close() }()
	hdr := make([]byte, 5)
	if _, err := io.ReadFull(s, hdr); err != nil {
		t.Fatal(err)
	}
	body := make([]byte, binary.BigEndian.Uint16(hdr[3:]))
	if _, err := io.ReadFull(s, body); err != nil {
		t.Fatal(err)
	}
	return slices.Concat(hdr, body)
}

// split carries a record's body in two records of the same type and
// version.
func split(record []byte) []byte {
	body := record[5:]
	half := len(body) / 2
	frame := func(b []byte) []byte {
		h := []byte{record[0], record[1], record[2], 0, 0}
		binary.BigEndian.PutUint16(h[3:], uint16(len(b))) //nolint:gosec // half a record
		return append(h, b...)
	}
	return append(frame(body[:half]), frame(body[half:])...)
}

func TestPeekSNI(t *testing.T) {
	hello := clientHello(t, "Slip.example.com")
	rows := []struct {
		name  string
		sent  []byte
		max   int
		sni   string
		fails bool
	}{
		{name: "one record", sent: hello, max: 16 << 10, sni: "Slip.example.com"},
		{name: "two records", sent: split(hello), max: 16 << 10, sni: "Slip.example.com"},
		{name: "no server name", sent: clientHello(t, ""), max: 16 << 10},
		{name: "plain HTTP", sent: []byte("GET / HTTP/1.1\r\nHost: slip.example.com\r\n\r\n"), max: 16 << 10, fails: true},
		{name: "longer than hello_max", sent: hello, max: len(hello) - 1, fails: true},
		{name: "nothing within hello_wait", max: 16 << 10, fails: true},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				c, s := net.Pipe()
				defer func() { _ = c.Close(); _ = s.Close() }()
				go func() { _, _ = c.Write(row.sent) }()
				sni, read, err := peekSNI(s, row.max, 10*time.Second)
				if row.fails {
					if err == nil {
						t.Fatalf("peekSNI read %q and no error, want an error", sni)
					}
					return
				}
				if err != nil || sni != row.sni || !bytes.Equal(read, row.sent) {
					t.Fatalf("peekSNI = %q, %d bytes, %v, want %q and the %d bytes sent", sni, len(read), err, row.sni, len(row.sent))
				}
			})
		})
	}
}

// FuzzPeekSNI holds that the peek never reads past hello_max and returns
// only bytes the client sent, in order.
func FuzzPeekSNI(f *testing.F) {
	hello := clientHello(f, "slip.example.com")
	f.Add(hello)
	f.Add(split(hello))
	f.Add(clientHello(f, ""))
	f.Add([]byte("GET / HTTP/1.1\r\n\r\n"))
	const limit = 1 << 10
	f.Fuzz(func(t *testing.T, sent []byte) {
		c, s := net.Pipe()
		defer func() { _ = s.Close() }()
		go func() {
			_, _ = c.Write(sent)
			_ = c.Close()
		}()
		_, read, err := peekSNI(s, limit, time.Second)
		if err == nil && (len(read) > limit || !bytes.HasPrefix(sent, read)) {
			t.Fatalf("peekSNI returned %d bytes that aren't a prefix of the %d sent within %d", len(read), len(sent), limit)
		}
	})
}
