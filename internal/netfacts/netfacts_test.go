package netfacts_test

import (
	"context"
	"encoding/binary"
	"fmt"
	"iter"
	"log/slog"
	"net"
	"net/netip"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"google.golang.org/protobuf/types/known/emptypb"

	"github.com/jatassi/slipstream/fakes/fake"
	"github.com/jatassi/slipstream/fakes/fake/faketest"
	"github.com/jatassi/slipstream/fakes/scenario"
	fakestun "github.com/jatassi/slipstream/fakes/stun"
	"github.com/jatassi/slipstream/internal/netfacts"
	"github.com/jatassi/slipstream/internal/netfacts/script"
	"github.com/jatassi/slipstream/internal/netmodel"
	"github.com/jatassi/slipstream/internal/node"
	"github.com/jatassi/slipstream/internal/node/endpoint"
	netv1 "github.com/jatassi/slipstream/internal/pb/slipstream/network/v1"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/storage/storagetest"
)

// holder is the network channel's holder half as Watch sees it: the
// intents a test sends, and the facts Watch publishes.
type holder struct {
	intents chan *netv1.Intent
	mu      sync.Mutex
	facts   []*netv1.Facts
	set     chan struct{}
}

func newHolder() *holder {
	return &holder{intents: make(chan *netv1.Intent), set: make(chan struct{}, 16)}
}

func (h *holder) Intent(ctx context.Context) iter.Seq[role.Snapshot[*netv1.Intent]] {
	return func(yield func(role.Snapshot[*netv1.Intent]) bool) {
		for {
			select {
			case i := <-h.intents:
				if !yield(role.Snapshot[*netv1.Intent]{Intent: i, Standing: role.Live}) {
					return
				}
			case <-ctx.Done():
				return
			}
		}
	}
}

func (h *holder) SetFacts(f *netv1.Facts) {
	h.mu.Lock()
	h.facts = append(h.facts, f)
	h.mu.Unlock()
	h.set <- struct{}{}
}

func (h *holder) Report(context.Context, *storage.Tx[storage.Local], *emptypb.Empty) error {
	return nil
}

func (h *holder) published() []*netv1.Facts {
	h.mu.Lock()
	defer h.mu.Unlock()
	return append([]*netv1.Facts(nil), h.facts...)
}

// watch runs n's watch until the test ends.
func watch(t *testing.T, n *netfacts.Netfacts) *holder {
	t.Helper()
	h := newHolder()
	ctx, cancel := context.WithCancel(context.WithoutCancel(t.Context()))
	done := make(chan error, 1)
	go func() { done <- n.Watch(ctx, h) }()
	t.Cleanup(func() {
		cancel()
		if err := <-done; err != nil {
			t.Errorf("watch: %v", err)
		}
	})
	return h
}

// awaitFacts waits for the watch's next publish.
func awaitFacts(t *testing.T, h *holder) {
	t.Helper()
	select {
	case <-h.set:
	case <-t.Context().Done():
		t.Fatal("the watch published nothing")
	}
}

// loopback opens sockets on this machine. As the scripted network does,
// it sends a datagram to an IPv6 destination to 127.0.0.1 on the same
// port, behind the envelope that names its source: source6 for an
// unbound socket. A socket listening on an IPv6 address listens on
// 127.0.0.1, so an IPv6 multicast search finds nothing.
type loopback struct{}

var source6 = netip.MustParseAddr("2001:db8:1::20")

func (loopback) DialUDP(_ context.Context, raddr netip.AddrPort) (net.Conn, error) {
	if raddr.Addr().Is6() {
		return envelope(source6, raddr)
	}
	c, err := net.DialUDP("udp", nil, net.UDPAddrFromAddrPort(raddr))
	if err != nil {
		return nil, fmt.Errorf("open a UDP socket to %s: %w", raddr, err)
	}
	return c, nil
}

func (loopback) DialUDPFrom(_ context.Context, local netip.Addr, raddr netip.AddrPort) (net.Conn, error) {
	if raddr.Addr().Is6() {
		return envelope(local, raddr)
	}
	c, err := net.DialUDP("udp", net.UDPAddrFromAddrPort(netip.AddrPortFrom(local, 0)), net.UDPAddrFromAddrPort(raddr))
	if err != nil {
		return nil, fmt.Errorf("open a UDP socket from %s to %s: %w", local, raddr, err)
	}
	return c, nil
}

