package host

import (
	"encoding/binary"
	"encoding/hex"
	"net/netip"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/jatassi/slipstream/internal/netmodel"
)

// proc writes a /proc tree under a temp root: the TCP tables, bindv6only,
// and process 100, docker-proxy, owning inode 12345.
func proc(t *testing.T, tcp, tcp6, bindv6only string) {
	t.Helper()
	root := t.TempDir()
	for name, data := range map[string]string{
		"proc/net/tcp":                 "  sl  local_address rem_address   st tx_queue rx_queue tr tm->when retrnsmt   uid  timeout inode\n" + tcp,
		"proc/net/tcp6":                "  sl  local_address rem_address   st tx_queue rx_queue tr tm->when retrnsmt   uid  timeout inode\n" + tcp6,
		"proc/sys/net/ipv6/bindv6only": bindv6only + "\n",
		"proc/100/comm":                "docker-proxy\n",
		"proc/net/route":               "Iface\tDestination\tGateway \tFlags\nwg0\t00000000\t00000000\t0001\neth0\t0001A8C0\t00000000\t0001\neth0\t00000000\t0101A8C0\t0003\n",
	} {
		p := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Join(root, "proc", "100", "fd"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("socket:[12345]", filepath.Join(root, "proc", "100", "fd", "3")); err != nil {
		t.Fatal(err)
	}
	old := procRoot
	procRoot = root
	t.Cleanup(func() { procRoot = old })
}

func row(local, inode string) string {
	return "   0: " + local + " 00000000:0000 0A 00000000:00000000 00:00000000 00000000  1000        0 " + inode + " 1 0000000000000000 100 0 0 10 0\n"
}

func TestSocketsReadEachPortsFamilies(t *testing.T) {
	const (
		any4    = "00000000"
		local4  = "0100007F"
		any6    = "00000000000000000000000000000000"
		local6  = "00000000000000000000000001000000"
		port    = ":2124" // 8484
		plex    = ":7E90" // 32400
		torrent = ":1AE1" // 6881
	)
	yes, no, unknown := netmodel.Yes, netmodel.No, netmodel.Unknown
	for _, c := range []struct {
		name       string
		tcp, tcp6  string
		bindv6only string
		noIPv6     bool
		want       []netmodel.Listener
	}{
		{
			name: "every kind of listener", bindv6only: "0",
			tcp:  row(any4+port, "1") + row(local4+torrent, "2"),
			tcp6: row(any6+plex, "12345") + row(local6+torrent, "3"),
			want: []netmodel.Listener{
				{Port: 8484, V4: yes, V6: no},
				{Port: 32400, Program: netmodel.Program{Name: "docker-proxy"}, Docker: true, V4: yes, V6: yes},
				{Port: 6881, V4: no, V6: no, Loopback: true},
				{Port: 1, V4: no, V6: no},
			},
		},
		{
			name: "a kernel with IPv6 off", noIPv6: true,
			tcp:  row(any4+port, "1"),
			want: []netmodel.Listener{{Port: 8484, V4: yes, V6: no}, {Port: 32400, V4: no, V6: no}, {Port: 6881, V4: no, V6: no}, {Port: 1, V4: no, V6: no}},
		},
		{
			name: "an IPv6 wildcard where bindv6only is set", bindv6only: "1",
			tcp6: row(any6+plex, "7"),
			want: []netmodel.Listener{{Port: 8484, V4: no, V6: no}, {Port: 32400, V4: unknown, V6: yes}, {Port: 6881, V4: no, V6: no}, {Port: 1, V4: no, V6: no}},
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			proc(t, c.tcp, c.tcp6, c.bindv6only)
			if c.noIPv6 {
				if err := os.Remove(filepath.Join(procRoot, "proc", "net", "tcp6")); err != nil {
					t.Fatal(err)
				}
			}
			got, err := Sockets(t.Context(), []uint16{8484, 32400, 6881, 1})
			if err != nil || !reflect.DeepEqual(got, c.want) {
				t.Errorf("Sockets = %+v, %v; want %+v", got, err, c.want)
			}
		})
	}
}

func TestTheDefaultGatewayIsTheInterfaces(t *testing.T) {
	proc(t, "", "", "0")
	table, err := os.ReadFile(filepath.Join(procRoot, "proc", "net", "route"))
	if err != nil {
		t.Fatal(err)
	}
	for iface, want := range map[string]netip.Addr{"eth0": netip.MustParseAddr("192.168.1.1"), "wg0": {}, "eth1": {}} {
		if got := defaultGateway(table, iface); got != want {
			t.Errorf("%s's gateway = %v, want %v", iface, got, want)
		}
	}
}

// Without privilege no Linux firewall can be read whole, so the reader
// never answers Allows.
func TestTheFirewallReadsUnknown(t *testing.T) {
	asks := []netmodel.Rule{{Port: 32400, Family: netmodel.IPv4}, {Port: 32400, Family: netmodel.IPv6}}
	got, err := Firewall(t.Context(), "eth0", asks)
	if err != nil || len(got) != len(asks) {
		t.Fatalf("Firewall = %+v, %v", got, err)
	}
	for _, r := range got {
		if r.Policy != netmodel.PolicyUnknown {
			t.Errorf("%v reads %v, want unknown", r.Family, r.Policy)
		}
	}
}

// The kernel's layouts, from linux/netlink.h, linux/if_addr.h and
// linux/rtnetlink.h.
const (
	rtmNewaddrType    = 20
	nlmsgDone         = 3
	ifaAddress        = 1
	ifaLocal          = 2
	ifaFlags          = 8
	ifaFTemporary     = 0x01
	ifaFDadfailed     = 0x08
	ifaFDeprecated    = 0x20
	ifaFTentative     = 0x40
	ifaFPermanent     = 0x80
	ifaFManagetempadd = 0x100
)

// rtmNewaddr is one RTM_NEWADDR message: a 16-byte nlmsghdr, an 8-byte
// ifaddrmsg, then each rtattr padded to four bytes.
func rtmNewaddr(headerFlags uint8, attrs ...rtattr) []byte {
	body := []byte{10, 64, headerFlags, 0, 2, 0, 0, 0}
	for _, a := range attrs {
		n := 4 + len(a.value)
		body = binary.NativeEndian.AppendUint16(body, uint16(n)) //nolint:gosec // G115: a short test attribute
		body = binary.NativeEndian.AppendUint16(body, a.kind)
		body = append(body, a.value...)
		body = append(body, make([]byte, (4-n%4)%4)...)
	}
	return nlmsg(rtmNewaddrType, body)
}

type rtattr struct {
	kind  uint16
	value []byte
}

func nlmsg(kind uint16, body []byte) []byte {
	h := binary.NativeEndian.AppendUint32(nil, uint32(16+len(body))) //nolint:gosec // G115: a short test message
	h = binary.NativeEndian.AppendUint16(h, kind)
	h = append(h, make([]byte, 10)...)
	return append(h, body...)
}

func ip6(s string) rtattr { return rtattr{ifaAddress, netip.MustParseAddr(s).AsSlice()} }

// ext is IFA_FLAGS, which kernels before 3.14 leave out.
func ext(flags uint32) rtattr { return rtattr{ifaFlags, binary.NativeEndian.AppendUint32(nil, flags)} }

func TestParseAddrFlags(t *testing.T) {
	captured, err := os.ReadFile(filepath.Join("testdata", "getaddr-inet6-on-a-kernel-without-ipv6.hex"))
	if err != nil {
		t.Fatal(err)
	}
	withoutIPv6, err := hex.DecodeString(strings.TrimSpace(string(captured)))
	if err != nil {
		t.Fatal(err)
	}
	yes, no := netmodel.Yes, netmodel.No
	stable := Flags{Temporary: no, Deprecated: no}
	for _, c := range []struct {
		name string
		dump []byte
		want map[netip.Addr]Flags
	}{
		{
			name: "a stable address that makes temporaries",
			dump: rtmNewaddr(ifaFPermanent, ip6("2001:db8::5"), ext(ifaFPermanent|ifaFManagetempadd)),
			want: map[netip.Addr]Flags{netip.MustParseAddr("2001:db8::5"): stable},
		},
		{
			name: "a temporary address",
			dump: rtmNewaddr(ifaFTemporary, ip6("2001:db8::a1"), ext(ifaFTemporary)),
			want: map[netip.Addr]Flags{netip.MustParseAddr("2001:db8::a1"): {Temporary: yes, Deprecated: no}},
		},
		{
			name: "a deprecated temporary address",
			dump: rtmNewaddr(ifaFTemporary|ifaFDeprecated, ip6("2001:db8::a2"), ext(ifaFTemporary|ifaFDeprecated)),
			want: map[netip.Addr]Flags{netip.MustParseAddr("2001:db8::a2"): {Temporary: yes, Deprecated: yes}},
		},
		{
			name: "tentative",
			dump: rtmNewaddr(ifaFTentative, ip6("fe80::1"), ext(ifaFTentative)),
			want: map[netip.Addr]Flags{netip.MustParseAddr("fe80::1"): {Temporary: no, Deprecated: yes}},
		},
		{
			name: "DAD failed",
			dump: rtmNewaddr(ifaFTentative|ifaFDadfailed, ip6("fd00::7"), ext(ifaFTentative|ifaFDadfailed)),
			want: map[netip.Addr]Flags{netip.MustParseAddr("fd00::7"): {Temporary: no, Deprecated: yes}},
		},
		{
			name: "a kernel that sends no IFA_FLAGS",
			dump: rtmNewaddr(ifaFTemporary, ip6("2001:db8::a3")),
			want: map[netip.Addr]Flags{netip.MustParseAddr("2001:db8::a3"): {Temporary: yes, Deprecated: no}},
		},
		{
			name: "a point-to-point address names its peer",
			dump: rtmNewaddr(ifaFPermanent, ip6("2001:db8::99"), rtattr{ifaLocal, netip.MustParseAddr("2001:db8::6").AsSlice()}, ext(ifaFPermanent)),
			want: map[netip.Addr]Flags{netip.MustParseAddr("2001:db8::6"): stable},
		},
		{
			name: "one dump of two addresses",
			dump: append(append(rtmNewaddr(0, ip6("2001:db8::5"), ext(0)), rtmNewaddr(ifaFTemporary, ip6("2001:db8::a1"), ext(ifaFTemporary))...), nlmsg(nlmsgDone, make([]byte, 4))...),
			want: map[netip.Addr]Flags{netip.MustParseAddr("2001:db8::5"): stable, netip.MustParseAddr("2001:db8::a1"): {Temporary: yes, Deprecated: no}},
		},
		{name: "a kernel without IPv6 answers with its IPv4 addresses", dump: withoutIPv6, want: map[netip.Addr]Flags{}},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, err := parseAddrFlags(c.dump)
			if err != nil || !reflect.DeepEqual(got, c.want) {
				t.Errorf("parseAddrFlags = %+v, %v; want %+v", got, err, c.want)
			}
		})
	}
	for name, dump := range map[string][]byte{
		"a message cut short":         rtmNewaddr(0, ip6("2001:db8::5"), ext(0))[:30],
		"a message with no ifaddrmsg": nlmsg(rtmNewaddrType, []byte{10, 64}),
	} {
		if got, err := parseAddrFlags(dump); err == nil {
			t.Errorf("%s: parseAddrFlags = %+v, want an error", name, got)
		}
	}
}

