package judge

import (
	"net/netip"
	"slices"
	"strings"
	"time"

	"github.com/jatassi/slipstream/internal/netmodel"
)

// row is one check of the table. Each verdict rule is a row or a case in a
// row's Eval. Rows emit FixIDs and FactIDs with Params, never sentences.
type row struct {
	ID  CheckID
	Hop HopKind
	// Only is the one family the row runs for; nil runs it for every
	// offered family. An Exposure row has no family at all.
	Only       *netmodel.Family
	Applies    func(in *familyIn) bool
	LocalGuess bool // a passing outside test overrules it into a fact
	Eval       func(in *familyIn) outcome
}

type outcome struct {
	Result   Result
	Fact     bool
	Points   Verdict
	Observed Value
	Fix      *Fix
	Facts    []Fact // added to the check's hop
	Found    *Fact
	byPlex   bool
}

func passes() outcome                      { return outcome{Result: Passes} }
func notReached() outcome                  { return outcome{Result: NotReached} }
func notUsed() outcome                     { return outcome{Result: NotUsed} }
func fails(v Verdict, fx *Fix) outcome     { return outcome{Result: Fails, Points: v, Fix: fx} }
func notTested(v Verdict, fx *Fix) outcome { return outcome{Result: NotTested, Points: v, Fix: fx} }
func fix(id FixID, p Params) *Fix          { return &Fix{ID: id, Params: p} }
func asFact(v Value, facts ...Fact) outcome {
	return outcome{Result: Passes, Fact: true, Observed: v, Facts: facts}
}
func (o outcome) with(facts ...Fact) outcome { o.Facts = append(o.Facts, facts...); return o }
func (o outcome) seen(v Value) outcome       { o.Observed = v; return o }
func (f *Fix) action(a Action) *Fix          { f.Action = &a; return f }

func ptr[T any](v T) *T { return &v }

func always(*familyIn) bool { return true }

func addrs(as []netip.Addr) Value {
	s := make([]string, len(as))
	for i, a := range as {
		s[i] = a.String()
	}
	return Value{Text: strings.Join(s, ", ")}
}

// named is an Exposure with a public host to look up: not a named port.
func named(in *familyIn) bool { return in.exposure.Public != nil }

var rowDNSA = row{ID: CheckDNSA, Hop: DNSHop, Only: ptr(netmodel.IPv4), Applies: named,
	Eval: func(in *familyIn) outcome {
		o := dnsA(in)
		if in.relay != nil && slices.ContainsFunc(in.dns.a, cloudflare) {
			o = o.with(Fact{ID: FactCloudflare, Params: Params{Host: in.host}})
		}
		return o
	}}

func dnsA(in *familyIn) outcome {
	d, r := in.dns, in.f.Rules
	seen := addrs(d.a)
	nonGlobal := slices.IndexFunc(d.a, func(a netip.Addr) bool { return !r.Global(a) })
	switch {
	case in.route.Kind == Unplaced:
		// Only home resolvers answered, all non-Global. A neutral fact;
		// outside.connect carries the Not tested step.
		return asFact(seen, Fact{ID: FactSplitHorizon, Params: Params{Host: in.host, Addr: d.a[0]}})
	case len(d.a) == 0 && len(d.aaaa) > 0:
		return noA(in)
	case in.exposure.Kind == UIPortal && !slices.ContainsFunc(d.a, r.Global):
		return fails(Fixable, fix(FixPrivateAddress, Params{URL: in.exposure.Public.String()})).seen(seen)
	case len(d.a) == 0:
		return fails(Fixable, fix(FixDNSFailed, Params{Host: in.host, Raw: d.errA.String()}))
	case in.through():
		// Every A must be the Relay Node's: players given another skip it.
		if i := slices.IndexFunc(d.a, func(a netip.Addr) bool { return !in.relay.holds(a) }); i >= 0 {
			return fails(Fixable, fix(FixExtraA, Params{Host: in.host, Addr: d.a[i], Relay: in.relay.Node})).seen(seen).with(in.ttl(d.a[i])...)
		}
	case in.direct() && in.o.public4.IsValid() && slices.ContainsFunc(d.a, in.o.previous):
		return fails(Fixable, fix(FixStaleA, Params{Host: in.host, Addr: in.o.facts.Previous4, Want: in.o.public4})).seen(seen)
	case in.direct() && nonGlobal >= 0:
		return fails(Fixable, fix(FixPrivateA, Params{Host: in.host, Addr: d.a[nonGlobal]})).seen(seen)
	case in.direct():
		if i := slices.IndexFunc(d.a, func(a netip.Addr) bool { return !in.o.holds(a) }); i >= 0 {
			return fails(Fixable, fix(FixExtraA, Params{Host: in.host, Addr: d.a[i]})).seen(seen)
		}
	}
	return passes().seen(seen)
}

