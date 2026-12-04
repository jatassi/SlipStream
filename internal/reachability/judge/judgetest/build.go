// Package judgetest builds judge.Facts in the shapes of the remote-*
// Scenarios, holds the verdict table TestJudge and words_test.go share, and
// generates the Facts FuzzJudge reads.
package judgetest

import (
	"net/netip"
	"net/url"
	"slices"
	"time"

	"github.com/jatassi/slipstream/internal/mediaserverlink/link"
	"github.com/jatassi/slipstream/internal/netmodel"
	"github.com/jatassi/slipstream/internal/reachability/judge"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/storage"
)

func id(b byte) role.NodeID {
	u, err := storage.UUIDFromBytes([]byte{0x01, 0x9a, 0, 0, 0, 0, 0x70, 0, 0x80, 0, 0, 0, 0, 0, 0, b})
	if err != nil {
		panic(err)
	}
	return role.NodeID{UUID: u}
}

// The Nodes of every shape: atlas is the Controller at home, den a Worker
// at home, seedbox a Worker in another site, the-vps the Admin's proxy
// paired as a Worker, relay-fra the Relay Node on a VPS.
var (
	Atlas    = id(1)
	Den      = id(2)
	Seedbox  = id(3)
	VPS      = id(4)
	RelayFra = id(5)
	Names    = map[role.NodeID]string{Atlas: "atlas", Den: "den", Seedbox: "seedbox", VPS: "the-vps", RelayFra: "relay-fra"}
)

var (
	Now           = time.Date(2026, 11, 24, 21, 38, 0, 0, time.UTC)
	HomeWAN       = ip("203.0.113.9")
	AtlasLAN      = ip("192.168.1.20")
	SeedboxIP     = ip("192.0.2.44")
	ProxyIP       = ip("198.51.100.8")
	AtlasV6       = ip("2001:db8:1::20")
	SeedboxV6     = ip("2001:db8:9::44")
	RelayIP       = ip("198.51.100.8")
	RelayV6       = ip("2001:db8:8::8")
	RelayPlexURL  = "http://" + netip.AddrPortFrom(RelayIP, 32400).String()
	RelayPlexURL6 = "http://" + netip.AddrPortFrom(RelayV6, 32400).String()
	Expires       = time.Date(2026, 10, 7, 0, 0, 0, 0, time.UTC)
	PlexServer    = link.ServerID{UUID: id(9).UUID}
)

func ip(s string) netip.Addr { return netip.MustParseAddr(s) }

// B builds one judge.Facts. Each method changes one thing and returns B.
// class6 is atlas's IPv6 class when a row set it, kept across rebuilds.
type B struct {
	f      judge.Facts
	class6 *netmodel.Class6
}

func (b *B) Facts() judge.Facts { return b.f }

func base(public string) *B {
	b := &B{f: judge.Facts{
		Rules:  netmodel.Rules{DocumentationGlobal: true},
		Origin: judge.Origin{Node: Atlas, Label: judge.RunsOn},
		Nodes:  map[role.NodeID]netmodel.NetworkFacts{},
		Paired: map[netip.Addr]role.NodeID{},
		Pins:   map[role.NodeID]netip.Addr{},
		Churn:  map[role.NodeID]bool{},
	}}
	b.Plex(public)
	b.node(Atlas, true, homeLAN(netmodel.Mappable))
	b.ServerListens(netmodel.Yes, netmodel.Yes).Firewall(netmodel.Allows)
	return b
}

// Plex makes the Exposure a Plex Media Server on atlas at public.
func (b *B) Plex(public string) *B {
	u, err := url.Parse(public)
	if err != nil {
		panic(err)
	}
	b.f.Exposure = judge.Exposure{ID: judge.ExposureID{UUID: id(8).UUID}, Kind: judge.MediaServer, Server: PlexServer, Public: u, Local: 32400}
	b.f.Origin = judge.Origin{Node: Atlas, Label: judge.RunsOn}
	b.f.Server = &judge.ServerFacts{Kind: judge.Plex, Name: "Plex", Custom: []string{public}}
	return b
}

