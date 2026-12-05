package host

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"

	"golang.org/x/sys/unix"

	"github.com/jatassi/slipstream/internal/netmodel"
)

// procRoot is where the readers find /proc and /sys, so a test can hand
// them a tree of its own.
var procRoot = "/"

// arphrdNone is the link type of a WireGuard or TUN interface, which has
// no link-layer header.
const arphrdNone = "65534"

func tunnels() (func(net.Interface) bool, error) { return tunnel, nil }

func tunnel(i net.Interface) bool {
	if i.Flags&net.FlagPointToPoint != 0 {
		return true
	}
	kind, err := os.ReadFile(filepath.Join(procRoot, "sys", "class", "net", i.Name, "type"))
	return err == nil && strings.TrimSpace(string(kind)) == arphrdNone
}

// Route is the interface that holds local and that interface's IPv4
// default gateway from /proc/net/route.
func Route(ctx context.Context, local netip.Addr) (string, netip.Addr, error) {
	iface, err := ifaceOf(ctx, local)
	if err != nil || iface == "" {
		return iface, netip.Addr{}, err
	}
	data, err := os.ReadFile(filepath.Join(procRoot, "proc", "net", "route"))
	if err != nil {
		return iface, netip.Addr{}, fmt.Errorf("read the routes: %w", err)
	}
	return iface, defaultGateway(data, iface), nil
}

func defaultGateway(table []byte, iface string) netip.Addr {
	lines := bufio.NewScanner(bytes.NewReader(table))
	for lines.Scan() {
		f := strings.Fields(lines.Text())
		if len(f) < 3 || f[0] != iface || f[1] != "00000000" {
			continue
		}
		b, err := hex.DecodeString(f[2])
		if err != nil || len(b) != 4 {
			continue
		}
		if gw := netip.AddrFrom4([4]byte{b[3], b[2], b[1], b[0]}); !gw.IsUnspecified() {
			return gw
		}
		return netip.Addr{}
	}
	return netip.Addr{}
}

// addrFlags is every IPv6 address's flags from an RTM_GETADDR dump.
func addrFlags() (map[netip.Addr]Flags, error) {
	dump, err := syscall.NetlinkRIB(syscall.RTM_GETADDR, syscall.AF_INET6)
	if err != nil {
		return nil, fmt.Errorf("read the address flags: %w", err)
	}
	return parseAddrFlags(dump)
}

// parseAddrFlags reads the IPv6 RTM_NEWADDR messages of a netlink dump.
// A kernel without IPv6 answers with its IPv4 addresses, which are left
// out. IFA_FLAGS, where the kernel sends it, holds the flags past the
// header's eight bits.
func parseAddrFlags(dump []byte) (map[netip.Addr]Flags, error) {
	msgs, err := syscall.ParseNetlinkMessage(dump)
	if err != nil {
		return nil, fmt.Errorf("read the address flags: %w", err)
	}
	out := map[netip.Addr]Flags{}
	for _, m := range msgs {
		if m.Header.Type != syscall.RTM_NEWADDR {
			continue
		}
		address, flags, err := newaddr(m)
		if err != nil {
			return nil, err
		}
		if !address.Is6() {
			continue
		}
		out[address] = Flags{
			Temporary:  known(flags&unix.IFA_F_TEMPORARY != 0),
			Deprecated: known(flags&(unix.IFA_F_DEPRECATED|unix.IFA_F_TENTATIVE|unix.IFA_F_DADFAILED) != 0),
		}
	}
	return out, nil
}

// newaddr is an RTM_NEWADDR's own address and its flags. A point-to-point
// address names its peer in IFA_ADDRESS and itself in IFA_LOCAL.
func newaddr(m syscall.NetlinkMessage) (netip.Addr, uint32, error) {
	if len(m.Data) < syscall.SizeofIfAddrmsg {
		return netip.Addr{}, 0, errors.New("read the address flags: a message shorter than its header")
	}
	attrs, err := syscall.ParseNetlinkRouteAttr(&m)
	if err != nil {
		return netip.Addr{}, 0, fmt.Errorf("read the address flags: %w", err)
	}
	flags := uint32(m.Data[2])
	var address, local netip.Addr
	for _, a := range attrs {
		switch a.Attr.Type {
		case unix.IFA_ADDRESS:
			address, _ = netip.AddrFromSlice(a.Value)
		case unix.IFA_LOCAL:
			local, _ = netip.AddrFromSlice(a.Value)
		case unix.IFA_FLAGS:
			if len(a.Value) == 4 {
				flags = binary.NativeEndian.Uint32(a.Value)
			}
		}
	}
	if local.IsValid() {
		return local, flags, nil
	}
	return address, flags, nil
}

// Router6 is the IPv6 default router with the lowest metric in
// /proc/net/ipv6_route, zoned to its interface. A kernel without IPv6 has
// no table and no router.
func Router6(context.Context) (netip.Addr, error) {
	table, err := os.ReadFile(filepath.Join(procRoot, "proc", "net", "ipv6_route"))
	if errors.Is(err, fs.ErrNotExist) {
		return netip.Addr{}, nil
	}
	if err != nil {
		return netip.Addr{}, fmt.Errorf("read the IPv6 routes: %w", err)
	}
	return defaultGateway6(table), nil
}

