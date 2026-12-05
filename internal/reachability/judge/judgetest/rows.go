package judgetest

import (
	"fmt"
	"net/netip"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/jatassi/slipstream/internal/netmodel"
	"github.com/jatassi/slipstream/internal/reachability/judge"
)

// The presets are the remote-* Scenarios' shapes: atlas, the Controller,
// runs Plex on its home network.

// Open is remote-open: atlas holds the public address, seedbox is outside.
func Open() *B {
	return base("http://plex.open.localhost:32400").Class(netmodel.Open).Outside().Resolves("203.0.113.9")
}

// Mappable is remote-mappable: the router answers UPnP IGD and its WAN
// address is the STUN answer, with nothing forwarded.
func Mappable() *B {
	return base("http://plex.mappable.localhost:32400").Class(netmodel.Mappable).Outside().Resolves("203.0.113.9")
}

// SingleMachine is remote-single-machine: one Controller behind a router
// that answers no mapping protocol, and no other Node.
func SingleMachine() *B {
	return base("http://plex.single.localhost:32400").Class(netmodel.BehindRouter).Resolves("203.0.113.9")
}

// CGNAT is remote-cgnat: the router's WAN address is in 100.64.0.0/10.
func CGNAT() *B {
	return base("http://plex.cgnat.localhost:32400").Class(netmodel.CGNAT).Outside().Resolves("203.0.113.50")
}

// DoubleNAT is remote-double-nat: the router's WAN address is private.
func DoubleNAT() *B {
	return base("http://plex.double.localhost:32400").Class(netmodel.DoubleNAT).Outside().Resolves("203.0.113.9")
}

// VPN is remote-vpn: atlas's egress is a WireGuard tunnel.
func VPN() *B {
	return base("http://plex.vpn.localhost:32400").Class(netmodel.ThroughVPN).Outside().Resolves("203.0.113.9")
}

// OwnProxy is remote-own-proxy, Jackson's shape: the A names the Admin's
// proxy at 198.51.100.8, which isn't paired.
func OwnProxy() *B {
	return base("https://plex.proxy.fake.localhost").Class(netmodel.Mappable).Resolves("198.51.100.8").PlexMapping("mapped", false)
}

// PairedProxy is OwnProxy with the proxy paired as the Worker the-vps.
func PairedProxy() *B {
	return base("https://plex.proxy.fake.localhost").Class(netmodel.Mappable).Proxy().Resolves("198.51.100.8")
}

// IPv6 is remote-ipv6: Open, with atlas at 2001:db8:1::20 and an AAAA.
func IPv6() *B {
	return base("http://plex.v6.localhost:32400").Class(netmodel.Open).V6("2001:db8:1::20/64").Outside().
		Resolves("203.0.113.9", "2001:db8:1::20")
}

// Literal6 is IPv6 with Plex's public URL on atlas's IPv6 address.
func Literal6() *B {
	return base(literal6URL).Class(netmodel.Open).V6("2001:db8:1::20/64").Outside()
}

var literal6URL = "http://" + netip.AddrPortFrom(AtlasV6, 32400).String()

// OpenUI is remote-open for the UI and portal at https://slipstream.open.localhost.
func OpenUI() *B {
	return Open().UI("https://slipstream.open.localhost")
}

// RelayedPlex is remote-relay: atlas behind CGNAT, Plex published at
// relay-fra's address through it.
func RelayedPlex() *B {
	return base(RelayPlexURL).Class(netmodel.CGNAT).Outside().Relay(Relay())
}

// RelayedUI is remote-relay for the UI and portal, whose A names relay-fra.
func RelayedUI() *B {
	return base(RelayPlexURL).Class(netmodel.CGNAT).Outside().UI("https://slipstream.example.com").
		Relay(Relay()).Resolves("198.51.100.8")
}

// GamePort is a TCP named port relay-fra forwards to atlas.
func GamePort() *B {
	return base(RelayPlexURL).Class(netmodel.CGNAT).Outside().Port(judge.TCP, 2456).Relay(Relay())
}

// VoicePort is a UDP named port relay-fra forwards to atlas.
func VoicePort() *B {
	return base(RelayPlexURL).Class(netmodel.CGNAT).Outside().Port(judge.UDP, 9987).Relay(Relay())
}

// Port makes the Exposure a named port to atlas. Call Relay after it.
func (b *B) Port(t judge.Transport, public uint16) *B {
	b.f.Exposure = judge.Exposure{ID: judge.ExposureID{UUID: id(6).UUID}, Kind: judge.NamedPort, Relayed: true,
		Port: &judge.PortSpec{Transport: t, Public: public, Target: Atlas, Local: netip.AddrPortFrom(ip("127.0.0.1"), public).String()}}
	b.f.Origin = judge.Origin{Node: Atlas, Label: judge.RunsOn}
	b.f.Server = nil
	return b
}

// TestedPort has the first tester connect to a named port over fam, or
// fail to: its test stops once it connects.
func (b *B) TestedPort(fam netmodel.Family, connects bool) *B {
	pl := judge.Place(b.f)
	ts, _ := judge.Testers(b.f, pl, fam)
	if len(ts) == 0 || len(pl.Routes[fam].Dialed) == 0 {
		return b
	}
	d := judge.Dial{Kind: judge.PlayerDial, Tester: ts[0], Family: fam, Stage: judge.Connected,
		Addr: netip.AddrPortFrom(pl.Routes[fam].Dialed[0], b.f.Exposure.PublicPort())}
	if !connects {
		d.Stage = judge.Resolved
	}
	b.f.Dials = append(b.f.Dials, d)
	return b
}

// TTL gives every answer of every resolver a TTL of secs, read at Now.
func (b *B) TTL(secs uint32) *B {
	for i := range b.f.DNS {
		d := &b.f.DNS[i]
		d.At, d.TTLA, d.TTLAAAA = Now, slices.Repeat([]uint32{secs}, len(d.A)), slices.Repeat([]uint32{secs}, len(d.AAAA))
	}
	return b
}

// Published6 has plex.tv list a connection to Plex at the IPv6 address a.
func (b *B) Published6(a string) *B {
	u := "http://[" + a + "]:32400"
	b.f.Server.Published = append(slices.Clone(b.f.Server.Published), judge.Connection{URL: u, Addr: ip(a), Port: 32400, Family: netmodel.IPv6})
	return b
}

// Allowed sets Plex's networks allowed without signing in.
func (b *B) Allowed(prefixes ...string) *B {
	b.f.Server.AllowedNetworks = nil
	for _, p := range prefixes {
		b.f.Server.AllowedNetworks = append(b.f.Server.AllowedNetworks, pfx(p))
	}
	return b
}

// Want is what a row asserts: ids and params, never words.
type Want struct {
	Verdict  judge.Verdict
	Tested   bool
	Card     judge.Card
	Deciding judge.CheckID
	Family   netmodel.Family // the deciding check's; zero for one with no family
	Fix      judge.FixID
	Params   judge.Params
	Facts    []judge.FactID // each shown somewhere on the route
	// Action is the fix's button, asserted on the rows that name one.
	Action *judge.Action
	// Hops is each hop's worst result, asserted on the rows that name them.
	Hops []judge.Result
	// Pinholes is the route's pinhole wants, asserted on the rows that
	// name them.
	Pinholes []judge.Pinhole
	// CutOff is who can't connect while IPv6 is enough, asserted on the
	// rows that name it.
	CutOff []judge.FactID
}