// UI makes the Exposure the UI and portal at public, served by atlas on
// port 8484.
func (b *B) UI(public string) *B {
	u, err := url.Parse(public)
	if err != nil {
		panic(err)
	}
	b.f.Exposure = judge.Exposure{ID: judge.ExposureID{UUID: id(7).UUID}, Kind: judge.UIPortal, Public: u, Local: 8484}
	b.f.Origin = judge.Origin{Node: Atlas, Label: judge.Controller}
	b.f.Server = nil
	nf := b.f.Nodes[Atlas]
	nf.Listeners = []netmodel.Listener{{Port: 8484, Program: netmodel.Program{Name: "slipstream", SlipStream: true}, V4: netmodel.Yes, V6: netmodel.Yes}}
	nf.Firewall = rules(8484, netmodel.Allows)
	b.f.Nodes[Atlas] = nf
	return b
}

func rules(port uint16, p netmodel.Policy) []netmodel.Rule {
	return []netmodel.Rule{
		{Tool: netmodel.WindowsDefender, Port: port, Family: netmodel.IPv4, Policy: p},
		{Tool: netmodel.WindowsDefender, Port: port, Family: netmodel.IPv6, Policy: p},
	}
}

func iface(name string, tunnel bool, prefixes ...string) netmodel.Iface {
	i := netmodel.Iface{Name: name, Tunnel: tunnel}
	for _, p := range prefixes {
		i.Addrs = append(i.Addrs, netmodel.IfaceAddr{Prefix: netip.MustParsePrefix(p)})
	}
	return i
}

func stun(a netip.Addr) []netmodel.STUNAnswer {
	return []netmodel.STUNAnswer{
		{Server: "stun.fake.localhost:3478", Mapped: netip.AddrPortFrom(a, 40000)},
		{Server: "stun-2.fake.localhost:3478", Mapped: netip.AddrPortFrom(a, 40000)},
	}
}

// homeLAN is atlas's network observed so that Classify gives c.
func homeLAN(c netmodel.Class4) netmodel.NetworkFacts {
	nf := netmodel.NetworkFacts{
		Node: Atlas, At: Now, Watched: true,
		Interfaces: []netmodel.Iface{iface("eth0", false, "192.168.1.20/24"), iface("wg0", true, "10.8.0.2/24")},
		Egress:     netmodel.Egress{Iface: "eth0", Local: AtlasLAN},
		Gateway:    netmodel.Gateway{Addr: ip("192.168.1.1"), WAN: HomeWAN, Protocols: netmodel.Protocols{UPnP: netmodel.Yes, NATPMP: netmodel.No, PCP: netmodel.No}},
		STUN:       stun(HomeWAN),
	}
	switch c {
	case netmodel.Mappable:
	case netmodel.Open:
		nf.Interfaces = []netmodel.Iface{iface("eth0", false, "203.0.113.9/24")}
		nf.Egress.Local = HomeWAN
		nf.Gateway = netmodel.Gateway{}
	case netmodel.ThroughVPN:
		nf.Egress = netmodel.Egress{Iface: "wg0", Local: ip("10.8.0.2")}
		nf.STUN = stun(ip("198.51.100.77"))
	case netmodel.CGNAT:
		nf.Gateway.WAN = ip("100.64.12.7")
		nf.STUN = stun(ip("203.0.113.50"))
	case netmodel.DoubleNAT:
		nf.Gateway.WAN = ip("192.168.0.5")
	case netmodel.BehindRouter:
		nf.Gateway = netmodel.Gateway{Addr: ip("192.168.1.1"), Protocols: netmodel.Protocols{UPnP: netmodel.No, NATPMP: netmodel.No, PCP: netmodel.No}}
	case netmodel.Class4Unknown:
		nf.STUN = nil
		nf.Egress = netmodel.Egress{}
		nf.Gateway = netmodel.Gateway{}
	}
	return nf
}