func (loopback) ListenUDP(_ context.Context, local netip.AddrPort) (net.PacketConn, error) {
	if local.Addr().Is6() {
		local = netip.AddrPortFrom(netip.AddrFrom4([4]byte{127, 0, 0, 1}), 0)
	}
	c, err := net.ListenUDP("udp", net.UDPAddrFromAddrPort(local))
	if err != nil {
		return nil, fmt.Errorf("open a UDP socket on %s: %w", local, err)
	}
	return c, nil
}

func (loopback) DialTCPFrom(ctx context.Context, local netip.Addr, raddr netip.AddrPort) (net.Conn, error) {
	c, err := (&net.Dialer{LocalAddr: net.TCPAddrFromAddrPort(netip.AddrPortFrom(local, 0))}).DialContext(ctx, "tcp", raddr.String())
	if err != nil {
		return nil, fmt.Errorf("connect to %s from %s: %w", raddr, local, err)
	}
	return c, nil
}

func envelope(src netip.Addr, dst netip.AddrPort) (net.Conn, error) {
	c, err := net.DialUDP("udp", nil, net.UDPAddrFromAddrPort(netip.AddrPortFrom(netip.AddrFrom4([4]byte{127, 0, 0, 1}), dst.Port())))
	if err != nil {
		return nil, fmt.Errorf("open a UDP socket to %s: %w", dst, err)
	}
	local := netip.AddrPortFrom(src, netip.MustParseAddrPort(c.LocalAddr().String()).Port())
	return &enveloped{UDPConn: c, header: script.Envelope(local, dst), local: local}, nil
}

type enveloped struct {
	*net.UDPConn
	header []byte
	local  netip.AddrPort
}

func (c *enveloped) Write(b []byte) (int, error) {
	_, err := c.UDPConn.Write(append(slices.Clip(c.header), b...))
	return len(b), err
}

func (c *enveloped) LocalAddr() net.Addr { return net.UDPAddrFromAddrPort(c.local) }

var home = []netmodel.Iface{{Name: "eth0", Index: 2, Addrs: []netmodel.IfaceAddr{{Prefix: netip.MustParsePrefix("192.168.1.20/24")}}}}

// env is a machine with home's interfaces, no router and no firewall
// reader, whose sockets are loopback's.
func env() netfacts.Env {
	return netfacts.Env{
		Interfaces: func(context.Context) ([]netmodel.Iface, error) { return home, nil },
		Route: func(context.Context, netip.Addr) (netfacts.Route, error) {
			return netfacts.Route{Iface: "eth0"}, nil
		},
		Router6: func(context.Context) (netip.Addr, error) { return netip.Addr{}, nil },
		Sockets: func(context.Context, []uint16) ([]netmodel.Listener, error) { return nil, nil },
		Firewall: func(_ context.Context, _ string, qs []netfacts.Query) ([]netmodel.Rule, error) {
			return make([]netmodel.Rule, len(qs)), nil
		},
		Net:  loopback{},
		Self: func() []netmodel.Listener { return nil },
	}
}

func timings() netfacts.Timings {
	t := netfacts.DefaultTimings()
	t.STUN, t.Gateway, t.ConfirmFloor = 200*time.Millisecond, 200*time.Millisecond, 10*time.Millisecond
	return t
}

func stunSites() scenario.Scenario {
	return scenario.Scenario{
		Name: "stun",
		Nodes: []scenario.Node{
			{Name: "atlas", Setup: scenario.SetupController, Site: "home"},
			{Name: "den", Setup: scenario.SetupJoin, Site: "cell"},
		},
		Network: &scenario.Network{Sites: []scenario.Site{
			{Name: "home", WAN: "public", Address: "203.0.113.9"},
			{Name: "cell", WAN: "cgnat", Address: "203.0.113.50", Gateway: "100.64.12.7", STUN: "timeout"},
		}},
	}
}

// stunServers serves fake-stun's two servers and answers each origin's
// endpoints.network.stun, as the servers list it, and the capture both
// record into.
func stunServers(t *testing.T) (func(origin string) netfacts.Endpoints, faketest.Served) {
	t.Helper()
	s, shared := stunSites(), fake.NewShared()
	origins := faketest.WithOrigins("atlas", "den")
	first := faketest.UDP(t, fakestun.Fake, s, origins, faketest.WithShared(shared))
	second := faketest.UDP(t, fakestun.Second, s, origins, faketest.WithShared(shared))
	return func(origin string) netfacts.Endpoints {
		var e node.EndpointsBlock
		fakestun.Fake.Endpoints(&e, fake.Address{AddrPort: first.Sockets[origin]})
		fakestun.Second.Endpoints(&e, fake.Address{AddrPort: second.Sockets[origin]})
		return e.Network
	}, first
}