// noA is an AAAA with no A. IPv6 alone never replaces the relay (ADR 0022),
// and with a Relay Node assigned the step is to use it.
func noA(in *familyIn) outcome {
	p := Params{Host: in.host, Program: in.subject()}
	switch {
	case in.relay == nil || !in.exposure.Relayed:
		return in.relayInstead(fix(FixNoA, p))
	case !in.relay.Public4.IsValid():
		return fails(Fixable, in.relayIPv4())
	}
	return fails(Fixable, fix(FixNoA, p))
}

// relayInstead is a route only a Relay Node can carry, behind the gate.
func (in *familyIn) relayInstead(fx *Fix) outcome { return in.unreachable(in.relayRoute(fx)) }

// relayRoute is Needs a relay with fx while no Relay Node is assigned, else
// Fixable by turning the route through it.
func (in *familyIn) relayRoute(fx *Fix) outcome {
	if in.relay == nil {
		return fails(NeedsRelay, fx.action(Action{Kind: SetUpRelay}))
	}
	if in.exposure.Kind != UIPortal {
		return fails(Fixable, fix(FixTurnOnRelay, Params{Relay: in.relay.Node, Node: in.o.node, Program: in.subject()}))
	}
	if !in.relay.Public4.IsValid() {
		return fails(Fixable, in.relayIPv4())
	}
	return fails(Fixable, fix(FixTurnOnRelayUI, Params{Relay: in.relay.Node, Node: in.o.node, Host: in.host, Want: in.relay.Public4}))
}

func (in *familyIn) relayIPv4() *Fix {
	return fix(FixRelayIPv4, Params{Relay: in.relay.Node}).action(Action{Kind: SetUpRelay})
}

// ttl is the moment the last resolver that answered a may drop it.
func (in *familyIn) ttl(a netip.Addr) []Fact {
	var until time.Time
	for _, d := range in.f.DNS {
		as, ttls := d.A, d.TTLA
		if a.Is6() {
			as, ttls = d.AAAA, d.TTLAAAA
		}
		if i := slices.Index(as, a); i >= 0 && i < len(ttls) {
			if t := d.At.Add(time.Duration(ttls[i]) * time.Second); t.After(until) {
				until = t
			}
		}
	}
	if until.IsZero() {
		return nil
	}
	return []Fact{{ID: FactTTL, Params: Params{Addr: a, Date: until}}}
}

// cloudflareRanges are Cloudflare's published proxy ranges
// (https://www.cloudflare.com/ips/).
var cloudflareRanges = func() []netip.Prefix {
	var out []netip.Prefix
	for _, s := range []string{
		"173.245.48.0/20", "103.21.244.0/22", "103.22.200.0/22", "103.31.4.0/22", "141.101.64.0/18",
		"108.162.192.0/18", "190.93.240.0/20", "188.114.96.0/20", "197.234.240.0/22", "198.41.128.0/17",
		"162.158.0.0/15", "104.16.0.0/13", "104.24.0.0/14", "172.64.0.0/13", "131.0.72.0/22",
		"2400:cb00::/32", "2606:4700::/32", "2803:f800::/32", "2405:b500::/32", "2405:8100::/32",
		"2a06:98c0::/29", "2c0f:f248::/32",
	} {
		out = append(out, netip.MustParsePrefix(s))
	}
	return out
}()

func cloudflare(a netip.Addr) bool {
	return slices.ContainsFunc(cloudflareRanges, func(p netip.Prefix) bool { return p.Contains(a) })
}

