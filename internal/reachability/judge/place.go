package judge

import (
	"cmp"
	"net/netip"
	"slices"

	"github.com/jatassi/slipstream/internal/netmodel"
	"github.com/jatassi/slipstream/internal/role"
)

type Placement struct {
	Origin      role.NodeID
	OriginLabel OriginLabel
	// Required is the family every player must reach: IPv6 when IPv6 is
	// enough and the IPv6 route is Direct or Unplaced, else IPv4.
	Required netmodel.Family
	// Offered lists the required family first. With IPv6 required, IPv4 is
	// offered only by an A answer.
	Offered []netmodel.Family
	Routes  map[netmodel.Family]FamilyRoute
	Notes   []Fact // split-horizon, ipv6-skips-proxy
	// Bypass6 is the home IPv6 addresses a Media Server publishes beside
	// a relayed route, which players could reach without the Relay Node:
	// the targets of the Relay Node's dns.bypass6 connections.
	Bypass6 []netip.Addr
}

type FamilyRoute struct {
	Kind RouteKind
	// Dialed is the addresses a player would connect to.
	Dialed []netip.Addr
	// Proxy is the own proxy's or Relay Node's address, and ProxyNode the
	// paired Node that holds it.
	Proxy     netip.Addr
	ProxyNode role.NodeID
	Hops      []HopKind
	// Port is the port players use over this family: a Plex-published
	// IPv6 connection's own, else the public port.
	Port uint16
}

var hopsOf = map[RouteKind][]HopKind{
	Direct:       {PlayerHop, DNSHop, TLSHop, OriginHop, MediaServerHop},
	Unplaced:     {PlayerHop, DNSHop, TLSHop, OriginHop, MediaServerHop},
	OwnProxy:     {PlayerHop, DNSHop, ProxyHop, TLSHop, OriginHop, MediaServerHop},
	ThroughRelay: {PlayerHop, DNSHop, RelayHop, TLSHop, NodeLinkHop, OriginHop, MediaServerHop},
}

// portHops is a named port's route: no name to look up and no TLS.
var portHops = []HopKind{PlayerHop, RelayHop, NodeLinkHop, OriginHop}

// Place decides each family's route and hops from the DNS answers, the
// origin and the paired Nodes. The run calls it before testing to pick
// testers, and Judge calls it again on the full facts.
func Place(f Facts) Placement {
	if f.Exposure.Kind == NamedPort {
		return placePort(f)
	}
	v := answers(f, f.Origin.Node)
	pl := Placement{Origin: f.Origin.Node, OriginLabel: f.Origin.Label, Required: netmodel.IPv4, Routes: map[netmodel.Family]FamilyRoute{}}
	if f.Exposure.Kind == UIPortal {
		for _, a := range v.a {
			if n, ok := f.Paired[a]; ok && slices.Contains(f.Origin.Serving, n) {
				pl.Origin, pl.OriginLabel = n, Serving
				break
			}
		}
	}
	o := originOf(f, pl.Origin)
	r4 := o.place(v.a, v.outside)
	published, port6 := published6(f)
	if r4.Kind == ThroughRelay {
		pl.Bypass6, published = published, nil
	}
	r6, ok6 := o.place6(v.aaaa, published, port6, r4.Kind == ThroughRelay)
	if !ok6 && f.Exposure.IPv6Enough && r4.Kind != ThroughRelay && hostIsName(f.Exposure) {
		r6, ok6 = route(Direct, nil), true
	}
	pl.offer(f.Exposure, len(v.a) > 0, r4, r6, ok6)
	if len(pl.Offered) == 2 && r4.Kind == OwnProxy && r6.Kind == Direct {
		pl.Notes = append(pl.Notes, Fact{ID: FactIPv6SkipsProxy, Params: Params{Node: pl.Origin, Addr: r4.Proxy}})
	}
	if r4.Kind != Unplaced {
		if home := v.homeLocal(f.Rules); home.IsValid() {
			pl.Notes = append(pl.Notes, Fact{ID: FactSplitHorizon, Params: Params{Host: f.Exposure.Public.Hostname(), Addr: home}})
		}
	}
	pl.finish(f.Exposure)
	return pl
}

// finish gives each route the public port unless it has its own, and ends
// the UI and portal's routes at the origin: SlipStream itself.
func (pl *Placement) finish(e Exposure) {
	for fam, r := range pl.Routes {
		if r.Port == 0 {
			r.Port = e.PublicPort()
		}
		if e.Kind == UIPortal {
			r.Hops = slices.DeleteFunc(slices.Clone(r.Hops), func(k HopKind) bool { return k == MediaServerHop })
		}
		pl.Routes[fam] = r
	}
}

