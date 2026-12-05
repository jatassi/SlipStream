package link

import "net/netip"

type Family uint8

const (
	FamilyAuto Family = iota
	FamilyIPv6
	FamilyIPv4
)

// Dialing is how this Node dials, from its Network intent. A live session
// never changes family.
type Dialing struct {
	Family Family
	// Source6 is the Stable IPv6 address IPv6 dials leave from. Zero
	// leaves from Pick.
	Source6 netip.Addr
	// Pick is the Node's pick, read at each dial. Nil or zero dials IPv6
	// unbound.
	Pick func() netip.Addr
}

// SetDialing applies d to every dial from now on.
func (l *Link) SetDialing(d Dialing) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.dialing = d
}

// families is a's addresses of each family d dials.
func (d Dialing) families(a Addresses) (v6, v4 []netip.AddrPort) {
	v6, v4 = a.families()
	switch d.Family {
	case FamilyAuto:
	case FamilyIPv6:
		v4 = nil
	case FamilyIPv4:
		v6 = nil
	}
	return v6, v4
}
