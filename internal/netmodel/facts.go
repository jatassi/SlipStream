package netmodel

import (
	"net/netip"
	"slices"
	"time"

	"github.com/jatassi/slipstream/internal/role"
)

// Tri is a fact a reader may not know. Its zero value is Unknown, so a field
// no reader filled never reads as Yes.
type Tri uint8

const (
	Unknown Tri = iota
	Yes
	No
)

// Policy is a firewall's answer for one port and family. Zero is Unknown.
type Policy uint8

const (
	PolicyUnknown Policy = iota
	Allows
	Blocks
)

type Family uint8

const (
	IPv4 Family = 4
	IPv6 Family = 6
)

func (f Family) String() string {
	if f == IPv6 {
		return "IPv6"
	}
	return "IPv4"
}

// Class4 is the IPv4 class, in the class rule's order. Zero is Unknown.
type Class4 uint8

const (
	Class4Unknown Class4 = iota
	Open
	ThroughVPN
	CGNAT
	DoubleNAT
	Mappable
	BehindRouter
)

// Class6 is the IPv6 class, computed on the Node. Zero is Unknown: a Node
// that predates S60 (IPv6 direct reach) sends none.
type Class6 uint8

const (
	Class6Unknown Class6 = iota
	Class6None
	LocalOnly
	Global6
	// NPTv6 is a translator swapping the prefix: players reach the external
	// form.
	NPTv6
	// NAT66 is the home router translating a ULA source.
	NAT66
	// NAT66Upstream is something past the home translating a Global source.
	NAT66Upstream
)

// Public is whether players can reach the Node's IPv6 addresses.
func (c Class6) Public() bool { return c == Global6 || c == NPTv6 }

// CanTest is whether the Node can connect out over IPv6.
func (c Class6) CanTest() bool {
	switch c {
	case Global6, NPTv6, NAT66, NAT66Upstream:
		return true
	case Class6Unknown, Class6None, LocalOnly:
	}
	return false
}

type Iface struct {
	Name  string
	Index int
	// Tunnel is Linux's pointtopoint flag or netlink kind, Windows' IfType
	// 53, or a macOS utun.
	Tunnel bool
	Addrs  []IfaceAddr
}

type IfaceAddr struct {
	Prefix netip.Prefix
	Class  AddrClass
	// Temporary and Deprecated are set by the per-OS readers; tentative and
	// DAD-failed addresses read Deprecated.
	Temporary, Deprecated Tri
	// CLAT is macOS's IN6_IFF_CLAT46: never picked.
	CLAT bool
}

// Egress is the interface the STUN socket left by.
type Egress struct {
	Iface string // empty when no STUN server was asked
	Local netip.Addr
}

type Protocols struct{ PCP, NATPMP, UPnP Tri }

type Protocols6 struct{ PCP, IGD2 Tri }

// Forward is a port forward the gateway lists over UPnP IGD.
type Forward struct {
	External uint16
	Client   netip.Addr
	Internal uint16
	// Description is the entry's own name. It stays on the Node, where
	// the mapper knows its own entries by it, and isn't on the wire.
	Description string
}

type Gateway struct {
	Addr      netip.Addr // the egress interface's gateway, zero when none
	Protocols Protocols
	WAN       netip.Addr // zero when hidden, empty, or PCP-only with mapping off
	Forwards  []Forward  // deduped across WANIP and WANPPP
	// Addr6 is the IPv6 default router. Its zone stays on the Node.
	Addr6      netip.Addr
	Protocols6 Protocols6
}

type STUNError uint8

const (
	STUNNone STUNError = iota
	STUNTimeout
	STUNRefused
	STUNNoAnswer
)

type STUNAnswer struct {
	Server string // host:port as configured, never resolved
	Mapped netip.AddrPort
	Err    STUNError
}

// STUN6Answer is one IPv6 Binding, a type of its own so the IPv4 class
// rule can't take it.
type STUN6Answer struct {
	Server string
	Local  netip.AddrPort // the source the Binding left from
	Mapped netip.AddrPort
	Err    STUNError
}

// Program is the owner of a listening socket. An empty Name is an owner
// the reader couldn't see.
type Program struct {
	Name string
	// SlipStream is set by the Node on its own sockets.
	SlipStream bool
}

type Listener struct {
	Port     uint16
	Program  Program
	V4, V6   Tri  // listening on the family beyond loopback
	Loopback bool // bound to loopback addresses only
	// Docker is a port docker-proxy owns: the firewall can't say whether
	// it is allowed.
	Docker bool
}

// Family is whether the listener takes the family beyond loopback.
func (l Listener) Family(f Family) Tri {
	if f == IPv6 {
		return l.V6
	}
	return l.V4
}

type Tool uint8

const (
	ToolUnknown Tool = iota
	WindowsDefender
	SocketFilter
	Firewalld
	UFW
)

type Rule struct {
	Tool   Tool
	Port   uint16
	Family Family
	Policy Policy
	// Partial is firewalld allowing the port while other rules are unread.
	Partial bool
	Because string // the reader's raw reason, under Details
}