type Row struct {
	Name  string
	Facts judge.Facts
	Want  Want
}

var (
	v4 = netmodel.IPv4
	v6 = netmodel.IPv6
)

func forward() judge.Params {
	return judge.Params{Node: Atlas, Port: 32400, LocalAddr: AtlasLAN, LocalPort: 32400}
}

func row(name string, b *B, w Want) Row { return Row{Name: name, Facts: b.Facts(), Want: w} }

// Rows is the verdict spec: one row per verdict rule and deciding check.
func Rows() []Row {
	reachable := Want{Verdict: judge.Reachable, Tested: true, Card: judge.NoCard}
	with := func(w Want, facts ...judge.FactID) Want { w.Facts = facts; return w }
	button := func(w Want, k judge.ActionKind) Want { w.Action = &judge.Action{Kind: k, Node: Atlas}; return w }
	setUp := func(w Want) Want { w.Action = &judge.Action{Kind: judge.SetUpRelay}; return w }
	hops := func(w Want, worst ...judge.Result) Want { w.Hops = worst; return w }
	pass, fail, unreached := judge.Passes, judge.Fails, judge.NotReached
	untested := func(v judge.Verdict, check judge.CheckID, fam netmodel.Family, fx judge.FixID, p judge.Params, facts ...judge.FactID) Want {
		return Want{Verdict: v, Card: judge.Untested, Deciding: check, Family: fam, Fix: fx, Params: p, Facts: facts}
	}
	failing := func(v judge.Verdict, tested bool, check judge.CheckID, fam netmodel.Family, fx judge.FixID, p judge.Params, facts ...judge.FactID) Want {
		card := judge.Warn
		if v == judge.NeedsRelay {
			card = judge.Fail
		}
		return Want{Verdict: v, Tested: tested, Card: card, Deciding: check, Family: fam, Fix: fx, Params: p, Facts: facts}
	}
	confirm := untested(judge.Reachable, judge.CheckOutsideConnect, v4, judge.FixNotTested, judge.Params{})
	firewall := func(fam netmodel.Family) judge.Params {
		return judge.Params{Node: Atlas, Port: 32400, Tool: netmodel.WindowsDefender, Program: "Plex Media Server", Family: &fam}
	}
	plexOn := judge.Params{Node: Atlas, Program: "Plex Media Server", Port: 32400}
	keep := func(p judge.Params) judge.Params { p.KeepRecord = true; return p }
	dropA := func(p judge.Params, host string) judge.Params {
		p.Drop = judge.Drop{Family: v4, Host: host}
		return p
	}
	ui := "slipstream.open.localhost"
	proxyCustom := "http://" + netip.AddrPortFrom(ProxyIP, 32400).String()
	return []Row{
		// Jackson's own proxy (U2).
		row("own proxy tested from atlas", OwnProxy().Tested(v4, Passed), with(reachable, judge.FactTestedThroughProxy, judge.FactPlexMapping)),
		row("own proxy with a custom URL listed with its default port",
			OwnProxy().Custom(proxyCustom+",https://plex.proxy.fake.localhost:443").Tested(v4, Passed), reachable),
		row("own proxy untested", OwnProxy(),
			untested(judge.Fixable, judge.CheckOutsideConnect, v4, judge.FixNotTested, judge.Params{})),
		row("own proxy certificate expired", OwnProxy().Tested(v4, Expired),
			hops(failing(judge.Fixable, true, judge.CheckTLSCertificate, v4, judge.FixCertificate,
				judge.Params{Host: "plex.proxy.fake.localhost", Date: Expires, Raw: "expired"}),
				pass, pass, pass, fail, unreached, unreached)),
		row("own proxy certificate expired for the UI", OwnProxy().UI("https://slipstream.proxy.fake.localhost").Tested(v4, Expired),
			hops(failing(judge.Fixable, true, judge.CheckTLSCertificate, v4, judge.FixCertificate,
				judge.Params{Host: "slipstream.proxy.fake.localhost", Date: Expires, Raw: "expired"}),
				pass, pass, pass, fail, unreached)),
		row("own proxy certificate for another name", OwnProxy().Tested(v4, WrongName),
			failing(judge.Fixable, true, judge.CheckTLSCertificate, v4, judge.FixCertificate,
				judge.Params{Host: "plex.proxy.fake.localhost", Date: Expires.AddDate(1, 0, 0), Raw: "wrong-name"})),
		row("own proxy sign-in page before Plex", OwnProxy().Tested(v4, SignInPage),
			failing(judge.Fixable, true, judge.CheckIdentity, v4, judge.FixSignInServer, judge.Params{Host: "plex.proxy.fake.localhost", Program: "Plex"})),
		row("Plex doesn't list the public URL", OwnProxy().Custom(proxyCustom).Tested(v4, Passed),
			failing(judge.Fixable, true, judge.CheckPlexCustomURL, 0, judge.FixCustomURL, judge.Params{URL: "https://plex.proxy.fake.localhost"})),
		row("paired proxy closed with its leg home open", PairedProxy().Tested(v4, Closed).ProxyLeg(true),
			hops(failing(judge.Fixable, true, judge.CheckOutsideConnect, v4, judge.FixProxyPort, judge.Params{Port: 443, Addr: ProxyIP},
				judge.FactProxyLeg), fail, pass, fail, unreached, unreached, unreached)),
		row("paired proxy and its leg home both closed", PairedProxy().Tested(v4, Closed).ProxyLeg(false),
			failing(judge.Fixable, true, judge.CheckOutsideConnect, v4, judge.FixProxyForward, judge.Params{Addr: ProxyIP, Node: Atlas, Port: 32400})),
		row("paired proxy closed and Plex on this machine only", PairedProxy().Loopback().Tested(v4, Closed).ProxyLeg(false),
			failing(judge.Fixable, true, judge.CheckOutsideConnect, v4, judge.FixBindProgram, plexOn)),

		// A single machine (U3, stories 30 and 31).
		row("single machine with no tester", SingleMachine(),
			untested(judge.Fixable, judge.CheckOriginClass, v4, judge.FixForwardNotSeen, forward())),
		row("single machine where Plex's own check passes", SingleMachine().PlexMapping("mapped", false), reachable),
		row("Plex's mapping still pending counts for nothing", SingleMachine().PlexMapping("mapped", true),
			untested(judge.Fixable, judge.CheckOriginClass, v4, judge.FixForwardNotSeen, forward(), judge.FactPlexMapping)),
		row("Plex's own check passes beside a failed test", Mappable().PlexMapping("mapped", false).Tested(v4, Closed),
			with(reachable, judge.FactPlexTested)),

		// Classes (U4 to U6, U11).
		row("open and tested", Open().Tested(v4, Passed), reachable),
		row("open and untested is Reachable on local proof", Open(), confirm),
		row("mappable with no mapping", Mappable(),
			button(untested(judge.Fixable, judge.CheckOriginClass, v4, judge.FixMappablePlex, judge.Params{Node: Atlas}), judge.MapPorts)),
		row("mappable UI with no mapping", Mappable().UI("https://slipstream.mappable.localhost:8484"),
			button(untested(judge.Fixable, judge.CheckOriginClass, v4, judge.FixMappable, judge.Params{Node: Atlas, Port: 8484}), judge.MapPorts)),
		row("mappable with SlipStream's mapping, untested", Mappable().Mapped(time.Hour), confirm),
		row("mappable granted on another port", Mappable().Refused(netmodel.OtherPort),
			untested(judge.Fixable, judge.CheckOriginClass, v4, judge.FixManualForward, forward())),
		row("mappable and the router refuses SlipStream", Mappable().Refused(netmodel.NotAuthorized),
			untested(judge.Fixable, judge.CheckOriginClass, v4, judge.FixManualForward, forward())),
		row("mappable and closed from outside", Mappable().Tested(v4, Closed),
			button(failing(judge.Fixable, true, judge.CheckOutsideConnect, v4, judge.FixMappablePlex, judge.Params{Node: Atlas}), judge.MapPorts)),
		row("a permanent mapping", Mappable().Mapped(0).Tested(v4, Passed), with(reachable, judge.FactMappingPermanent)),
		row("CGNAT", CGNAT().Tested(v4, Closed),
			setUp(failing(judge.NeedsRelay, true, judge.CheckOutsideConnect, v4, judge.FixCGNAT, judge.Params{Node: Atlas, Program: "Plex"}, judge.FactPlexRelayQuality))),
		row("CGNAT with IPv6 that works", CGNAT().V6("2001:db8:1::20/64").Resolves("203.0.113.50", "2001:db8:1::20").Tested(v6, Passed),
			failing(judge.NeedsRelay, false, judge.CheckOriginClass, v4, judge.FixCGNAT, judge.Params{Node: Atlas, Program: "Plex"}, judge.FactIPv6EnoughOffer)),
		row("double NAT", DoubleNAT(),
			failing(judge.Fixable, false, judge.CheckOriginClass, v4, judge.FixDoubleNAT, judge.Params{Node: Atlas, Port: 32400, Addr: ip("192.168.0.5")})),
		row("double NAT whose outer router forwards", DoubleNAT().Tested(v4, Passed), reachable),
		row("STUN answers that differ by address", Mappable().STUNVaries(true),
			untested(judge.Fixable, judge.CheckOriginClass, v4, judge.FixForwardNotSeen, forward(), judge.FactSTUNVariesAddress)),
		row("STUN answers that differ by port", Mappable().STUNVaries(false).Tested(v4, Passed), with(reachable, judge.FactSTUNVariesPort)),
		row("VPN egress", VPN(), untested(judge.Fixable, judge.CheckOriginClass, v4, judge.FixVPN, forward())),

		// Bind and firewall (stories 22 and 37).
		row("firewall blocks, closed from outside", Open().Firewall(netmodel.Blocks).Tested(v4, Closed),
			failing(judge.Fixable, true, judge.CheckOutsideConnect, v4, judge.FixFirewall, firewall(v4))),
		row("firewall unknown", Open().Firewall(netmodel.PolicyUnknown),
			untested(judge.Fixable, judge.CheckOriginFirewall, v4, judge.FixFirewallUnknown, firewall(v4))),
		row("firewall unknown is overruled by a passing test", Open().Firewall(netmodel.PolicyUnknown).Tested(v4, Passed), reachable),
		row("firewalld allows with its other rules unread", Open().FirewalldPartial(),
			untested(judge.Fixable, judge.CheckOriginFirewall, v4, judge.FixFirewallUnknown,
				judge.Params{Node: Atlas, Port: 32400, Tool: netmodel.Firewalld, Program: "Plex Media Server", Family: &v4}, judge.FactFirewalldPartial)),
		row("Docker publishes the port", Open().Docker(),
			untested(judge.Fixable, judge.CheckOriginFirewall, v4, judge.FixFirewallDocker, firewall(v4))),
		row("Plex on this machine only", Open().Loopback(),
			failing(judge.Fixable, false, judge.CheckOriginBind, v4, judge.FixBindProgram, plexOn)),
		row("SlipStream on this machine only", OpenUI().Loopback(),
			failing(judge.Fixable, false, judge.CheckOriginBind, v4, judge.FixBind, judge.Params{Node: Atlas})),
		row("bind families unknown", Open().ServerListens(netmodel.Unknown, netmodel.Unknown),
			untested(judge.Fixable, judge.CheckOriginBind, v4, judge.FixBindUnknown,
				judge.Params{Node: Atlas, Program: "Plex Media Server", Port: 32400, Family: &v4})),
		row("Plex listens on IPv4 only", IPv6().ServerListens(netmodel.Yes, netmodel.No).Tested(v4, Passed).Tested(v6, Closed),
			failing(judge.Fixable, true, judge.CheckOutsideConnect, v6, judge.FixBindFamily,
				judge.Params{Node: Atlas, Program: "Plex Media Server", Port: 32400, Family: &v6, Reason: "plex"})),
		row("the firewall blocks IPv6 only", IPv6().FirewallFor(v6, netmodel.Blocks).Tested(v4, Passed).Tested(v6, Closed),
			failing(judge.Fixable, true, judge.CheckOutsideConnect, v6, judge.FixFirewall, firewall(v6))),
		row("closed with nothing local to blame", Open().Tested(v4, Closed).ConnectBack(false),
			failing(judge.Fixable, true, judge.CheckOutsideConnect, v4, judge.FixNoGateway, judge.Params{Node: Atlas, Port: 32400}, judge.FactConnectBack)),
		row("something else responds", Open().Tested(v4, Something),
			failing(judge.Fixable, true, judge.CheckIdentity, v4, judge.FixIdentity, judge.Params{Host: "plex.open.localhost", Port: 32400, Program: "Plex"})),
		row("connected with no response", Open().Tested(v4, NoResponse),
			failing(judge.Fixable, true, judge.CheckIdentity, v4, judge.FixIdentity, judge.Params{Host: "plex.open.localhost", Port: 32400, Program: "Plex"})),

		// DNS (stories 27 and 34).
		row("an A on the home's old address", Open().Previous4("203.0.113.7").Resolves("203.0.113.7"),
			failing(judge.Fixable, false, judge.CheckDNSA, v4, judge.FixStaleA,
				judge.Params{Host: "plex.open.localhost", Addr: ip("203.0.113.7"), Want: HomeWAN})),
		row("an A on the home's old address the tester can't connect to", Open().Previous4("203.0.113.7").Resolves("203.0.113.7").Tested(v4, Closed),
			failing(judge.Fixable, true, judge.CheckOutsideConnect, v4, judge.FixStaleA,
				judge.Params{Host: "plex.open.localhost", Addr: ip("203.0.113.7"), Want: HomeWAN})),
		row("an extra A", Open().Resolves("203.0.113.9", "198.51.100.99"),
			failing(judge.Fixable, false, judge.CheckDNSA, v4, judge.FixExtraA, judge.Params{Host: "plex.open.localhost", Addr: ip("198.51.100.99")})),
		row("a private A seen from outside", Open().Resolves("192.168.1.20"),
			failing(judge.Fixable, false, judge.CheckDNSA, v4, judge.FixPrivateA, judge.Params{Host: "plex.open.localhost", Addr: AtlasLAN})),
		row("the UI's Address is private", OpenUI().Resolves("192.168.1.20"),
			failing(judge.Fixable, false, judge.CheckDNSA, v4, judge.FixPrivateAddress, judge.Params{URL: "https://slipstream.open.localhost"})),
		row("NXDOMAIN", Open().DNSError(v4, judge.NXDomain),
			failing(judge.Fixable, false, judge.CheckDNSA, v4, judge.FixDNSFailed, judge.Params{Host: "plex.open.localhost", Raw: "NXDOMAIN"})),
		row("split horizon with no outside resolver", SingleMachine().Resolves("192.168.1.20"),
			untested(judge.Fixable, judge.CheckOutsideConnect, v4, judge.FixNotTested, judge.Params{}, judge.FactSplitHorizon)),
		row("split horizon beside an outside answer", Open().ResolvesAt(Atlas, "192.168.1.20").Tested(v4, Passed),
			with(reachable, judge.FactSplitHorizon)),

		// IPv6 (U12, ADR 0022).
		row("IPv6 tested both ways", IPv6().Tested(v4, Passed).Tested(v6, Passed), reachable),
		row("an AAAA with no A", IPv6().Resolves("2001:db8:1::20").Tested(v6, Passed),
			setUp(failing(judge.NeedsRelay, false, judge.CheckDNSA, v4, judge.FixNoA, judge.Params{Host: "plex.v6.localhost", Program: "Plex"}, judge.FactIPv6EnoughOffer))),
		row("untested IPv6", IPv6().Tested(v4, Passed),
			untested(judge.Fixable, judge.CheckOutsideConnect, v6, judge.FixUntestedIPv6, judge.Params{Node: Atlas, Port: 32400})),
		row("a broken AAAA", IPv6().Tested(v4, Passed).Tested(v6, Closed),
			failing(judge.Fixable, true, judge.CheckOutsideConnect, v6, judge.FixBrokenAAAA,
				judge.Params{Host: "plex.v6.localhost", Addr: AtlasV6, Port: 32400, Node: Atlas})),
		row("a private AAAA offers nothing and fails", Open().Resolves("203.0.113.9", "fd72::20").Tested(v4, Passed),
			failing(judge.Fixable, true, judge.CheckDNSAAAA, v6, judge.FixPrivateAAAA, judge.Params{Host: "plex.open.localhost", Addr: ip("fd72::20")})),
		row("an AAAA lookup that fails", Open().DNSError(v6, judge.ServFail).Tested(v4, Passed),
			failing(judge.Fixable, true, judge.CheckDNSAAAA, v6, judge.FixAAAAFailed, judge.Params{Host: "plex.open.localhost", Raw: "SERVFAIL"})),
		row("an AAAA in the old prefix", IPv6().Class(netmodel.Open).V6("2001:db8:2::20/64").Previous6("2001:db8:1::/64").Tested(v4, Passed),
			failing(judge.Fixable, false, judge.CheckDNSAAAA, v6, judge.FixPrefixChange,
				judge.Params{Host: "plex.v6.localhost", Addr: AtlasV6, Node: Atlas, Prefix: pfx("2001:db8:2::/64")})),
		row("an AAAA in the old prefix with a pinned address",
			IPv6().Class(netmodel.Open).V6("2001:db8:2::20/64").Previous6("2001:db8:1::/64").Pin("2001:db8:2::20").Tested(v4, Passed),
			failing(judge.Fixable, false, judge.CheckDNSAAAA, v6, judge.FixPrefixChange,
				judge.Params{Host: "plex.v6.localhost", Addr: AtlasV6, Node: Atlas, Prefix: pfx("2001:db8:2::/64"), Want: ip("2001:db8:2::20")})),
		row("an AAAA off the origin", IPv6().Resolves("203.0.113.9", "2001:db8:1::20", "2001:db8:5::1").Tested(v4, Passed),
			failing(judge.Fixable, false, judge.CheckDNSAAAA, v6, judge.FixAAAAOffOrigin,
				judge.Params{Host: "plex.v6.localhost", Addr: ip("2001:db8:5::1"), Node: Atlas})),
		row("an AAAA on the origin beside a proxy A", OwnProxy().V6("2001:db8:1::20/64").Resolves("198.51.100.8", "2001:db8:1::20").Tested(v4, Passed),
			failing(judge.Fixable, false, judge.CheckOriginBind, v6, judge.FixBindIPv6Port,
				judge.Params{Node: Atlas, Program: "Plex", Port: 443, LocalPort: 32400}, judge.FactIPv6SkipsProxy, judge.FactPlexIPv6Port)),

		// IPv6 is enough (S60 (IPv6 direct reach)).
		row("IPv6 is enough with an AAAA and no A", IPv6().Resolves("2001:db8:1::20").IPv6Enough().Tested(v6, Passed),
			cutOff(with(reachable, judge.FactCutOffNoIPv6), judge.FactCutOffNoIPv6)),
		row("IPv6 is enough with an A behind CGNAT", CGNAT().V6("2001:db8:1::20/64").Resolves("203.0.113.50", "2001:db8:1::20").IPv6Enough().Tested(v6, Passed),
			failing(judge.Fixable, false, judge.CheckOriginClass, v4, judge.FixDropRecord, dropA(judge.Params{}, "plex.cgnat.localhost"), judge.FactPlexRelayQuality)),
		row("IPv6 is enough with an A behind two routers", DoubleNAT().V6("2001:db8:1::20/64").Resolves("203.0.113.9", "2001:db8:1::20").IPv6Enough().Tested(v6, Passed),
			failing(judge.Fixable, false, judge.CheckOriginClass, v4, judge.FixDropRecord, dropA(judge.Params{}, "plex.double.localhost"))),
		row("IPv6 is enough with an A the router refuses to map",
			Mappable().V6("2001:db8:1::20/64").Resolves("203.0.113.9", "2001:db8:1::20").Refused(netmodel.NotAuthorized).IPv6Enough().Tested(v6, Passed),
			untested(judge.Fixable, judge.CheckOriginClass, v4, judge.FixManualForward, dropA(forward(), "plex.mappable.localhost"))),
		row("IPv6 is enough with an AAAA off the origin", IPv6().Resolves("203.0.113.9", "2001:db8:1::20", "2001:db8:5::1").IPv6Enough().Tested(v4, Passed),
			failing(judge.Fixable, false, judge.CheckDNSAAAA, v6, judge.FixAAAAOffOrigin,
				keep(judge.Params{Host: "plex.v6.localhost", Addr: ip("2001:db8:5::1"), Node: Atlas}))),
		row("IPv6 is enough with no AAAA", Open().V6("2001:db8:1::20/64").Pin("2001:db8:1::20").IPv6Enough().Tested(v4, Passed),
			failing(judge.Fixable, false, judge.CheckDNSAAAA, v6, judge.FixAAAAMissing,
				keep(judge.Params{Host: "plex.open.localhost", Addr: AtlasV6, Node: Atlas}))),
		row("CGNAT origin, AAAA held, IPv6 tester refused",
			CGNAT().V6("2001:db8:1::20/64").Resolves("203.0.113.50", "2001:db8:1::20").IPv6Enough().Tested(v6, Closed),
			failing(judge.Fixable, false, judge.CheckOutsideConnect, v6, judge.FixBrokenAAAA,
				keep(judge.Params{Host: "plex.cgnat.localhost", Addr: AtlasV6, Port: 32400, Node: Atlas}))),

		// The IPv6 class (S60 (IPv6 direct reach)).
		row("IPv6 is enough on a Node with no public IPv6", IPv6().IPv6Enough().Class6(netmodel.LocalOnly),
			failing(judge.Fixable, false, judge.CheckOriginClass6, v6, judge.FixTurnOffIPv6Enough,
				keep(judge.Params{Node: Atlas, Program: "Plex", Reason: string(judge.FactNoPublic6)}))),
		row("IPv6 is enough on a Node with no public IPv6 behind CGNAT", cgnat6().IPv6Enough().Class6(netmodel.LocalOnly),
			setUp(failing(judge.NeedsRelay, false, judge.CheckOriginClass6, v6, judge.FixCGNAT,
				keep(judge.Params{Node: Atlas, Program: "Plex"}), judge.FactNoPublic6))),
		row("IPv6 is enough on a Node with no public IPv6 behind CGNAT IPv4 passes", cgnat6().IPv6Enough().Class6(netmodel.LocalOnly).Tested(v4, Passed),
			failing(judge.Fixable, false, judge.CheckOriginClass6, v6, judge.FixTurnOffIPv6Enough,
				keep(judge.Params{Node: Atlas, Program: "Plex", Reason: string(judge.FactNoPublic6)}))),
		row("IPv6 is enough on a Node with no public IPv6 behind CGNAT with a Relay Node",
			cgnat6().IPv6Enough().Class6(netmodel.LocalOnly).Relay(Relay().FlagOff()),
			failing(judge.Fixable, false, judge.CheckOriginClass6, v6, judge.FixTurnOnRelay,
				relayed(keep(judge.Params{Node: Atlas, Program: "Plex"})), judge.FactNoPublic6)),
		row("IPv6 is enough behind NAT66 upstream and CGNAT", cgnat6().IPv6Enough().Class6(netmodel.NAT66Upstream),
			setUp(failing(judge.NeedsRelay, false, judge.CheckOriginClass6, v6, judge.FixCGNAT,
				keep(judge.Params{Node: Atlas, Program: "Plex"}), judge.FactNAT66Upstream))),
		row("IPv6 is enough behind NAT66 at home", IPv6().IPv6Enough().Class6(netmodel.NAT66),
			failing(judge.Fixable, false, judge.CheckOriginClass6, v6, judge.FixNAT66, keep(judge.Params{Node: Atlas, Port: 32400}))),
		row("NAT66 at home with a live PCP grant", IPv6().IPv6Enough().Class6(netmodel.NAT66).Pinhole("2001:db8:1::20", 32400),
			untested(judge.Reachable, judge.CheckOutsideConnect, v6, judge.FixNotTested, keep(judge.Params{}))),
		row("NPTv6 from a ULA network", nptv6().IPv6Enough().Tested(v6, Passed),
			pinholes(with(reachable, judge.FactNPTv6), judge.Pinhole{Addr: ip("fd00:1::20"), Port: 32400})),

		// Pinholes (S60 (IPv6 direct reach)).
		row("a live pinhole proves untested IPv6", IPv6().Pinhole("2001:db8:1::20", 32400).Tested(v4, Passed),
			pinholes(untested(judge.Reachable, judge.CheckOutsideConnect, v6, judge.FixNotTested, judge.Params{}, judge.FactClass6Unchecked),
				judge.Pinhole{Addr: AtlasV6, Port: 32400})),
		row("a router that can open the pinhole", IPv6().PCP6().Tested(v4, Passed),
			button(untested(judge.Fixable, judge.CheckOriginPinhole, v6, judge.FixOpenPinhole, pinhole("off")), judge.MapPorts)),
		row("a failed IPv6 test names the pinhole the router could open", IPv6().IPv6Enough().PCP6().Tested(v6, Closed),
			button(failing(judge.Fixable, false, judge.CheckOutsideConnect, v6, judge.FixOpenPinhole, keep(pinhole("off"))), judge.MapPorts)),
		row("a refused pinhole names the failed IPv6 test", IPv6().PinholeRefused("2001:db8:1::20", 32400, netmodel.NotAuthorized).Tested(v4, Passed).Tested(v6, Closed),
			failing(judge.Fixable, true, judge.CheckOutsideConnect, v6, judge.FixOpenPinhole, raw(pinhole("refused"), "not authorized"))),
		row("a router that never opens a pinhole", IPv6().PinholeRefused("2001:db8:1::20", 32400, netmodel.NoAnswer).Tested(v4, Passed),
			failing(judge.Fixable, false, judge.CheckOriginPinhole, v6, judge.FixOpenPinhole, pinhole("no-answer"))),
		row("a pinhole requested from another address", IPv6().PinholeRefused("2001:db8:1::20", 32400, netmodel.AddressMismatch).Tested(v4, Passed),
			failing(judge.Fixable, false, judge.CheckOriginPinhole, v6, judge.FixOpenPinhole, pinhole("address-mismatch"))),
		row("an IPv4 mapping leaves IPv6 untested", IPv6().Mapped(time.Hour).Tested(v4, Passed),
			untested(judge.Fixable, judge.CheckOutsideConnect, v6, judge.FixUntestedIPv6, judge.Params{Node: Atlas, Port: 32400})),
		row("a pinhole leaves IPv4 Mappable", Mappable().V6("2001:db8:1::20/64").Resolves("203.0.113.9", "2001:db8:1::20").Pinhole("2001:db8:1::20", 32400),
			button(untested(judge.Fixable, judge.CheckOriginClass, v4, judge.FixMappablePlex, judge.Params{Node: Atlas}), judge.MapPorts)),
		row("IPv6 players connect to a port nothing listens on",
			OpenUI().V6("2001:db8:1::20/64").Resolves("203.0.113.9", "2001:db8:1::20").Tested(v4, Passed),
			pinholes(failing(judge.Fixable, false, judge.CheckOriginBind, v6, judge.FixBindIPv6Port,
				judge.Params{Node: Atlas, Port: 443, LocalPort: 8484}), []judge.Pinhole{}...)),

		// Address flags (S60 (IPv6 direct reach)).
		row("an AAAA naming a temporary address", flagged().Resolves("203.0.113.9", "2001:db8:1::abcd").Tested(v4, Passed),
			pinholes(failing(judge.Fixable, false, judge.CheckDNSAAAA, v6, judge.FixAAAANotStable, notStable("2001:db8:1::abcd", "temporary")),
				[]judge.Pinhole{}...)),
		row("an AAAA naming a deprecated address", flagged().Flags("2001:db8:1::abcd", netmodel.No, netmodel.Yes).Resolves("203.0.113.9", "2001:db8:1::abcd").Tested(v4, Passed),
			failing(judge.Fixable, false, judge.CheckDNSAAAA, v6, judge.FixAAAANotStable, notStable("2001:db8:1::abcd", "deprecated"))),
		row("an AAAA naming an address atlas no longer has", flagged().Resolves("203.0.113.9", "2001:db8:1::99").Tested(v4, Passed),
			failing(judge.Fixable, false, judge.CheckDNSAAAA, v6, judge.FixAAAANotStable, notStable("2001:db8:1::99", "gone"))),
		row("an AAAA in the old prefix names the pick",
			IPv6().Class(netmodel.Open).V6("2001:db8:2::20/64").Flags("2001:db8:2::20", netmodel.No, netmodel.No).Previous6("2001:db8:1::/64").Tested(v4, Passed),
			failing(judge.Fixable, false, judge.CheckDNSAAAA, v6, judge.FixPrefixChange,
				judge.Params{Host: "plex.v6.localhost", Addr: AtlasV6, Node: Atlas, Prefix: pfx("2001:db8:2::/64"), Want: ip("2001:db8:2::20")})),

		// Plex over IPv6, the offer and who can't connect (S60 (IPv6 direct reach)).
		row("Plex with IPv6 turned off", Literal6().IPv6Enough().ServerIPv6(netmodel.No),
			failing(judge.Fixable, false, judge.CheckPlexIPv6, v6, judge.FixPlexIPv6Off, keep(judge.Params{Node: Atlas, Program: "Plex"}))),
		row("Plex without Plex Pass", Literal6().IPv6Enough().PlexPass(netmodel.No),
			failing(judge.Fixable, false, judge.CheckPlexIPv6, v6, judge.FixPlexPass, keep(judge.Params{Node: Atlas, Program: "Plex"}))),
		row("Plex publishes no IPv6 address", Literal6().IPv6Enough().ServerIPv6(netmodel.Yes).PlexPass(netmodel.Yes),
			failing(judge.Fixable, false, judge.CheckPlexIPv6, v6, judge.FixPlexNoIPv6, keep(judge.Params{Node: Atlas, Program: "Plex", URL: literal6URL}))),
		row("Plex publishes its IPv6 address", Literal6().IPv6Enough().ServerIPv6(netmodel.No).Published6("2001:db8:1::20").Tested(v6, Passed), reachable),
		row("plex.ipv6 leaves a name to dns.aaaa", IPv6().Resolves("2001:db8:1::20").IPv6Enough().ServerIPv6(netmodel.No).Tested(v6, Passed), reachable),
		row("Plex publishes a temporary address", flagged().Published6("2001:db8:1::abcd").Tested(v4, Passed).Tested(v6, Passed),
			failing(judge.Fixable, true, judge.CheckPlexIPv6, v6, judge.FixPlexTemporary,
				judge.Params{Node: Atlas, Program: "Plex", Addr: ip("2001:db8:1::abcd"), Port: 32400, Want: AtlasV6, Reason: "temporary"})),
		row("Plex publishes a deprecated address",
			flagged().Flags("2001:db8:1::abcd", netmodel.No, netmodel.Yes).Published6("2001:db8:1::abcd").Tested(v4, Passed).Tested(v6, Passed),
			failing(judge.Fixable, true, judge.CheckPlexIPv6, v6, judge.FixPlexTemporary,
				judge.Params{Node: Atlas, Program: "Plex", Addr: ip("2001:db8:1::abcd"), Port: 32400, Want: AtlasV6, Reason: "deprecated"})),
		row("Jellyfin with IPv6 turned off", IPv6().Jellyfin().ServerIPv6(netmodel.No).Tested(v4, Passed).Tested(v6, Passed),
			with(reachable, judge.FactServerIPv6Off)),
		row("IPv6 is enough with IPv4 Reachable cuts off nobody", IPv6().IPv6Enough().Tested(v4, Passed).Tested(v6, Passed), cutOff(reachable)),
		row("IPv6 is enough for the UI lists Members and Admins",
			OpenUI().V6("2001:db8:1::20/64").Resolves("2001:db8:1::20").IPv6Enough().Tested(v6, Passed),
			cutOff(with(reachable, judge.FactCutOffMembers), judge.FactCutOffMembers)),

		// Testers with IPv6 required (S60 (IPv6 direct reach)).
		row("a Worker with no IPv6 can't test required IPv6", IPv6().Proxy().IPv6Enough(),
			untested(judge.Fixable, judge.CheckOutsideConnect, v6, judge.FixUntestedIPv6, keep(judge.Params{Node: Atlas, Port: 32400}), judge.FactTesterSkip6)),
		row("an IPv6-only Worker resolves from outside", IPv6().Outside6().Resolves("2001:db8:1::20").ResolvesAt(Atlas, "fd00:1::20").IPv6Enough().Tested(v6, Passed),
			reachable),

		// Testers and trust (U8, U9, U17).
		row("an inside tester never tests", Open().Inside().Away(Seedbox),
			with(confirm, judge.FactSameNetwork, judge.FactTesterAway)),
		row("a contradicted claim", Open().LinkFrom(Seedbox, "198.51.100.20"), with(confirm, judge.FactClaimContradicted)),
		row("a link over a private network", Open().LinkFrom(Seedbox, "100.101.7.3").Tested(v4, Passed),
			with(reachable, judge.FactLinkUnconfirmed)),
		row("a Worker that serves the Exposure", Open().Serves(Seedbox), with(confirm, judge.FactServesIt)),
		row("a public address that keeps changing", Open().Churn().Tested(v4, Passed), with(reachable, judge.FactAddressChurn)),
		row("a Media Server on no Node", Open().Reaching().Loopback(), with(confirm, judge.FactClassFromReaching)),

		// The UI and portal and its echo (U7, U16, story 21).
		row("plain HTTP", Open().UI("http://slipstream.open.localhost:8484").Tested(v4, Passed),
			failing(judge.Fixable, true, judge.CheckHTTPPlain, 0, judge.FixPlainHTTP, judge.Params{})),
		row("the echo from outside", OpenUI().Tested(v4, Passed), reachable),
		row("the echo through Caddy", OpenUI().Caddy().Loopback().Tested(v4, Passed).Echo(ThroughCaddy),
			with(reachable, judge.FactEchoThroughProgram, judge.FactOwnBind)),
		row("a loopback echo with no program in front", OpenUI().Tested(v4, Passed).Echo(ThroughCaddy),
			untested(judge.Reachable, judge.CheckIdentity, v4, judge.FixEchoUnconfirmed, judge.Params{Tester: Seedbox}, judge.FactEchoSource)),
		row("the echo through the tester's own stream", OpenUI().Tested(v4, Passed).Echo(OwnStream),
			untested(judge.Reachable, judge.CheckIdentity, v4, judge.FixEchoUnconfirmed, judge.Params{Tester: Seedbox}, judge.FactEchoOwnStream)),
		row("the echo from the tester itself", OpenUI().Tested(v4, Passed).Echo(TesterLoopback),
			untested(judge.Reachable, judge.CheckIdentity, v4, judge.FixEchoUnconfirmed, judge.Params{Tester: Seedbox}, judge.FactEchoTesterAddress)),
		row("the echo from another address", OpenUI().Tested(v4, Passed).Echo(OtherSource),
			untested(judge.Reachable, judge.CheckIdentity, v4, judge.FixEchoUnconfirmed, judge.Params{Tester: Seedbox}, judge.FactEchoSource)),
		row("an echo the Controller forgot", OpenUI().Tested(v4, Passed).Echo(Dropped),
			untested(judge.Reachable, judge.CheckIdentity, v4, judge.FixEchoUnconfirmed, judge.Params{Tester: Seedbox})),
		row("a sign-in page before the UI", OpenUI().Tested(v4, SignInPage),
			untested(judge.Reachable, judge.CheckIdentity, v4, judge.FixSignInUI, judge.Params{Host: ui}, judge.FactSignInPage)),

		// A Relay Node assigned (S52 (Relay Node)).
		row("CGNAT with a Relay Node Plex doesn't go through", CGNAT().Relay(Relay().FlagOff()).Tested(v4, Closed),
			failing(judge.Fixable, true, judge.CheckOutsideConnect, v4, judge.FixTurnOnRelay, relayed(judge.Params{Node: Atlas, Program: "Plex"}), judge.FactPlexRelayQuality)),
		row("CGNAT with a Relay Node the UI doesn't go through", CGNAT().UI("https://slipstream.cgnat.localhost").Relay(Relay().FlagOff()),
			failing(judge.Fixable, false, judge.CheckOriginClass, v4, judge.FixTurnOnRelayUI,
				relayed(judge.Params{Node: Atlas, Host: "slipstream.cgnat.localhost", Want: RelayIP}))),
		row("an AAAA with no A and a Relay Node", IPv6().Resolves("2001:db8:1::20").Relay(Relay().FlagOff()).Tested(v6, Passed),
			failing(judge.Fixable, false, judge.CheckDNSA, v4, judge.FixTurnOnRelay, relayed(judge.Params{Node: Atlas, Program: "Plex"}), judge.FactIPv6ViewersDirect)),
		row("relayed Plex tested from atlas", RelayedPlex().Tested(v4, Passed),
			hops(reachable, pass, pass, pass, judge.NotUsed, pass, pass, pass)),
		row("relayed UI tested from atlas", RelayedUI().Tested(v4, Passed), reachable),
		row("relayed UI certificate expired", RelayedUI().Tested(v4, Expired),
			failing(judge.Fixable, true, judge.CheckTLSCertificate, v4, judge.FixCertificate,
				relayed(judge.Params{Host: "slipstream.example.com", Date: Expires, Raw: "expired"}))),
		row("relayed Plex Nodes could test reads untested", RelayedPlex(),
			untested(judge.Fixable, judge.CheckOutsideConnect, v4, judge.FixNotTested, judge.Params{})),
		row("relayed Plex no Node can test reads on its local facts", base(RelayPlexURL).Class(netmodel.Class4Unknown).Relay(Relay()), confirm),
		row("relayed UI no Node can test with an untrusted certificate",
			base(RelayPlexURL).Class(netmodel.Class4Unknown).UI("https://slipstream.example.com").Relay(Relay().Cert(false)).Resolves("198.51.100.8"),
			untested(judge.Fixable, judge.CheckOutsideConnect, v4, judge.FixNotTested, judge.Params{})),
		row("the Relay Node offline", base(RelayPlexURL).Class(netmodel.CGNAT).Outside().Relay(Relay().Away()),
			setUp(failing(judge.Fixable, false, judge.CheckRelayOnline, 0, judge.FixRelayOffline, relayed(judge.Params{})))),
		row("the Relay Node offline when a test fails", base(RelayPlexURL).Class(netmodel.CGNAT).Outside().Relay(Relay().Away()).Tested(v4, Closed),
			hops(failing(judge.Fixable, true, judge.CheckOutsideConnect, v4, judge.FixRelayOffline, relayed(judge.Params{})),
				fail, pass, fail, unreached, unreached, unreached, unreached)),
		row("a Relay Node on another version forwards on", base(RelayPlexURL).Class(netmodel.CGNAT).Outside().Relay(Relay().Mismatched()).Tested(v4, Passed),
			with(reachable, judge.FactRelayMismatched)),
		row("the A names the Relay Node and the UI doesn't go through it",
			base(RelayPlexURL).Class(netmodel.CGNAT).Outside().UI("https://slipstream.example.com").Relay(Relay().FlagOff()).Resolves("198.51.100.8"),
			failing(judge.Fixable, false, judge.CheckRelayForward, 0, judge.FixRelayForward, relayed(judge.Params{Host: "slipstream.example.com"}))),
		row("the Relay Node's IPv4 listener isn't bound", base(RelayPlexURL).Class(netmodel.CGNAT).Outside().Relay(Relay().Unbound(v4)).Tested(v4, Closed),
			failing(judge.Fixable, true, judge.CheckOutsideConnect, v4, judge.FixRelayListen, relayed(judge.Params{Port: 32400, Family: &v4}))),
		row("a Relay Node with no public IPv4", base(RelayPlexURL6).Class(netmodel.CGNAT).Outside().Relay(Relay().NoIPv4()),
			setUp(failing(judge.Fixable, false, judge.CheckDNSA, v4, judge.FixRelayIPv4, relayed(judge.Params{})))),
		row("the Relay Node passes on another address", RelayedUI().Tested(v4, Passed).Echo(OtherSource),
			failing(judge.Fixable, false, judge.CheckRelayClient, v4, judge.FixRelayClient,
				relayed(judge.Params{Tester: Atlas, Addr: ip("198.51.100.20")}), judge.FactEchoSource)),
		row("the Relay Node has no connection to atlas", base(RelayPlexURL).Class(netmodel.CGNAT).Outside().Relay(Relay().NoSession(Atlas)).Tested(v4, Closed),
			failing(judge.Fixable, true, judge.CheckOutsideConnect, v4, judge.FixConnectionUp, relayed(judge.Params{Node: Atlas}))),
		row("the Relay Node can't reach Plex through its forward", base(RelayPlexURL).Class(netmodel.CGNAT).Outside().Relay(Relay().LegFails()),
			failing(judge.Fixable, false, judge.CheckConnectionLeg, 0, judge.FixConnectionLeg,
				relayed(judge.Params{Node: Atlas, LocalPort: 32400, Program: "Plex"}))),
		row("a home AAAA under the Relay Node's A",
			RelayedUI().V6("2001:db8:1::20/64").Resolves("198.51.100.8", "2001:db8:1::20").TTL(300).Tested(v4, Passed),
			failing(judge.Fixable, false, judge.CheckDNSAAAA, v6, judge.FixRelayAAAA,
				relayed(judge.Params{Host: "slipstream.example.com", Addr: AtlasV6, Want: RelayV6}), judge.FactTTL)),
		row("a home A beside the Relay Node's", RelayedUI().Resolves("198.51.100.8", "203.0.113.50").TTL(300),
			failing(judge.Fixable, false, judge.CheckDNSA, v4, judge.FixExtraA,
				relayed(judge.Params{Host: "slipstream.example.com", Addr: ip("203.0.113.50")}), judge.FactTTL)),
		row("an A behind Cloudflare's proxy with a Relay Node", RelayedUI().Resolves("104.16.1.1"),
			untested(judge.Fixable, judge.CheckOutsideConnect, v4, judge.FixNotTested, judge.Params{}, judge.FactCloudflare)),
		row("Plex publishes a home IPv6 that skips the Relay Node",
			RelayedPlex().V6("2001:db8:1::20/64").Published6("2001:db8:1::20").Tested(v4, Passed).Bypass6("2001:db8:1::20", true),
			failing(judge.Fixable, true, judge.CheckDNSBypass6, 0, judge.FixBypass6, relayed(judge.Params{Addr: AtlasV6, Port: 32400}))),
		row("a published home IPv6 closed to the Relay Node",
			RelayedPlex().V6("2001:db8:1::20/64").Published6("2001:db8:1::20").Tested(v4, Passed).Bypass6("2001:db8:1::20", false), reachable),
		row("Plex publishes the Relay Node's own IPv6 URL",
			RelayedPlex().Published6("2001:db8:8::8").Tested(v4, Passed).Bypass6("2001:db8:8::8", true), reachable),
		row("Plex lets relayed viewers in without signing in", RelayedPlex().Allowed("192.168.1.0/24").Tested(v4, Passed),
			failing(judge.Fixable, true, judge.CheckPlexAllowed, 0, judge.FixAllowedNetworks, relayed(judge.Params{Addr: AtlasLAN}))),
		row("a TCP port that connects", GamePort().TestedPort(v4, true).TestedPort(v6, true), reachable),
		row("a TCP port the relay can't reach", GamePort().Relay(Relay().LegFails()).TestedPort(v4, false),
			failing(judge.Fixable, false, judge.CheckOutsideConnect, v4, judge.FixConnectionLeg,
				relayed(judge.Params{Node: Atlas, LocalPort: 2456, Program: "TCP port 2456"}))),
		row("a UDP port reads on its local facts", VoicePort(), untested(judge.Reachable, judge.CheckOutsideConnect, v4, judge.FixNotTested, judge.Params{})),
		row("a UDP port whose IPv4 listener isn't bound", VoicePort().Relay(Relay().Unbound(v4)),
			failing(judge.Fixable, false, judge.CheckRelayListen, v4, judge.FixRelayListen, relayed(judge.Params{Port: 9987, Family: &v4}))),
	}
}