func (b *B) node(n role.NodeID, self bool, nf netmodel.NetworkFacts) {
	nf.Node = n
	old := b.f.Nodes[n]
	nf.Listeners, nf.Firewall, nf.Mappings, nf.Previous4, nf.Previous6 = old.Listeners, old.Firewall, old.Mappings, old.Previous4, old.Previous6
	nf.STUN6, nf.Pick6 = old.STUN6, old.Pick6
	nf.Gateway.Addr6, nf.Gateway.Protocols6 = old.Gateway.Addr6, old.Gateway.Protocols6
	b.derive6(&nf)
	b.f.Nodes[n] = nf
	b.f.Candidates = slices.DeleteFunc(b.f.Candidates, func(c judge.Candidate) bool { return c.Node == n })
	c := judge.Candidate{Node: n, Name: Names[n], InStep: true, Self: self}
	if !self {
		c.Link = judge.LinkSeen{Addr: b.f.Rules.Public4(nf.Observed())}
	}
	b.f.Candidates = append(b.f.Candidates, c)
	for _, i := range nf.Interfaces {
		for _, a := range i.Addrs {
			if b.f.Rules.Global(a.Prefix.Addr()) {
				b.f.Paired[a.Prefix.Addr()] = n
			}
		}
	}
}

// derive6 sets the IPv6 class and the pick as the Node does, from the
// first STUN6 answer's source, unless the row set atlas's class.
func (b *B) derive6(nf *netmodel.NetworkFacts) {
	r := b.f.Rules
	var from netip.Addr
	if len(nf.STUN6) > 0 {
		from = nf.STUN6[0].Local.Addr()
	}
	nf.Class6 = r.Network6(nf.Interfaces, nf.STUN6, from)
	if nf.Node == Atlas && b.class6 != nil {
		nf.Class6 = *b.class6
	}
	nf.Pick6 = netmodel.Pick6(r, nf.Interfaces, nf.Pick6, nf.Class6)
}

// Class6 sets the IPv6 class atlas sends.
func (b *B) Class6(c netmodel.Class6) *B {
	b.class6 = &c
	return b.atlas(func(*netmodel.NetworkFacts) {})
}

// IPv6Enough turns on IPv6 is enough. Call it after the Exposure is set.
func (b *B) IPv6Enough() *B {
	b.f.Exposure.IPv6Enough = true
	return b
}

// Class makes atlas's network classify as c.
func (b *B) Class(c netmodel.Class4) *B {
	b.node(Atlas, true, homeLAN(c))
	return b
}

// Outside pairs seedbox, an Open Worker in another site, with a Global
// IPv6 address of its own.
func (b *B) Outside() *B {
	b.node(Seedbox, false, netmodel.NetworkFacts{
		Watched:    true,
		Interfaces: []netmodel.Iface{iface("eth0", false, "192.0.2.44/24", "2001:db8:9::44/64")},
		Egress:     netmodel.Egress{Iface: "eth0", Local: SeedboxIP},
		Gateway:    netmodel.Gateway{Addr: ip("192.0.2.1")},
		STUN:       stun(SeedboxIP),
	})
	return b
}

// Outside6 pairs seedbox as an outside Worker with IPv6 only.
func (b *B) Outside6() *B {
	b.node(Seedbox, false, netmodel.NetworkFacts{
		Watched:    true,
		Interfaces: []netmodel.Iface{iface("eth0", false, "2001:db8:9::44/64")},
	})
	return b
}

// Inside pairs den, a Worker on atlas's home network.
func (b *B) Inside() *B {
	nf := homeLAN(netmodel.Mappable)
	nf.Interfaces = []netmodel.Iface{iface("eth0", false, "192.168.1.30/24")}
	nf.Egress.Local = ip("192.168.1.30")
	b.node(Den, false, nf)
	return b
}

// Proxy pairs the-vps, the Admin's own proxy, as a Worker.
func (b *B) Proxy() *B {
	b.node(VPS, false, netmodel.NetworkFacts{
		Watched:    true,
		Interfaces: []netmodel.Iface{iface("eth0", false, "198.51.100.8/24")},
		Egress:     netmodel.Egress{Iface: "eth0", Local: ProxyIP},
		Gateway:    netmodel.Gateway{Addr: ip("198.51.100.1")},
		STUN:       stun(ProxyIP),
	})
	return b
}

// V6 gives atlas the Global address prefix, such as 2001:db8:1::20/64.
func (b *B) V6(prefix string) *B {
	b.f.Paired[netip.MustParsePrefix(prefix).Addr()] = Atlas
	return b.atlas(func(nf *netmodel.NetworkFacts) {
		nf.Interfaces = append(slices.Clone(nf.Interfaces), iface("eth1", false, prefix))
	})
}

