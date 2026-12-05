package link_test

import (
	"bytes"
	"context"
	"log/slog"
	"net"
	"net/netip"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/jatassi/slipstream/fakes/fault"
	"github.com/jatassi/slipstream/internal/link"
	"github.com/jatassi/slipstream/internal/link/linktest"
	linkv1 "github.com/jatassi/slipstream/internal/pb/slipstream/link/v1"
)

type dial struct {
	at   time.Duration
	addr string
	// from is the source a dial named, empty for an unbound one.
	from string
}

// recorder notes when each dial starts, counted from its creation.
type recorder struct {
	link.Network
	start time.Time
	mu    sync.Mutex
	dials []dial
}

func (r *recorder) note(d dial) {
	r.mu.Lock()
	defer r.mu.Unlock()
	d.at = time.Since(r.start)
	r.dials = append(r.dials, d)
}

func (r *recorder) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	r.note(dial{addr: address})
	return r.Network.DialContext(ctx, network, address)
}

func (r *recorder) DialFrom(ctx context.Context, network string, local netip.Addr, address string) (net.Conn, error) {
	r.note(dial{addr: address, from: local.String()})
	return r.Network.DialFrom(ctx, network, local, address)
}

func (r *recorder) seen() []dial {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.dials)
}

var (
	controller6 = netip.MustParseAddr("fd00::2")
	worker6     = netip.MustParseAddr("fd00::3")
	// stable6 is the Worker's second IPv6 address, which its IPv6 dials
	// leave from only when Dialing names it.
	stable6 = netip.MustParseAddr("fd00::13")
)

// dualStack is a Controller and a Worker with both families, the Worker
// dialing through a recorder.
func dualStack(t *testing.T) (n *fault.Network, controller, worker *linktest.Node, dials *recorder) {
	n = fault.NewNetwork()
	dials = &recorder{start: time.Now()}
	controller = linktest.Start(t, n, "controller", []netip.Addr{controller6, linktest.ControllerAddr}, linktest.Side{})
	worker = linktest.Start(t, n, "worker", []netip.Addr{worker6, stable6, linktest.WorkerAddr}, linktest.Side{
		Net: func(h *fault.Host) link.Network { dials.Network = h; return dials },
	})
	controller.Trust.Set(worker.Key, link.Pinned{})
	worker.Trust.Set(controller.Key, link.Pinned{})
	return n, controller, worker, dials
}

// Each row has the Worker keep the Controller, which listens on both
// families, and reads the dials of the first 5 s and the session they
// made, if any.
func TestTheRaceDialsTheFamiliesAndSourceItIsSet(t *testing.T) {
	v6, v4 := "[fd00::2]:8485", "127.0.0.2:8485"
	for _, tc := range []struct {
		name    string
		dialing link.Dialing
		stall6  bool
		dials   []dial
		local   netip.Addr
		remote  string
	}{
		{name: "IPv6 stalls and IPv4 joins after fallback_delay", stall6: true, dials: []dial{{0, v6, ""}, {300 * time.Millisecond, v4, ""}}, local: linktest.WorkerAddr, remote: v4},
		{name: "IPv6 connects and IPv4 is never dialed", dials: []dial{{0, v6, ""}}, local: worker6, remote: v6},
		{name: "IPv4 only", dialing: link.Dialing{Family: link.FamilyIPv4}, dials: []dial{{0, v4, ""}}, local: linktest.WorkerAddr, remote: v4},
		{name: "IPv6 only, stalled", dialing: link.Dialing{Family: link.FamilyIPv6}, stall6: true, dials: []dial{{0, v6, ""}}},
		{name: "IPv6 leaves from the stable address", dialing: link.Dialing{Source6: stable6}, dials: []dial{{0, v6, "fd00::13"}}, local: stable6, remote: v6},
		{name: "IPv6 leaves from the pick while no stable address is set", dialing: link.Dialing{Pick: func() netip.Addr { return stable6 }}, dials: []dial{{0, v6, "fd00::13"}}, local: stable6, remote: v6},
		{name: "the stable address wins over the pick", dialing: link.Dialing{Source6: stable6, Pick: func() netip.Addr { return worker6 }}, dials: []dial{{0, v6, "fd00::13"}}, local: stable6, remote: v6},
		{
			name:    "a stable address the host doesn't hold fails IPv6 and IPv4 joins at once",
			dialing: link.Dialing{Source6: netip.MustParseAddr("fd00::99")},
			dials:   []dial{{0, v6, "fd00::99"}, {0, v4, ""}},
			local:   linktest.WorkerAddr,
			remote:  v4,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				n, controller, worker, dials := dualStack(t)
				if tc.stall6 {
					for _, from := range []netip.Addr{worker6, stable6} {
						if _, err := n.Path(from, controller6).Set(fault.Rule{Fault: fault.Stall{}}); err != nil {
							t.Fatal(err)
						}
					}
				}
				worker.SetDialing(tc.dialing)
				worker.Keep(controller.Target())
				time.Sleep(5 * time.Second)
				if got := dials.seen(); !slices.Equal(got, tc.dials) {
					t.Fatalf("dials %v, want %v", got, tc.dials)
				}
				expectRunning(t, worker.State(controller.Key), tc.local, tc.remote)
			})
		})
	}
}

