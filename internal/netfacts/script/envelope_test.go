package script_test

import (
	"bytes"
	"net/netip"
	"testing"

	"github.com/jatassi/slipstream/internal/netfacts/script"
)

func TestTheEnvelopeCarriesAnIPv6DatagramsSource(t *testing.T) {
	src, dst := netip.MustParseAddrPort("[2001:db8:1::20]:50000"), netip.MustParseAddrPort("[fe80::1]:5351")
	payload := []byte{2, 0, 0, 0}
	from, to, rest, ok := script.Open(append(script.Envelope(src, dst), payload...))
	if !ok || from != src || to != dst || !bytes.Equal(rest, payload) {
		t.Fatalf("Open = %s, %s, %v, %t; want %s, %s, %v", from, to, rest, ok, src, dst, payload)
	}
	for _, plain := range [][]byte{payload, {}, []byte("M-SEARCH * HTTP/1.1\r\n\r\n")} {
		if _, _, _, ok := script.Open(plain); ok {
			t.Errorf("Open(%q) found an envelope in a datagram with no header", plain)
		}
	}
}