// offer decides the required family and offers it first. With IPv6
// required, IPv4 is offered only by an A answer.
func (pl *Placement) offer(e Exposure, hasA bool, r4, r6 FamilyRoute, ok6 bool) {
	if ok6 && e.IPv6Enough && (r6.Kind == Direct || r6.Kind == Unplaced) {
		pl.Required = netmodel.IPv6
	}
	add := func(fam netmodel.Family, r FamilyRoute) {
		pl.Routes[fam] = r
		pl.Offered = append(pl.Offered, fam)
	}
	switch {
	case pl.Required == netmodel.IPv6:
		add(netmodel.IPv6, r6)
		if hasA {
			add(netmodel.IPv4, r4)
		}
	case ok6:
		add(netmodel.IPv4, r4)
		add(netmodel.IPv6, r6)
	default:
		add(netmodel.IPv4, r4)
	}
}

// origin is the origin's network as placement and the rows read it.
type origin struct {
	f       *Facts
	node    role.NodeID
	facts   netmodel.NetworkFacts
	public4 netip.Addr
	addrs   []netip.Addr   // Public4, the gateway's Global WAN, Global interface addresses
	slash64 []netip.Prefix // the Global /64s it holds, then its external ones
}

// slash64s is the Global /64s a Node holds, then the Global /64s its IPv6
// STUN answers map to: the external form under NPTv6.
func slash64s(r netmodel.Rules, nf netmodel.NetworkFacts) []netip.Prefix {
	out := r.Prefixes6(nf.Interfaces)
	for _, s := range nf.STUN6 {
		if p := netmodel.Slash64(s.Mapped.Addr()); s.Err == netmodel.STUNNone && r.Global(s.Mapped.Addr()) && !slices.Contains(out, p) {
			out = append(out, p)
		}
	}
	return out
}

func originOf(f Facts, node role.NodeID) origin {
	nf := f.Nodes[node]
	o := origin{f: &f, node: node, facts: nf, public4: f.Rules.Public4(nf.Observed()), slash64: slash64s(f.Rules, nf)}
	if o.public4.IsValid() {
		o.addrs = append(o.addrs, o.public4)
	}
	if w := nf.Gateway.WAN; f.Rules.Global(w) {
		o.addrs = append(o.addrs, w)
	}
	for _, i := range nf.Interfaces {
		for _, a := range i.Addrs {
			if f.Rules.Global(a.Prefix.Addr()) {
				o.addrs = append(o.addrs, a.Prefix.Addr())
			}
		}
	}
	return o
}

func (o origin) holds(a netip.Addr) bool {
	if a.Is6() && o.f.Rules.Global(a) {
		return slices.Contains(o.slash64, netmodel.Slash64(a))
	}
	return slices.Contains(o.addrs, a)
}

func (o origin) previous(a netip.Addr) bool {
	if a.Is6() {
		return slices.Contains(o.facts.Previous6, netmodel.Slash64(a))
	}
	return o.facts.Previous4.IsValid() && a == o.facts.Previous4
}

// placePort is a named port's route: the Relay Node's address for each
// family it has, IPv4 always offered.
func placePort(f Facts) Placement {
	pl := Placement{Origin: f.Origin.Node, OriginLabel: f.Origin.Label, Required: netmodel.IPv4, Routes: map[netmodel.Family]FamilyRoute{},
		Offered: []netmodel.Family{netmodel.IPv4}}
	r := FamilyRoute{Kind: ThroughRelay, Hops: portHops}
	rel := f.Relay
	if rel == nil {
		pl.Routes[netmodel.IPv4] = r
		return pl
	}
	r.ProxyNode = rel.Node
	if rel.Public4.IsValid() {
		r.Proxy, r.Dialed = rel.Public4, []netip.Addr{rel.Public4}
	}
	pl.Routes[netmodel.IPv4] = r
	r.Port = f.Exposure.PublicPort()
	if rel.Global6.IsValid() {
		r.Proxy, r.Dialed = rel.Global6, []netip.Addr{rel.Global6}
		pl.Routes[netmodel.IPv6] = r
		pl.Offered = append(pl.Offered, netmodel.IPv6)
	}
	return pl
}

// place routes a family's answers: through the Relay Node when any of
// them is its address, so the others fail the DNS check, then Direct when
// the origin holds or held one, else the own proxy the first one names.
func (o origin) place(as []netip.Addr, outside bool) FamilyRoute {
	r := o.f.Rules
	if rel := o.f.Relay; rel != nil {
		if i := slices.IndexFunc(as, rel.holds); i >= 0 {
			fr := route(ThroughRelay, as)
			fr.Proxy, fr.ProxyNode = as[i], rel.Node
			return fr
		}
	}
	switch {
	case len(as) == 0:
		return route(Direct, nil)
	case !outside && !slices.ContainsFunc(as, r.Global):
		return route(Unplaced, as)
	case slices.ContainsFunc(as, o.holds) || slices.ContainsFunc(as, o.previous) ||
		slices.ContainsFunc(as, func(a netip.Addr) bool { return !r.Global(a) }):
		return route(Direct, as)
	}
	fr := route(OwnProxy, as)
	fr.Proxy = as[0]
	fr.ProxyNode = o.f.Paired[as[0]]
	return fr
}