// expectRunning checks st is Live from local to remote, or with remote
// empty, that it isn't Live.
func expectRunning(t *testing.T, st link.State, local netip.Addr, remote string) {
	t.Helper()
	live, ok := st.(link.Live)
	switch {
	case remote == "" && ok:
		t.Fatalf("a session went live from %v", live.Local)
	case remote == "":
	case !ok:
		t.Fatal("no session went live")
	case live.Local.Addr() != local || live.Remote.String() != remote:
		t.Fatalf("the session runs %v to %v, want from %v to %s", live.Local, live.Remote, local, remote)
	}
}

// After a drop the Worker re-dials once the first draw from its link
// stream has passed, and a Welcome resets the attempt count.
func TestRedialAfterADrop(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		dials := &recorder{start: time.Now()}
		n := fault.NewNetwork()
		controller := linktest.Start(t, n, "controller", []netip.Addr{linktest.ControllerAddr}, linktest.Side{})
		worker := linktest.Start(t, n, "worker", []netip.Addr{linktest.WorkerAddr}, linktest.Side{
			Net: func(h *fault.Host) link.Network { dials.Network = h; return dials },
		})
		controller.Trust.Set(worker.Key, link.Pinned{})
		worker.Trust.Set(controller.Key, link.Pinned{})
		changes := worker.Subscribe(t.Context())
		worker.Keep(controller.Target())
		linktest.AwaitLive(t, changes, controller.Key)

		path := n.Path(linktest.WorkerAddr, linktest.ControllerAddr)
		if _, err := path.Set(fault.Rule{Fault: fault.Stall{}}); err != nil {
			t.Fatal(err)
		}
		if c := <-changes; c.State != (link.Down{}) {
			t.Fatalf("after the stall the Worker saw %+v", c)
		}
		down := time.Since(dials.start)
		path.Clear("")
		linktest.AwaitLive(t, changes, controller.Key)
		got := dials.seen()
		if want := []dial{{0, "127.0.0.2:8485", ""}, {35*time.Second + 580305161, "127.0.0.2:8485", ""}}; down != 35*time.Second || !slices.Equal(got, want) {
			t.Fatalf("down at %v, dials %v", down, got)
		}
	})
}

// recordLog keeps every record's message and error.
type recordLog struct {
	mu   sync.Mutex
	logs []string
}

func (r *recordLog) Enabled(context.Context, slog.Level) bool { return true }
func (r *recordLog) WithAttrs([]slog.Attr) slog.Handler       { return r }
func (r *recordLog) WithGroup(string) slog.Handler            { return r }
func (r *recordLog) Handle(_ context.Context, rec slog.Record) error {
	line := rec.Message
	rec.Attrs(func(a slog.Attr) bool {
		if a.Key == "err" {
			line += ": " + a.Value.String()
		}
		return true
	})
	r.mu.Lock()
	r.logs = append(r.logs, line)
	r.mu.Unlock()
	return nil
}

func (r *recordLog) lines() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.logs)
}

func (r *recordLog) warnings() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.DeleteFunc(slices.Clone(r.logs), func(s string) bool { return s[:len("link refused")] != "link refused" })
}

