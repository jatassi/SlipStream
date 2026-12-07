package relaying_test

import (
	"context"
	"crypto/ed25519"
	"encoding/binary"
	"io"
	"iter"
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
	"github.com/jatassi/slipstream/internal/netmodel"
	linkv1 "github.com/jatassi/slipstream/internal/pb/slipstream/link/v1"
	relayingv1 "github.com/jatassi/slipstream/internal/pb/slipstream/relaying/v1"
	"github.com/jatassi/slipstream/internal/relaying"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/storage"
)

// opened is one Forward stream the relay opened: its header and the
// target's end of it.
type opened struct {
	to  link.Key
	hdr link.Forward
	end net.Conn
}

// fakeLink hands each Forward the relay opens to the test, and keeps the
// splice admission the relay set.
type fakeLink struct {
	opened chan opened
	mu     sync.Mutex
	admit  link.SpliceAdmit
}

func newFakeLink() *fakeLink { return &fakeLink{opened: make(chan opened, 8)} }

func (l *fakeLink) OpenForward(_ context.Context, to link.Key, f link.Forward) (link.Stream, error) {
	near, far := net.Pipe()
	l.opened <- opened{to: to, hdr: f, end: far}
	return stream{near}, nil
}

func (l *fakeLink) RelaySplices(admit link.SpliceAdmit) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.admit = admit
}

func (l *fakeLink) splices() link.SpliceAdmit {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.admit
}

func (*fakeLink) State(link.Key) link.State  { return link.Down{} }
func (*fakeLink) SetRelays(link.Relays)      {}
func (*fakeLink) UseRelay() (release func()) { return func() {} }

type stream struct{ net.Conn }

func (s stream) Reset() error { return s.Close() } //nolint:wrapcheck // the pipe's own Close

// holder sends the intents a test gives it and keeps the latest facts.
type holder struct {
	intents chan *relayingv1.Intent
	facts   chan *relayingv1.Facts
}

func newHolder() *holder {
	return &holder{intents: make(chan *relayingv1.Intent), facts: make(chan *relayingv1.Facts, 64)}
}

func (h *holder) Intent(ctx context.Context) iter.Seq[role.Snapshot[*relayingv1.Intent]] {
	return func(yield func(role.Snapshot[*relayingv1.Intent]) bool) {
		for {
			select {
			case <-ctx.Done():
				return
			case in := <-h.intents:
				if !yield(role.Snapshot[*relayingv1.Intent]{Intent: in, Standing: role.Live}) {
					return
				}
			}
		}
	}
}

func (h *holder) SetFacts(f *relayingv1.Facts) { h.facts <- f }

func (*holder) Report(context.Context, *storage.Tx[storage.Local], *relayingv1.Result) error {
	return nil
}

func key(t *testing.T, seed byte) link.Key {
	t.Helper()
	pub, _ := ed25519.NewKeyFromSeed(slices.Repeat([]byte{seed}, ed25519.SeedSize)).Public().(ed25519.PublicKey)
	k, err := link.KeyFromBytes(pub)
	if err != nil {
		t.Fatal(err)
	}
	return k
}

type forward struct {
	id        byte
	transport linkv1.Transport
	public    uint16
	target    link.Key
}

func intent(admit []link.Key, fs ...forward) *relayingv1.Intent {
	in := &relayingv1.Intent{}
	for _, f := range fs {
		in.Forwards = append(in.Forwards, &relayingv1.Forward{
			ForwardId: slices.Repeat([]byte{f.id}, 16), Transport: f.transport, Public: uint32(f.public), Target: f.target[:],
		})
	}
	for _, k := range admit {
		in.Admit = append(in.Admit, k[:])
	}
	return in
}

// relay runs a Relay on n until the test ends or stop is called.
type relay struct {
	*relaying.Relay
	link  *fakeLink
	hold  *holder
	stop  context.CancelFunc
	ended chan struct{}
}

func runRelay(t *testing.T, n relaying.Net, timings relaying.Timings) *relay {
	t.Helper()
	r := &relay{link: newFakeLink(), hold: newHolder(), ended: make(chan struct{})}
	r.Relay = relaying.NewRelay(relaying.RelayConfig{
		Link: r.link, Net: n, Self: key(t, 1), Timings: timings, Section: relaying.DefaultSection(),
		Log: slog.New(slog.DiscardHandler),
	})
	ctx, cancel := context.WithCancel(context.Background())
	r.stop = cancel
	go func() {
		defer close(r.ended)
		_ = r.Run(ctx, r.hold)
	}()
	t.Cleanup(func() {
		cancel()
		<-r.ended
		_ = r.Release(ctx)
	})
	return r
}

