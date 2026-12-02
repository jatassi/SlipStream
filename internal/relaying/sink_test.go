package relaying

import (
	"context"
	"encoding/binary"
	"io"
	"iter"
	"log/slog"
	"net"
	"net/netip"
	"sync/atomic"
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/emptypb"

	"github.com/jatassi/slipstream/internal/link"
	linkv1 "github.com/jatassi/slipstream/internal/pb/slipstream/link/v1"
	netv1 "github.com/jatassi/slipstream/internal/pb/slipstream/network/v1"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/storage"
)

// TestAForwardIsResetUnlessItsTargetListsIt opens Forward streams to a
// Worker, whose Network intent names relay-fra and the draining relay-ams,
// and to a Controller, whose roster names the Nodes serving Relaying. Only
// a stream from a relay, for a forward this Node's own intent targets with
// that transport, reaches the local service.
func TestAForwardIsResetUnlessItsTargetListsIt(t *testing.T) {
	fra, ams, cpt := link.Key{1}, link.Key{2}, link.Key{3}
	plex, game, elsewhere := [16]byte{10}, [16]byte{11}, [16]byte{12}
	for _, tc := range []struct {
		name      string
		worker    bool
		peer      link.Key
		id        [16]byte
		transport link.Transport
		delivered bool
	}{
		{"the relay", true, fra, plex, link.TCP, true},
		{"the draining relay", true, ams, plex, link.TCP, true},
		{"a Node that isn't a relay", true, cpt, plex, link.TCP, false},
		{"an unknown id", true, fra, [16]byte{99}, link.TCP, false},
		{"the wrong transport", true, fra, game, link.TCP, false},
		{"another Node's forward", true, fra, elsewhere, link.TCP, false},
		{"a relay on the Controller's roster", false, ams, plex, link.TCP, true},
		{"a Node the Controller's roster has no Relaying on", false, cpt, plex, link.TCP, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			local, err := new(net.ListenConfig).Listen(t.Context(), "tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = local.Close() })
			in := &netv1.Intent{Targets: []*netv1.Target{
				{ForwardId: plex[:], Transport: netv1.Transport_TRANSPORT_TCP, Local: local.Addr().String()},
				{ForwardId: game[:], Transport: netv1.Transport_TRANSPORT_UDP, Local: local.Addr().String()},
			}}
			var fromRelay func(link.Key) (role.NodeID, bool)
			if tc.worker {
				in.Relay, in.DrainingRelay = &netv1.Relay{Key: fra[:]}, &netv1.Relay{Key: ams[:]}
			} else {
				fromRelay = func(k link.Key) (role.NodeID, bool) {
					return role.NodeID{UUID: storage.NewUUID()}, k == fra || k == ams
				}
			}
			c := watched(t, in, fromRelay)
			near, far := net.Pipe()
			st := &stream{Conn: far}
			go NewSink(c.Admit, dialer{}, DefaultTimings(), slog.New(slog.DiscardHandler)).Serve(tc.peer, st)
			writeForward(t, near, &linkv1.Forward{ForwardId: tc.id[:], Transport: linkv1.Transport(tc.transport)})
			if tc.delivered {
				delivered(t, near, local)
			} else if _, err := near.Read(make([]byte, 1)); err == nil || !st.reset.Load() {
				t.Fatalf("the stream reads %v and reset %v, want it reset", err, st.reset.Load())
			}
		})
	}
}

// watched is a Client that took in as its Network intent, and holds a
// relay use while in lists targets.
func watched(t *testing.T, in *netv1.Intent, fromRelay func(link.Key) (role.NodeID, bool)) *Client {
	t.Helper()
	l := &clientLink{}
	c := NewClient(l, fromRelay)
	ctx, stop := context.WithCancel(t.Context())
	done := make(chan struct{})
	seen := make(chan struct{})
	go func() {
		defer close(done)
		_ = c.Watch(ctx, oneIntent{in, seen})
	}()
	t.Cleanup(func() {
		stop()
		<-done
	})
	<-seen
	if l.uses.Load() != 1 {
		t.Errorf("relay uses held = %d, want 1 while the intent lists targets", l.uses.Load())
	}
	return c
}

// delivered checks bytes written on near reach the service on local.
func delivered(t *testing.T, near net.Conn, local net.Listener) {
	t.Helper()
	got := make(chan net.Conn, 1)
	go func() {
		if conn, err := local.Accept(); err == nil {
			got <- conn
		}
	}()
	if _, err := near.Write([]byte("hello")); err != nil {
		t.Fatal(err)
	}
	conn := <-got
	defer func() { _ = conn.Close() }()
	b := make([]byte, 5)
	if _, err := io.ReadFull(conn, b); err != nil || string(b) != "hello" {
		t.Fatalf("the local service read %q, %v; want hello", b, err)
	}
}

func writeForward(t *testing.T, w io.Writer, h *linkv1.Forward) {
	t.Helper()
	h.Client = &linkv1.Address{Ip: netip.MustParseAddr("203.0.113.9").AsSlice(), Port: 50000}
	h.Public = &linkv1.Address{Ip: netip.MustParseAddr("198.51.100.8").AsSlice(), Port: 443}
	b, err := proto.Marshal(h)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write(append(binary.BigEndian.AppendUint16(nil, uint16(len(b))), b...)); err != nil { //nolint:gosec // G115: a test header is small
		t.Fatal(err)
	}
}

type stream struct {
	net.Conn
	reset atomic.Bool
}

func (s *stream) Reset() error {
	s.reset.Store(true)
	return s.Close() //nolint:wrapcheck // the pipe's own close
}

// oneIntent yields in, closes seen once the watcher has taken it, and
// holds until ctx ends.
type oneIntent struct {
	in   *netv1.Intent
	seen chan struct{}
}

func (o oneIntent) Intent(ctx context.Context) iter.Seq[role.Snapshot[*netv1.Intent]] {
	return func(yield func(role.Snapshot[*netv1.Intent]) bool) {
		if !yield(role.Snapshot[*netv1.Intent]{Intent: o.in}) {
			return
		}
		close(o.seen)
		<-ctx.Done()
	}
}

func (oneIntent) SetFacts(*netv1.Facts) {}

func (oneIntent) Report(context.Context, *storage.Tx[storage.Local], *emptypb.Empty) error {
	return nil
}

type clientLink struct{ uses atomic.Int32 }

func (*clientLink) OpenForward(context.Context, link.Key, link.Forward) (link.Stream, error) {
	return nil, link.ErrNoRelay
}
func (*clientLink) RelaySplices(link.SpliceAdmit) {}
func (*clientLink) State(link.Key) link.State     { return link.Down{} }
func (*clientLink) SetRelays(link.Relays)         {}
func (*clientLink) SetDialing(link.Dialing)       {}

func (l *clientLink) UseRelay() func() {
	l.uses.Add(1)
	return func() { l.uses.Add(-1) }
}

type dialer struct{}

func (dialer) Listen(string, string) (net.Listener, error) { return nil, net.ErrClosed }

func (dialer) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	return new(net.Dialer).DialContext(ctx, network, address) //nolint:wrapcheck // the sink names the address
}

func (dialer) DialFrom(context.Context, string, netip.Addr, string) (net.Conn, error) {
	return nil, net.ErrClosed
}

func (dialer) ListenPacket(string, string) (net.PacketConn, error) { return nil, net.ErrClosed }
