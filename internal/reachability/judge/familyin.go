package judge

import (
	"net/netip"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/jatassi/slipstream/internal/netmodel"
)

// familyIn is one family's facts, built once before any row runs, so a row
// never reads another row's result.
type familyIn struct {
	f          Facts
	pl         Placement
	fam        netmodel.Family
	route      FamilyRoute
	exposure   Exposure
	host       string
	publicPort uint16
	dns        dnsView
	o          origin
	class      netmodel.Class4
	notes      []netmodel.Note
	// port is the port the Origin hop reads: the public URL's port when a
	// program on the origin listens on it, else the Exposure's local port.
	port     uint16
	listener netmodel.Listener
	// own is the service's own listener when another program owns port.
	own                           netmodel.Listener
	firewall                      netmodel.Rule
	player, connectBack, proxyLeg *Dial
	server                        *ServerFacts
	// relay is the Relay Node, nil while no Node has Relaying, and fwd its
	// forward for this Exposure when hasFwd.
	relay  *Relay
	fwd    Forward
	hasFwd bool
}

func newFamilyIn(f Facts, pl Placement, fam netmodel.Family) *familyIn {
	o := originOf(f, pl.Origin)
	in := &familyIn{
		f: f, pl: pl, fam: fam, route: pl.Routes[fam], exposure: f.Exposure,
		publicPort: f.Exposure.PublicPort(), dns: answers(f, f.Origin.Node), o: o, server: f.Server,
	}
	if f.Exposure.Public != nil {
		in.host = f.Exposure.Public.Hostname()
	}
	in.class, in.notes = f.Rules.Classify(o.facts.Observed())
	in.port = f.Exposure.Local
	if _, ok := o.facts.Listener(in.publicPort); ok {
		in.port = in.publicPort
	}
	in.listener, _ = o.facts.Listener(in.port)
	in.own, _ = o.facts.Listener(f.Exposure.Local)
	in.firewall = o.facts.Rule(in.port, fam)
	for i := range f.Dials {
		d := &f.Dials[i]
		if d.Family != fam {
			continue
		}
		switch d.Kind {
		case PlayerDial:
			in.player = first(in.player, d)
		case ConnectBackDial:
			in.connectBack = first(in.connectBack, d)
		case ProxyLegDial:
			in.proxyLeg = first(in.proxyLeg, d)
		case RelayLegDial, BypassDial:
		}
	}
	if f.Relay != nil {
		in.relay = f.Relay
		in.fwd, in.hasFwd = f.Relay.Forwards[f.Exposure.ID]
	}
	return in
}

func first(a, b *Dial) *Dial {
	if a != nil {
		return a
	}
	return b
}

// ours is whether the program on the Origin hop's port is the service
// itself rather than a proxy in front of it.
func (in *familyIn) ours() bool { return in.port == in.exposure.Local }

func (in *familyIn) direct() bool { return in.route.Kind == Direct }

func (in *familyIn) plex() bool { return in.server != nil && in.server.Kind == Plex }

// through is whether this family goes through the Relay Node.
func (in *familyIn) through() bool { return in.route.Kind == ThroughRelay && in.relay != nil }

// relayed is whether any offered family goes through the Relay Node.
func (in *familyIn) relayed() bool {
	return in.relay != nil && slices.ContainsFunc(in.pl.Offered, func(f netmodel.Family) bool { return in.pl.Routes[f].Kind == ThroughRelay })
}

// subject is the service's name for a fix: the Media Server's name, a named
// port's transport and number, empty for SlipStream itself.
func (in *familyIn) subject() string {
	switch {
	case in.exposure.Kind == MediaServer && in.server != nil:
		return in.server.Name
	case in.exposure.Kind == NamedPort:
		return [...]string{TCP: "TCP", UDP: "UDP"}[in.exposure.Port.Transport] + " port " + strconv.Itoa(int(in.exposure.Port.Public))
	}
	return ""
}

func (in *familyIn) https() bool {
	return in.exposure.Public != nil && in.exposure.Public.Scheme == "https"
}

func (in *familyIn) udp() bool { return in.exposure.Port != nil && in.exposure.Port.Transport == UDP }

// localAddr is the origin's address inside the home, where a forward
// points.
func (in *familyIn) localAddr() netip.Addr {
	for _, i := range in.o.facts.Interfaces {
		for _, a := range i.Addrs {
			if ad := a.Prefix.Addr(); !i.Tunnel && ad.Is4() && in.f.Rules.Of(ad) == netmodel.Private {
				return ad
			}
		}
	}
	return in.o.facts.Egress.Local
}