// rowDNSAAAA runs for IPv6 whenever the deciding resolvers saw an AAAA
// answer or error, offered or not, and for a public name while IPv6 is
// required. A failing or non-Global AAAA offers nothing, yet clients that
// ask for IPv6 stall on it.
var rowDNSAAAA = row{ID: CheckDNSAAAA, Hop: DNSHop, Only: ptr(netmodel.IPv6),
	Applies: func(in *familyIn) bool { return aaaaSeen(in) || in.required() && hostIsName(in.exposure) },
	Eval: func(in *familyIn) outcome {
		d, r := in.dns, in.f.Rules
		seen := addrs(d.aaaa)
		switch {
		case in.pl.Routes[netmodel.IPv4].Kind == Unplaced:
			return asFact(seen)
		case d.errAAAA != DNSNone:
			return fails(Fixable, fix(FixAAAAFailed, Params{Host: in.host, Raw: d.errAAAA.String()}))
		case len(d.aaaa) == 0:
			return fails(Fixable, in.aaaaMissing())
		}
		if i := slices.IndexFunc(d.aaaa, func(a netip.Addr) bool { return !r.Global(a) }); i >= 0 {
			return fails(Fixable, fix(FixPrivateAAAA, Params{Host: in.host, Addr: d.aaaa[i]})).seen(seen)
		}
		if in.through() {
			return relayAAAA(in).seen(seen)
		}
		if !in.direct() {
			return passes().seen(seen)
		}
		if i := slices.IndexFunc(d.aaaa, in.o.previous); i >= 0 {
			p := Params{Host: in.host, Addr: d.aaaa[i], Node: in.o.node, Want: in.stable6()}
			if len(in.o.slash64) > 0 {
				p.Prefix = in.o.slash64[0]
			}
			return fails(Fixable, fix(FixPrefixChange, p)).seen(seen)
		}
		if i := slices.IndexFunc(d.aaaa, func(a netip.Addr) bool { return !in.o.holds(a) }); i >= 0 {
			return fails(Fixable, fix(FixAAAAOffOrigin, Params{Host: in.host, Addr: d.aaaa[i], Node: in.o.node})).seen(seen)
		}
		if fx := in.notStable(d.aaaa); fx != nil {
			return fails(Fixable, fx).seen(seen)
		}
		return passes().seen(seen)
	}}

// notStable is an AAAA naming an address of the origin that changes: a
// temporary or deprecated one, or one in a held /64 that no interface has.
// It reads only while the origin's flags are known, and under NPTv6 only an
// address with its own STUN answer.
func (in *familyIn) notStable(aaaa []netip.Addr) *Fix {
	nf := in.o.facts
	if !netmodel.FlagsKnown(nf.Interfaces) {
		return nil
	}
	for _, a := range aaaa {
		held, ok := nf.Internal6(a)
		switch {
		case ok:
		case nf.Class6 == netmodel.NPTv6 || !slices.Contains(in.f.Rules.Prefixes6(nf.Interfaces), netmodel.Slash64(a)):
			continue
		default:
			held = a
		}
		var reason string
		switch ia, ok := nf.Flags(held); {
		case !ok:
			reason = "gone"
		case ia.Temporary == netmodel.Yes:
			reason = "temporary"
		case ia.Deprecated == netmodel.Yes:
			reason = "deprecated"
		default:
			continue
		}
		return fix(FixAAAANotStable, Params{Host: in.host, Addr: a, Node: in.o.node, Reason: reason, Want: in.stable6()})
	}
	return nil
}

// relayAAAA is every AAAA the Relay Node's: a home one under a relayed A
// lets IPv6 players skip it.
func relayAAAA(in *familyIn) outcome {
	r := in.relay
	if i := slices.IndexFunc(in.dns.aaaa, func(a netip.Addr) bool { return !r.holds(a) }); i >= 0 {
		a := in.dns.aaaa[i]
		return fails(Fixable, fix(FixRelayAAAA, Params{Host: in.host, Addr: a, Relay: r.Node, Want: r.Global6})).with(in.ttl(a)...)
	}
	return passes()
}

func aaaaSeen(in *familyIn) bool {
	d := in.dns
	return len(d.aaaa) > 0 || d.errAAAA != DNSNone && (d.errAAAA != NXDomain || d.errA != NXDomain)
}

// notReaching is every origin row but class on a Media Server that runs on
// no Node: the reaching Node's bind and firewall say nothing about it.
func notReaching(in *familyIn) bool { return in.pl.OriginLabel != Reaching }

// rowBind reads the program on the Origin hop's port. Another program
// there, Caddy or IIS, is judged by its own socket, and the service's own
// bind is a fact.
var rowBind = row{ID: CheckOriginBind, Hop: OriginHop, Applies: notReaching, LocalGuess: true,
	Eval: func(in *familyIn) outcome {
		l := in.listener
		if !in.direct() {
			return asFact(Value{})
		}
		o := passes()
		if !in.ours() {
			id := FactOtherProgram
			if in.own.Loopback {
				id = FactOwnBind
			}
			o.Facts = append(o.Facts, Fact{ID: id, Params: Params{Node: in.o.node, Program: l.Program.Name, Port: l.Port}})
		}
		p := Params{Node: in.o.node, Program: l.Program.Name, Port: l.Port, Family: ptr(in.fam)}
		switch {
		case in.fam == netmodel.IPv6 && in.port != in.route.Port:
			o.Result, o.Points, o.Fix = Fails, Fixable, fix(FixBindIPv6Port,
				Params{Node: in.o.node, Program: in.subject(), Port: in.route.Port, LocalPort: in.port})
		case l.Loopback:
			o.Result, o.Points, o.Fix = Fails, Fixable, in.bindFix()
		case l.Family(in.fam) == netmodel.Unknown:
			o.Result, o.Points, o.Fix = NotTested, Fixable, fix(FixBindUnknown, p)
		case l.Family(in.fam) == netmodel.No:
			if in.fam == netmodel.IPv6 && in.plex() && in.ours() {
				p.Reason = "plex"
			}
			o.Result, o.Points, o.Fix = Fails, Fixable, fix(FixBindFamily, p)
		}
		return o
	}}

