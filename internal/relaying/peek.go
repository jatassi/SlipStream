package relaying

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"time"
)

var (
	errPeeked    = errors.New("relaying: the ClientHello was read")
	errHelloSize = errors.New("relaying: the ClientHello is longer than hello_max")
	errReadOnly  = errors.New("relaying: the SNI peek never writes")
)

// peekSNI reads a ClientHello across records, up to limit bytes within wait,
// through tls.Server on a conn that can't write, and returns the server
// name and every byte read. Anything else is an error and the caller
// closes the connection.
func peekSNI(c net.Conn, limit int, wait time.Duration) (name string, hello []byte, err error) {
	if err := c.SetReadDeadline(time.Now().Add(wait)); err != nil {
		return "", nil, fmt.Errorf("bound the ClientHello read: %w", err)
	}
	rec := &recording{Conn: c, max: limit}
	err = tls.Server(rec, &tls.Config{GetConfigForClient: func(h *tls.ClientHelloInfo) (*tls.Config, error) {
		name = h.ServerName
		return nil, errPeeked
	}}).HandshakeContext(context.Background())
	if !errors.Is(err, errPeeked) {
		return "", nil, fmt.Errorf("read the ClientHello: %w", err)
	}
	if err := c.SetReadDeadline(time.Time{}); err != nil {
		return "", nil, fmt.Errorf("clear the ClientHello deadline: %w", err)
	}
	return name, rec.read, nil
}

// recording keeps every byte read from its Conn, up to max, and refuses
// every write.
type recording struct {
	net.Conn
	max  int
	read []byte
}

func (r *recording) Read(b []byte) (int, error) {
	if len(r.read) >= r.max {
		return 0, errHelloSize
	}
	b = b[:min(len(b), r.max-len(r.read))]
	n, err := r.Conn.Read(b)
	r.read = append(r.read, b[:n]...)
	return n, err //nolint:wrapcheck // tls reads io.EOF as itself
}

func (*recording) Write([]byte) (int, error) { return 0, errReadOnly }

// prefixed reads hello before the rest of its Conn.
type prefixed struct {
	net.Conn
	hello []byte
}

func (p *prefixed) Read(b []byte) (int, error) {
	if len(p.hello) == 0 {
		return p.Conn.Read(b) //nolint:wrapcheck // a Reader returns io.EOF as itself
	}
	n := copy(b, p.hello)
	p.hello = p.hello[n:]
	return n, nil
}
