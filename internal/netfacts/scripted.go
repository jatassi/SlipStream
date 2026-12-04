package netfacts

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"os"
	"slices"
	"sync"
	"time"

	"github.com/jatassi/slipstream/internal/netfacts/gateway"
	"github.com/jatassi/slipstream/internal/netfacts/script"
	"github.com/jatassi/slipstream/internal/netmodel"
)

// Scripted is the Fake world's scripted-network divergence: interfaces,
// the route, both routers, SlipStream's own listeners' scope, Docker's
// ports and the firewall come from the scripted readers' file at path,
// read again whenever it changes. Lookups stay host's, and so do packets
// to an IPv4 destination. A packet to an IPv6 destination goes to
// 127.0.0.1 on the same port, a UDP datagram behind the envelope that
// names its source and destination (R14).
func Scripted(path string, host Env) Env {
	s := &scripted{path: path, host: host}
	env := host
	env.Interfaces, env.Route, env.Router6, env.Self, env.Sockets, env.Firewall = s.interfaces, s.route, s.router6, s.self, s.sockets, s.firewall
	env.Net = scriptedNet{Net: host.Net, s: s}
	return env
}

type scripted struct {
	path string
	host Env
	mu   sync.Mutex
	mod  time.Time
	last script.File
}

func (s *scripted) interfaces(context.Context) ([]netmodel.Iface, error) {
	f, err := s.file()
	if err != nil {
		return nil, err
	}
	out := make([]netmodel.Iface, len(f.Interfaces))
	for i, fi := range f.Interfaces {
		out[i] = netmodel.Iface{Name: fi.Name, Index: i + 1, Tunnel: fi.Tunnel}
		for _, a := range fi.Addresses {
			out[i].Addrs = append(out[i].Addrs, netmodel.IfaceAddr{Prefix: a.Prefix, Temporary: tri(a.Temporary), Deprecated: tri(a.Deprecated)})
		}
	}
	return out, nil
}

func (s *scripted) route(context.Context, netip.Addr) (Route, error) {
	f, err := s.file()
	return Route{Iface: f.Egress, Gateway: f.Gateway}, err
}

func (s *scripted) router6(context.Context) (netip.Addr, error) {
	f, err := s.file()
	return f.Gateway6, err
}

// source6 is the address an unbound IPv6 socket leaves from: the
// script's first global unicast IPv6 address.
func (s *scripted) source6() (netip.Addr, error) {
	f, err := s.file()
	if err != nil {
		return netip.Addr{}, err
	}
	for _, i := range f.Interfaces {
		for _, a := range i.Addresses {
			if ad := a.Prefix.Addr(); ad.Is6() && ad.IsGlobalUnicast() {
				return ad, nil
			}
		}
	}
	return netip.Addr{}, errors.New("the script holds no IPv6 address to send from")
}

func (s *scripted) self() []netmodel.Listener {
	f, _ := s.file()
	local := f.Bind == script.BindLocal
	own := s.host.Self()
	for i := range own {
		own[i].V4, own[i].V6 = tri(!local), tri(!local)
		own[i].Loopback = local
	}
	return own
}

func (s *scripted) sockets(ctx context.Context, ports []uint16) ([]netmodel.Listener, error) {
	f, err := s.file()
	if err != nil {
		return nil, err
	}
	listeners, err := s.host.Sockets(ctx, ports)
	for i, l := range listeners {
		listeners[i].Docker = slices.ContainsFunc(f.Firewall, func(r script.Rule) bool { return r.Port == l.Port && r.Policy == script.Docker })
		if l.Loopback {
			listeners[i].V4, listeners[i].V6, listeners[i].Loopback = netmodel.Yes, netmodel.Yes, false
		}
	}
	return listeners, err
}