var rowFirewall = row{ID: CheckOriginFirewall, Hop: OriginHop, Applies: notReaching, LocalGuess: true,
	Eval: func(in *familyIn) outcome {
		if !in.direct() {
			return asFact(Value{Text: in.firewall.Because})
		}
		p := Params{Node: in.o.node, Port: in.port, Tool: in.firewall.Tool, Program: in.listener.Program.Name, Family: ptr(in.fam)}
		switch {
		case in.firewall.Policy == netmodel.Blocks:
			return fails(Fixable, &Fix{ID: FixFirewall, Params: p, Command: true})
		case in.firewall.Policy == netmodel.PolicyUnknown && in.listener.Docker:
			return notTested(Fixable, fix(FixFirewallDocker, p))
		case in.firewall.Policy == netmodel.PolicyUnknown:
			return notTested(Fixable, fix(FixFirewallUnknown, p).action(Action{Kind: PairNode}))
		case in.firewall.Partial:
			return notTested(Fixable, fix(FixFirewallUnknown, p).action(Action{Kind: PairNode})).
				with(Fact{ID: FactFirewalldPartial, Params: Params{Node: in.o.node, Port: in.port}})
		}
		return passes()
	}}

var rowClass = row{ID: CheckOriginClass, Hop: OriginHop, Only: ptr(netmodel.IPv4), LocalGuess: true,
	Applies: func(in *familyIn) bool { return in.direct() },
	Eval: func(in *familyIn) outcome {
		node := in.o.node
		switch in.class {
		case netmodel.Open:
			return passes()
		case netmodel.Mappable:
			switch {
			case in.liveMapping():
				return passes()
			case in.mappingRefused():
				return notTested(Fixable, fix(FixManualForward, in.forwardParams()))
			}
			fx := fix(FixMappable, Params{Node: node, Port: in.publicPort})
			if in.plex() {
				fx = fix(FixMappablePlex, Params{Node: node})
			}
			if in.forward() != nil {
				fx.action(Action{Kind: MapPorts, Node: node})
			}
			return notTested(Fixable, fx)
		case netmodel.CGNAT:
			o := in.relayInstead(fix(FixCGNAT, Params{Node: node, Program: in.subject()}))
			if in.plex() {
				o.Facts = append(o.Facts, Fact{ID: FactPlexRelayQuality})
			}
			return o
		case netmodel.DoubleNAT:
			return in.unreachable(fails(Fixable, fix(FixDoubleNAT, Params{Node: node, Port: in.publicPort, Addr: in.o.facts.Gateway.WAN})))
		case netmodel.ThroughVPN:
			return notTested(Fixable, fix(FixVPN, in.forwardParams()))
		case netmodel.BehindRouter, netmodel.Class4Unknown:
			if in.class == netmodel.BehindRouter && !in.o.facts.Gateway.Addr.IsValid() {
				return notTested(Fixable, fix(FixNoGateway, Params{Node: node, Port: in.publicPort}))
			}
		}
		return notTested(Fixable, fix(FixForwardNotSeen, in.forwardParams()).action(Action{Kind: PairNode}))
	}}

// rowClass6 reads the IPv6 class the origin sends. A class only a relay
// or upstream work could fix reads what IPv4 would as the required family.
var rowClass6 = row{ID: CheckOriginClass6, Hop: OriginHop, Only: ptr(netmodel.IPv6), LocalGuess: true,
	Applies: func(in *familyIn) bool {
		c := in.o.facts.Class6
		return in.direct() && c != netmodel.Class6Unknown && (in.required() || c != netmodel.Class6None && c != netmodel.LocalOnly)
	},
	Eval: func(in *familyIn) outcome {
		nf := in.o.facts
		node := Params{Node: in.o.node}
		switch nf.Class6 {
		case netmodel.Global6:
			if !nf.Checked6() {
				return passes().with(Fact{ID: FactClass6Unchecked, Params: node})
			}
			return passes()
		case netmodel.NPTv6:
			return passes().with(Fact{ID: FactNPTv6, Params: Params{Node: in.o.node, Addr: in.external6()}})
		case netmodel.NAT66:
			switch {
			case in.liveMapping():
				return passes()
			case !in.required():
				return asFact(Value{})
			}
			return fails(Fixable, fix(FixNAT66, Params{Node: in.o.node, Port: in.route.Port}))
		case netmodel.NAT66Upstream:
			if !in.required() {
				return asFact(Value{}, Fact{ID: FactNAT66Upstream, Params: node})
			}
			return in.ipv4Would(FactNAT66Upstream)
		case netmodel.Class6Unknown, netmodel.Class6None, netmodel.LocalOnly:
		}
		return in.ipv4Would(FactNoPublic6)
	}}