// watchedRead is a Read of a Node on host with endpoints e once its watch,
// told pin and named6, published.
func watchedRead(t *testing.T, host netfacts.Env, e netfacts.Endpoints, pin netip.Addr, named6 []netip.Addr) (netmodel.NetworkFacts, *holder) {
	t.Helper()
	intent := &netv1.Intent{Watch: true, IntervalMs: time.Hour.Milliseconds(), StableIpv6: pin.AsSlice()}
	for _, a := range named6 {
		intent.Named6 = append(intent.Named6, a.AsSlice())
	}
	n := netfacts.New(netfacts.Config{Local: storagetest.Local(t, netfacts.Schema()), Env: host, Endpoints: e, Timings: timings(), Rules: netmodel.Rules{DocumentationGlobal: true}, Log: slog.New(slog.DiscardHandler)})
	h := watch(t, n)
	h.intents <- intent
	awaitFacts(t, h)
	f, err := n.Facts(t.Context(), nil, time.Hour, false)
	if err != nil {
		t.Fatal(err)
	}
	return f, h
}

// withIPv6 is home with addrs on eth0, each with flags, but a ::abcd
// address is temporary.
func withIPv6(flags netmodel.Tri, addrs ...string) []netmodel.Iface {
	ifaces := slices.Clone(home)
	ifaces[0].Addrs = slices.Clone(ifaces[0].Addrs)
	for _, a := range addrs {
		temporary := flags
		if strings.HasSuffix(a, "abcd") {
			temporary = netmodel.Yes
		}
		ifaces[0].Addrs = append(ifaces[0].Addrs, netmodel.IfaceAddr{Prefix: netip.PrefixFrom(netip.MustParseAddr(a), 64), Temporary: temporary, Deprecated: flags})
	}
	return ifaces
}

// answer6 is an IPv6 STUN answer by its server's index in the STUN list.
type answer6 struct {
	server        int
	local, mapped netip.Addr
}

// answers6 is each answer in answers, each of which must have mapped the
// port it left from.
func answers6(t *testing.T, servers endpoint.Optional, answers []netmodel.STUN6Answer) []answer6 {
	t.Helper()
	var out []answer6
	for _, a := range answers {
		if a.Err != netmodel.STUNNone || a.Local.Port() != a.Mapped.Port() {
			t.Errorf("IPv6 answer %+v, want one that maps the port it left from", a)
		}
		out = append(out, answer6{slices.IndexFunc(servers, func(s endpoint.HostPort) bool { return s.String() == a.Server }), a.Local.Addr(), a.Mapped.Addr()})
	}
	return out
}