// cgnat6 is CGNAT with atlas at 2001:db8:1::20, an A and an AAAA.
func cgnat6() *B {
	return CGNAT().V6("2001:db8:1::20/64").Resolves("203.0.113.50", "2001:db8:1::20")
}

// nptv6 is atlas on a ULA network whose router translates fd00:1::/64 to
// 2001:db8:5::/64, with an AAAA on the external form.
func nptv6() *B {
	return base("http://plex.nptv6.localhost:32400").Class(netmodel.Open).V6("fd00:1::20/64").Flags("fd00:1::20", netmodel.No, netmodel.No).
		STUN6("fd00:1::20", "2001:db8:5::20", 50000).Outside().Resolves("2001:db8:5::20")
}

// flagged is IPv6 with the flags read: 2001:db8:1::20 stable and
// 2001:db8:1::abcd temporary.
func flagged() *B {
	return IPv6().V6("2001:db8:1::abcd/64").Flags("2001:db8:1::20", netmodel.No, netmodel.No).Flags("2001:db8:1::abcd", netmodel.Yes, netmodel.No)
}

func pinhole(reason string) judge.Params {
	return judge.Params{Node: Atlas, Host: "plex.v6.localhost", Port: 32400, Addr: AtlasV6, Reason: reason}
}

func raw(p judge.Params, r string) judge.Params { p.Raw = r; return p }

