package judgetest

import (
	"time"

	"github.com/jatassi/slipstream/internal/netmodel"
	"github.com/jatassi/slipstream/internal/reachability/judge"
)

var presets = []func() *B{
	Open, Mappable, SingleMachine, CGNAT, DoubleNAT, VPN, OwnProxy, PairedProxy, IPv6, OpenUI,
	RelayedPlex, RelayedUI, GamePort, VoicePort,
}

// relays are the Relay Node's variants the relay op picks from.
var relays = []func() *R{
	Relay,
	func() *R { return Relay().Away() },
	func() *R { return Relay().Mismatched() },
	func() *R { return Relay().NoIPv6() },
	func() *R { return Relay().NoIPv4() },
	func() *R { return Relay().FlagOff() },
	func() *R { return Relay().Unbound(netmodel.IPv4) },
	func() *R { return Relay().Unbound(netmodel.IPv6) },
	func() *R { return Relay().NoSession(Atlas) },
	func() *R { return Relay().LegFails() },
	func() *R { return Relay().Cert(false) },
}

// tested is a tester's connection over fam, a named port's when the
// Exposure is one.
func (b *B) tested(fam netmodel.Family, x byte) *B {
	if b.f.Exposure.Port != nil {
		return b.TestedPort(fam, x%2 == 0)
	}
	return b.Tested(fam, outcomes[int(x)%len(outcomes)])
}

var classes = []netmodel.Class4{netmodel.Class4Unknown, netmodel.Open, netmodel.ThroughVPN, netmodel.CGNAT, netmodel.DoubleNAT, netmodel.Mappable, netmodel.BehindRouter}

var class6s = []netmodel.Class6{
	netmodel.Class6Unknown, netmodel.Class6None, netmodel.LocalOnly, netmodel.Global6, netmodel.NPTv6, netmodel.NAT66, netmodel.NAT66Upstream,
}

// stun6s are IPv6 STUN answers of each class: Global6, NPTv6, NAT66 and
// NAT66Upstream.
var stun6s = []struct {
	local, mapped string
	port          uint16
}{
	{"2001:db8:1::20", "2001:db8:1::20", 50000}, {"fd00:1::20", "2001:db8:5::20", 50000},
	{"fd00:1::20", "2001:db8:5::1", 61000}, {"2001:db8:1::20", "2001:db8:77::9", 50000},
}

var outcomes = []Outcome{Passed, Closed, Expired, WrongName, SignInPage, Something, NoResponse}