// Resolves sets what every paired Node resolves the public host to.
func (b *B) Resolves(as ...string) *B {
	b.f.DNS = nil
	for _, c := range b.f.Candidates {
		d := judge.DNSAnswer{By: c.Node}
		for _, s := range as {
			if a := ip(s); a.Is4() {
				d.A = append(d.A, a)
			} else {
				d.AAAA = append(d.AAAA, a)
			}
		}
		b.f.DNS = append(b.f.DNS, d)
	}
	return b
}

// ResolvesAt sets one Node's answer apart from the others.
func (b *B) ResolvesAt(n role.NodeID, as ...string) *B {
	b.f.DNS = slices.DeleteFunc(b.f.DNS, func(d judge.DNSAnswer) bool { return d.By == n })
	d := judge.DNSAnswer{By: n}
	for _, s := range as {
		if a := ip(s); a.Is4() {
			d.A = append(d.A, a)
		} else {
			d.AAAA = append(d.AAAA, a)
		}
	}
	b.f.DNS = append(b.f.DNS, d)
	return b
}

// DNSError makes every resolver fail the A or the AAAA lookup.
func (b *B) DNSError(fam netmodel.Family, e judge.DNSError) *B {
	for i := range b.f.DNS {
		if fam == netmodel.IPv4 {
			b.f.DNS[i].A, b.f.DNS[i].ErrA = nil, e
		} else {
			b.f.DNS[i].AAAA, b.f.DNS[i].ErrAAAA = nil, e
		}
	}
	return b
}

func (b *B) atlas(fn func(*netmodel.NetworkFacts)) *B {
	nf := b.f.Nodes[Atlas]
	fn(&nf)
	b.derive6(&nf)
	b.f.Nodes[Atlas] = nf
	return b
}

// ServerListens sets the service's own socket's families.
func (b *B) ServerListens(v4, v6 netmodel.Tri) *B {
	return b.atlas(func(nf *netmodel.NetworkFacts) {
		port := b.f.Exposure.Local
		nf.Listeners = slices.DeleteFunc(slices.Clone(nf.Listeners), func(l netmodel.Listener) bool { return l.Port == port })
		nf.Listeners = append(nf.Listeners, netmodel.Listener{Port: port, Program: program(b.f.Exposure), V4: v4, V6: v6})
	})
}

func program(e judge.Exposure) netmodel.Program {
	if e.Kind == judge.UIPortal {
		return netmodel.Program{Name: "slipstream", SlipStream: true}
	}
	return netmodel.Program{Name: "Plex Media Server"}
}

// Loopback binds the service to loopback only.
func (b *B) Loopback() *B {
	return b.atlas(func(nf *netmodel.NetworkFacts) {
		for i := range nf.Listeners {
			if nf.Listeners[i].Port == b.f.Exposure.Local {
				nf.Listeners[i].Loopback, nf.Listeners[i].V4, nf.Listeners[i].V6 = true, netmodel.No, netmodel.No
			}
		}
	})
}

// Caddy puts another program on the public port, in front of the service.
func (b *B) Caddy() *B {
	return b.atlas(func(nf *netmodel.NetworkFacts) {
		port := b.f.Exposure.PublicPort()
		nf.Listeners = append(slices.Clone(nf.Listeners), netmodel.Listener{Port: port, Program: netmodel.Program{Name: "caddy"}, V4: netmodel.Yes, V6: netmodel.Yes})
		nf.Firewall = append(slices.Clone(nf.Firewall), rules(port, netmodel.Allows)...)
	})
}

// Firewall sets atlas's answer for the service's port on both families.
func (b *B) Firewall(p netmodel.Policy) *B {
	return b.FirewallFor(netmodel.IPv4, p).FirewallFor(netmodel.IPv6, p)
}

func (b *B) FirewallFor(fam netmodel.Family, p netmodel.Policy) *B {
	return b.atlas(func(nf *netmodel.NetworkFacts) {
		port := b.f.Exposure.Local
		nf.Firewall = slices.DeleteFunc(slices.Clone(nf.Firewall), func(r netmodel.Rule) bool { return r.Port == port && r.Family == fam })
		nf.Firewall = append(nf.Firewall, netmodel.Rule{Tool: netmodel.WindowsDefender, Port: port, Family: fam, Policy: p})
	})
}