// defaultGateway6 reads ipv6_route's lines: destination, its length, the
// source, its length, the next hop, the metric, refcount, use, flags and
// the interface, each address as 32 hex digits.
func defaultGateway6(table []byte) netip.Addr {
	var best netip.Addr
	var bestMetric uint64
	lines := bufio.NewScanner(bytes.NewReader(table))
	for lines.Scan() {
		f := strings.Fields(lines.Text())
		if len(f) < 10 || f[0] != strings.Repeat("0", 32) || f[1] != "00" {
			continue
		}
		hop, err1 := hex.DecodeString(f[4])
		metric, err2 := strconv.ParseUint(f[5], 16, 32)
		flags, err3 := strconv.ParseUint(f[8], 16, 32)
		if err1 != nil || err2 != nil || err3 != nil || len(hop) != 16 || flags&unix.RTF_GATEWAY == 0 {
			continue
		}
		if best.IsValid() && metric >= bestMetric {
			continue
		}
		best, bestMetric = netip.AddrFrom16([16]byte(hop)).WithZone(f[9]), metric
	}
	return best
}

// procSocket is a listening socket in /proc/net/tcp or tcp6.
type procSocket struct {
	local netip.AddrPort
	inode string
}

// tcpListen is the state of a listening socket in /proc/net/tcp.
const tcpListen = "0A"

// Sockets is what listens on each port, from /proc/net/tcp and tcp6, with
// its owner where /proc lets this process see it.
func Sockets(_ context.Context, ports []uint16) ([]netmodel.Listener, error) {
	socks, err := procSockets(ports)
	return listenersOn(ports, socks), err
}

func procSockets(ports []uint16) ([]socket, error) {
	var found []procSocket
	for _, name := range []string{"tcp", "tcp6"} {
		data, err := os.ReadFile(filepath.Join(procRoot, "proc", "net", name)) //nolint:gosec // G304: a /proc path
		if name == "tcp6" && errors.Is(err, fs.ErrNotExist) {
			// A kernel booted with IPv6 off has no tcp6 table.
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("read the listening sockets: %w", err)
		}
		found = append(found, listening(data, ports)...)
	}
	owners := ownersOf(found)
	v4 := netmodel.Unknown
	if bindV6Only() == "0" {
		v4 = netmodel.Yes
	}
	out := make([]socket, len(found))
	for i, s := range found {
		out[i] = socket{local: s.local, owner: owners[s.inode], v4: v4}
	}
	return out, nil
}

// listening is the sockets in a /proc/net/tcp or tcp6 table that listen
// on one of ports.
func listening(table []byte, ports []uint16) []procSocket {
	var out []procSocket
	lines := bufio.NewScanner(bytes.NewReader(table))
	for lines.Scan() {
		f := strings.Fields(lines.Text())
		if len(f) < 10 || f[3] != tcpListen {
			continue
		}
		at, ok := procAddr(f[1])
		if ok && slices.Contains(ports, at.Port()) {
			out = append(out, procSocket{local: at, inode: f[9]})
		}
	}
	return out
}

// procAddr parses /proc's ADDR:PORT, whose address is in 32-bit words of
// host order.
func procAddr(s string) (netip.AddrPort, bool) {
	a, p, ok := strings.Cut(s, ":")
	b, err1 := hex.DecodeString(a)
	port, err2 := strconv.ParseUint(p, 16, 16)
	if !ok || err1 != nil || err2 != nil || (len(b) != 4 && len(b) != 16) {
		return netip.AddrPort{}, false
	}
	for i := 0; i < len(b); i += 4 {
		binary.BigEndian.PutUint32(b[i:], binary.NativeEndian.Uint32(b[i:]))
	}
	addr, _ := netip.AddrFromSlice(b)
	return netip.AddrPortFrom(addr, uint16(port)), true
}

// ownersOf names each socket's owning process by its inode, where this
// process may read that process's descriptors.
func ownersOf(socks []procSocket) map[string]string {
	want := map[string]bool{}
	for _, s := range socks {
		want["socket:["+s.inode+"]"] = true
	}
	out := map[string]string{}
	procs, _ := filepath.Glob(filepath.Join(procRoot, "proc", "[0-9]*"))
	for _, proc := range procs {
		fds, _ := os.ReadDir(filepath.Join(proc, "fd"))
		for _, fd := range fds {
			link, err := os.Readlink(filepath.Join(proc, "fd", fd.Name()))
			if err != nil || !want[link] {
				continue
			}
			comm, err := os.ReadFile(filepath.Join(proc, "comm")) //nolint:gosec // G304: a /proc path
			if err == nil {
				out[strings.TrimSuffix(strings.TrimPrefix(link, "socket:["), "]")] = strings.TrimSpace(string(comm))
			}
		}
	}
	return out
}

func bindV6Only() string {
	b, err := os.ReadFile(filepath.Join(procRoot, "proc", "sys", "net", "ipv6", "bindv6only"))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

// Firewall reads Unknown: nftables and ufw can't be read without
// privilege, and an Allows from firewalld alone would hide every other
// rule.
func Firewall(_ context.Context, _ string, asks []netmodel.Rule) ([]netmodel.Rule, error) {
	return asks, nil
}