// liveMapping is SlipStream's granted mapping of this family, a forward the
// router lists to the origin, or Plex's own mapping at the address this
// route uses. Only IPv4 has forwards and Plex's mapping.
func (in *familyIn) liveMapping() bool {
	nf := in.o.facts
	if slices.ContainsFunc(nf.Mappings, func(m netmodel.Mapping) bool {
		return m.Family == in.fam && m.Live() && m.External == in.publicPort
	}) {
		return true
	}
	if in.fam != netmodel.IPv4 {
		return false
	}
	if slices.ContainsFunc(nf.Gateway.Forwards, func(fw netmodel.Forward) bool {
		return fw.External == in.publicPort && nf.Holds(fw.Client)
	}) {
		return true
	}
	return in.plexCounts()
}

// plexCounts is Plex's own check counting for this route: mapped, at an
// address the route connects to, on the public port.
func (in *familyIn) plexCounts() bool {
	if in.fam != netmodel.IPv4 || !in.plex() || !in.server.Mapping.Counts() {
		return false
	}
	pub := in.server.Mapping.Public
	return pub.Port() == in.publicPort && slices.Contains(in.route.Dialed, pub.Addr())
}

// mappingRefused is SlipStream's mapping of this family refused, granted
// on another port or unanswered, so the step falls back to the manual
// forward.
func (in *familyIn) mappingRefused() bool {
	return slices.ContainsFunc(in.o.facts.Mappings, func(m netmodel.Mapping) bool {
		return m.Family == in.fam && m.Refused != netmodel.RefusedNone
	})
}

// forward is the forward SlipStream may map for this route on the origin's
// router: an offered Direct IPv4 route from the machine that serves it, not
// a reaching Node standing in, whose Media Server doesn't map its own port.
func (in *familyIn) forward() *PortForward {
	if in.fam != netmodel.IPv4 || !slices.Contains(in.pl.Offered, netmodel.IPv4) || !in.direct() || in.pl.Origin.IsZero() ||
		in.pl.OriginLabel == Reaching || in.plexCounts() {
		return nil
	}
	return &PortForward{External: in.publicPort, Internal: in.port}
}

// untestedPoints is what an untested family points to: Reachable on a
// Direct IPv4 route, where origin.class, origin.bind and origin.firewall
// point on their own, Reachable on a Direct IPv6 route whose pinholes are
// live or that the router can open, where origin.pinhole points on its
// own, Reachable on a relayed route no Node can test whose local facts all
// pass, and Fixable everywhere else, which nothing local can prove.
func (in *familyIn) untestedPoints() Verdict {
	switch {
	case in.direct() && in.fam == netmodel.IPv4:
		return Reachable
	case in.pinholesLive() || in.speaks6() && len(in.pinholes()) > 0:
		return Reachable
	case in.through() && in.relayStands():
		return Reachable
	}
	return Fixable
}

// pinholes are the IPv6 firewall openings this route needs on the origin's
// router: one per address the Direct route dials that the origin holds as
// a stable Global address, or as a ULA under NPTv6, while the service runs
// on the origin and listens for IPv6 on the port players use.
func (in *familyIn) pinholes() []Pinhole {
	if in.fam != netmodel.IPv6 || !in.direct() || in.pl.Origin.IsZero() || in.pl.OriginLabel == Reaching {
		return nil
	}
	if l, ok := in.o.facts.Listener(in.route.Port); !ok || l.Loopback || l.V6 == netmodel.No {
		return nil
	}
	var out []Pinhole
	for _, a := range in.route.Dialed {
		if p, ok := in.pinholeFor(a); ok && !slices.Contains(out, p) {
			out = append(out, p)
		}
	}
	return out
}

// pinholeFor is the pinhole for the dialed address a: the address the
// origin holds, its internal form under NPTv6.
func (in *familyIn) pinholeFor(a netip.Addr) (Pinhole, bool) {
	nf := in.o.facts
	a = in.held6(a)
	ia, ok := nf.Flags(a)
	k := in.f.Rules.Of(a)
	switch {
	case !ok, ia.Temporary == netmodel.Yes, ia.Deprecated == netmodel.Yes:
		return Pinhole{}, false
	case k == netmodel.Global, k == netmodel.ULA && nf.Class6 == netmodel.NPTv6:
		return Pinhole{Addr: a, Port: in.route.Port}, true
	}
	return Pinhole{}, false
}