// external6 is the address players reach the origin at under NPTv6: the
// stable address's external form, else the first STUN answer's.
func (in *familyIn) external6() netip.Addr {
	if a := in.stable6(); a.IsValid() {
		return a
	}
	for _, s := range in.o.facts.STUN6 {
		if s.Err == netmodel.STUNNone {
			return s.Mapped.Addr()
		}
	}
	return netip.Addr{}
}

// rowPinhole reads SlipStream's pinholes for the route's addresses. Only a
// router that speaks PCP or IGDv2 can open one, so otherwise the step is
// the manual one at once.
var rowPinhole = row{ID: CheckOriginPinhole, Hop: OriginHop, Only: ptr(netmodel.IPv6), LocalGuess: true,
	Applies: func(in *familyIn) bool { return len(in.pinholes()) > 0 },
	Eval: func(in *familyIn) outcome {
		var open []Pinhole
		for _, ph := range in.pinholes() {
			m, ok := in.pinhole(ph)
			p := Params{Node: in.o.node, Host: in.host, Port: ph.Port, Addr: ph.Addr}
			switch {
			case ok && m.Refused != netmodel.RefusedNone:
				p.Reason, p.Raw = refusals[m.Refused].reason, refusals[m.Refused].raw
				return fails(Fixable, fix(FixOpenPinhole, p))
			case !ok || !m.Live():
				open = append(open, ph)
			}
		}
		if len(open) == 0 {
			return passes()
		}
		p := Params{Node: in.o.node, Host: in.host, Port: open[0].Port, Addr: open[0].Addr, Reason: "manual"}
		if in.speaks6() {
			p.Reason = "off"
			return notTested(Fixable, fix(FixOpenPinhole, p).action(Action{Kind: MapPorts, Node: in.o.node}))
		}
		return notTested(Fixable, fix(FixOpenPinhole, p))
	}}

// refusals are a refused pinhole's FixOpenPinhole reason and the router's
// answer.
var refusals = map[netmodel.MapRefusal]struct{ reason, raw string }{
	netmodel.NotAuthorized:   {"refused", "not authorized"},
	netmodel.OtherPort:       {"refused", "another port"},
	netmodel.NoAnswer:        {"no-answer", ""},
	netmodel.AddressMismatch: {"address-mismatch", ""},
}

var rowConnect = row{ID: CheckOutsideConnect, Hop: PlayerHop, Applies: always,
	Eval: func(in *familyIn) outcome {
		d := in.player
		switch {
		case d != nil && d.Stage >= Connected:
			o := passes().seen(Value{Text: d.Addr.String()})
			if in.route.Kind == OwnProxy {
				o.Facts = append(o.Facts, Fact{ID: FactTestedThroughProxy, Params: Params{Tester: d.Tester, Addr: in.route.Proxy}})
			}
			return o
		case in.plexCounts():
			// Plex's own check passes outside.connect and counts as tested,
			// even beside a failed test, which becomes a fact: a tester can
			// sit behind its own egress filter.
			o := passes()
			o.byPlex = true
			if d != nil {
				o.Facts = append(o.Facts, Fact{ID: FactPlexTested, Params: Params{Tester: d.Tester, Addr: d.Addr.Addr(), Port: d.Addr.Port()}})
			}
			return o
		case d == nil && in.through():
			fx := fix(FixNotTested, Params{})
			if !in.udp() {
				fx.action(Action{Kind: PairNode})
			}
			return notTested(in.untestedPoints(), fx)
		case d == nil && in.fam == netmodel.IPv6 && in.untestedPoints() == Fixable:
			return notTested(Fixable, fix(FixUntestedIPv6, Params{Node: in.o.node, Port: in.publicPort}))
		case d == nil:
			return notTested(in.untestedPoints(), fix(FixNotTested, Params{}).action(Action{Kind: PairNode}))
		}
		return fails(in.cause()).seen(Value{Text: d.Addr.String()})
	}}