func (s *scripted) firewall(_ context.Context, _ string, qs []Query) ([]netmodel.Rule, error) {
	f, err := s.file()
	if err != nil {
		return nil, err
	}
	web := map[uint16]bool{}
	for _, l := range s.host.Self() {
		web[l.Port] = true
	}
	out := make([]netmodel.Rule, len(qs))
	for i, q := range qs {
		out[i] = netmodel.Rule{Port: q.Port, Family: q.Family}
		fam := map[netmodel.Family]script.Family{netmodel.IPv4: script.IPv4, netmodel.IPv6: script.IPv6}[q.Family]
		j := slices.IndexFunc(f.Firewall, func(r script.Rule) bool {
			return r.Family == fam && (r.Port == q.Port || r.Web && web[q.Port])
		})
		if j >= 0 {
			out[i].Policy = map[script.Policy]netmodel.Policy{script.Allows: netmodel.Allows, script.Blocks: netmodel.Blocks}[f.Firewall[j].Policy]
		}
	}
	return out, nil
}

// file is the script, read again when its modification time changed.
func (s *scripted) file() (script.File, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	info, err := os.Stat(s.path)
	if err != nil {
		return script.File{}, err //nolint:wrapcheck // the path names the file
	}
	if info.ModTime().Equal(s.mod) {
		return s.last, nil
	}
	f, err := script.Read(s.path)
	if err != nil {
		return script.File{}, err
	}
	s.mod, s.last = info.ModTime(), f
	return f, nil
}

func tri(b bool) netmodel.Tri {
	if b {
		return netmodel.Yes
	}
	return netmodel.No
}

var loopback4 = netip.AddrFrom4([4]byte{127, 0, 0, 1})

type scriptedNet struct {
	gateway.Net
	s *scripted
}

func (n scriptedNet) DialUDP(ctx context.Context, raddr netip.AddrPort) (net.Conn, error) {
	if raddr.Addr().Unmap().Is4() {
		return n.Net.DialUDP(ctx, raddr)
	}
	src, err := n.s.source6()
	if err != nil {
		return nil, err
	}
	return n.enveloped(ctx, src, raddr)
}

func (n scriptedNet) DialUDPFrom(ctx context.Context, local netip.Addr, raddr netip.AddrPort) (net.Conn, error) {
	if raddr.Addr().Unmap().Is4() {
		return n.Net.DialUDPFrom(ctx, local, raddr)
	}
	return n.enveloped(ctx, local, raddr)
}

func (n scriptedNet) DialTCPFrom(ctx context.Context, local netip.Addr, raddr netip.AddrPort) (net.Conn, error) {
	if raddr.Addr().Unmap().Is4() {
		return n.Net.DialTCPFrom(ctx, local, raddr)
	}
	return n.Net.DialTCPFrom(ctx, loopback4, netip.AddrPortFrom(loopback4, raddr.Port()))
}

func (n scriptedNet) enveloped(ctx context.Context, src netip.Addr, dst netip.AddrPort) (net.Conn, error) {
	c, err := n.Net.DialUDP(ctx, netip.AddrPortFrom(loopback4, dst.Port()))
	if err != nil {
		return nil, err
	}
	local := netip.AddrPortFrom(src, netip.MustParseAddrPort(c.LocalAddr().String()).Port())
	return &envelopedConn{Conn: c, header: script.Envelope(local, dst), local: local, remote: dst}, nil
}

// envelopedConn puts the envelope before each datagram it writes, and
// names the intended source and destination as its addresses. ReadFrom
// and WriteTo make it a net.PacketConn, which miekg/dns needs to speak
// UDP over it.
type envelopedConn struct {
	net.Conn
	header        []byte
	local, remote netip.AddrPort
}

func (c *envelopedConn) Write(b []byte) (int, error) {
	if _, err := c.Conn.Write(append(slices.Clip(c.header), b...)); err != nil {
		return 0, err //nolint:wrapcheck // the socket's own error
	}
	return len(b), nil
}

func (c *envelopedConn) WriteTo(b []byte, _ net.Addr) (int, error) { return c.Write(b) }

func (c *envelopedConn) ReadFrom(b []byte) (int, net.Addr, error) {
	n, err := c.Read(b)
	return n, c.RemoteAddr(), err
}

func (c *envelopedConn) LocalAddr() net.Addr  { return net.UDPAddrFromAddrPort(c.local) }
func (c *envelopedConn) RemoteAddr() net.Addr { return net.UDPAddrFromAddrPort(c.remote) }