// pinhole is SlipStream's IPv6 mapping row for p.
func (in *familyIn) pinhole(p Pinhole) (netmodel.Mapping, bool) {
	i := slices.IndexFunc(in.o.facts.Mappings, func(m netmodel.Mapping) bool {
		return m.Family == netmodel.IPv6 && m.Addr == p.Addr && m.External == p.Port
	})
	if i < 0 {
		return netmodel.Mapping{}, false
	}
	return in.o.facts.Mappings[i], true
}

// pinholesLive is a live pinhole for every address the route dials.
func (in *familyIn) pinholesLive() bool {
	if len(in.pinholes()) == 0 {
		return false
	}
	for _, a := range in.route.Dialed {
		p, ok := in.pinholeFor(a)
		if !ok {
			return false
		}
		if m, ok := in.pinhole(p); !ok || !m.Live() {
			return false
		}
	}
	return true
}

// speaks6 is the origin's IPv6 router answering a protocol that opens
// pinholes.
func (in *familyIn) speaks6() bool {
	p := in.o.facts.Gateway.Protocols6
	return p.PCP == netmodel.Yes || p.IGD2 == netmodel.Yes
}

// relayStands is the local-fact rule: no Node can test the family, the
// Relay Node is in step, its listener is bound for the family, the forward
// exists, the target's session is live, the leg passes, and for the UI and
// portal the certificate is valid.
func (in *familyIn) relayStands() bool {
	r := in.relay
	if r.Standing != RelayInStep || !in.hasFwd || !r.Links[in.fwd.Target].Live {
		return false
	}
	if ts, _ := Testers(in.f, in.pl, in.fam); len(ts) > 0 {
		return false
	}
	if l, ok := in.listen(); !ok || !l.Bound {
		return false
	}
	if leg, ok := r.Leg[in.exposure.ID]; !in.udp() && (!ok || !legPasses(leg)) {
		return false
	}
	return in.exposure.Kind != UIPortal || r.Cert != nil && r.Cert.Valid
}

// listen is the relay's listener of the forward for the family.
func (in *familyIn) listen() (RelayListener, bool) {
	i := slices.IndexFunc(in.relay.Listeners, func(l RelayListener) bool {
		return l.Forward == in.exposure.ID && l.Family == in.fam
	})
	if i < 0 {
		return RelayListener{}, false
	}
	return in.relay.Listeners[i], true
}

// targetPort is the port the forward reaches on its target: the UI's own
// listen port when the Controller serves it.
func (in *familyIn) targetPort() uint16 {
	if ap, err := netip.ParseAddrPort(in.fwd.Local); err == nil {
		return ap.Port()
	}
	return in.exposure.Local
}

// viewerSource is the address relayed viewers reach the forward's local
// address from: loopback when it is loopback, else the target's own
// address on that network.
func (in *familyIn) viewerSource() netip.Addr {
	ap, err := netip.ParseAddrPort(in.fwd.Local)
	if err != nil {
		return netip.Addr{}
	}
	host := ap.Addr().Unmap()
	if host.IsLoopback() {
		return host
	}
	for _, i := range in.f.Nodes[in.fwd.Target].Interfaces {
		for _, a := range i.Addrs {
			if a.Prefix.Contains(host) {
				return a.Prefix.Addr()
			}
		}
	}
	return netip.Addr{}
}

func legPasses(l LegResult) bool {
	return l.Stage >= Connected && (l.TLS == nil || l.TLS.Problem == TLSNone)
}

func (in *familyIn) forwardParams() Params {
	return Params{Node: in.o.node, Port: in.publicPort, LocalAddr: in.localAddr(), LocalPort: in.port}
}

