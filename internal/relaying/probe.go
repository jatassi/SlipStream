package relaying

import (
	"errors"
	"io/fs"
	"net/netip"
	"slices"

	"github.com/jatassi/slipstream/internal/install"
	"github.com/jatassi/slipstream/internal/link"
	"github.com/jatassi/slipstream/internal/role"
)

// ProbePublicPort is role.PublicPort's check. bound is Relay.Bound() on
// this Node: while it holds 443 the verdict is read from it. Otherwise it
// binds 443 plus the offset on IPv4 and, when an IPv6 socket opens, on
// IPv6, then closes them. public is the addresses STUN reports and ifaces
// the interfaces' addresses, which only a Docker install reads.
func ProbePublicPort(n link.Network, sec Section, bound []Listener, kind install.Kind, public, ifaces []netip.Addr) (role.Fit, role.ProbeReason) {
	held, err := heldHTTPS(bound)
	if !held {
		err = bindHTTPS(n, sec)
	}
	if why := reasonOf(err, kind, public, ifaces); why != "" {
		return role.Fails, why
	}
	return role.Fits, ""
}

// heldHTTPS is whether the relay holds any 443 listener, and the first
// failure among them.
func heldHTTPS(bound []Listener) (bool, error) {
	held := false
	for _, l := range bound {
		if l.Transport != link.TCP || l.Public != httpsPort {
			continue
		}
		held = true
		if l.cause != nil {
			return true, l.cause
		}
	}
	return held, nil
}

// bindHTTPS binds 443 as the relay would and closes it, answering the
// first failure the Node can fix.
func bindHTTPS(n link.Network, sec Section) error {
	for _, fam := range families {
		network, address := bind{transport: link.TCP, public: httpsPort, family: fam}.address(sec.PortOffset)
		ln, err := n.Listen(network, address)
		if err != nil {
			if fixable(err, fam) {
				return err
			}
			continue
		}
		_ = ln.Close()
	}
	return nil
}

// reasonOf is why a Node can't relay (R6): Docker with no interface
// holding an address STUN reports is DockerBridge, whatever the bind did,
// since a bridge network binds and hides each viewer's address. Then a
// failed bind with fs.ErrPermission on a self-installed Kind is
// UserService, and any other failed bind PortTaken.
func reasonOf(err error, kind install.Kind, public, ifaces []netip.Addr) role.ProbeReason {
	switch {
	case kind == install.Docker && bridged(public, ifaces):
		return role.DockerBridge
	case err == nil:
		return ""
	case errors.Is(err, fs.ErrPermission) && kind.SelfInstalled():
		return role.UserService
	default:
		return role.PortTaken
	}
}

// bridged reports whether STUN reports an address and no interface holds
// any it reports.
func bridged(public, ifaces []netip.Addr) bool {
	return len(public) > 0 && !slices.ContainsFunc(public, func(a netip.Addr) bool { return slices.Contains(ifaces, a.Unmap()) })
}
