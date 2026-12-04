package netmodel_test

import (
	"net/netip"
	"slices"
	"strings"
	"testing"

	"github.com/jatassi/slipstream/internal/netmodel"
)

var ip = netip.MustParseAddr

func pfx(s string) netip.Prefix { return netip.MustParsePrefix(s) }

func TestAddrClass(t *testing.T) {
	for _, c := range []struct {
		addr    string
		off, on netmodel.AddrClass
	}{
		{"8.8.8.8", netmodel.Global, netmodel.Global},
		{"2606:4700::1111", netmodel.Global, netmodel.Global},
		{"192.168.1.20", netmodel.Private, netmodel.Private},
		{"10.0.0.1", netmodel.Private, netmodel.Private},
		{"100.64.12.7", netmodel.Shared, netmodel.Shared},
		{"fd72::20", netmodel.ULA, netmodel.ULA},
		{"fe80::1", netmodel.LinkLocal, netmodel.LinkLocal},
		{"169.254.1.1", netmodel.LinkLocal, netmodel.LinkLocal},
		{"127.0.0.3", netmodel.Loopback, netmodel.Loopback},
		{"::1", netmodel.Loopback, netmodel.Loopback},
		{"2002:c000:204::1", netmodel.SixToFour, netmodel.SixToFour},
		{"2001:0:4136:e378::1", netmodel.Teredo, netmodel.Teredo},
		{"64:ff9b::808:808", netmodel.NAT64, netmodel.NAT64},
		{"64:ff9b:1::1", netmodel.NAT64, netmodel.NAT64},
		{"::ffff:8.8.8.8", netmodel.Mapped, netmodel.Mapped},
		{"203.0.113.9", netmodel.Documentation, netmodel.Global},
		{"198.51.100.8", netmodel.Documentation, netmodel.Global},
		{"192.0.2.44", netmodel.Documentation, netmodel.Global},
		{"2001:db8:1::20", netmodel.Documentation, netmodel.Global},
		{"0.0.0.0", netmodel.Other, netmodel.Other},
		{"224.0.0.1", netmodel.Other, netmodel.Other},
		{"ff02::1", netmodel.Other, netmodel.Other},
	} {
		a := ip(c.addr)
		if got := (netmodel.Rules{}).Of(a); got != c.off {
			t.Errorf("Of(%s) = %d; want %d", c.addr, got, c.off)
		}
		if got := (netmodel.Rules{DocumentationGlobal: true}).Of(a); got != c.on {
			t.Errorf("Of(%s) under DocumentationGlobal = %d; want %d", c.addr, got, c.on)
		}
	}
	if (netmodel.Rules{}).Of(netip.Addr{}) != netmodel.Other {
		t.Error("the zero address isn't Other")
	}
}

func iface(name string, tunnel bool, addrs ...string) netmodel.Iface {
	i := netmodel.Iface{Name: name, Tunnel: tunnel}
	for _, a := range addrs {
		i.Addrs = append(i.Addrs, netmodel.IfaceAddr{Prefix: pfx(a)})
	}
	return i
}

func stun(addrs ...string) []netmodel.STUNAnswer {
	var out []netmodel.STUNAnswer
	for _, a := range addrs {
		out = append(out, netmodel.STUNAnswer{Server: "stun.fake.localhost:3478", Mapped: netip.MustParseAddrPort(a)})
	}
	return out
}