// send gives the relay in and returns the facts it reports on it.
func (r *relay) send(in *relayingv1.Intent) *relayingv1.Facts {
	r.hold.intents <- in
	return <-r.hold.facts
}

func exchange(t *testing.T, from, to io.ReadWriter, msg string) {
	t.Helper()
	if _, err := from.Write([]byte(msg)); err != nil {
		t.Fatalf("write %q: %v", msg, err)
	}
	got := make([]byte, len(msg))
	if _, err := io.ReadFull(to, got); err != nil || string(got) != msg {
		t.Fatalf("read %q, %v, want %q", got, err, msg)
	}
}

// forwardOne connects a player to addr and returns its connection and the
// Forward the relay opened for it, once "hello" crossed.
func forwardOne(t *testing.T, r *relay, player *fault.Host, addr string) (net.Conn, opened) {
	t.Helper()
	c, err := player.DialContext(t.Context(), "tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Write([]byte("hello")); err != nil {
		t.Fatal(err)
	}
	f := <-r.link.opened
	got := make([]byte, 5)
	if _, err := io.ReadFull(f.end, got); err != nil || string(got) != "hello" {
		t.Fatalf("the target read %q, %v", got, err)
	}
	return c, f
}

// TestAHeldConnectionOutlivesRunAndClosesAfterDrain forwards a player to
// its target, ends Run and keeps forwarding, then Release refuses new
// players, keeps the held one through Drain and closes it after.
func TestAHeldConnectionOutlivesRunAndClosesAfterDrain(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		world := fault.NewNetwork()
		at := netip.MustParseAddr("198.51.100.8")
		player := world.Host(netip.MustParseAddr("203.0.113.20"))
		timings := relaying.DefaultTimings()
		timings.Figures = time.Hour
		r := runRelay(t, world.Host(at), timings)
		atlas, den, stranger := key(t, 2), key(t, 3), key(t, 4)
		r.send(intent([]link.Key{atlas, den}, forward{id: 7, transport: linkv1.Transport_TRANSPORT_TCP, public: 32400, target: atlas}))
		if admit := r.link.splices(); !admit(atlas, den) || admit(atlas, stranger) {
			t.Fatal("the relay's splice admission doesn't match its intent's keys")
		}

		addr := netip.AddrPortFrom(at, 32400).String()
		c, f := forwardOne(t, r, player, addr)
		if want := (link.Forward{ID: [16]byte(slices.Repeat([]byte{7}, 16)), Client: netip.MustParseAddrPort(c.LocalAddr().String()), Public: netip.AddrPortFrom(at, 32400), Transport: link.TCP}); f.to != atlas || f.hdr != want {
			t.Fatalf("the relay opened %+v to %s, want %+v to atlas", f.hdr, f.to.Fingerprint(), want)
		}

		r.stop()
		<-r.ended
		exchange(t, f.end, c, "after run")

		released := make(chan struct{})
		go func() {
			defer close(released)
			_ = r.Release(context.Background())
		}()
		synctest.Wait()
		if r.link.splices() != nil {
			t.Fatal("the relay still relays splices once Release starts")
		}
		if late, err := player.DialContext(t.Context(), "tcp", addr); err == nil {
			_ = late.Close()
			t.Fatal("a new player connected once Release started")
		}
		time.Sleep(timings.Drain - time.Second)
		synctest.Wait()
		select {
		case <-released:
			t.Fatal("Release returned before Drain with a connection open")
		default:
		}
		exchange(t, c, f.end, "draining")
		time.Sleep(2 * time.Second)
		<-released
		if _, err := c.Read(make([]byte, 1)); err == nil {
			t.Fatal("the held connection is open after Drain")
		}
	})
}

// osNet binds and dials through the OS.
type osNet struct{ net.Dialer }

func (*osNet) Listen(network, address string) (net.Listener, error) {
	return net.Listen(network, address) //nolint:noctx,wrapcheck // as the Node binds
}

func (*osNet) ListenPacket(network, address string) (net.PacketConn, error) {
	return net.ListenPacket(network, address) //nolint:noctx,wrapcheck // as the Node binds
}

func (d *osNet) DialFrom(ctx context.Context, network string, _ netip.Addr, address string) (net.Conn, error) {
	return d.DialContext(ctx, network, address) //nolint:wrapcheck // as the Node dials
}