// FirewalldPartial makes firewalld allow the service's port while its
// other rules are unread.
func (b *B) FirewalldPartial() *B {
	return b.atlas(func(nf *netmodel.NetworkFacts) {
		port := b.f.Exposure.Local
		nf.Firewall = []netmodel.Rule{
			{Tool: netmodel.Firewalld, Port: port, Family: netmodel.IPv4, Policy: netmodel.Allows, Partial: true},
			{Tool: netmodel.Firewalld, Port: port, Family: netmodel.IPv6, Policy: netmodel.Allows, Partial: true},
		}
	})
}

// STUNVaries makes the second STUN server see atlas on another port, or
// at another address.
func (b *B) STUNVaries(address bool) *B {
	return b.atlas(func(nf *netmodel.NetworkFacts) {
		if len(nf.STUN) < 2 {
			return
		}
		nf.STUN = slices.Clone(nf.STUN)
		m := nf.STUN[0].Mapped
		nf.STUN[1].Mapped = netip.AddrPortFrom(m.Addr(), m.Port()+1)
		if address {
			nf.STUN[1].Mapped = netip.AddrPortFrom(ip("203.0.113.10"), m.Port())
		}
	})
}

// Docker marks the service's port as published by docker-proxy, past ufw.
func (b *B) Docker() *B {
	b.Firewall(netmodel.PolicyUnknown)
	return b.atlas(func(nf *netmodel.NetworkFacts) {
		for i := range nf.Listeners {
			nf.Listeners[i].Docker = true
		}
	})
}

// Mapped gives atlas SlipStream's own granted mapping of the public port.
func (b *B) Mapped(lifetime time.Duration) *B {
	p := b.f.Exposure.PublicPort()
	return b.mapping(netmodel.Mapping{Family: netmodel.IPv4, Protocol: netmodel.MapUPnP, External: p, Internal: p, Lifetime: lifetime})
}

// Refused makes the gateway refuse SlipStream's mapping the way r says.
func (b *B) Refused(r netmodel.MapRefusal) *B {
	p := b.f.Exposure.PublicPort()
	return b.mapping(netmodel.Mapping{Family: netmodel.IPv4, Protocol: netmodel.MapPCP, External: p, Internal: p, Refused: r})
}

// Pinhole gives atlas SlipStream's own live PCP pinhole for port on addr.
func (b *B) Pinhole(addr string, port uint16) *B {
	a := ip(addr)
	return b.mapping(netmodel.Mapping{Family: netmodel.IPv6, Addr: a, Protocol: netmodel.MapPCP, External: port, Internal: port,
		ExternalAddr: a, Lifetime: 2 * time.Hour, Expires: Now.Add(time.Hour)})
}

// PinholeRefused makes the router refuse the pinhole for port on addr the
// way r says.
func (b *B) PinholeRefused(addr string, port uint16, r netmodel.MapRefusal) *B {
	return b.mapping(netmodel.Mapping{Family: netmodel.IPv6, Addr: ip(addr), Protocol: netmodel.MapPCP, External: port, Internal: port, Refused: r})
}

// mapping replaces atlas's mapping with m's family, address and port.
func (b *B) mapping(m netmodel.Mapping) *B {
	return b.atlas(func(nf *netmodel.NetworkFacts) {
		nf.Mappings = slices.DeleteFunc(slices.Clone(nf.Mappings), func(o netmodel.Mapping) bool {
			return o.Family == m.Family && o.Addr == m.Addr && o.External == m.External
		})
		nf.Mappings = append(nf.Mappings, m)
	})
}

// PCP6 makes atlas's IPv6 router answer PCP.
func (b *B) PCP6() *B {
	return b.atlas(func(nf *netmodel.NetworkFacts) {
		nf.Gateway.Addr6, nf.Gateway.Protocols6.PCP = ip("fe80::1"), netmodel.Yes
	})
}

// STUN6 adds an IPv6 STUN answer that saw atlas's Binding from local port
// 50000 at mapped and port.
func (b *B) STUN6(local, mapped string, port uint16) *B {
	return b.atlas(func(nf *netmodel.NetworkFacts) {
		nf.STUN6 = append(slices.Clone(nf.STUN6), netmodel.STUN6Answer{Server: "stun.fake.localhost:3478",
			Local: netip.AddrPortFrom(ip(local), 50000), Mapped: netip.AddrPortFrom(ip(mapped), port)})
	})
}

