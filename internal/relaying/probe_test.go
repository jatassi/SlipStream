package relaying

import (
	"context"
	"net"
	"net/netip"
	"os"
	"slices"
	"syscall"
	"testing"

	"github.com/jatassi/slipstream/internal/install"
	"github.com/jatassi/slipstream/internal/link"
	"github.com/jatassi/slipstream/internal/netmodel"
	"github.com/jatassi/slipstream/internal/role"
)

// scriptedNet fails each listen network with its error and records every
// address it binds.
type scriptedNet struct {
	fail  map[string]error
	bound []string
}

func (n *scriptedNet) Listen(network, address string) (net.Listener, error) {
	if err := n.fail[network]; err != nil {
		return nil, &net.OpError{Op: "listen", Net: network, Err: os.NewSyscallError("bind", err)}
	}
	n.bound = append(n.bound, network+" "+address)
	return nopListener{}, nil
}

func (*scriptedNet) DialContext(context.Context, string, string) (net.Conn, error) {
	return nil, syscall.ENETUNREACH
}

func (*scriptedNet) DialFrom(context.Context, string, netip.Addr, string) (net.Conn, error) {
	return nil, syscall.ENETUNREACH
}

type nopListener struct{ net.Listener }

func (nopListener) Close() error { return nil }

func TestProbePublicPort(t *testing.T) {
	stun := []netip.Addr{netip.MustParseAddr("203.0.113.4")}
	bridge := []netip.Addr{netip.MustParseAddr("172.17.0.2"), netip.MustParseAddr("127.0.0.1")}
	host := []netip.Addr{netip.MustParseAddr("203.0.113.4"), netip.MustParseAddr("127.0.0.1")}
	both := []string{"tcp4 0.0.0.0:443", "tcp6 [::]:443"}
	held := func(public uint16, cause error) []Listener {
		return []Listener{{Transport: link.TCP, Public: public, Family: netmodel.IPv4, cause: cause}}
	}
	rows := []struct {
		name          string
		fail          map[string]error
		offset        uint16
		bound         []Listener
		kind          install.Kind
		public, iface []netip.Addr
		fit           role.Fit
		why           role.ProbeReason
		binds         []string
	}{
		{name: "both families bind", kind: install.Deb, fit: role.Fits, binds: both},
		{name: "the offset moves the port", offset: 8000, kind: install.Deb, fit: role.Fits, binds: []string{"tcp4 0.0.0.0:8443", "tcp6 [::]:8443"}},
		{name: "IPv4 taken", fail: map[string]error{"tcp4": syscall.EADDRINUSE}, kind: install.Deb, fit: role.Fails, why: role.PortTaken},
		{name: "IPv6 taken", fail: map[string]error{"tcp6": syscall.EADDRINUSE}, kind: install.Deb, fit: role.Fails, why: role.PortTaken, binds: both[:1]},
		{name: "no IPv6 passes on IPv4", fail: map[string]error{"tcp6": syscall.EAFNOSUPPORT}, kind: install.Deb, fit: role.Fits, binds: both[:1]},
		{name: "a user service", fail: map[string]error{"tcp4": syscall.EACCES}, kind: install.Tarball, fit: role.Fails, why: role.UserService},
		{name: "refused on a system service", fail: map[string]error{"tcp4": syscall.EACCES}, kind: install.Deb, fit: role.Fails, why: role.PortTaken},
		{name: "Docker on a bridge", kind: install.Docker, public: stun, iface: bridge, fit: role.Fails, why: role.DockerBridge, binds: both},
		{name: "Docker on the host network", kind: install.Docker, public: stun, iface: host, fit: role.Fits, binds: both},
		{name: "Docker before STUN answers", kind: install.Docker, iface: bridge, fit: role.Fits, binds: both},
		{name: "the relay holds 443", bound: held(443, nil), kind: install.Deb, fit: role.Fits},
		{name: "the relay couldn't bind 443", bound: held(443, syscall.EADDRINUSE), kind: install.Deb, fit: role.Fails, why: role.PortTaken},
		{name: "the relay holds another port", bound: held(32400, nil), kind: install.Deb, fit: role.Fits, binds: both},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			n := &scriptedNet{fail: row.fail}
			fit, why := ProbePublicPort(n, Section{PortOffset: row.offset}, row.bound, row.kind, row.public, row.iface)
			if fit != row.fit || why != row.why || !slices.Equal(n.bound, row.binds) {
				t.Fatalf("ProbePublicPort = %v %q binding %v, want %v %q binding %v", fit, why, n.bound, row.fit, row.why, row.binds)
			}
		})
	}
}