func TestClassify(t *testing.T) {
	lan := []netmodel.Iface{iface("eth0", false, "192.168.1.20/24"), iface("wg0", true, "10.8.0.2/24")}
	egress := netmodel.Egress{Iface: "eth0", Local: ip("192.168.1.20")}
	upnp := netmodel.Protocols{UPnP: netmodel.Yes}
	gw := func(wan string, p netmodel.Protocols) netmodel.Gateway {
		g := netmodel.Gateway{Addr: ip("192.168.1.1"), Protocols: p}
		if wan != "" {
			g.WAN = ip(wan)
		}
		return g
	}
	for _, c := range []struct {
		name    string
		o       netmodel.Observed
		want    netmodel.Class4
		notes   []netmodel.Note
		public4 string
	}{
		{"an interface holds the STUN answer", netmodel.Observed{
			Interfaces: []netmodel.Iface{iface("eth0", false, "203.0.113.9/24")}, Egress: netmodel.Egress{Iface: "eth0"},
			STUN: stun("203.0.113.9:40000")}, netmodel.Open, nil, "203.0.113.9"},
		{"the egress is a tunnel, before CGNAT is tried", netmodel.Observed{
			Interfaces: lan, Egress: netmodel.Egress{Iface: "wg0"}, Gateway: gw("100.64.12.7", upnp),
			STUN: stun("198.51.100.77:40000")}, netmodel.ThroughVPN, nil, ""},
		{"a tunnel that doesn't carry the egress", netmodel.Observed{
			Interfaces: lan, Egress: egress, Gateway: gw("203.0.113.9", upnp),
			STUN: stun("203.0.113.9:40000")}, netmodel.Mappable, nil, "203.0.113.9"},
		{"a gateway WAN in 100.64.0.0/10", netmodel.Observed{
			Interfaces: lan, Egress: egress, Gateway: gw("100.64.12.7", upnp),
			STUN: stun("203.0.113.50:40000")}, netmodel.CGNAT, nil, "203.0.113.50"},
		{"a private gateway WAN", netmodel.Observed{
			Interfaces: lan, Egress: egress, Gateway: gw("192.168.0.5", upnp),
			STUN: stun("203.0.113.9:40000")}, netmodel.DoubleNAT, nil, "203.0.113.9"},
		{"a public gateway WAN that differs from STUN", netmodel.Observed{
			Interfaces: lan, Egress: egress, Gateway: gw("203.0.113.70", netmodel.Protocols{}),
			STUN: stun("203.0.113.9:40000")}, netmodel.DoubleNAT, nil, "203.0.113.9"},
		{"WAN equals STUN and NAT-PMP answered", netmodel.Observed{
			Interfaces: lan, Egress: egress, Gateway: gw("203.0.113.9", netmodel.Protocols{NATPMP: netmodel.Yes}),
			STUN: stun("203.0.113.9:40000")}, netmodel.Mappable, nil, "203.0.113.9"},
		{"WAN equals STUN and no protocol answered", netmodel.Observed{
			Interfaces: lan, Egress: egress, Gateway: gw("203.0.113.9", netmodel.Protocols{UPnP: netmodel.No}),
			STUN: stun("203.0.113.9:40000")}, netmodel.BehindRouter, nil, "203.0.113.9"},
		{"the gateway hid its WAN", netmodel.Observed{
			Interfaces: lan, Egress: egress, Gateway: gw("", upnp),
			STUN: stun("203.0.113.9:40000")}, netmodel.BehindRouter, nil, "203.0.113.9"},
		{"no gateway", netmodel.Observed{
			Interfaces: lan, Egress: egress, STUN: stun("203.0.113.9:40000")}, netmodel.BehindRouter, nil, "203.0.113.9"},
		{"STUN answers differ by port", netmodel.Observed{
			Interfaces: lan, Egress: egress, Gateway: gw("203.0.113.9", upnp),
			STUN: stun("203.0.113.9:40000", "203.0.113.9:40001")}, netmodel.Mappable, []netmodel.Note{netmodel.STUNVariesPort}, "203.0.113.9"},
		{"STUN answers differ by address", netmodel.Observed{
			Interfaces: lan, Egress: egress, Gateway: gw("203.0.113.9", upnp),
			STUN: stun("203.0.113.9:40000", "203.0.113.10:40000")}, netmodel.BehindRouter, []netmodel.Note{netmodel.STUNVariesAddress}, "203.0.113.9"},
		{"no STUN answer", netmodel.Observed{
			Interfaces: lan, Egress: egress, Gateway: gw("203.0.113.9", upnp),
			STUN: []netmodel.STUNAnswer{{Server: "stun.fake.localhost:3478", Err: netmodel.STUNTimeout}}}, netmodel.Class4Unknown, nil, ""},
	} {
		r := netmodel.Rules{DocumentationGlobal: true}
		got, notes := r.Classify(c.o)
		if got != c.want || !slices.Equal(notes, c.notes) {
			t.Errorf("%s: Classify = %d %v; want %d %v", c.name, got, notes, c.want, c.notes)
		}
		var want4 netip.Addr
		if c.public4 != "" {
			want4 = ip(c.public4)
		}
		if got := r.Public4(c.o); got != want4 {
			t.Errorf("%s: Public4 = %v; want %v", c.name, got, want4)
		}
	}
}

