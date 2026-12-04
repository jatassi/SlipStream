package netsite

import (
	"net/netip"
	"slices"
	"strings"

	"github.com/jatassi/slipstream/fakes/scenario"
	"github.com/jatassi/slipstream/internal/netfacts/script"
)

// Arrival is where a connection from outside lands: a service on a Node,
// or one of the Admin's proxies, with the address it comes from.
type Arrival struct {
	Service Service
	Proxy   string
	Source  netip.Addr
	// Hairpin is a connection to its own site's public address, which the
	// router turned back in.
	Hairpin bool
}

// Route is the outside dialer's decision for a connection or, with UDP,
// a datagram flow from origin to to: through the site's NAT and forwards,
// its IPv6 firewall, the Node's own firewall and bind, or to a proxy. A
// cgnat site, and a double NAT whose outer router forwards nothing, let
// no connection in. A port no service of the Node listens on lands on its
// relay listener, the only one that takes UDP.
func (m *Model) Route(origin string, to netip.AddrPort, transport string) (Arrival, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	addr, six := to.Addr().Unmap(), to.Addr().Unmap().Is6()
	src, ok := m.source(origin, six)
	if !ok {
		return Arrival{}, ErrUnreachable
	}
	if i := slices.IndexFunc(m.proxies, func(p scenario.Proxy) bool { return netip.MustParseAddr(p.Address) == addr }); i >= 0 {
		if transport != TCP {
			return Arrival{}, ErrRefused
		}
		return Arrival{Proxy: m.proxies[i].Name, Source: src}, nil
	}
	from := m.siteOf(origin)
	if six {
		src = from.out6(netip.AddrPortFrom(src, 0), 0).Addr()
	}
	if i := slices.IndexFunc(m.nodes, func(n *nodeState) bool { return global(addr) && n.holds(n.site.in6(addr)) }); i >= 0 {
		n := m.nodes[i]
		inside := n.site.in6(addr)
		if six && n.site.Firewall6 != "open" && n.site != from && !n.site.pinholed(inside, to.Port(), transport) {
			return Arrival{}, ErrRefused
		}
		return m.arrive(n, to.Port(), transport, six, src, false)
	}
	if six {
		return Arrival{}, ErrUnreachable
	}
	i := slices.IndexFunc(m.sites, func(s *site) bool { return s.address == addr })
	if i < 0 {
		return Arrival{}, ErrUnreachable
	}
	st := m.sites[i]
	if st.WAN == "cgnat" || st.WAN == "none" || (st.WAN == "private" && st.Upstream != "forwarded") {
		return Arrival{}, ErrUnreachable
	}
	node, port, ok := m.forward(st, to.Port(), transport)
	if !ok {
		return Arrival{}, ErrRefused
	}
	return m.arrive(node, port, transport, false, src, st == from)
}

// forward is the Node and port a forward of transport on st sends port
// to. A manual forward carries TCP.
func (m *Model) forward(st *site, port uint16, transport string) (*nodeState, uint16, bool) {
	for _, g := range st.granted {
		if g.Family == script.IPv4 && g.Transport == transport && g.External == port {
			return m.node(g.Node), g.Internal, true
		}
	}
	if transport != TCP {
		return nil, 0, false
	}
	for _, f := range st.Forwards {
		if at, err := m.locate(Service{Node: f.Node, Kind: f.Service}); err == nil && at.Port() == port {
			return m.node(f.Node), port, true
		}
	}
	return nil, 0, false
}

