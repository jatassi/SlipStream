package netsite

import (
	"net/netip"
	"slices"
	"time"

	"github.com/jatassi/slipstream/fakes/scenario"
	"github.com/jatassi/slipstream/internal/netfacts/script"
)

// stunPort is the first port a site's NAT maps a Node's STUN socket to,
// one per Node so two Nodes behind one address differ.
const stunPort = 50000

// Mapped is the address and port fake-stun answers origin, from its first
// server or its second, and false when the origin's site plays a STUN
// timeout. A site that plays a varying mapping answers the second server
// another port.
func (m *Model) Mapped(origin string, second bool) (netip.AddrPort, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := m.node(origin)
	if n == nil {
		return netip.AddrPortFrom(Outside, stunPort), true
	}
	if n.site.STUN == "timeout" {
		return netip.AddrPort{}, false
	}
	port := stunPort + uint16(n.index)
	if second && n.site.STUN == "varying" {
		port += 1000
	}
	src, _ := m.source(origin, false)
	return netip.AddrPortFrom(src, port), true
}

// Answers is whether origin's site answers STUN at all, and whether its
// router answers NAT-PMP, so doctor knows a silence it pings is a play.
func (m *Model) Answers(origin string) (stun, natPMP bool) {
	gw, ok := m.Gateway(origin)
	_, stun = m.Mapped(origin, false)
	return stun, ok && gw.Speaks("nat-pmp")
}

// Gateway is a site's router as it answers a Node behind it.
type Gateway struct {
	// WAN is the address it reports on its internet side, invalid when it
	// has none.
	WAN       netip.Addr
	Protocols []string
	Refuse    string
	// Router6 is its IPv6 address, invalid when the site has no IPv6.
	Router6       netip.Addr
	Pinholes      string
	PinholeRefuse string
	// Epoch is when it last started.
	Epoch time.Time
}

func (g Gateway) Speaks(protocol string) bool { return slices.Contains(g.Protocols, protocol) }

// Gateway is the router origin's gateway entry reaches, false when its
// site has none. The world's own socket answers as a public router that
// speaks every protocol.
func (m *Model) Gateway(origin string) (Gateway, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	st := m.siteOf(origin)
	if st == nil {
		return Gateway{WAN: Outside, Protocols: []string{"pcp", "nat-pmp", "upnp"}, Epoch: m.start}, true
	}
	if st.WAN == "none" {
		return Gateway{}, false
	}
	g := Gateway{Protocols: st.Mapping, Refuse: st.Refuse, Router6: st.router6(), Pinholes: st.Pinholes, PinholeRefuse: st.PinholeRefuse, Epoch: st.epoch}
	switch st.WAN {
	case "public":
		g.WAN = st.address
	case "cgnat", "private":
		g.WAN = st.gateway
	}
	return g, true
}

// Mapping is a forward on a site's router: one a protocol granted, or one
// the Admin set by hand, which Protocol leaves empty. An IPv6 one is a
// pinhole in the router's firewall to Addr, which the router names by
// UniqueID.
type Mapping struct {
	Family      script.Family
	Addr        netip.Addr
	Protocol    string
	Transport   string
	External    uint16
	Node        string
	Internal    uint16
	Lifetime    time.Duration
	Description string
	UniqueID    uint16
}

// Grant adds g to origin's site, replacing any forward of its family,
// address, external port and transport, and returns it as granted. A
// pinhole that replaces another keeps its UniqueID; a new one takes the
// next.
func (m *Model) Grant(origin string, g Mapping) Mapping {
	m.mu.Lock()
	defer m.mu.Unlock()
	st := m.siteOf(origin)
	if st == nil {
		return g
	}
	same := func(x Mapping) bool {
		return x.Family == g.Family && x.Addr == g.Addr && x.External == g.External && x.Transport == g.Transport
	}
	if g.Family == script.IPv6 {
		if i := slices.IndexFunc(st.granted, same); i >= 0 {
			g.UniqueID = st.granted[i].UniqueID
		} else {
			st.uniqueID++
			g.UniqueID = st.uniqueID
		}
	}
	st.granted = append(slices.DeleteFunc(st.granted, same), g)
	return g
}

// Pinhole is origin's site's pinhole named id.
func (m *Model) Pinhole(origin string, id uint16) (Mapping, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	st := m.siteOf(origin)
	if st == nil {
		return Mapping{}, false
	}
	i := slices.IndexFunc(st.granted, func(x Mapping) bool { return x.Family == script.IPv6 && x.UniqueID == id })
	if i < 0 {
		return Mapping{}, false
	}
	return st.granted[i], true
}