// cause is the first local reason a connection would fail, the same Fix
// the row naming it returns, so two rows that name one cause give one
// step.
func (in *familyIn) cause() (Verdict, *Fix) {
	if in.through() {
		return in.relayCause()
	}
	if !in.direct() {
		switch {
		case in.proxyLeg != nil && in.proxyLeg.Stage >= Connected:
			return Fixable, fix(FixProxyPort, Params{Port: in.publicPort, Addr: in.route.Proxy})
		case in.listener.Loopback:
			return Fixable, in.bindFix()
		}
		return Fixable, fix(FixProxyForward, Params{Addr: in.route.Proxy, Node: in.o.node, Port: in.port})
	}
	dns := rowDNSA
	if in.fam == netmodel.IPv6 {
		dns = rowDNSAAAA
	}
	for _, r := range []row{dns, rowBind, rowFirewall, rowClass, rowClass6, rowPinhole} {
		if r.Only != nil && *r.Only != in.fam || !r.Applies(in) {
			continue
		}
		// An unrefused pinhole the router can't open says no more than the
		// AAAA step.
		if o := r.Eval(in); o.Fix != nil && (o.Result == Fails || o.Result == NotTested && (r.ID != CheckOriginPinhole || in.speaks6())) {
			return o.Points, o.Fix
		}
	}
	switch {
	case in.fam == netmodel.IPv6 && len(in.route.Dialed) == 0:
		return Fixable, in.aaaaMissing()
	case in.fam == netmodel.IPv6:
		return Fixable, fix(FixBrokenAAAA, Params{Host: in.host, Addr: in.route.Dialed[0], Port: in.publicPort, Node: in.o.node})
	case in.o.facts.Gateway.Addr.IsValid():
		return Fixable, fix(FixManualForward, in.forwardParams())
	}
	return Fixable, fix(FixNoGateway, Params{Node: in.o.node, Port: in.publicPort})
}

// relayCause is cause on a relayed route: the family's DNS check, then the
// Relay Node's own checks in route order, never the origin's bind or a
// proxy. With nothing local to blame, the relay's listener stands accused.
func (in *familyIn) relayCause() (Verdict, *Fix) {
	dns := rowDNSA
	if in.fam == netmodel.IPv6 {
		dns = rowDNSAAAA
	}
	for _, r := range []row{dns, rowRelayOnline, rowRelayForward, rowRelayListen, rowConnectionUp, rowConnectionLeg} {
		if r.Applies(in) {
			if o := r.Eval(in); o.Result == Fails {
				return o.Points, o.Fix
			}
		}
	}
	return Fixable, fix(FixRelayListen, Params{Relay: in.relay.Node, Port: in.publicPort, Family: ptr(in.fam)})
}

// required is whether this family is the one every player must reach.
func (in *familyIn) required() bool { return in.fam == in.pl.Required }

// unreachable is the gate on an outcome only a relay or work upstream of
// the home can fix: the required family keeps it, and any other family
// fails Fixable with removing its record.
func (in *familyIn) unreachable(o outcome) outcome {
	if in.required() {
		return o
	}
	return fails(Fixable, fix(FixDropRecord, in.drop()))
}

// relayReason is what only a relay could fix for IPv4 if it were
// required: no A beside an AAAA, or CGNAT no tester has proven wrong. It
// mirrors dns.a and origin.class.
func (in *familyIn) relayReason() *Fix {
	switch {
	case named(in) && in.route.Kind != Unplaced && len(in.dns.a) == 0 && len(in.dns.aaaa) > 0:
		return fix(FixNoA, Params{Host: in.host, Program: in.subject()})
	case in.direct() && in.class == netmodel.CGNAT && !in.proven():
		return fix(FixCGNAT, Params{Node: in.o.node, Program: in.subject()})
	}
	return nil
}

// proven is Plex's own check or a tester proving the family, which
// overrules every local guess.
func (in *familyIn) proven() bool {
	var g judging
	_, proven := g.rows(in, testerRows)
	return proven
}

// testerRows are the rows that prove a family. init sets them, since
// rowConnect's cause runs rowClass6, which reads them.
var testerRows []row

func init() { testerRows = []row{rowConnect, rowTLS, rowIdentity} }

// ipv4Would is required IPv6 failing for problem: what IPv4 would read if
// it were required. Needs a relay, or the Relay Node's step, when IPv4
// would need one; else turning IPv6 is enough off.
func (in *familyIn) ipv4Would(problem FactID) outcome {
	in4 := newFamilyIn(in.f, in.pl, netmodel.IPv4)
	if fx := in4.relayReason(); fx != nil {
		return in4.relayRoute(fx).with(Fact{ID: problem, Params: Params{Node: in.o.node}})
	}
	return fails(Fixable, fix(FixTurnOffIPv6Enough, Params{Node: in.o.node, Program: in.subject(), Reason: string(problem)}))
}