func TestClass6(t *testing.T) {
	r := netmodel.Rules{DocumentationGlobal: true}
	for _, c := range []struct {
		addrs    []string
		want     netmodel.Class6
		prefixes []netip.Prefix
	}{
		{[]string{"192.168.1.20/24"}, netmodel.Class6None, nil},
		{[]string{"fe80::1/64", "fd72::20/64"}, netmodel.LocalOnly, nil},
		{[]string{"fe80::1/64", "2001:db8:1::20/64", "2001:db8:1::abcd/64", "2001:db8:2::1/64"}, netmodel.Global6,
			[]netip.Prefix{pfx("2001:db8:1::/64"), pfx("2001:db8:2::/64")}},
	} {
		ifs := []netmodel.Iface{iface("eth0", false, c.addrs...)}
		if got := r.Class6(ifs); got != c.want {
			t.Errorf("Class6(%v) = %d; want %d", c.addrs, got, c.want)
		}
		if got := r.Prefixes6(ifs); !slices.Equal(got, c.prefixes) {
			t.Errorf("Prefixes6(%v) = %v; want %v", c.addrs, got, c.prefixes)
		}
	}
}

func TestCarry(t *testing.T) {
	r := netmodel.Rules{DocumentationGlobal: true}
	facts := func(public4 string, v6 ...string) netmodel.NetworkFacts {
		f := netmodel.NetworkFacts{
			Interfaces: []netmodel.Iface{iface("eth0", false, append([]string{"192.168.1.20/24"}, v6...)...)},
			Egress:     netmodel.Egress{Iface: "eth0"},
		}
		if public4 != "" {
			f.STUN = stun(public4 + ":40000")
		}
		return f
	}
	p1, p2 := pfx("2001:db8:1::/64"), pfx("2001:db8:2::/64")
	for _, c := range []struct {
		name   string
		stored netmodel.Stored
		fresh  netmodel.NetworkFacts
		want   netmodel.Stored
	}{
		{"a first read", netmodel.Stored{}, facts("203.0.113.9", "2001:db8:1::20/64"),
			netmodel.Stored{Public4: ip("203.0.113.9"), Prefixes6: []netip.Prefix{p1}}},
		{"no change keeps the previous addresses",
			netmodel.Stored{Public4: ip("203.0.113.9"), Previous4: ip("203.0.113.7"), Prefixes6: []netip.Prefix{p1}, Previous6: []netip.Prefix{p2}},
			facts("203.0.113.9", "2001:db8:1::abcd/64"),
			netmodel.Stored{Public4: ip("203.0.113.9"), Previous4: ip("203.0.113.7"), Prefixes6: []netip.Prefix{p1}, Previous6: []netip.Prefix{p2}}},
		{"a new Public4 and a new /64",
			netmodel.Stored{Public4: ip("203.0.113.9"), Prefixes6: []netip.Prefix{p1}},
			facts("203.0.113.10", "2001:db8:2::20/64"),
			netmodel.Stored{Public4: ip("203.0.113.10"), Previous4: ip("203.0.113.9"), Prefixes6: []netip.Prefix{p2}, Previous6: []netip.Prefix{p1}}},
		{"an unknown Public4 keeps the last known one",
			netmodel.Stored{Public4: ip("203.0.113.9"), Previous4: ip("203.0.113.7")},
			facts(""),
			netmodel.Stored{Public4: ip("203.0.113.9"), Previous4: ip("203.0.113.7")}},
		{"a /64 added keeps nothing previous",
			netmodel.Stored{Public4: ip("203.0.113.9"), Prefixes6: []netip.Prefix{p1}},
			facts("203.0.113.9", "2001:db8:1::20/64", "2001:db8:2::20/64"),
			netmodel.Stored{Public4: ip("203.0.113.9"), Prefixes6: []netip.Prefix{p1, p2}}},
	} {
		got, row := r.Carry(c.stored, c.fresh)
		if row.Public4 != c.want.Public4 || row.Previous4 != c.want.Previous4 ||
			!slices.Equal(row.Prefixes6, c.want.Prefixes6) || !slices.Equal(row.Previous6, c.want.Previous6) {
			t.Errorf("%s: row = %+v; want %+v", c.name, row, c.want)
		}
		if got.Previous4 != row.Previous4 || !slices.Equal(got.Previous6, row.Previous6) {
			t.Errorf("%s: facts carry %v %v; the row has %v %v", c.name, got.Previous4, got.Previous6, row.Previous4, row.Previous6)
		}
	}
}