// freePort is a port the OS hands out for transport on every address, so
// none of its excluded ranges (Windows reserves some) holds it.
func freePort(t *testing.T, transport linkv1.Transport) uint16 {
	t.Helper()
	var addr net.Addr
	if transport == linkv1.Transport_TRANSPORT_UDP {
		ln, err := net.ListenPacket("udp", ":0") //nolint:noctx // a test's own socket
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = ln.Close() }()
		addr = ln.LocalAddr()
	} else {
		ln, err := net.Listen("tcp", ":0") //nolint:noctx,gosec // the relay binds every address too
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = ln.Close() }()
		addr = ln.Addr()
	}
	return netip.MustParseAddrPort(addr.String()).Port()
}

// TestListenersBindEachFamily binds one public port as 0.0.0.0 and as
// [::] with IPV6_V6ONLY, and each family's player reaches the target from
// its own unmapped address. A host with no IPv6 relays on IPv4 alone.
func TestListenersBindEachFamily(t *testing.T) {
	r := runRelay(t, &osNet{}, relaying.DefaultTimings())
	port := freePort(t, linkv1.Transport_TRANSPORT_TCP)
	atlas := key(t, 2)
	facts := r.send(intent([]link.Key{atlas}, forward{id: 9, transport: linkv1.Transport_TRANSPORT_TCP, public: port, target: atlas}))

	bound := r.Bound()
	fams := map[netmodel.Family]bool{}
	for _, l := range bound {
		if l.Err != "" {
			t.Fatalf("the relay couldn't bind %d on family %d: %s", l.Public, l.Family, l.Err)
		}
		fams[l.Family] = true
	}
	if !fams[netmodel.IPv4] || len(facts.GetListeners()) != len(bound) {
		t.Fatalf("the relay bound %+v and reported %v, want IPv4 at least and one listener fact per family", bound, facts.GetListeners())
	}
	players := []string{"127.0.0.1"}
	if fams[netmodel.IPv6] {
		players = append(players, "::1")
	}
	for _, from := range players {
		c, err := net.Dial("tcp", netip.AddrPortFrom(netip.MustParseAddr(from), port).String()) //nolint:noctx // a test's own player
		if err != nil {
			t.Fatal(err)
		}
		f := <-r.link.opened
		if f.hdr.Client.Addr().String() != from || f.hdr.Public.Port() != port {
			t.Fatalf("the forward from %s has client %s and public %s", from, f.hdr.Client, f.hdr.Public)
		}
		exchange(t, c, f.end, "from "+from)
		_ = c.Close()
	}
}

// TestAUDPFlowCrossesTheRelay carries a datagram from a player to the
// target as one frame of a UDP Forward stream, and the target's frame
// back to the player as a datagram from the public port.
func TestAUDPFlowCrossesTheRelay(t *testing.T) {
	r := runRelay(t, &osNet{}, relaying.DefaultTimings())
	port := freePort(t, linkv1.Transport_TRANSPORT_UDP)
	den := key(t, 3)
	r.send(intent([]link.Key{den}, forward{id: 5, transport: linkv1.Transport_TRANSPORT_UDP, public: port, target: den}))

	player, err := net.ListenPacket("udp4", "127.0.0.1:0") //nolint:noctx // a test's own player
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = player.Close() }()
	public := net.UDPAddrFromAddrPort(netip.AddrPortFrom(netip.MustParseAddr("127.0.0.1"), port))
	if _, err := player.WriteTo([]byte("ping"), public); err != nil {
		t.Fatal(err)
	}
	f := <-r.link.opened
	if f.to != den || f.hdr.Transport != link.UDP || f.hdr.Client.String() != player.LocalAddr().String() {
		t.Fatalf("the relay opened %+v to %s, want UDP from %s to den", f.hdr, f.to.Fingerprint(), player.LocalAddr())
	}
	frame := make([]byte, 6)
	if _, err := io.ReadFull(f.end, frame); err != nil || binary.BigEndian.Uint16(frame) != 4 || string(frame[2:]) != "ping" {
		t.Fatalf("den read the frame %q, %v, want ping with its length", frame, err)
	}
	if _, err := f.end.Write(append([]byte{0, 4}, "pong"...)); err != nil {
		t.Fatal(err)
	}
	got := make([]byte, 16)
	n, from, err := player.ReadFrom(got)
	if err != nil || string(got[:n]) != "pong" || from.String() != public.String() {
		t.Fatalf("the player read %q from %v, %v, want pong from %s", got[:n], from, err, public)
	}
}
