//go:build linux || darwin || windows

package host

import (
	"testing"

	"github.com/jatassi/slipstream/internal/netmodel"
)

// Hosted runners have link-local IPv6 addresses even without a global
// one, and a host with no IPv6 at all passes with none.
func TestTheAddressFlagsReaderReadsThisHost(t *testing.T) {
	ifaces, err := Interfaces(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, i := range ifaces {
		for _, a := range i.Addrs {
			if !a.Prefix.Addr().Is6() || !a.Prefix.Addr().IsLinkLocalUnicast() {
				continue
			}
			if a.Temporary == netmodel.Unknown || a.Deprecated == netmodel.Unknown {
				t.Errorf("%s on %s reads Temporary %v, Deprecated %v; want both known", a.Prefix, i.Name, a.Temporary, a.Deprecated)
			}
		}
	}
}

func TestTheIPv6RouterLookupRunsHere(t *testing.T) {
	gw, err := Router6(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if gw.IsValid() && (!gw.Is6() || gw.IsLinkLocalUnicast() && gw.Zone() == "") {
		t.Errorf("Router6 = %v, want an IPv6 router with its zone", gw)
	}
}
