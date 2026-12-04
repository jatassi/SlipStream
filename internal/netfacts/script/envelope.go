package script

import (
	"net"
	"net/netip"

	"github.com/pires/go-proxyproto"
)

// Envelope is the PROXY v2 header the scripted network puts before each
// UDP datagram to an IPv6 destination, which it sends to 127.0.0.1 on
// the same port: the Fake world's only way to carry a datagram's family
// and intended source (R14).
func Envelope(src, dst netip.AddrPort) []byte {
	h, _ := proxyproto.HeaderProxyFromAddrs(2, net.UDPAddrFromAddrPort(src), net.UDPAddrFromAddrPort(dst)).Format()
	return h
}

// Open reads b's envelope: the intended source and destination and the
// datagram behind it, false when b carries none.
func Open(b []byte) (src, dst netip.AddrPort, rest []byte, ok bool) {
	h, rest, err := proxyproto.ParseUDPDatagram(b)
	if err != nil {
		return netip.AddrPort{}, netip.AddrPort{}, nil, false
	}
	from, to, ok := h.UDPAddrs()
	if !ok {
		return netip.AddrPort{}, netip.AddrPort{}, nil, false
	}
	return from.AddrPort(), to.AddrPort(), rest, true
}