// rowConnectBack places a failure for cause. It is a fact with a result,
// so it never decides a verdict on its own.
var rowConnectBack = row{ID: CheckConnectBack, Hop: OriginHop,
	Applies: func(in *familyIn) bool { return in.direct() },
	Eval: func(in *familyIn) outcome {
		d := in.connectBack
		if d == nil {
			return notUsed()
		}
		o := outcome{Result: Passes, Fact: true, Observed: Value{Text: d.Addr.String()}}
		if d.Stage < Connected {
			o.Result = Fails
			o.Found = &Fact{ID: FactConnectBack, Params: Params{Tester: d.Tester, Addr: d.Addr.Addr(), Port: d.Addr.Port()}}
		}
		return o
	}}

var rowTLS = row{ID: CheckTLSCertificate, Hop: TLSHop, Applies: (*familyIn).https,
	Eval: func(in *familyIn) outcome {
		d := in.player
		p := Params{Host: in.host}
		if in.relayed() && in.exposure.Kind == UIPortal {
			p.Relay = in.relay.Node
		}
		switch {
		case d == nil || d.Stage < Connected:
			return notReached()
		case d.TLS == nil || d.Stage < TLSDone:
			p.Raw = Handshake.String()
			return fails(Fixable, fix(FixCertificate, p))
		case d.TLS.Problem != TLSNone:
			p.Date, p.Raw = d.TLS.NotAfter, d.TLS.Problem.String()
			return fails(Fixable, fix(FixCertificate, p)).
				seen(Value{Text: strings.Join(d.TLS.Names, ", ")})
		}
		return passes()
	}}

// rowIdentity reads what answered. A named port's test stops once it
// connects, so nothing answers it.
var rowIdentity = row{ID: CheckIdentity, Hop: OriginHop, Applies: named,
	Eval: func(in *familyIn) outcome {
		d := in.player
		switch {
		case d == nil || d.Stage < Connected:
			return notReached()
		case in.https() && (d.TLS == nil || d.TLS.Problem != TLSNone):
			return notReached()
		case d.Stage < HTTPDone, d.Identity == OtherIdentity, d.Identity == Unread:
			return fails(Fixable, fix(FixIdentity, Params{Host: in.host, Port: in.publicPort, Program: in.subject()}))
		case d.Identity == SignIn && in.exposure.Kind == UIPortal:
			// A sign-in page in front of the UI is a fact, and the family
			// isn't proven, because nothing can test past it.
			return notTested(in.untestedPoints(), fix(FixSignInUI, Params{Host: in.host})).
				with(Fact{ID: FactSignInPage, Params: Params{Host: in.host}})
		case d.Identity == SignIn:
			return fails(Fixable, fix(FixSignInServer, Params{Host: in.host, Program: in.subject()}))
		case in.exposure.Kind == UIPortal:
			ok, why := AcceptEcho(in.f, in.pl, *d)
			o := passes()
			if !ok {
				o = notTested(in.untestedPoints(), fix(FixEchoUnconfirmed, Params{Tester: d.Tester}))
			}
			if why.ID != "" {
				o.Facts = append(o.Facts, why)
			}
			return o
		}
		return passes()
	}}

// rowPlexIPv6 reads the IPv6 addresses Plex publishes on plex.tv. With
// IPv6 required and a public URL that is an IPv6 literal, players need a
// Global one, since a name is dns.aaaa's; and none may be an address that
// changes.
var rowPlexIPv6 = row{ID: CheckPlexIPv6, Hop: MediaServerHop, Only: ptr(netmodel.IPv6),
	Applies: func(in *familyIn) bool {
		if !in.plex() || !in.direct() {
			return false
		}
		_, why := in.plexChanging()
		return why != "" || in.unpublished6()
	},
	Eval: func(in *familyIn) outcome {
		p := Params{Node: in.o.node, Program: in.subject()}
		if c, why := in.plexChanging(); why != "" {
			p.Addr, p.Port, p.Want, p.Reason = c.Addr, c.Port, in.stable6(), why
			return fails(Fixable, fix(FixPlexTemporary, p))
		}
		switch {
		case in.server.IPv6 == netmodel.No:
			return fails(Fixable, fix(FixPlexIPv6Off, p))
		case in.server.PlexPass == netmodel.No:
			return fails(Fixable, fix(FixPlexPass, p))
		}
		p.URL = in.exposure.Public.String()
		return fails(Fixable, fix(FixPlexNoIPv6, p))
	}}