// drop is this family's record for a step to offer removing: the DNS
// record, or the public URL when its host is an address. Only a published
// Plex connection makes IPv6 required beside such a URL.
func (in *familyIn) drop() Params {
	if !hostIsName(in.exposure) {
		return Params{Drop: Drop{Family: in.fam, URL: in.exposure.Public.String()}}
	}
	return Params{Drop: Drop{Family: in.fam, Host: in.host}}
}

// stable6 is the address an AAAA should name: the pin while the origin
// holds it, else its pick, in the external form under NPTv6.
func (in *familyIn) stable6() netip.Addr { return in.o.facts.Stable6(in.f.Pins[in.o.node]) }

func (in *familyIn) aaaaMissing() *Fix {
	return fix(FixAAAAMissing, Params{Host: in.host, Node: in.o.node, Addr: in.stable6()})
}

func (in *familyIn) bindFix() *Fix {
	if in.listener.Program.SlipStream {
		return fix(FixBind, Params{Node: in.o.node})
	}
	return fix(FixBindProgram, Params{Node: in.o.node, Program: in.listener.Program.Name, Port: in.listener.Port})
}

// hopFacts are the family's neutral facts that no row owns.
func (in *familyIn) hopFacts() []placedFact {
	fam := in.fam
	var out []placedFact
	add := func(h HopKind, id FactID, p Params) {
		out = append(out, placedFact{h, Fact{ID: id, Family: &fam, Params: p}})
	}
	_, skipped := Testers(in.f, in.pl, fam)
	skipped = append(skipped, in.f.Skipped...)
	for _, s := range skipped {
		if s.Family != nil && *s.Family != fam {
			continue
		}
		if in.player == nil || s.Params.Tester == in.player.Tester {
			out = append(out, placedFact{PlayerHop, s})
		}
	}
	if d := in.proxyLeg; d != nil {
		add(ProxyHop, FactProxyLeg, Params{Tester: d.Tester, Node: in.o.node})
	}
	if in.pl.OriginLabel == Reaching && in.required() {
		add(OriginHop, FactClassFromReaching, Params{Node: in.o.node, Program: in.subject()})
	}
	if fam == netmodel.IPv6 {
		return append(out, in.serverFacts6()...)
	}
	if in.f.Churn[in.o.node] {
		add(OriginHop, FactAddressChurn, Params{Node: in.o.node})
	}
	if !in.direct() {
		add(OriginHop, FactClass, Params{Node: in.o.node, Class: in.class})
	}
	for _, n := range in.notes {
		id := FactSTUNVariesPort
		if n == netmodel.STUNVariesAddress {
			id = FactSTUNVariesAddress
		}
		add(OriginHop, id, Params{Node: in.o.node})
	}
	if slices.ContainsFunc(in.o.facts.Mappings, func(m netmodel.Mapping) bool {
		return m.Refused == netmodel.RefusedNone && m.Lifetime == 0
	}) {
		add(OriginHop, FactMappingPermanent, Params{Node: in.o.node})
	}
	return out
}

// serverFacts6 are the Media Server's own IPv6 facts: Plex accepting
// IPv6 on its own port whatever the AAAA's URL names (PM-5364), and
// another server's IPv6 setting off.
func (in *familyIn) serverFacts6() []placedFact {
	fam := netmodel.IPv6
	switch {
	case in.server == nil:
	case in.plex() && in.direct() && in.route.Port == in.publicPort && in.publicPort != in.exposure.Local:
		return []placedFact{{MediaServerHop, Fact{ID: FactPlexIPv6Port, Family: &fam, Params: Params{Node: in.o.node, Port: in.exposure.Local}}}}
	case !in.plex() && in.server.IPv6 == netmodel.No:
		return []placedFact{{MediaServerHop, Fact{ID: FactServerIPv6Off, Family: &fam, Params: Params{Node: in.o.node, Program: in.subject()}}}}
	}
	return nil
}

type placedFact struct {
	hop  HopKind
	fact Fact
}

// listsPublic is whether the Media Server lists the public URL among its
// custom URLs, by host and port with default ports normalized.
func (in *familyIn) listsPublic() bool {
	want := in.exposure.Public
	for _, c := range in.server.Custom {
		for _, s := range strings.Split(c, ",") {
			u, err := url.Parse(strings.TrimSpace(s))
			if err == nil && strings.EqualFold(u.Hostname(), want.Hostname()) &&
				(Exposure{Public: u}).PublicPort() == in.publicPort {
				return true
			}
		}
	}
	return false
}