// Flags sets the flags the reader read for atlas's address addr.
func (b *B) Flags(addr string, temporary, deprecated netmodel.Tri) *B {
	return b.atlas(func(nf *netmodel.NetworkFacts) {
		nf.Interfaces = slices.Clone(nf.Interfaces)
		for i := range nf.Interfaces {
			as := slices.Clone(nf.Interfaces[i].Addrs)
			for j := range as {
				if as[j].Prefix.Addr() == ip(addr) {
					as[j].Temporary, as[j].Deprecated = temporary, deprecated
				}
			}
			nf.Interfaces[i].Addrs = as
		}
	})
}

// ServerIPv6 sets the Media Server's own IPv6 setting.
func (b *B) ServerIPv6(t netmodel.Tri) *B {
	b.f.Server.IPv6 = t
	return b
}

// PlexPass sets whether Plex's account has Plex Pass.
func (b *B) PlexPass(t netmodel.Tri) *B {
	b.f.Server.PlexPass = t
	return b
}

// Jellyfin makes the Media Server Jellyfin.
func (b *B) Jellyfin() *B {
	b.f.Server.Kind, b.f.Server.Name, b.f.Server.Mapping = "jellyfin", "Jellyfin", nil
	return b
}

// PlexMapping sets Plex's own mapping state at the home's address.
func (b *B) PlexMapping(state string, pending bool) *B {
	b.f.Server.Mapping = &judge.PlexMapping{State: state, Pending: pending, Public: netip.AddrPortFrom(HomeWAN, b.f.Exposure.PublicPort())}
	return b
}

// Custom sets Plex's custom server access URLs.
func (b *B) Custom(urls ...string) *B {
	b.f.Server.Custom = urls
	return b
}

func (b *B) Previous4(a string) *B {
	return b.atlas(func(nf *netmodel.NetworkFacts) { nf.Previous4 = ip(a) })
}

func (b *B) Previous6(p string) *B {
	return b.atlas(func(nf *netmodel.NetworkFacts) { nf.Previous6 = []netip.Prefix{netip.MustParsePrefix(p)} })
}

func (b *B) Pin(a string) *B {
	b.f.Pins[Atlas] = ip(a)
	return b
}

func (b *B) Churn() *B {
	b.f.Churn[Atlas] = true
	return b
}

// Away takes n out of step with the Controller.
func (b *B) Away(n role.NodeID) *B {
	for i := range b.f.Candidates {
		if b.f.Candidates[i].Node == n {
			b.f.Candidates[i].InStep = false
		}
	}
	return b
}

// LinkFrom sets the address n's Node link arrives from.
func (b *B) LinkFrom(n role.NodeID, a string) *B {
	for i := range b.f.Candidates {
		if b.f.Candidates[i].Node == n {
			b.f.Candidates[i].Link = judge.LinkSeen{Addr: ip(a)}
		}
	}
	return b
}

// Serves marks n as a Worker that serves the Exposure.
func (b *B) Serves(n role.NodeID) *B {
	for i := range b.f.Candidates {
		if b.f.Candidates[i].Node == n {
			b.f.Candidates[i].Serves = true
		}
	}
	return b
}

// Reaching makes the Media Server run on no Node, read through atlas.
func (b *B) Reaching() *B {
	b.f.Origin.Label = judge.Reaching
	return b
}

func pfx(s string) netip.Prefix { return netip.MustParsePrefix(s) }

// R builds the Relay Node's facts. Relay() is relay-fra in step, with both
// families, every listener bound, a live session to the target, a passing
// leg and a valid certificate; each method changes one thing.
type R struct {
	r         judge.Relay
	flagOff   bool
	unbound   []netmodel.Family
	noSession []role.NodeID
	legFails  bool
	certValid bool
}

func Relay() *R {
	return &R{r: judge.Relay{
		Node: RelayFra, Name: Names[RelayFra], Standing: judge.RelayInStep,
		Public4: RelayIP, Global6: RelayV6, Ports: judge.RelayPorts{Link: 8485, Web: 8484},
	}, certValid: true}
}

func (r *R) Away() *R       { r.r.Standing = judge.RelayAway; return r }
func (r *R) Mismatched() *R { r.r.Standing = judge.RelayMismatched; return r }
func (r *R) NoIPv6() *R     { r.r.Global6 = netip.Addr{}; return r }
func (r *R) NoIPv4() *R     { r.r.Public4 = netip.Addr{}; return r }