// A superseded Controller that keeps dialing its old Worker gets Hello
// answered with the new key, backs off at redial_max and logs it once.
func TestSupersededHelloBacksOffAtRedialMaxAndLogsOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		log := &recordLog{}
		dials := &recorder{start: time.Now()}
		n := fault.NewNetwork()
		replacement := link.NewPrivateKey([32]byte{7}).Public()
		worker := linktest.Start(t, n, "worker", []netip.Addr{linktest.WorkerAddr}, linktest.Side{})
		old := linktest.Start(t, n, "controller", []netip.Addr{linktest.ControllerAddr}, linktest.Side{
			Log: slog.New(log),
			Net: func(h *fault.Host) link.Network { dials.Network = h; return dials },
		})
		worker.Trust.Set(old.Key, link.Superseded{By: replacement, Addresses: addresses(t, "127.0.0.9:8485")})
		old.Trust.Set(worker.Key, link.Pinned{})
		old.Keep(worker.Target())
		time.Sleep(3 * time.Minute)

		want := []string{"link refused: the peer reported that key " + replacement.Fingerprint() + " superseded this Node"}
		if got := log.warnings(); !slices.Equal(got, want) {
			t.Fatalf("warnings %q, want %q", got, want)
		}
		if got := dials.seen(); !slices.Equal(got, []dial{
			{0, "127.0.0.3:8485", ""},
			{52304516711, "127.0.0.3:8485", ""},
			{101256348671, "127.0.0.3:8485", ""},
			{153521574840, "127.0.0.3:8485", ""},
		}) {
			t.Fatalf("dials %v", got)
		}
		if got := old.State(worker.Key); got != (link.Down{}) {
			t.Fatalf("the superseded Controller sees %+v", got)
		}
	})
}

// A Worker that comes back under the same key while the Controller still
// holds its old, half-open session replaces it: the Controller goes from
// the old session to the new one without a Down between.
func TestNewerSessionClosesTheOlder(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := linktest.New(t, linktest.Side{}, linktest.Side{})
		changes := p.Controller.Subscribe(t.Context())
		p.Connect(t)
		if _, err := p.Net.Path(linktest.WorkerAddr, linktest.ControllerAddr).Set(fault.Rule{Fault: fault.Stall{}}); err != nil {
			t.Fatal(err)
		}

		again := linktest.Start(t, p.Net, "worker", []netip.Addr{netip.MustParseAddr("127.0.0.4")}, linktest.Side{})
		again.Trust.Set(p.Controller.Key, link.Pinned{})
		again.Keep(p.Controller.Target())
		first, next := <-changes, <-changes
		synctest.Wait()

		old, ok := first.State.(link.Live)
		second, ok2 := next.State.(link.Live)
		if !ok || !ok2 || old.Remote != netip.MustParseAddrPort("127.0.0.3:49152") || second.Remote != netip.MustParseAddrPort("127.0.0.4:49153") {
			t.Fatalf("the Controller saw %+v then %+v", first, next)
		}
		if got := p.Controller.State(p.Worker.Key); got != second {
			t.Fatalf("the Controller settled on %+v", got)
		}
		select {
		case c := <-changes:
			t.Fatalf("after the new session the Controller saw %+v", c)
		default:
		}
	})
}

// Keeping a Target whose key the peer does not hold dials, finds another
// key and stays Down, logging why at Debug.
func TestKeepRefusesAPeerHoldingAnotherKey(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		log := &recordLog{}
		n := fault.NewNetwork()
		controller := linktest.Start(t, n, "controller", []netip.Addr{linktest.ControllerAddr}, linktest.Side{})
		worker := linktest.Start(t, n, "worker", []netip.Addr{linktest.WorkerAddr}, linktest.Side{Log: slog.New(log)})
		controller.Trust.Set(worker.Key, link.Pinned{})
		pinned := link.NewPrivateKey([32]byte{9}).Public()
		worker.Keep(link.Target{Key: pinned, Addresses: controller.Target().Addresses})
		synctest.Wait()
		want := []string{"link dial failed: handshake with 127.0.0.2:8485: peer key " + controller.Key.Fingerprint() + " isn't the pinned key " + pinned.Fingerprint()}
		if got := log.lines(); !slices.Equal(got, want) {
			t.Fatalf("the Worker logged %q, want %q", got, want)
		}
		if got := worker.State(pinned); got != (link.Down{}) {
			t.Fatalf("the Worker sees %+v for the pinned key, want Down", got)
		}
	})
}

// drain is every Change queued on changes, once the bubble is idle.
func drain(changes <-chan link.Change) []link.Change {
	var got []link.Change
	for {
		synctest.Wait()
		select {
		case c := <-changes:
			got = append(got, c)
		default:
			return got
		}
	}
}