// ops each change one fact by an argument byte.
var ops = []func(b *B, x byte) *B{
	func(b *B, x byte) *B { return b.Class(classes[int(x)%len(classes)]) },
	func(b *B, x byte) *B { return b.Firewall(netmodel.Policy(x % 3)) },
	func(b *B, x byte) *B { return b.FirewallFor(netmodel.IPv6, netmodel.Policy(x%3)) },
	func(b *B, x byte) *B { return b.ServerListens(netmodel.Tri(x%3), netmodel.Tri(x/3%3)) },
	func(b *B, _ byte) *B { return b.Loopback() },
	func(b *B, _ byte) *B { return b.Docker() },
	func(b *B, _ byte) *B { return b.FirewalldPartial() },
	func(b *B, x byte) *B { return b.STUNVaries(x%2 == 0) },
	func(b *B, _ byte) *B { return b.Caddy() },
	func(b *B, x byte) *B { return b.Mapped(time.Duration(x%2) * time.Hour) },
	func(b *B, x byte) *B { return b.Refused(netmodel.MapRefusal(1 + x%3)) },
	func(b *B, x byte) *B {
		if b.f.Server == nil {
			return b
		}
		return b.PlexMapping([]string{"mapped", "unknown", "failed"}[x%3], x&4 != 0)
	},
	func(b *B, _ byte) *B { return b.Previous4("203.0.113.7") },
	func(b *B, _ byte) *B { return b.Previous6("2001:db8:1::/64") },
	func(b *B, _ byte) *B { return b.Pin("2001:db8:2::20") },
	func(b *B, _ byte) *B { return b.Churn() },
	func(b *B, _ byte) *B { return b.V6("2001:db8:1::20/64") },
	func(b *B, x byte) *B {
		return b.Resolves([][]string{
			{"203.0.113.9"}, {"203.0.113.7"}, {"198.51.100.8"}, {"192.168.1.20"}, {"2001:db8:1::20"},
			{"203.0.113.9", "2001:db8:1::20"}, {"203.0.113.9", "fd72::20"}, {"203.0.113.9", "198.51.100.99"},
			{"198.51.100.8", "2001:db8:1::20"}, {"203.0.113.50"}, {"192.0.2.44"},
			{"198.51.100.8", "2001:db8:8::8"}, {"2001:db8:8::8"}, {"198.51.100.8", "203.0.113.50"}, {"104.16.1.1"},
		}[int(x)%15]...)
	},
	func(b *B, x byte) *B { return b.ResolvesAt(Atlas, []string{"192.168.1.20", "203.0.113.9"}[x%2]) },
	func(b *B, x byte) *B {
		return b.DNSError(netmodel.Family([]uint8{4, 6}[x%2]), judge.DNSError(1+x/2%4))
	},
	func(b *B, _ byte) *B { return b.Outside() },
	func(b *B, _ byte) *B { return b.Inside() },
	func(b *B, _ byte) *B { return b.Proxy() },
	func(b *B, _ byte) *B { return b.Away(Seedbox) },
	func(b *B, _ byte) *B { return b.Serves(Seedbox) },
	func(b *B, x byte) *B {
		return b.LinkFrom(Seedbox, []string{"192.0.2.44", "198.51.100.20", "100.101.7.3", "2001:db8:9::44"}[x%4])
	},
	func(b *B, _ byte) *B { return b.Reaching() },
	func(b *B, x byte) *B { return b.tested(netmodel.IPv4, x) },
	func(b *B, x byte) *B { return b.tested(netmodel.IPv6, x) },
	func(b *B, x byte) *B { return b.Echo(Arrival(x % 6)) },
	func(b *B, x byte) *B { return b.ConnectBack(x%2 == 0) },
	func(b *B, x byte) *B { return b.ProxyLeg(x%2 == 0) },
	func(b *B, x byte) *B { return b.Relay(relays[int(x)%len(relays)]()) },
	func(b *B, x byte) *B { return b.TTL(uint32(x) * 60) },
	func(b *B, x byte) *B { return b.Bypass6("2001:db8:1::20", x%2 == 0) },
	func(b *B, x byte) *B {
		if b.f.Server == nil {
			return b
		}
		return b.Published6([]string{"2001:db8:1::20", "2001:db8:9::44"}[x%2])
	},
	func(b *B, x byte) *B {
		if b.f.Server == nil {
			return b
		}
		return b.Allowed([]string{"192.168.1.0/24", "127.0.0.1/32", "10.0.0.0/8"}[x%3])
	},
	func(b *B, _ byte) *B {
		if b.f.Exposure.Relayed || b.f.Exposure.Kind == judge.NamedPort {
			return b
		}
		return b.IPv6Enough()
	},
	func(b *B, x byte) *B { return b.Class6(class6s[int(x)%len(class6s)]) },
	func(b *B, x byte) *B { return b.V6([]string{"fd00:1::20/64", "2001:db8:1::abcd/64"}[x%2]) },
	func(b *B, x byte) *B {
		return b.Flags([]string{"2001:db8:1::20", "2001:db8:1::abcd", "fd00:1::20"}[x%3], netmodel.Tri(x/3%3), netmodel.Tri(x/9%3))
	},
	func(b *B, x byte) *B { s := stun6s[int(x)%len(stun6s)]; return b.STUN6(s.local, s.mapped, s.port) },
	func(b *B, x byte) *B {
		return b.Pinhole([]string{"2001:db8:1::20", "fd00:1::20"}[x%2], []uint16{32400, 443, 8484}[x/2%3])
	},
	func(b *B, x byte) *B {
		return b.PinholeRefused([]string{"2001:db8:1::20", "fd00:1::20"}[x%2], 32400, netmodel.MapRefusal(1+x/2%4))
	},
	func(b *B, _ byte) *B { return b.PCP6() },
	func(b *B, _ byte) *B { return b.Outside6() },
	func(b *B, x byte) *B {
		if b.f.Server == nil {
			return b
		}
		return b.ServerIPv6(netmodel.Tri(x % 3))
	},
	func(b *B, x byte) *B {
		if b.f.Server == nil {
			return b
		}
		return b.PlexPass(netmodel.Tri(x % 3))
	},
	func(b *B, _ byte) *B {
		if b.f.Server == nil {
			return b
		}
		return b.Plex(literal6URL)
	},
	func(b *B, _ byte) *B {
		if b.f.Server == nil {
			return b
		}
		return b.Jellyfin()
	},
}

// Gen builds Facts from fuzz bytes: the first picks a preset, and each
// following pair picks an op and its argument.
func Gen(in []byte) judge.Facts {
	if len(in) == 0 {
		return Open().Facts()
	}
	b := presets[int(in[0])%len(presets)]()
	for i := 1; i+1 < len(in); i += 2 {
		b = ops[int(in[i])%len(ops)](b, in[i+1])
	}
	return b.Facts()
}

// Seeds are inputs for Gen that reach every op from every preset.
func Seeds() [][]byte {
	var out [][]byte
	for p := byte(0); int(p) < len(presets); p++ {
		for o := byte(0); int(o) < len(ops); o++ {
			out = append(out, []byte{p, o, o * 7, o + 1, p})
		}
	}
	return out
}