// FlagOff leaves Through the Relay Node off for the Exposure.
func (r *R) FlagOff() *R { r.flagOff = true; return r }

// Unbound fails the forward's listener for fam.
func (r *R) Unbound(fam netmodel.Family) *R { r.unbound = append(r.unbound, fam); return r }

// NoSession drops the relay's session to target.
func (r *R) NoSession(target role.NodeID) *R { r.noSession = append(r.noSession, target); return r }

// LegFails has the relay's own connection through the forward stop short.
func (r *R) LegFails() *R { r.legFails = true; return r }

// Cert sets whether the UI and portal's certificate is valid.
func (r *R) Cert(valid bool) *R { r.certValid = valid; return r }

// Relay pairs relay-fra with Relaying and sets the Exposure's relay facts
// from r. Call it after the Exposure is set.
func (b *B) Relay(r *R) *B {
	families := []netmodel.Family{netmodel.IPv4}
	addrs := []string{"198.51.100.8/24"}
	if r.r.Global6.IsValid() {
		families = append(families, netmodel.IPv6)
		addrs = append(addrs, r.r.Global6.String()+"/64")
	}
	eth0 := iface("eth0", false, addrs...)
	for i := range eth0.Addrs {
		eth0.Addrs[i].Temporary, eth0.Addrs[i].Deprecated = netmodel.No, netmodel.No
	}
	b.node(RelayFra, false, netmodel.NetworkFacts{
		Watched:    true,
		Interfaces: []netmodel.Iface{eth0},
		Egress:     netmodel.Egress{Iface: "eth0", Local: RelayIP},
		Gateway:    netmodel.Gateway{Addr: ip("198.51.100.1")},
		STUN:       stun(RelayIP),
	})
	for i := range b.f.Candidates {
		if c := &b.f.Candidates[i]; c.Node == RelayFra {
			c.InStep = r.r.Standing != judge.RelayAway
		}
	}
	b.f.Exposure.Relayed = !r.flagOff
	// Turning on Through the Relay Node turns IPv6 is enough off.
	b.f.Exposure.IPv6Enough = b.f.Exposure.IPv6Enough && !b.f.Exposure.Relayed
	rel := r.r
	e := b.f.Exposure
	t := judge.Forwards(judge.ForwardInputs{
		Exposures: []judge.Exposure{e}, Holder: RelayFra, Controller: Atlas,
		CertName: certName(e),
		Servers:  map[link.ServerID]judge.ServerAddr{PlexServer: {Reaching: Atlas, Local: netip.AddrPortFrom(AtlasLAN, e.Local).String()}},
	})
	rel.Forwards = map[judge.ExposureID]judge.Forward{}
	rel.Links = map[role.NodeID]judge.Session{}
	rel.Leg = map[judge.ExposureID]judge.LegResult{}
	for _, f := range t.Forwards {
		rel.Forwards[f.Exposure] = f
		for _, fam := range families {
			bound := !slices.Contains(r.unbound, fam)
			l := judge.RelayListener{Forward: f.Exposure, Family: fam, Bound: bound}
			if !bound {
				l.Err = "address already in use"
			}
			rel.Listeners = append(rel.Listeners, l)
		}
		rel.Links[f.Target] = judge.Session{Live: !slices.Contains(r.noSession, f.Target), Family: netmodel.IPv4}
		leg := judge.LegResult{Family: netmodel.IPv4, Stage: judge.HTTPDone}
		if f.SNI != "" {
			leg.TLS = &judge.TLSFacts{Names: []string{f.SNI}, NotAfter: Expires.AddDate(1, 0, 0)}
		}
		if r.legFails {
			leg.Stage, leg.TLS = judge.Resolved, nil
		}
		rel.Leg[f.Exposure] = leg
	}
	if name := certName(e); name != "" {
		rel.Cert = &judge.CertState{Name: name, Valid: r.certValid, NotAfter: Expires.AddDate(1, 0, 0)}
		if !r.certValid {
			rel.Cert.NotAfter = Expires
		}
	}
	b.f.Relay = &rel
	return b
}

func certName(e judge.Exposure) string {
	if e.Kind != judge.UIPortal || e.Public.Scheme != "https" {
		return ""
	}
	return e.Public.Hostname()
}
