package host

import (
	"net"
	"net/netip"
	"os"
	"strings"
	"syscall"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/jatassi/slipstream/internal/netmodel"
)

// listen opens an IPv4 socket. A wildcard "tcp" listener would be Go's
// dual-stack IPv6 one.
func listen(t *testing.T, at string) net.Listener {
	t.Helper()
	ln, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp4", at)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	return ln
}

func portOf(ln net.Listener) uint16 { return netip.MustParseAddrPort(ln.Addr().String()).Port() }

func TestWindowsSocketsNameFamiliesAndOwner(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	wild, loop, closed := listen(t, "0.0.0.0:0"), listen(t, "127.0.0.1:0"), listen(t, "127.0.0.1:0")
	_ = closed.Close()
	got, err := Sockets(t.Context(), []uint16{portOf(wild), portOf(loop), portOf(closed)})
	if err != nil {
		t.Fatal(err)
	}
	if l := got[0]; l.V4 != netmodel.Yes || l.Loopback || !strings.EqualFold(l.Program.Name, exe) {
		t.Errorf("the wildcard listener reads %+v, want IPv4 owned by %s", l, exe)
	}
	if l := got[1]; !l.Loopback || !strings.EqualFold(l.Program.Name, exe) {
		t.Errorf("the loopback listener reads %+v", l)
	}
	if l := got[2]; l.V4 != netmodel.No || l.V6 != netmodel.No || l.Program.Name != "" {
		t.Errorf("a port nothing listens on reads %+v", l)
	}
}

func TestWindowsLoopbackLeavesByAnInterfaceWithNoGateway(t *testing.T) {
	iface, gw, err := Route(t.Context(), netip.MustParseAddr("127.0.0.1"))
	if err != nil || iface == "" || gw.IsValid() {
		t.Fatalf("Route = %q, %v, %v", iface, gw, err)
	}
	ifaces, err := Interfaces(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, i := range ifaces {
		if i.Name == iface && i.Tunnel {
			t.Errorf("%s reads as a tunnel", iface)
		}
	}
}

func TestWindowsFirewallReadsWithoutElevation(t *testing.T) {
	port := portOf(listen(t, "0.0.0.0:0"))
	asks := []netmodel.Rule{{Port: port, Family: netmodel.IPv4}, {Port: port, Family: netmodel.IPv6}}
	got, err := Firewall(t.Context(), "", asks)
	if err != nil || len(got) != len(asks) {
		t.Fatalf("Firewall = %+v, %v", got, err)
	}
	for _, r := range got {
		if r.Tool != netmodel.WindowsDefender || r.Because == "" {
			t.Errorf("port %d on %v reads %+v, want an answer from INetFwPolicy2", r.Port, r.Family, r)
		}
	}
}

// The rows are the shapes the S60 (IPv6 direct reach) recorded run read
// on a Windows 11 host: netsh's Temporary rows have a Random suffix on a
// /128, its Public row a link-layer suffix on a /64, and its Deprecated
// rows DadState Deprecated. The randomized stable row is inferred.
func TestEachUnicastRowHasItsFlags(t *testing.T) {
	const (
		suffixLinkLayer, suffixRandom, suffixWellKnown          = 4, 5, 2
		dadTentative, dadDuplicate, dadDeprecated, dadPreferred = 1, 2, 3, 4
	)
	yes, no := netmodel.Yes, netmodel.No
	for _, c := range []struct {
		name   string
		suffix int32
		onLink uint8
		dad    int32
		want   Flags
	}{
		{"a temporary address", suffixRandom, 128, dadPreferred, Flags{Temporary: yes, Deprecated: no}},
		{"a deprecated temporary address", suffixRandom, 128, dadDeprecated, Flags{Temporary: yes, Deprecated: yes}},
		{"a stable address from the link-layer address", suffixLinkLayer, 64, dadPreferred, Flags{Temporary: no, Deprecated: no}},
		{"a randomized stable address", suffixRandom, 64, dadPreferred, Flags{Temporary: no, Deprecated: no}},
		{"a link-local address", suffixLinkLayer, 64, dadPreferred, Flags{Temporary: no, Deprecated: no}},
		{"a well-known address", suffixWellKnown, 128, dadPreferred, Flags{Temporary: no, Deprecated: no}},
		{"tentative", suffixLinkLayer, 64, dadTentative, Flags{Temporary: no, Deprecated: yes}},
		{"duplicate", suffixRandom, 64, dadDuplicate, Flags{Temporary: no, Deprecated: yes}},
	} {
		u := windows.IpAdapterUnicastAddress{SuffixOrigin: c.suffix, OnLinkPrefixLength: c.onLink, DadState: c.dad}
		if got := flagsOf(&u); got != c.want {
			t.Errorf("%s: flagsOf = %+v, want %+v", c.name, got, c.want)
		}
	}
}

func TestTheIPv6RouterIsTheFirstIPv6Gateway(t *testing.T) {
	gateway := func(a netip.Addr) *windows.IpAdapterGatewayAddress {
		raw := new(syscall.RawSockaddrAny)
		var n uintptr
		if a.Is4() {
			v := (*windows.RawSockaddrInet4)(unsafe.Pointer(raw)) //nolint:gosec // G103: a sockaddr as GetAdaptersAddresses lays it out
			*v = windows.RawSockaddrInet4{Family: windows.AF_INET, Addr: a.As4()}
			n = unsafe.Sizeof(*v)
		} else {
			v := (*windows.RawSockaddrInet6)(unsafe.Pointer(raw)) //nolint:gosec // G103: a sockaddr as GetAdaptersAddresses lays it out
			*v = windows.RawSockaddrInet6{Family: windows.AF_INET6, Addr: a.As16()}
			n = unsafe.Sizeof(*v)
		}
		return &windows.IpAdapterGatewayAddress{Address: windows.SocketAddress{Sockaddr: raw, SockaddrLength: int32(n)}}
	}
	v4only := &windows.IpAdapterAddresses{Ipv6IfIndex: 3, FirstGatewayAddress: gateway(netip.MustParseAddr("192.168.1.1"))}
	dual := &windows.IpAdapterAddresses{Ipv6IfIndex: 11, FirstGatewayAddress: gateway(netip.MustParseAddr("192.168.1.1"))}
	dual.FirstGatewayAddress.Next = gateway(netip.MustParseAddr("fe80::1"))
	if got := gateway6([]*windows.IpAdapterAddresses{v4only, dual}); got != netip.MustParseAddr("fe80::1%11") {
		t.Errorf("gateway6 = %v, want fe80::1%%11", got)
	}
	if got := gateway6([]*windows.IpAdapterAddresses{v4only}); got.IsValid() {
		t.Errorf("with only an IPv4 gateway, gateway6 = %v, want none", got)
	}
}
