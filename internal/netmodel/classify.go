package netmodel

import (
	"encoding/binary"
	"net/netip"
	"slices"
)

// Note is a fact a class rule adds beside the class.
type Note uint8

const (
	// STUNVariesPort is STUN servers seeing one address on different ports.
	STUNVariesPort Note = iota + 1
	// STUNVariesAddress is STUN servers seeing different addresses.
	STUNVariesAddress
)

// Classify is the class rule; the first rule that matches wins. The Node
// calls it for its summary and the judge calls it again on the full facts,
// so the Controller decides the class.
func (r Rules) Classify(o Observed) (Class4, []Note) {
	mapped := stunMapped(o.STUN)
	if len(mapped) == 0 {
		return Class4Unknown, nil
	}
	stun := mapped[0].Addr()
	var notes []Note
	varies := false
	for _, m := range mapped[1:] {
		if m.Addr() != stun {
			varies = true
		} else if m.Port() != mapped[0].Port() && !slices.Contains(notes, STUNVariesPort) {
			notes = append(notes, STUNVariesPort)
		}
	}
	wan := o.Gateway.WAN
	p := o.Gateway.Protocols
	switch {
	case holds(o.Interfaces, stun):
		return Open, notes
	case egressTunnel(o):
		return ThroughVPN, notes
	case varies:
		return BehindRouter, append(notes, STUNVariesAddress)
	case shared.Contains(wan):
		// The gateway's answer only: STUN can't carry 100.64.0.0/10.
		return CGNAT, notes
	case wan.IsValid() && (!r.Global(wan) || wan != stun):
		return DoubleNAT, notes
	case wan == stun && (p.PCP == Yes || p.NATPMP == Yes || p.UPnP == Yes):
		return Mappable, notes
	}
	return BehindRouter, notes
}

// Public4 is the STUN answer, zero under ThroughVPN, where it is the
// tunnel's exit, and with no answer.
func (r Rules) Public4(o Observed) netip.Addr {
	c, _ := r.Classify(o)
	if c == ThroughVPN || c == Class4Unknown {
		return netip.Addr{}
	}
	return stunMapped(o.STUN)[0].Addr()
}

func (r Rules) Class6(ifaces []Iface) Class6 {
	c := Class6None
	for _, i := range ifaces {
		for _, a := range i.Addrs {
			if !a.Prefix.Addr().Is6() {
				continue
			}
			k := r.Of(a.Prefix.Addr())
			if k == Global {
				return Global6
			}
			if k == ULA || k == LinkLocal {
				c = LocalOnly
			}
		}
	}
	return c
}

// Prefixes6 is the sorted set of Global /64s the interfaces hold.
func (r Rules) Prefixes6(ifaces []Iface) []netip.Prefix {
	var out []netip.Prefix
	for _, i := range ifaces {
		for _, a := range i.Addrs {
			if ad := a.Prefix.Addr(); ad.Is6() && r.Global(ad) {
				out = append(out, Slash64(ad))
			}
		}
	}
	return sortPrefixes(out)
}

func sortPrefixes(ps []netip.Prefix) []netip.Prefix {
	slices.SortFunc(ps, func(a, b netip.Prefix) int { return a.Addr().Compare(b.Addr()) })
	return slices.Compact(ps)
}

func stunMapped(as []STUNAnswer) []netip.AddrPort {
	var out []netip.AddrPort
	for _, a := range as {
		if a.Err == STUNNone && a.Mapped.IsValid() {
			out = append(out, netip.AddrPortFrom(a.Mapped.Addr().Unmap(), a.Mapped.Port()))
		}
	}
	return out
}

func holds(ifaces []Iface, a netip.Addr) bool {
	return NetworkFacts{Interfaces: ifaces}.Holds(a)
}

func egressTunnel(o Observed) bool {
	for _, i := range o.Interfaces {
		if i.Name == o.Egress.Iface && i.Tunnel {
			return true
		}
	}
	return false
}

// Class6Of is one IPv6 STUN answer's class: Global6 when the mapped address
// is the source; NPTv6 when only the address changed and the translation is
// checksum-neutral (RFC 6296) or keeps the low 64 bits; otherwise NAT66 for a
// ULA source and NAT66Upstream for any other.
func (r Rules) Class6Of(a STUN6Answer) Class6 {
	local, mapped := a.Local.Addr(), a.Mapped.Addr()
	switch {
	case mapped == local:
		return Global6
	case a.Mapped.Port() == a.Local.Port() && (checksum(local) == checksum(mapped) || low64(local) == low64(mapped)):
		return NPTv6
	case r.Of(local) == ULA:
		return NAT66
	}
	return NAT66Upstream
}