// A watched pass asks each server over IPv4, and over IPv6 from the pick,
// the Stable IPv6 address and the addresses the intent names, or unbound
// while flags are Unknown. A server listed with no IPv6 address is asked
// over IPv4 only.
func TestAWatchedReadAsksEachSTUNServer(t *testing.T) {
	endpoints, _ := stunServers(t)
	router6 := netip.MustParseAddr("fe80::1%eth0")
	for _, c := range []struct {
		name   string
		origin string
		ifaces []netmodel.Iface
		pin    netip.Addr
		named6 []netip.Addr
		only4  bool
		want   []netip.AddrPort
		err    netmodel.STUNError
		class  netmodel.Class4
		want6  []answer6
		class6 netmodel.Class6
		pick6  netip.Addr
	}{
		{name: "IPv4 only", origin: "atlas", ifaces: home, want: []netip.AddrPort{netip.MustParseAddrPort("203.0.113.9:50000"), netip.MustParseAddrPort("203.0.113.9:50000")}, class: netmodel.BehindRouter, class6: netmodel.Class6None},
		{name: "a site that plays a timeout", origin: "den", ifaces: home, want: []netip.AddrPort{{}, {}}, err: netmodel.STUNTimeout, class: netmodel.Class4Unknown, class6: netmodel.Class6None},
		{
			name: "IPv6 from the pick", origin: "atlas", ifaces: withIPv6(netmodel.No, "2001:db8:1::20", "2001:db8:1::abcd"),
			want:  []netip.AddrPort{netip.MustParseAddrPort("203.0.113.9:50000"), netip.MustParseAddrPort("203.0.113.9:50000")},
			class: netmodel.BehindRouter,
			want6: []answer6{
				{1, netip.MustParseAddr("2001:db8:1::20"), netip.MustParseAddr("2001:db8:1::20")},
				{3, netip.MustParseAddr("2001:db8:1::20"), netip.MustParseAddr("2001:db8:1::20")},
			},
			class6: netmodel.Global6, pick6: netip.MustParseAddr("2001:db8:1::20"),
		},
		{
			name: "IPv6 also from the Stable IPv6 address and named6", origin: "atlas", ifaces: withIPv6(netmodel.No, "2001:db8:1::20", "2001:db8:1::30", "2001:db8:1::abcd"),
			pin:    netip.MustParseAddr("2001:db8:1::30"),
			named6: []netip.Addr{netip.MustParseAddr("2001:db8:1::abcd"), netip.MustParseAddr("2001:db8:9::1")},
			want:   []netip.AddrPort{netip.MustParseAddrPort("203.0.113.9:50000"), netip.MustParseAddrPort("203.0.113.9:50000")},
			class:  netmodel.BehindRouter,
			want6: []answer6{
				{1, netip.MustParseAddr("2001:db8:1::20"), netip.MustParseAddr("2001:db8:1::20")},
				{1, netip.MustParseAddr("2001:db8:1::30"), netip.MustParseAddr("2001:db8:1::30")},
				{1, netip.MustParseAddr("2001:db8:1::abcd"), netip.MustParseAddr("2001:db8:1::abcd")},
				{3, netip.MustParseAddr("2001:db8:1::20"), netip.MustParseAddr("2001:db8:1::20")},
				{3, netip.MustParseAddr("2001:db8:1::30"), netip.MustParseAddr("2001:db8:1::30")},
				{3, netip.MustParseAddr("2001:db8:1::abcd"), netip.MustParseAddr("2001:db8:1::abcd")},
			},
			class6: netmodel.Global6, pick6: netip.MustParseAddr("2001:db8:1::20"),
		},
		{
			name: "IPv6 unbound while flags are Unknown, from the server that has IPv6", origin: "atlas", ifaces: withIPv6(netmodel.Unknown, "2001:db8:1::20"), only4: true,
			want:   []netip.AddrPort{netip.MustParseAddrPort("203.0.113.9:50000"), netip.MustParseAddrPort("203.0.113.9:50000")},
			class:  netmodel.BehindRouter,
			want6:  []answer6{{1, source6, source6}},
			class6: netmodel.Global6,
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			e := endpoints(c.origin)
			if c.only4 {
				e.STUN = e.STUN[:3]
			}
			host := env()
			host.Interfaces = func(context.Context) ([]netmodel.Iface, error) { return c.ifaces, nil }
			host.Router6 = func(context.Context) (netip.Addr, error) { return router6, nil }
			f, h := watchedRead(t, host, e, c.pin, c.named6)
			var want []netmodel.STUNAnswer
			for i, m := range c.want {
				want = append(want, netmodel.STUNAnswer{Server: e.STUN[2*i].String(), Mapped: m, Err: c.err})
			}
			if !f.Watched || !reflect.DeepEqual(f.STUN, want) {
				t.Errorf("STUN answers %+v (watched %t), want %+v", f.STUN, f.Watched, want)
			}
			if got6 := answers6(t, e.STUN, f.STUN6); !slices.Equal(got6, c.want6) || f.Class6 != c.class6 || f.Pick6 != c.pick6 || f.Gateway.Addr6 != router6 {
				t.Errorf("IPv6 answers %v, class %v, pick %v, router %v; want %v, %v, %v, %v", got6, f.Class6, f.Pick6, f.Gateway.Addr6, c.want6, c.class6, c.pick6, router6)
			}
			s, err := netmodel.ParseSummary(h.published()[0])
			if err != nil || s.Class != c.class {
				t.Errorf("published class %v, %v; want %v", s.Class, err, c.class)
			}
		})
	}
}

// Reads share the last pass while it is younger than max_age; a local
// Read, or any Read once the intent stops the watch, sends nothing. A
// local Read while watching carries the last pass's STUN answers and
// router.
func TestReadsShareAPassAndALocalReadSendsNothing(t *testing.T) {
	endpoints, stun := stunServers(t)
	n := netfacts.New(netfacts.Config{Local: storagetest.Local(t, netfacts.Schema()), Env: env(), Endpoints: endpoints("atlas"), Timings: timings(), Rules: netmodel.Rules{DocumentationGlobal: true}, Log: slog.New(slog.DiscardHandler)})
	h := watch(t, n)
	h.intents <- &netv1.Intent{Watch: true, IntervalMs: time.Hour.Milliseconds()}
	awaitFacts(t, h)
	sent := len(stun.Records(t))
	for _, c := range []struct {
		name    string
		maxAge  time.Duration
		local   bool
		stop    bool
		sends   int
		watched bool
		stun    int
	}{
		{"a Read inside max_age", time.Hour, false, false, 0, true, 2},
		{"a Read with no max_age", 0, false, false, 2, true, 2},
		{"a local Read", 0, true, false, 0, false, 2},
		{"a Read once the watch stops", 0, false, true, 0, false, 0},
	} {
		if c.stop {
			h.intents <- &netv1.Intent{}
			awaitFacts(t, h)
		}
		f, err := n.Facts(t.Context(), []uint16{8484}, c.maxAge, c.local)
		got := len(stun.Records(t)) - sent
		sent += got
		if err != nil || got != c.sends || f.Watched != c.watched || len(f.STUN) != c.stun {
			t.Errorf("%s sent %d STUN requests and read watched %t with %d STUN answers, %v; want %d, %t and %d",
				c.name, got, f.Watched, len(f.STUN), err, c.sends, c.watched, c.stun)
		}
	}
	if last := h.published(); last[len(last)-1].GetWatched() {
		t.Error("the watch stopped without publishing that it doesn't watch")
	}
}