// unpublished6 is required IPv6 on a public URL that is an IPv6 literal,
// with no Global IPv6 connection on plex.tv to connect to.
func (in *familyIn) unpublished6() bool {
	published, _ := published6(in.f)
	return in.required() && in.exposure.Public != nil && !hostIsName(in.exposure) && len(published) == 0
}

// plexChanging is the first IPv6 connection Plex publishes at an address
// the origin holds as temporary or deprecated, and which of the two.
func (in *familyIn) plexChanging() (c Connection, why string) {
	published, _ := published6(in.f)
	for _, c = range in.server.Published {
		if !slices.Contains(published, c.Addr) {
			continue
		}
		switch ia, _ := in.o.facts.Flags(in.held6(c.Addr)); {
		case ia.Temporary == netmodel.Yes:
			return c, "temporary"
		case ia.Deprecated == netmodel.Yes:
			return c, "deprecated"
		}
	}
	return Connection{}, ""
}

// held6 is the address the origin holds for a, its internal form under
// NPTv6.
func (in *familyIn) held6(a netip.Addr) netip.Addr {
	if i, ok := in.o.facts.Internal6(a); ok && in.o.facts.Class6 == netmodel.NPTv6 {
		return i
	}
	return a
}

// forwarding is a relayed route whose Relay Node reports, with a forward
// for the Exposure.
func forwarding(in *familyIn) bool {
	return in.relayed() && in.relay.Standing != RelayAway && in.hasFwd
}

var rowRelayOnline = row{ID: CheckRelayOnline, Hop: RelayHop, Applies: (*familyIn).relayed,
	Eval: func(in *familyIn) outcome {
		p := Params{Relay: in.relay.Node}
		switch in.relay.Standing {
		case RelayAway:
			return fails(Fixable, fix(FixRelayOffline, p).action(Action{Kind: SetUpRelay}))
		case RelayMismatched:
			// It keeps forwarding its cached table (ADR 0003).
			return passes().with(Fact{ID: FactRelayMismatched, Params: p})
		case RelayInStep:
		}
		return passes()
	}}

var rowRelayForward = row{ID: CheckRelayForward, Hop: RelayHop, Applies: (*familyIn).relayed,
	Eval: func(in *familyIn) outcome {
		if !in.exposure.Relayed {
			return fails(Fixable, fix(FixRelayForward, Params{Relay: in.relay.Node, Host: in.host, Program: in.subject()}))
		}
		return passes()
	}}

var rowRelayIPv4 = row{ID: CheckRelayIPv4, Hop: RelayHop, Applies: (*familyIn).relayed,
	Eval: func(in *familyIn) outcome {
		if !in.relay.Public4.IsValid() {
			return fails(Fixable, in.relayIPv4())
		}
		return passes().seen(Value{Text: in.relay.Public4.String()})
	}}

var rowRelayListen = row{ID: CheckRelayListen, Hop: RelayHop,
	Applies: func(in *familyIn) bool {
		if !in.through() || !forwarding(in) {
			return false
		}
		_, ok := in.listen()
		return ok
	},
	Eval: func(in *familyIn) outcome {
		if l, _ := in.listen(); !l.Bound {
			return fails(Fixable, fix(FixRelayListen, Params{Relay: in.relay.Node, Port: in.fwd.Public, Family: ptr(in.fam)}))
		}
		return passes()
	}}

// rowRelayClient: on a relayed route the echo must come from the tester's
// own address, which proves the relay passes each player's address on.
var rowRelayClient = row{ID: CheckRelayClient, Hop: RelayHop,
	Applies: func(in *familyIn) bool {
		return in.through() && in.exposure.Kind == UIPortal && in.player != nil && in.player.Echo != nil
	},
	Eval: func(in *familyIn) outcome {
		if ok, why := AcceptEcho(in.f, in.pl, *in.player); !ok && why.ID == FactEchoSource {
			return fails(Fixable, fix(FixRelayClient, Params{Relay: in.relay.Node, Tester: in.player.Tester, Addr: why.Params.Addr}))
		}
		return passes()
	}}

var rowConnectionUp = row{ID: CheckConnectionUp, Hop: NodeLinkHop, Applies: forwarding,
	Eval: func(in *familyIn) outcome {
		if !in.relay.Links[in.fwd.Target].Live {
			return fails(Fixable, fix(FixConnectionUp, Params{Relay: in.relay.Node, Node: in.fwd.Target}))
		}
		return passes()
	}}