// flagged builds an interface from "prefix flag..." entries: stable,
// temporary, deprecated or clat. A bare prefix has Unknown flags.
func flagged(name string, tunnel bool, addrs ...string) netmodel.Iface {
	i := netmodel.Iface{Name: name, Tunnel: tunnel}
	for _, a := range addrs {
		f := strings.Fields(a)
		ia := netmodel.IfaceAddr{Prefix: pfx(f[0])}
		for _, flag := range f[1:] {
			switch flag {
			case "stable":
				ia.Temporary, ia.Deprecated = netmodel.No, netmodel.No
			case "temporary":
				ia.Temporary, ia.Deprecated = netmodel.Yes, netmodel.No
			case "deprecated":
				ia.Temporary, ia.Deprecated = netmodel.No, netmodel.Yes
			case "clat":
				ia.Temporary, ia.Deprecated, ia.CLAT = netmodel.No, netmodel.No, true
			}
		}
		i.Addrs = append(i.Addrs, ia)
	}
	return i
}

func stun6(local, mapped string) netmodel.STUN6Answer {
	return netmodel.STUN6Answer{Server: "stun.fake.localhost:3478", Local: netip.MustParseAddrPort(local), Mapped: netip.MustParseAddrPort(mapped)}
}

func TestEachSTUNAnswerHasItsClass(t *testing.T) {
	r := netmodel.Rules{DocumentationGlobal: true}
	for _, c := range []struct {
		name          string
		local, mapped string
		want          netmodel.Class6
	}{
		{"mapped is the source", "[2001:db8:1::20]:50000", "[2001:db8:1::20]:50000", netmodel.Global6},
		{"mapped is the source on another port", "[2001:db8:1::20]:50000", "[2001:db8:1::20]:61000", netmodel.Global6},
		// fd00::20 sums to 0xfd20; 2001:db8:5::cf42:20 sums to 0x2dde+0xcf42 = 0xfd20.
		{"checksum-neutral, low 64 bits differ", "[fd00::20]:50000", "[2001:db8:5::cf42:20]:50000", netmodel.NPTv6},
		{"only the prefix swapped", "[fd00:1::20]:50000", "[2001:db8:5::20]:50000", netmodel.NPTv6},
		{"a Global prefix swapped", "[2001:db8:1::20]:50000", "[2001:db8:77::20]:50000", netmodel.NPTv6},
		{"a ULA source's port changed", "[fd00:1::20]:50000", "[2001:db8:5::20]:61000", netmodel.NAT66},
		{"a ULA source's address changed", "[fd00:1::20]:50000", "[2001:db8:5::1]:50000", netmodel.NAT66},
		{"a Global source's address changed", "[2001:db8:1::20]:50000", "[2001:db8:77::9]:50000", netmodel.NAT66Upstream},
		{"a Global source's port changed", "[2001:db8:1::20]:50000", "[2001:db8:77::20]:61000", netmodel.NAT66Upstream},
	} {
		if got := r.Class6Of(stun6(c.local, c.mapped)); got != c.want {
			t.Errorf("%s: Class6Of = %d; want %d", c.name, got, c.want)
		}
	}

	ula := []netmodel.Iface{flagged("eth0", false, "fe80::1/64", "fd00:1::20/64 stable", "fd00:1::77/64 temporary")}
	global := []netmodel.Iface{flagged("eth0", false, "2001:db8:1::20/64 stable", "fd00:1::20/64 stable")}
	nptv6 := stun6("[fd00:1::20]:50000", "[2001:db8:5::20]:50000")
	nat66 := stun6("[fd00:1::20]:50000", "[2001:db8:5::1]:61000")
	upstream := stun6("[2001:db8:1::20]:50000", "[2001:db8:77::9]:50000")
	failed := netmodel.STUN6Answer{Server: "stun.fake.localhost:3478", Local: netip.MustParseAddrPort("[2001:db8:1::20]:50000"), Err: netmodel.STUNTimeout}
	for _, c := range []struct {
		name    string
		ifaces  []netmodel.Iface
		answers []netmodel.STUN6Answer
		from    string
		want    netmodel.Class6
	}{
		{"no answer keeps the interfaces' class", ula, nil, "", netmodel.LocalOnly},
		{"a translated answer upgrades LocalOnly", ula, []netmodel.STUN6Answer{nptv6}, "", netmodel.NPTv6},
		{"NAT66 upgrades LocalOnly", ula, []netmodel.STUN6Answer{nat66}, "", netmodel.NAT66},
		{"from's answer decides", global, []netmodel.STUN6Answer{nptv6, upstream}, "2001:db8:1::20", netmodel.NAT66Upstream},
		{"a translated answer leaves Global6 as it is", global, []netmodel.STUN6Answer{nptv6}, "", netmodel.Global6},
		{"from's failed answer leaves the interfaces' class", global, []netmodel.STUN6Answer{failed}, "2001:db8:1::20", netmodel.Global6},
	} {
		var from netip.Addr
		if c.from != "" {
			from = ip(c.from)
		}
		if got := r.Network6(c.ifaces, c.answers, from); got != c.want {
			t.Errorf("%s: Network6 = %d; want %d", c.name, got, c.want)
		}
	}
}

