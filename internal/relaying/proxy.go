package relaying

import (
	"errors"
	"fmt"
	"net"
	"net/netip"

	"github.com/pires/go-proxyproto"
)

var errProxyVersion = errors.New("relaying: a PROXY header other than version 2 with PROXY command")

// proxied reads the PROXY v2 header a connection from relaying.proxy_from
// must open with, within hello_wait, and returns c with the header's
// source as its RemoteAddr. Any other connection is c itself.
func (r *Relay) proxied(c net.Conn) (net.Conn, error) {
	from := r.cfg.Section.ProxyFrom
	if !from.IsValid() || addrPortOf(c.RemoteAddr()).Addr() != from.Unmap() {
		return c, nil
	}
	p := proxyproto.NewConn(c,
		proxyproto.WithPolicy(proxyproto.REQUIRE),
		proxyproto.SetReadHeaderTimeout(r.cfg.Timings.HelloWait),
		proxyproto.ValidateHeader(func(h *proxyproto.Header) error {
			if h.Version != 2 || !h.Command.IsProxy() {
				return errProxyVersion
			}
			return nil
		}),
	)
	if p.ProxyHeader() == nil {
		_, err := p.Read(nil)
		return nil, fmt.Errorf("read the PROXY header from %s: %w", from, err)
	}
	return p, nil
}

// addrPortOf is a conn address unmapped, zero when it isn't IP.
func addrPortOf(a net.Addr) netip.AddrPort {
	var ap netip.AddrPort
	switch a := a.(type) {
	case *net.TCPAddr:
		ap = a.AddrPort()
	case *net.UDPAddr:
		ap = a.AddrPort()
	}
	return netip.AddrPortFrom(ap.Addr().Unmap(), ap.Port())
}