var rowConnectionLeg = row{ID: CheckConnectionLeg, Hop: NodeLinkHop,
	Applies: func(in *familyIn) bool {
		if !forwarding(in) {
			return false
		}
		_, ok := in.relay.Leg[in.exposure.ID]
		return ok
	},
	Eval: func(in *familyIn) outcome {
		if !legPasses(in.relay.Leg[in.exposure.ID]) {
			return fails(Fixable, fix(FixConnectionLeg, Params{Relay: in.relay.Node, Node: in.fwd.Target, LocalPort: in.targetPort(), Program: in.subject()}))
		}
		return passes()
	}}

// rowBypass6 reads the Relay Node's connections to the home IPv6 addresses
// a Media Server publishes: one that connects lets players skip the relay.
var rowBypass6 = row{ID: CheckDNSBypass6, Hop: DNSHop,
	Applies: func(in *familyIn) bool { return in.relayed() && slices.ContainsFunc(in.f.Dials, in.bypass) },
	Eval: func(in *familyIn) outcome {
		for _, d := range in.f.Dials {
			if in.bypass(d) && d.Stage >= Connected {
				return fails(Fixable, fix(FixBypass6, Params{Relay: in.relay.Node, Addr: d.Addr.Addr(), Port: d.Addr.Port()})).
					seen(Value{Text: d.Addr.String()})
			}
		}
		return passes()
	}}

func (in *familyIn) bypass(d Dial) bool {
	return d.Kind == BypassDial && slices.Contains(in.pl.Bypass6, d.Addr.Addr())
}

// rowPlexAllowed: relayed viewers reach Plex from its reaching Node, so an
// allowed network that holds that address lets them in without signing in.
var rowPlexAllowed = row{ID: CheckPlexAllowed, Hop: MediaServerHop,
	Applies: func(in *familyIn) bool { return in.plex() && in.relayed() && in.hasFwd },
	Eval: func(in *familyIn) outcome {
		src := in.viewerSource()
		if src.IsValid() && slices.ContainsFunc(in.server.AllowedNetworks, func(p netip.Prefix) bool { return p.Contains(src) }) {
			return fails(Fixable, fix(FixAllowedNetworks, Params{Relay: in.relay.Node, Addr: src}))
		}
		return passes()
	}}

var familyRows = []row{
	rowDNSA, rowDNSAAAA, rowBind, rowFirewall, rowClass, rowClass6, rowPinhole, rowConnect, rowConnectBack, rowTLS, rowIdentity,
	rowPlexIPv6, rowRelayListen, rowRelayClient,
}

// exposureRows have no family and point for the Exposure directly.
var exposureRows = []row{
	{ID: CheckHTTPPlain, Hop: TLSHop, Applies: func(in *familyIn) bool { return in.exposure.Kind == UIPortal },
		Eval: func(in *familyIn) outcome {
			if !in.https() {
				return fails(Fixable, fix(FixPlainHTTP, Params{}))
			}
			return passes()
		}},
	{ID: CheckPlexCustomURL, Hop: MediaServerHop,
		Applies: func(in *familyIn) bool { return in.plex() && !strings.HasSuffix(in.host, ".plex.direct") },
		Eval: func(in *familyIn) outcome {
			if in.listsPublic() {
				return passes()
			}
			return fails(Fixable, fix(FixCustomURL, Params{URL: in.exposure.Public.String()})).
				seen(Value{Text: strings.Join(in.server.Custom, ", ")})
		}},
	{ID: CheckPlexMapping, Hop: MediaServerHop,
		Applies: func(in *familyIn) bool { return in.plex() && in.server.Mapping != nil },
		Eval: func(in *familyIn) outcome {
			// Never fails: it feeds plexCounts and liveMapping.
			m := in.server.Mapping
			return asFact(Value{Text: m.Public.String()}, Fact{ID: FactPlexMapping, Params: Params{Raw: m.State}})
		}},
	rowRelayOnline, rowRelayForward, rowRelayIPv4, rowConnectionUp, rowConnectionLeg, rowBypass6, rowPlexAllowed,
}

func (in *familyIn) check(r row, o outcome, perFamily bool) Check {
	c := Check{ID: r.ID, Hop: r.Hop, Result: o.Result, Fact: o.Fact, Points: o.Points, Observed: o.Observed, Fix: o.Fix, Found: o.Found}
	if !perFamily {
		return c
	}
	c.Family = ptr(in.fam)
	if r.ID == CheckIdentity && in.exposure.Kind == MediaServer {
		c.Hop = MediaServerHop
	}
	switch {
	case r.ID == CheckConnectBack && in.connectBack != nil:
		c.By = in.connectBack.Tester
	case c.Hop == OriginHop && r.ID != CheckIdentity:
		c.By = in.o.node
	case in.player != nil:
		c.By = in.player.Tester
	}
	return c
}