func TestThePickIsStickyAndStable(t *testing.T) {
	r := netmodel.Rules{DocumentationGlobal: true}
	addrs := func(as ...string) []netip.Addr {
		var out []netip.Addr
		for _, a := range as {
			out = append(out, ip(a))
		}
		return out
	}
	for _, c := range []struct {
		name    string
		ifaces  []netmodel.Iface
		prev    string
		class   netmodel.Class6
		named6  []string
		pick    string
		sources []netip.Addr
	}{
		{"no prev picks the lowest stable Global",
			[]netmodel.Iface{flagged("eth0", false, "2001:db8:2::20/64 stable", "2001:db8:1::abcd/64 temporary", "2001:db8:1::20/64 stable")},
			"", netmodel.Global6, nil, "2001:db8:1::20", addrs("2001:db8:1::20")},
		{"prev held stays",
			[]netmodel.Iface{flagged("eth0", false, "2001:db8:1::20/64 stable", "2001:db8:2::20/64 stable")},
			"2001:db8:2::20", netmodel.Global6, nil, "2001:db8:2::20", addrs("2001:db8:2::20")},
		{"prev deprecated moves",
			[]netmodel.Iface{flagged("eth0", false, "2001:db8:1::20/64 deprecated", "2001:db8:2::20/64 stable")},
			"2001:db8:1::20", netmodel.Global6, nil, "2001:db8:2::20", addrs("2001:db8:2::20")},
		{"prev gone moves",
			[]netmodel.Iface{flagged("eth0", false, "2001:db8:2::20/64 stable")},
			"2001:db8:1::20", netmodel.Global6, nil, "2001:db8:2::20", addrs("2001:db8:2::20")},
		{"temporary only picks nothing and asks from the named temporary",
			[]netmodel.Iface{flagged("eth0", false, "2001:db8:1::abcd/64 temporary")},
			"", netmodel.Global6, []string{"2001:db8:1::abcd", "2001:db8:9::1"}, "", addrs("2001:db8:1::abcd")},
		{"a tunnel's address is never picked",
			[]netmodel.Iface{flagged("wg0", true, "2001:db8:1::5/64 stable"), flagged("eth0", false, "2001:db8:2::20/64 stable")},
			"", netmodel.Global6, nil, "2001:db8:2::20", addrs("2001:db8:2::20")},
		{"a CLAT address is never picked",
			[]netmodel.Iface{flagged("en0", false, "2001:db8:1::5/64 clat", "2001:db8:2::20/64 stable")},
			"", netmodel.Global6, nil, "2001:db8:2::20", addrs("2001:db8:2::20")},
		{"NPTv6 picks the lowest stable ULA",
			[]netmodel.Iface{flagged("eth0", false, "fd00:1::77/64 temporary", "fd00:1::30/64 stable", "fd00:1::20/64 stable")},
			"", netmodel.NPTv6, nil, "fd00:1::20", addrs("fd00:1::20", "fd00:1::30")},
		{"a ULA is never picked without NPTv6",
			[]netmodel.Iface{flagged("eth0", false, "fd00:1::20/64 stable")},
			"fd00:1::20", netmodel.LocalOnly, nil, "", addrs("fd00:1::20")},
		{"flags Unknown picks nothing and asks unbound",
			[]netmodel.Iface{flagged("eth0", false, "2001:db8:1::20/64")},
			"2001:db8:1::20", netmodel.Global6, []string{"2001:db8:1::20"}, "", nil},
	} {
		var prev, want netip.Addr
		if c.prev != "" {
			prev = ip(c.prev)
		}
		if c.pick != "" {
			want = ip(c.pick)
		}
		if got := netmodel.Pick6(r, c.ifaces, prev, c.class); got != want {
			t.Errorf("%s: Pick6 = %v; want %v", c.name, got, want)
		}
		if got := netmodel.Sources6(r, c.ifaces, prev, addrs(c.named6...)); !slices.Equal(got, c.sources) {
			t.Errorf("%s: Sources6 = %v; want %v", c.name, got, c.sources)
		}
	}
}