// When each side keeps the other, both dial at once, and over a 20 ms path
// each side welcomes the two sessions in its own order. Both keep the
// session the lower key dialed and close the other, so neither dials
// again: they settle on that session and stay on it. The lower key's side
// may first welcome the other session and see it end before its own
// dial's Welcome arrives, which is one Down, not a redial. The race runs
// eight times, since the order of goroutines at one instant varies.
func TestBothSidesKeepOneSession(t *testing.T) {
	for range 8 {
		bothSidesKeep(t)
	}
}

func bothSidesKeep(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		atC, atW := &recorder{start: time.Now()}, &recorder{start: time.Now()}
		p := linktest.New(t,
			linktest.Side{Net: func(h *fault.Host) link.Network { atC.Network = h; return atC }},
			linktest.Side{Net: func(h *fault.Host) link.Network { atW.Network = h; return atW }},
		)
		for _, path := range []*fault.Plan{p.Net.Path(linktest.WorkerAddr, linktest.ControllerAddr), p.Net.Path(linktest.ControllerAddr, linktest.WorkerAddr)} {
			if _, err := path.Set(fault.Rule{Fault: fault.Latency(20 * time.Millisecond)}); err != nil {
				t.Fatal(err)
			}
		}
		atController, atWorker := p.Controller.Subscribe(t.Context()), p.Worker.Subscribe(t.Context())
		p.Controller.Keep(p.Worker.Target())
		p.Worker.Keep(p.Controller.Target())
		time.Sleep(time.Minute)
		if c, w := len(atC.seen()), len(atW.seen()); c != 1 || w != 1 {
			t.Fatalf("the Controller dialed %d times and the Worker %d, want once each", c, w)
		}

		c, cok := p.Controller.State(p.Worker.Key).(link.Live)
		w, wok := p.Worker.State(p.Controller.Key).(link.Live)
		if !cok || !wok || c.Local != w.Remote || c.Remote != w.Local {
			t.Fatalf("the Controller sees %+v and the Worker %+v, want one live session", p.Controller.State(p.Worker.Key), p.Worker.State(p.Controller.Key))
		}
		workerLower := bytes.Compare(p.Worker.Key[:], p.Controller.Key[:]) < 0
		if w.Dialed != workerLower || c.Dialed == w.Dialed {
			t.Fatalf("the Worker dialed the live session: %v, the Controller: %v; want the lower key's side, and the Worker's key is lower: %v", w.Dialed, c.Dialed, workerLower)
		}

		drain(atController)
		drain(atWorker)
		time.Sleep(3 * time.Minute)
		if got := [2][]link.Change{drain(atController), drain(atWorker)}; len(got[0])+len(got[1]) > 0 {
			t.Fatalf("after settling the Controller saw %+v and the Worker %+v", got[0], got[1])
		}
		if p.Controller.State(p.Worker.Key) != c || p.Worker.State(p.Controller.Key) != w {
			t.Fatal("the session changed without a Change")
		}
	})
}

// Reset closes the live session and leaves the keeper, so the Worker
// dials again, whichever side resets.
func TestResetRedialsAKeptPeer(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := linktest.New(t, linktest.Side{}, linktest.Side{})
		changes := p.Worker.Subscribe(t.Context())
		p.Worker.Keep(p.Controller.Target())
		first := linktest.AwaitLive(t, changes, p.Controller.Key)
		for _, reset := range []func(){
			func() { p.Controller.Reset(p.Worker.Key) },
			func() { p.Worker.Reset(p.Controller.Key) },
		} {
			reset()
			if c := <-changes; c.State != (link.Down{}) {
				t.Fatalf("after Reset the Worker saw %+v, want Down", c)
			}
			again := linktest.AwaitLive(t, changes, p.Controller.Key)
			if again.Local == first.Local {
				t.Fatalf("the Worker came back on %v, the session Reset closed", again.Local)
			}
			first = again
		}
	})
}

