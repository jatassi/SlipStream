package judge

import (
	"cmp"
	"slices"

	"github.com/jatassi/slipstream/internal/mediaserverlink/link"
	"github.com/jatassi/slipstream/internal/role"
)

// HTTPSPort is the UI and portal's public port on the Relay Node, where it
// tells forwards apart by the name the player asks for.
const HTTPSPort = 443

// Forward is one row of the Relay Node's table. Its id is its Exposure's.
type Forward struct {
	Exposure  ExposureID
	Transport Transport
	Public    uint16
	SNI       string // the UI and portal only: the certificate's name
	Target    role.NodeID
	Local     string // host:port on Target; empty for the UI and portal, which the Controller serves itself
}

// Table is every forward the Relay Node runs, derived on each read and
// never stored.
type Table struct {
	Forwards []Forward // sorted by (Transport, Public, SNI)
	Holder   role.NodeID
}

func (t Table) Find(id ExposureID) (Forward, bool) {
	i := slices.IndexFunc(t.Forwards, func(f Forward) bool { return f.Exposure == id })
	if i < 0 {
		return Forward{}, false
	}
	return t.Forwards[i], true
}

type ForwardInputs struct {
	Exposures []Exposure
	// CertName is the certificate's name; empty leaves the UI and portal
	// out.
	CertName   string
	Servers    map[link.ServerID]ServerAddr
	Holder     role.NodeID // zero: no Node has Relaying, so the table is empty
	Controller role.NodeID // the UI and portal's target
}

// ServerAddr is where a Media Server is reached from: its reaching Node
// and its address there.
type ServerAddr struct {
	Reaching role.NodeID
	Local    string
}

// Forwards is the table: one forward per relayed Exposure that can have
// one.
func Forwards(in ForwardInputs) Table {
	t := Table{Holder: in.Holder}
	if in.Holder.IsZero() {
		return t
	}
	for _, e := range in.Exposures {
		if !e.Relayed {
			continue
		}
		f := Forward{Exposure: e.ID, Transport: TCP}
		switch e.Kind {
		case UIPortal:
			if in.CertName == "" {
				continue
			}
			f.Public, f.SNI, f.Target = HTTPSPort, in.CertName, in.Controller
		case MediaServer:
			s, ok := in.Servers[e.Server]
			if !ok {
				continue
			}
			f.Public, f.Target, f.Local = e.PublicPort(), s.Reaching, s.Local
		case NamedPort:
			f.Transport, f.Public, f.Target, f.Local = e.Port.Transport, e.Port.Public, e.Port.Target, e.Port.Local
		}
		t.Forwards = append(t.Forwards, f)
	}
	slices.SortFunc(t.Forwards, func(a, b Forward) int {
		return cmp.Or(cmp.Compare(a.Transport, b.Transport), cmp.Compare(a.Public, b.Public), cmp.Compare(a.SNI, b.SNI))
	})
	return t
}

type CollisionKind uint8

const (
	// CollidesForward is another relayed Exposure's forward.
	CollidesForward CollisionKind = iota + 1
	// CollidesHTTPS is 443/TCP, the UI and portal's.
	CollidesHTTPS
	CollidesLinkPort
	CollidesWebPort
)

type Collision struct {
	With ExposureID // the forward's owner for CollidesForward, zero for the relay's own ports
	Kind CollisionKind
	Port uint16
}

// Collides reports what already has f's transport and public port on the
// Relay Node: 443/TCP, the relay's own link and web ports, or another
// Exposure's forward. f's own Exposure in t never collides with it.
func Collides(t Table, f Forward, p RelayPorts) (Collision, bool) {
	if f.Transport == TCP {
		for _, own := range []struct {
			kind CollisionKind
			port uint16
		}{{CollidesHTTPS, HTTPSPort}, {CollidesLinkPort, p.Link}, {CollidesWebPort, p.Web}} {
			if f.Public == own.port && (own.kind != CollidesHTTPS || f.SNI == "") {
				return Collision{Kind: own.kind, Port: own.port}, true
			}
		}
	}
	for _, o := range t.Forwards {
		if o.Exposure != f.Exposure && o.Transport == f.Transport && o.Public == f.Public {
			return Collision{With: o.Exposure, Kind: CollidesForward, Port: o.Public}, true
		}
	}
	return Collision{}, false
}