func TestTheRevisionFollowsStableAddresses(t *testing.T) {
	r := netmodel.Rules{DocumentationGlobal: true}
	facts := func(public4 string, class6 netmodel.Class6, addrs ...string) netmodel.NetworkFacts {
		return netmodel.NetworkFacts{
			Watched:    true,
			Interfaces: []netmodel.Iface{flagged("eth0", false, addrs...)},
			Egress:     netmodel.Egress{Iface: "eth0"},
			STUN:       stun(public4 + ":40000"),
			Class6:     class6,
		}
	}
	unknown := r.Summary(facts("203.0.113.9", netmodel.Global6, "192.168.1.20/24", "2001:db8:1::20/64"))
	known := r.Summary(facts("203.0.113.9", netmodel.Global6, "192.168.1.20/24", "2001:db8:1::20/64 stable", "2001:db8:1::abcd/64 temporary"))
	for _, c := range []struct {
		name string
		base netmodel.Summary
		f    netmodel.NetworkFacts
		same bool
	}{
		{"Unknown flags: a rotated address inside the /64", unknown, facts("203.0.113.9", netmodel.Global6, "192.168.1.21/24", "2001:db8:1::99/64"), true},
		{"Unknown flags: a new Public4", unknown, facts("203.0.113.10", netmodel.Global6, "192.168.1.20/24", "2001:db8:1::20/64"), false},
		{"Unknown flags: a new /64", unknown, facts("203.0.113.9", netmodel.Global6, "192.168.1.20/24", "2001:db8:2::20/64"), false},
		{"Unknown flags: a new class", unknown, facts("203.0.113.9", netmodel.Global6, "203.0.113.9/24", "2001:db8:1::20/64"), false},
		{"Unknown flags: a new class6", unknown, facts("203.0.113.9", netmodel.NPTv6, "192.168.1.20/24", "2001:db8:1::20/64"), false},
		{"a temporary address swapped", known, facts("203.0.113.9", netmodel.Global6, "192.168.1.20/24", "2001:db8:1::20/64 stable", "2001:db8:1::beef/64 temporary"), true},
		{"a new stable address in a held /64", known, facts("203.0.113.9", netmodel.Global6, "192.168.1.20/24", "2001:db8:1::20/64 stable", "2001:db8:1::30/64 stable", "2001:db8:1::abcd/64 temporary"), false},
		{"a new stable address in a new /64", known, facts("203.0.113.9", netmodel.Global6, "192.168.1.20/24", "2001:db8:1::20/64 stable", "2001:db8:2::20/64 stable", "2001:db8:1::abcd/64 temporary"), false},
		{"the stable address deprecated", known, facts("203.0.113.9", netmodel.Global6, "192.168.1.20/24", "2001:db8:1::20/64 deprecated", "2001:db8:1::abcd/64 temporary"), false},
		{"a new class6", known, facts("203.0.113.9", netmodel.NAT66Upstream, "192.168.1.20/24", "2001:db8:1::20/64 stable", "2001:db8:1::abcd/64 temporary"), false},
	} {
		if got := r.Summary(c.f).Revision == c.base.Revision; got != c.same {
			t.Errorf("%s: same revision = %v; want %v", c.name, got, c.same)
		}
	}
}