// Network6 is the class of from's answer. Without one it is the interfaces'
// class, which a translated answer upgrades from LocalOnly.
func (r Rules) Network6(ifaces []Iface, answers []STUN6Answer, from netip.Addr) Class6 {
	var ok []STUN6Answer
	for _, a := range answers {
		if a.Err == STUNNone {
			ok = append(ok, a)
		}
	}
	slices.SortFunc(ok, func(a, b STUN6Answer) int { return a.Local.Addr().Compare(b.Local.Addr()) })
	for _, a := range ok {
		if a.Local.Addr() == from {
			return r.Class6Of(a)
		}
	}
	c := r.Class6(ifaces)
	if c != LocalOnly {
		return c
	}
	for _, a := range ok {
		if k := r.Class6Of(a); k == NPTv6 || k == NAT66 {
			return k
		}
	}
	return c
}

// FlagsKnown is whether a reader told some IPv6 address's Temporary flag.
func FlagsKnown(ifaces []Iface) bool {
	for _, i := range ifaces {
		for _, a := range i.Addrs {
			if a.Prefix.Addr().Is6() && a.Temporary != Unknown {
				return true
			}
		}
	}
	return false
}

// Stable6Set is the sorted Global and ULA addresses that aren't temporary,
// deprecated, CLAT or on a tunnel; nil while flags are Unknown.
func Stable6Set(r Rules, ifaces []Iface) []netip.Addr {
	if !FlagsKnown(ifaces) {
		return nil
	}
	var out []netip.Addr
	for _, i := range ifaces {
		if i.Tunnel {
			continue
		}
		for _, a := range i.Addrs {
			ad := a.Prefix.Addr()
			k := r.Of(ad)
			if ad.Is6() && (k == Global || k == ULA) && a.Temporary != Yes && a.Deprecated != Yes && !a.CLAT {
				out = append(out, ad)
			}
		}
	}
	slices.SortFunc(out, netip.Addr.Compare)
	return slices.Compact(out)
}

// Pick6 keeps prev while it is still a stable address the class allows,
// else picks the lowest stable Global, or under NPTv6 the lowest stable ULA
// when there is no stable Global. Zero while flags are Unknown.
func Pick6(r Rules, ifaces []Iface, prev netip.Addr, c Class6) netip.Addr {
	stable := Stable6Set(r, ifaces)
	global := slices.IndexFunc(stable, r.Global)
	ula := slices.IndexFunc(stable, func(a netip.Addr) bool { return r.Of(a) == ULA })
	switch {
	case slices.Contains(stable, prev) && (r.Global(prev) || c == NPTv6):
		return prev
	case global >= 0:
		return stable[global]
	case c == NPTv6 && ula >= 0:
		return stable[ula]
	}
	return netip.Addr{}
}

// Sources6 is the addresses STUN asks from: the pick while it is stable,
// else the lowest stable Global, else every stable ULA; plus each held
// address in named6. Nil, one unbound Binding, while flags are Unknown.
func Sources6(r Rules, ifaces []Iface, pick netip.Addr, named6 []netip.Addr) []netip.Addr {
	if !FlagsKnown(ifaces) {
		return nil
	}
	stable := Stable6Set(r, ifaces)
	var out []netip.Addr
	global := slices.IndexFunc(stable, r.Global)
	switch {
	case slices.Contains(stable, pick):
		out = append(out, pick)
	case global >= 0:
		out = append(out, stable[global])
	default:
		out = append(out, stable...)
	}
	held := NetworkFacts{Interfaces: ifaces}
	for _, a := range named6 {
		if held.Holds(a) {
			out = append(out, a)
		}
	}
	slices.SortFunc(out, netip.Addr.Compare)
	return slices.Compact(out)
}

func checksum(a netip.Addr) uint16 {
	b := a.As16()
	var sum uint32
	for i := range 8 {
		sum += uint32(binary.BigEndian.Uint16(b[2*i:]))
	}
	for sum > 0xffff {
		sum = sum&0xffff + sum>>16
	}
	return uint16(sum)
}

func low64(a netip.Addr) [8]byte {
	b := a.As16()
	return [8]byte(b[8:])
}