// place6 offers IPv6 for a Global AAAA or a Global published IPv6
// connection, never for any other class. Under a relayed A it offers IPv6
// through the Relay Node only, so a home AAAA fails dns.aaaa there.
func (o origin) place6(aaaa, published []netip.Addr, port uint16, relayed bool) (FamilyRoute, bool) {
	global := slices.DeleteFunc(slices.Clone(aaaa), func(a netip.Addr) bool { return !o.f.Rules.Global(a) })
	switch {
	case len(global) > 0 && relayed:
		fr := route(ThroughRelay, global)
		fr.Proxy, fr.ProxyNode = o.f.Relay.Global6, o.f.Relay.Node
		return fr, true
	case len(global) > 0:
		return o.place(global, true), true
	case len(published) > 0:
		fr := route(Direct, published)
		fr.Port = port
		return fr, true
	}
	return FamilyRoute{}, false
}

// hostIsName is a public URL whose host is a name, not an address.
func hostIsName(e Exposure) bool {
	if e.Public == nil {
		return false
	}
	_, err := netip.ParseAddr(e.Public.Hostname())
	return err != nil
}

func route(k RouteKind, as []netip.Addr) FamilyRoute {
	return FamilyRoute{Kind: k, Dialed: as, Hops: hopsOf[k]}
}

// published6 is the Global home IPv6 addresses a Media Server publishes,
// and the port the first of them lists.
func published6(f Facts) (addrs []netip.Addr, port uint16) {
	if f.Server == nil {
		return nil, 0
	}
	for _, c := range f.Server.Published {
		if c.Family == netmodel.IPv6 && !c.Relay && f.Rules.Global(c.Addr) && (f.Relay == nil || !f.Relay.holds(c.Addr)) {
			addrs = append(addrs, c.Addr)
			port = cmp.Or(port, c.Port)
		}
	}
	return addrs, port
}

func (r *Relay) holds(a netip.Addr) bool {
	return a.IsValid() && (a == r.Public4 || a == r.Global6)
}

// dnsView is the answers that decide the route: outside resolvers' when any
// outside Node resolved, else the home Nodes'.
type dnsView struct {
	a, aaaa       []netip.Addr
	errA, errAAAA DNSError
	outside       bool
	home          []netip.Addr // home resolvers' A answers, beside outside ones
}

func answers(f Facts, originNode role.NodeID) dnsView {
	if f.Exposure.Public == nil {
		return dnsView{}
	}
	if a, err := netip.ParseAddr(f.Exposure.Public.Hostname()); err == nil {
		if a.Is4() {
			return dnsView{a: []netip.Addr{a}, outside: true}
		}
		return dnsView{aaaa: []netip.Addr{a}, outside: true}
	}
	var out, home []DNSAnswer
	for _, d := range f.DNS {
		if outsideOf(f, originNode, d.By) {
			out = append(out, d)
		} else {
			home = append(home, d)
		}
	}
	v := dnsView{outside: len(out) > 0}
	chosen := home
	if v.outside {
		chosen = out
		for _, d := range home {
			v.home = append(v.home, d.A...)
		}
	}
	for _, d := range chosen {
		v.a = union(v.a, d.A)
		v.aaaa = union(v.aaaa, d.AAAA)
		if v.errA == DNSNone {
			v.errA = d.ErrA
		}
		if v.errAAAA == DNSNone {
			v.errAAAA = d.ErrAAAA
		}
	}
	return v
}

// homeLocal is a non-Global answer a home resolver got while outside ones
// answered: split-horizon DNS, a neutral fact.
func (v dnsView) homeLocal(r netmodel.Rules) netip.Addr {
	for _, a := range v.home {
		if !r.Global(a) {
			return a
		}
	}
	return netip.Addr{}
}

func union(a, b []netip.Addr) []netip.Addr {
	for _, x := range b {
		if !slices.Contains(a, x) {
			a = append(a, x)
		}
	}
	return a
}

// outsideOf is whether n is outside the origin's network: it shares
// neither the origin's Public4 nor any of its /64s, and has a Public4 of
// its own or, with IPv6 is enough on, connects out over IPv6.
func outsideOf(f Facts, originNode, n role.NodeID) bool {
	nf := f.Nodes[n]
	return n != originNode && !sameNetwork(f, originNode, n) &&
		(f.Rules.Public4(nf.Observed()).IsValid() || f.Exposure.IPv6Enough && nf.Class6.CanTest())
}

func sameNetwork(f Facts, a, b role.NodeID) bool {
	fa, fb := f.Nodes[a], f.Nodes[b]
	pa, pb := f.Rules.Public4(fa.Observed()), f.Rules.Public4(fb.Observed())
	if pa.IsValid() && pa == pb {
		return true
	}
	sa := slash64s(f.Rules, fa)
	return slices.ContainsFunc(slash64s(f.Rules, fb), func(p netip.Prefix) bool { return slices.Contains(sa, p) })
}