func TestTheIPv6RouterIsTheDefaultRouteWithTheLowestMetric(t *testing.T) {
	const (
		zero = "00000000000000000000000000000000"
		lo   = zero + " 00 " + zero + " 00 " + zero + " ffffffff 00000001 00000000 00200200       lo\n"
	)
	for _, c := range []struct {
		name, table string
		missing     bool
		want        netip.Addr
	}{
		{
			name: "two default routes and a routed prefix",
			table: "20010db8000000000000000000000000 20 " + zero + " 00 fe800000000000000000000000000009 00000001 00000000 00000000 00000003     eth0\n" +
				zero + " 00 " + zero + " 00 fe800000000000000000000000000001 00000400 00000001 00000000 00450003     eth0\n" +
				zero + " 00 " + zero + " 00 fe800000000000000000000000000002 00000258 00000001 00000000 00450003    wlan0\n" + lo,
			want: netip.MustParseAddr("fe80::2%wlan0"),
		},
		{name: "only the loopback's unreachable route", table: lo},
		{name: "a kernel without IPv6", missing: true},
	} {
		t.Run(c.name, func(t *testing.T) {
			proc(t, "", "", "0")
			p := filepath.Join(procRoot, "proc", "net", "ipv6_route")
			if !c.missing {
				if err := os.WriteFile(p, []byte(c.table), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			if got, err := Router6(t.Context()); err != nil || got != c.want {
				t.Errorf("Router6 = %v, %v; want %v", got, err, c.want)
			}
		})
	}
}