// A kept peer that refuses Hello leaves the key Down with the reason, in
// one Change however often the keeper dials again. A Welcome clears it,
// and so does Drop.
func TestRefusedHelloIsDownWithTheReason(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := linktest.New(t, linktest.Side{}, linktest.Side{})
		p.Controller.Trust.Set(p.Worker.Key, link.Pairing{})
		changes := p.Worker.Subscribe(t.Context())
		p.Worker.Keep(p.Controller.Target())
		time.Sleep(3 * time.Minute)
		refused := link.Down{Refused: linkv1.RefusedReason_REFUSED_REASON_UNKNOWN_KEY}
		if got := drain(changes); !slices.Equal(got, []link.Change{{Key: p.Controller.Key, State: refused}}) {
			t.Fatalf("the Worker saw %+v, want one Change to %+v", got, refused)
		}
		if got := p.Worker.State(p.Controller.Key); got != refused {
			t.Fatalf("the Worker sees %+v, want %+v", got, refused)
		}

		p.Controller.Trust.Set(p.Worker.Key, link.Pinned{})
		linktest.AwaitLive(t, changes, p.Controller.Key)
		p.Controller.Reset(p.Worker.Key)
		if c := <-changes; c.State != (link.Down{}) {
			t.Fatalf("after a Welcome the session's end is %+v, want Down with no reason", c)
		}

		p.Controller.Trust.Set(p.Worker.Key, link.Pairing{})
		p.Worker.Reset(p.Controller.Key)
		time.Sleep(3 * time.Minute)
		if got := p.Worker.State(p.Controller.Key); got != refused {
			t.Fatalf("refused again, the Worker sees %+v", got)
		}
		drain(changes)
		p.Worker.Drop(p.Controller.Key)
		if got := drain(changes); !slices.Equal(got, []link.Change{{Key: p.Controller.Key, State: link.Down{}}}) {
			t.Fatalf("after Drop the Worker saw %+v, want one Change to Down", got)
		}
	})
}

// osNet is the OS network, as the Node's composition root passes it.
type osNet struct{}

func (osNet) Listen(network, address string) (net.Listener, error) {
	return new(net.ListenConfig).Listen(context.Background(), network, address) //nolint:wrapcheck // the OS's own error
}

func (osNet) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	return new(net.Dialer).DialContext(ctx, network, address) //nolint:wrapcheck // the OS's own error
}

func (osNet) DialFrom(ctx context.Context, network string, local netip.Addr, address string) (net.Conn, error) {
	d := net.Dialer{LocalAddr: net.TCPAddrFromAddrPort(netip.AddrPortFrom(local, 0))}
	return d.DialContext(ctx, network, address) //nolint:wrapcheck // the OS's own error
}

// serveOS serves n's link on an OS listener at address and returns its
// address.
func serveOS(t *testing.T, n *linktest.Node, network, address string) (netip.AddrPort, error) {
	ln, err := osNet{}.Listen(network, address)
	if err != nil {
		return netip.AddrPort{}, err
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	serve := n.Serve(ln)
	go func() { done <- serve(ctx) }()
	t.Cleanup(func() {
		cancel()
		if err := <-done; err != nil {
			t.Errorf("serve: %v", err)
		}
	})
	return netip.MustParseAddrPort(ln.Addr().String()), nil
}

// The Worker dials over the OS network to a Controller on 127.0.0.1 and,
// where the host has IPv6, on ::1. A Worker whose stable address is ::1
// connects from it over IPv6. A stable address the host doesn't hold
// fails the IPv6 leg, and IPv4 connects in its place, never IPv6 unbound.
// On a host with no IPv6 both connect over IPv4.
func TestDialFromLeavesFromTheStableAddress(t *testing.T) {
	loopback6 := netip.IPv6Loopback()
	for _, tc := range []struct {
		name   string
		source netip.Addr
		ipv6   bool
	}{
		{name: "the stable address", source: loopback6, ipv6: true},
		{name: "an address the host doesn't hold", source: netip.MustParseAddr("2001:db8::5")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := linktest.New(t, linktest.Side{}, linktest.Side{Net: func(*fault.Host) link.Network { return osNet{} }})
			v4, err := serveOS(t, p.Controller, "tcp4", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			v6, err := serveOS(t, p.Controller, "tcp6", "[::1]:0")
			has6 := err == nil
			if !has6 {
				v6 = netip.AddrPortFrom(loopback6, v4.Port())
			}
			changes := p.Worker.Subscribe(t.Context())
			p.Worker.SetDialing(link.Dialing{Source6: tc.source})
			p.Worker.Keep(link.Target{Key: p.Controller.Key, Addresses: addresses(t, v6.String(), v4.String())})
			live := linktest.AwaitLive(t, changes, p.Controller.Key)
			want := v4.Addr()
			if tc.ipv6 && has6 {
				want = loopback6
			}
			if live.Local.Addr() != want {
				t.Fatalf("the session runs from %v to %v, want from %v", live.Local, live.Remote, want)
			}
		})
	}
}