func notStable(addr, reason string) judge.Params {
	return judge.Params{Host: "plex.v6.localhost", Addr: ip(addr), Node: Atlas, Reason: reason, Want: AtlasV6}
}

// pinholes is w asserting the route's pinhole wants.
func pinholes(w Want, ps ...judge.Pinhole) Want {
	w.Pinholes = append([]judge.Pinhole{}, ps...)
	return w
}

// cutOff is w asserting who can't connect while IPv6 is enough.
func cutOff(w Want, ids ...judge.FactID) Want {
	w.CutOff = append([]judge.FactID{}, ids...)
	return w
}

// relayed is p naming relay-fra.
func relayed(p judge.Params) judge.Params { p.Relay = RelayFra; return p }

// Check judges r and reports every way the result misses r.Want, printing
// the deciding check, fix id and params.
func Check(t testing.TB, r Row) {
	t.Helper()
	j := judge.Judge(r.Facts)
	w := r.Want
	got := Want{Verdict: j.Verdict, Tested: j.Tested, Card: j.Card()}
	if j.Deciding != nil {
		got.Deciding = j.Deciding.ID
		if j.Deciding.Family != nil {
			got.Family = *j.Deciding.Family
		}
	}
	if fx := j.Fix(); fx != nil {
		got.Fix, got.Params = fx.ID, fx.Params
		if w.Action != nil {
			got.Action = fx.Action
		}
	}
	if w.Hops != nil {
		for _, h := range j.Hops {
			got.Hops = append(got.Hops, h.Worst)
		}
	}
	if w.Pinholes != nil {
		got.Pinholes = append([]judge.Pinhole{}, j.Pinholes...)
	}
	if w.CutOff != nil {
		got.CutOff = []judge.FactID{}
		for _, f := range j.CutOff {
			got.CutOff = append(got.CutOff, f.ID)
		}
	}
	shown := Shown(j)
	for _, id := range w.Facts {
		if slices.Contains(shown, id) {
			got.Facts = append(got.Facts, id)
		}
	}
	if !reflect.DeepEqual(got, w) {
		t.Errorf("%s:\n got  %s\n want %s\n facts shown %v", r.Name, describe(got), describe(w), shown)
	}
}

func describe(w Want) string {
	return fmt.Sprintf("%v tested=%v card=%v deciding=%s/%v fix=%s params=%+v facts=%v action=%+v hops=%v pinholes=%v cut-off=%v",
		w.Verdict, w.Tested, w.Card, w.Deciding, w.Family, w.Fix, w.Params, w.Facts, w.Action, w.Hops, w.Pinholes, w.CutOff)
}

// Shown is every fact on j's route: hop facts, the facts of fixes'
// checks, and the Exposure's own.
func Shown(j judge.Judged) []judge.FactID {
	var out []judge.FactID
	for _, f := range j.Notes {
		out = append(out, f.ID)
	}
	for _, h := range j.Hops {
		for _, f := range h.Facts {
			out = append(out, f.ID)
		}
		for _, c := range h.Checks {
			if c.Found != nil {
				out = append(out, c.Found.ID)
			}
		}
	}
	return out
}