// The watch publishes a change only once it held for the wait, never a
// flap inside it nor a temporary address's swap, and passes no more once
// told not to watch.
func TestTheWatchPublishesAChangeThatHeld(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var mu sync.Mutex
		prefix, temporary, reads := netip.MustParsePrefix("2001:db8:1::1/64"), uint16(0xabcd), 0
		e := env()
		e.Interfaces = func(context.Context) ([]netmodel.Iface, error) {
			mu.Lock()
			defer mu.Unlock()
			reads++
			b := prefix.Masked().Addr().As16()
			binary.BigEndian.PutUint16(b[14:], temporary)
			return []netmodel.Iface{{Name: "eth0", Addrs: []netmodel.IfaceAddr{
				{Prefix: prefix, Temporary: netmodel.No, Deprecated: netmodel.No},
				{Prefix: netip.PrefixFrom(netip.AddrFrom16(b), 64), Temporary: netmodel.Yes, Deprecated: netmodel.No},
			}}}, nil
		}
		set := func(p string) {
			mu.Lock()
			prefix = netip.PrefixFrom(netip.MustParsePrefix(p).Addr().Next(), 64)
			mu.Unlock()
		}
		swap := func() {
			mu.Lock()
			temporary = 0xbeef
			mu.Unlock()
		}
		epoch := time.Now()
		n := netfacts.New(netfacts.Config{Local: storagetest.Local(t, netfacts.Schema()), Env: e, Timings: netfacts.DefaultTimings(), Rules: netmodel.Rules{DocumentationGlobal: true}, Log: slog.New(slog.DiscardHandler)})
		h := watch(t, n)
		h.intents <- &netv1.Intent{Watch: true, IntervalMs: time.Minute.Milliseconds(), WaitMs: (30 * time.Second).Milliseconds(), Stun: &netv1.StunList{}}
		a, b, c := "2001:db8:1::/64", "2001:db8:2::/64", "2001:db8:3::/64"
		for _, step := range []struct {
			at   time.Duration
			do   func()
			want []string
		}{
			{29 * time.Second, nil, nil},
			{31 * time.Second, nil, []string{a}},
			{90 * time.Second, func() { set(b) }, []string{a}},
			{130 * time.Second, func() { set(a) }, []string{a}},
			{160 * time.Second, nil, []string{a}},
			{210 * time.Second, func() { set(c) }, []string{a}},
			{271 * time.Second, nil, []string{a, c}},
			{280 * time.Second, swap, []string{a, c}},
			{340 * time.Second, nil, []string{a, c}},
			{350 * time.Second, func() { h.intents <- &netv1.Intent{} }, []string{a, c, "unwatched"}},
		} {
			time.Sleep(time.Until(epoch.Add(step.at)))
			if step.do != nil {
				step.do()
			}
			synctest.Wait()
			if got := prefixes(t, h); !reflect.DeepEqual(got, step.want) {
				t.Fatalf("at %v published %v, want %v", step.at, got, step.want)
			}
		}
		mu.Lock()
		before := reads
		mu.Unlock()
		time.Sleep(time.Hour)
		synctest.Wait()
		mu.Lock()
		defer mu.Unlock()
		if reads != before {
			t.Errorf("the watch passed %d times after it stopped, want none", reads-before)
		}
	})
}

// prefixes is each summary h published: its first IPv6 prefix, or
// unwatched.
func prefixes(t *testing.T, h *holder) []string {
	t.Helper()
	var out []string
	for _, f := range h.published() {
		s, err := netmodel.ParseSummary(f)
		if err != nil {
			t.Fatal(err)
		}
		p := "unwatched"
		if s.Watched {
			p = s.Prefix6[0].String()
		}
		out = append(out, p)
	}
	return out
}
