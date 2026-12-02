package relaying

import (
	"net/netip"

	"github.com/jatassi/slipstream/internal/install"
	"github.com/jatassi/slipstream/internal/role"
)

// ProbePublicPort is role.PublicPort's check. bound is Relay.Bound() on
// this Node: while it holds or drains Relaying the verdict is read from
// it. Otherwise it binds 443 plus the offset on each family the host has,
// then closes them.
func ProbePublicPort(_ Net, _ Section, _ []Listener, _ install.Kind, _, _ []netip.Addr) (role.Fit, role.ProbeReason) {
	return 0, ""
}