// arrive lands a connection on n's service on port, through its firewall
// and bind, or on n's relay listener for port.
func (m *Model) arrive(n *nodeState, port uint16, transport string, six bool, src netip.Addr, hairpin bool) (Arrival, error) {
	i := slices.IndexFunc(scenario.Services, func(kind string) bool {
		at, err := m.locate(Service{Node: n.name, Kind: kind})
		return transport == TCP && err == nil && at.Port() == port
	})
	if i < 0 {
		relay := Service{Node: n.name, Kind: Relay, Port: port}
		if _, err := m.locate(relay); err != nil {
			return Arrival{}, ErrRefused
		}
		return Arrival{Service: relay, Source: src, Hairpin: hairpin}, nil
	}
	kind := scenario.Services[i]
	family := "ipv4"
	if six {
		family = "ipv6"
	}
	blocked := slices.ContainsFunc(n.firewall, func(r scenario.FirewallRule) bool {
		return r.Service == kind && r.Family == family && r.Policy == "blocks"
	})
	if blocked || (kind == HTTP && n.bind == script.BindLocal) {
		return Arrival{}, ErrRefused
	}
	return Arrival{Service: Service{Node: n.name, Kind: kind}, Source: src, Hairpin: hairpin}, nil
}

// Proxied is the service a proxy routes host to, false when none does.
func (m *Model) Proxied(host string) (Service, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, p := range m.proxies {
		for _, r := range p.Routes {
			if lower(r.Host) == lower(host) {
				return Service{Node: r.Node, Kind: r.Service}, true
			}
		}
	}
	return Service{}, false
}

// Where is where svc listens as its Node runs now.
func (m *Model) Where(svc Service) (netip.AddrPort, error) { return m.locate(svc) }

// Source is the IPv4 address the internet sees a connection from origin
// come from.
func (m *Model) Source(origin string) netip.Addr {
	m.mu.Lock()
	defer m.mu.Unlock()
	src, _ := m.source(origin, false)
	return src
}

// pinholed is whether st's router holds a pinhole of transport to port
// on its address a.
func (st *site) pinholed(a netip.Addr, port uint16, transport string) bool {
	return slices.ContainsFunc(st.granted, func(g Mapping) bool {
		return g.Family == script.IPv6 && g.Addr == a && g.Internal == port && g.Transport == transport
	})
}

// in6 is the address on st that the internet's a reaches: a, or under
// NPTv6 the internal address whose external form a is.
func (st *site) in6(a netip.Addr) netip.Addr {
	if st.nptv6.IsValid() && st.nptv6.Contains(a) {
		return rebase(a, st.prefix6)
	}
	return a
}

// nat66Port is the first port a site's NAT66 maps a Node's socket to,
// one per Node.
const nat66Port = 61000

// out6 is the address and port the internet sees a datagram from src on
// st come from, for the Node with index i: src itself, its NPTv6 form,
// or the address of the NAT66 on the site's router or upstream of it.
// The world's own socket has no site.
func (st *site) out6(src netip.AddrPort, i uint8) netip.AddrPort {
	if st == nil {
		return src
	}
	kind, _, _ := strings.Cut(st.Translate6, " ")
	switch kind {
	case "nptv6":
		if st.prefix6.Contains(src.Addr()) {
			return netip.AddrPortFrom(rebase(src.Addr(), st.nptv6), src.Port())
		}
	case "nat66":
		return netip.AddrPortFrom(netip.AddrFrom16([16]byte{0x20, 0x01, 0x0d, 0xb8, 0, 0x66, 0, st.index, 15: 1}), nat66Port+uint16(i))
	case "nat66-upstream":
		return netip.AddrPortFrom(netip.AddrFrom16([16]byte{0x20, 0x01, 0x0d, 0xb8, 0, 0x77, 0, st.index, 15: 9}), nat66Port+uint16(i))
	}
	return src
}

// Mapped6 is the address and port fake-stun answers a Binding origin
// sent over IPv6 from source, false when the origin's site plays a STUN
// timeout.
func (m *Model) Mapped6(origin string, source netip.AddrPort) (netip.AddrPort, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := m.node(origin)
	if n == nil {
		return source, true
	}
	if n.site.STUN == "timeout" {
		return netip.AddrPort{}, false
	}
	return n.site.out6(source, n.index), true
}