// External6 is the address the internet reaches origin's site's IPv6
// address a at: a itself, or its NPTv6 form.
func (m *Model) External6(origin string, a netip.Addr) netip.Addr {
	m.mu.Lock()
	defer m.mu.Unlock()
	if st := m.siteOf(origin); st != nil && st.nptv6.IsValid() && st.prefix6.Contains(a) {
		return rebase(a, st.nptv6)
	}
	return a
}

// Release removes origin's site's granted forwards that match picks out,
// false when there is none.
func (m *Model) Release(origin string, match func(Mapping) bool) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	st := m.siteOf(origin)
	if st == nil {
		return false
	}
	n := len(st.granted)
	st.granted = slices.DeleteFunc(st.granted, match)
	return len(st.granted) < n
}

// Forwards are the forwards origin's router lists over UPnP: the manual
// ones the Scenario lists, at their services' ports as they run now, and
// every IPv4 one granted.
func (m *Model) Forwards(origin string) []Mapping {
	m.mu.Lock()
	defer m.mu.Unlock()
	st := m.siteOf(origin)
	if st == nil {
		return nil
	}
	var out []Mapping
	for _, f := range st.Forwards {
		if !f.Listed {
			continue
		}
		at, err := m.locate(Service{Node: f.Node, Kind: f.Service})
		if err != nil {
			continue
		}
		out = append(out, Mapping{Family: script.IPv4, Transport: "TCP", External: at.Port(), Node: f.Node, Internal: at.Port(), Description: f.Service})
	}
	for _, g := range st.granted {
		if g.Family == script.IPv4 {
			out = append(out, g)
		}
	}
	return out
}

// LAN is a Node's address on its site's LAN, its internal client in a
// forward.
func (m *Model) LAN(node string) netip.Addr {
	m.mu.Lock()
	defer m.mu.Unlock()
	if n := m.node(node); n != nil {
		return n.lan()
	}
	return netip.Addr{}
}

// Answer is what a resolver answers in place of records.
type Answer uint8

const (
	NoError Answer = iota
	NXDomain
	ServFail
)

// Query is the record type a question asks for.
type Query uint8

const (
	QueryA Query = iota
	QueryAAAA
	QueryCAA
)

// Answered is fake-dns's answer to one question: the addresses or CAA
// records, each kept for TTL seconds, or an Answer in their place.
type Answered struct {
	Addrs  []netip.Addr
	CAA    []scenario.CAA
	TTL    uint32
	Answer Answer
}

// defaultTTL keeps a Node from holding an answer past the network cue.
const defaultTTL = 1

// Lookup is fake-dns's answer to origin's query for name: the record's
// own addresses or CAA set, or under a split resolver its home addresses.
func (m *Model) Lookup(origin, name string, q Query) Answered {
	m.mu.Lock()
	defer m.mu.Unlock()
	r, ok := m.record(name)
	if !ok {
		return Answered{Answer: NXDomain}
	}
	switch {
	case r.Answer == "nxdomain":
		return Answered{Answer: NXDomain}
	case r.Answer == "servfail", r.Answer == "aaaa-servfail" && q == QueryAAAA:
		return Answered{Answer: ServFail}
	}
	out := Answered{TTL: defaultTTL}
	if r.TTL > 0 {
		out.TTL = r.TTL
	}
	if q == QueryCAA {
		out.CAA = r.CAA
		return out
	}
	addrs := r.A
	if q == QueryAAAA {
		addrs = r.AAAA
	}
	if st := m.siteOf(origin); st != nil && st.Resolver == "split" && len(r.Home) > 0 {
		addrs = r.Home
	}
	for _, s := range addrs {
		if a := netip.MustParseAddr(s); a.Is6() == (q == QueryAAAA) {
			out.Addrs = append(out.Addrs, a)
		}
	}
	return out
}

// Validation is the A answer for name that an ACME CA's validation
// resolver gets: the public one, with each address a Node holds turned
// into 127.0.0.1, where the CA's validation front reaches that Node's
// relay.
func (m *Model) Validation(name string) Answered {
	out := m.Lookup(World, name, QueryA)
	m.mu.Lock()
	defer m.mu.Unlock()
	for i, a := range out.Addrs {
		if slices.ContainsFunc(m.nodes, func(n *nodeState) bool { return global(a) && n.holds(a) }) {
			out.Addrs[i] = loopback
		}
	}
	slices.SortFunc(out.Addrs, netip.Addr.Compare)
	out.Addrs = slices.Compact(out.Addrs)
	return out
}

var loopback = netip.MustParseAddr("127.0.0.1")

func (m *Model) record(name string) (scenario.Record, bool) {
	i := slices.IndexFunc(m.dns, func(r scenario.Record) bool { return lower(r.Name) == lower(name) })
	if i < 0 {
		return scenario.Record{}, false
	}
	return m.dns[i], true
}