type MapProtocol uint8

const (
	MapPCP MapProtocol = iota + 1
	MapNATPMP
	MapUPnP
	MapIGD2Pinhole
)

type MapRefusal uint8

const (
	RefusedNone MapRefusal = iota
	NotAuthorized
	OtherPort
	NoAnswer
	AddressMismatch
)

type Mapping struct {
	Family   Family
	Addr     netip.Addr // a pinhole's address, zero for IPv4
	Protocol MapProtocol
	External uint16
	Internal uint16
	// ExternalAddr is what a PCP grant assigned, zero otherwise.
	ExternalAddr netip.Addr
	Lifetime     time.Duration // 0 is a permanent lease
	Expires      time.Time
	Refused      MapRefusal
	// Retry is set while SlipStream asks again after NO_RESOURCES or
	// NETWORK_FAILURE.
	Retry time.Time
}

func (m Mapping) Live() bool { return m.Refused == RefusedNone && m.Retry.IsZero() }

// NetworkFacts is one Node's facts as the Controller stores and judges them.
type NetworkFacts struct {
	Node       role.NodeID
	At         time.Time
	Watched    bool // false: the Node read local facts only, with no STUN and no gateway
	Interfaces []Iface
	Egress     Egress
	Gateway    Gateway
	STUN       []STUNAnswer
	// Previous4 and Previous6 are set on the Controller by Carry from the
	// stored row, never by a Node.
	Previous4 netip.Addr
	Previous6 []netip.Prefix
	Listeners []Listener
	Firewall  []Rule
	Mappings  []Mapping // SlipStream's own, granted or refused
	Egress6   Egress
	STUN6     []STUN6Answer
	Class6    Class6
	// Pick6 is the Node's sticky stable pick, zero while flags are Unknown.
	Pick6 netip.Addr
}

// Flags is the interface address a is, with its flags.
func (f NetworkFacts) Flags(a netip.Addr) (IfaceAddr, bool) {
	for _, i := range f.Interfaces {
		for _, ia := range i.Addrs {
			if ia.Prefix.Addr() == a {
				return ia, true
			}
		}
	}
	return IfaceAddr{}, false
}

// External6 is the mapped address of a's STUN6 answer.
func (f NetworkFacts) External6(a netip.Addr) (netip.Addr, bool) {
	for _, s := range f.STUN6 {
		if s.Err == STUNNone && s.Local.Addr() == a {
			return s.Mapped.Addr(), true
		}
	}
	return netip.Addr{}, false
}

// Internal6 is the source whose STUN6 answer mapped to ext.
func (f NetworkFacts) Internal6(ext netip.Addr) (netip.Addr, bool) {
	for _, s := range f.STUN6 {
		if s.Err == STUNNone && s.Mapped.Addr() == ext {
			return s.Local.Addr(), true
		}
	}
	return netip.Addr{}, false
}

// Stable6 is pin while the Node holds it, else Pick6, in its external form
// under NPTv6: zero when that address has no answer.
func (f NetworkFacts) Stable6(pin netip.Addr) netip.Addr {
	a := f.Pick6
	if f.Holds(pin) {
		a = pin
	}
	if f.Class6 == NPTv6 {
		ext, _ := f.External6(a)
		return ext
	}
	return a
}

// Checked6 is whether some STUN6 answer came back.
func (f NetworkFacts) Checked6() bool {
	return slices.ContainsFunc(f.STUN6, func(s STUN6Answer) bool { return s.Err == STUNNone })
}

// Listener is the socket on port, and whether one was read.
func (f NetworkFacts) Listener(port uint16) (Listener, bool) {
	for _, l := range f.Listeners {
		if l.Port == port {
			return l, true
		}
	}
	return Listener{Port: port}, false
}

// Rule is the firewall's answer for port and family; the zero Rule is
// Unknown.
func (f NetworkFacts) Rule(port uint16, fam Family) Rule {
	for _, r := range f.Firewall {
		if r.Port == port && r.Family == fam {
			return r
		}
	}
	return Rule{Port: port, Family: fam}
}

// Holds is whether an interface of the Node holds a.
func (f NetworkFacts) Holds(a netip.Addr) bool {
	_, ok := f.Flags(a)
	return ok
}

// OnLink is whether a lies in one of the Node's interface prefixes.
func (f NetworkFacts) OnLink(a netip.Addr) bool {
	for _, i := range f.Interfaces {
		for _, ia := range i.Addrs {
			if ia.Prefix.Contains(a) {
				return true
			}
		}
	}
	return false
}

// Observed is what Classify reads: the subset a summary also carries.
type Observed struct {
	Interfaces []Iface
	Egress     Egress
	Gateway    Gateway
	STUN       []STUNAnswer
}

func (f NetworkFacts) Observed() Observed {
	return Observed{Interfaces: f.Interfaces, Egress: f.Egress, Gateway: f.Gateway, STUN: f.STUN}
}
