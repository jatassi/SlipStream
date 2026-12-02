package link_test

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"crypto/tls"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"net/netip"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"google.golang.org/protobuf/proto"

	"github.com/jatassi/slipstream/fakes/fault"
	"github.com/jatassi/slipstream/internal/link"
	"github.com/jatassi/slipstream/internal/link/internal/wire"
	"github.com/jatassi/slipstream/internal/link/linktest"
	linkv1 "github.com/jatassi/slipstream/internal/pb/slipstream/link/v1"
)

var forward = link.Forward{
	ID:        [16]byte{1, 2, 3},
	Client:    netip.MustParseAddrPort("203.0.113.7:51000"),
	Public:    netip.MustParseAddrPort("198.51.100.8:443"),
	Transport: link.TCP,
}

// answer serves a stream or a lane by recording its peer and writing one
// byte, so the opener's first read succeeds only when it was served.
type answer struct{ peers chan link.Key }

func (a answer) serve(peer link.Key, c net.Conn) {
	a.peers <- peer
	_, _ = c.Write([]byte{1})
	_ = c.Close()
}

func (a answer) side(version string) linktest.Side {
	return linktest.Side{
		Version: version,
		Streams: map[link.Kind]func(link.Key, link.Stream){
			link.KindServe: func(peer link.Key, s link.Stream) { a.serve(peer, s) },
			link.KindForward: func(peer link.Key, s link.Stream) {
				if f, err := link.ReadForward(s); err != nil || f != forward {
					_ = s.Reset()
					return
				}
				a.serve(peer, s)
			},
		},
		Lanes: func(_ context.Context, peer link.Key, c net.Conn) { a.serve(peer, c) },
	}
}

// stranger is a key no Node of a Quad holds.
func stranger(t *testing.T) (link.Key, tls.Certificate) {
	t.Helper()
	seed := sha256.Sum256([]byte("splice stranger"))
	priv := ed25519.NewKeyFromSeed(seed[:])
	key, err := link.KeyFromBytes(priv[ed25519.SeedSize:])
	if err != nil {
		t.Fatal(err)
	}
	cert, err := wire.Certificate(priv)
	if err != nil {
		t.Fatal(err)
	}
	return key, cert
}

// frame is the frozen header framing: a big-endian uint16 length, then
// the message.
func frame(t testing.TB, m proto.Message) []byte {
	t.Helper()
	b, err := proto.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	return append(binary.BigEndian.AppendUint16(nil, uint16(len(b))), b...) //nolint:gosec // a test header is far under 64 KiB
}

// rawSplice opens kind 5 from over to its peer with h as the header, and
// runs a lane's dial side of TLS over it as cert, recording every byte the
// stream carries both ways into tap.
func rawSplice(t *testing.T, over *linktest.Node, peer link.Key, h *linkv1.Splice, cert tls.Certificate, alpn string, tap *tap) (net.Conn, error) {
	t.Helper()
	st, err := over.RawStream(t.Context(), peer, link.KindSplice)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.Write(frame(t, h)); err != nil {
		t.Fatal(err)
	}
	c := tls.Client(tapped{st, tap}, wire.LaneConfig(cert, alpn, func(ed25519.PublicKey, string) error { return nil }))
	if err := c.HandshakeContext(t.Context()); err != nil {
		return nil, fmt.Errorf("inner handshake: %w", err)
	}
	return c, nil
}

type tap struct {
	mu   sync.Mutex
	seen bytes.Buffer
}

func (p *tap) record(b []byte) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.seen.Write(b)
}

func (p *tap) contains(b []byte) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return bytes.Contains(p.seen.Bytes(), b)
}

type tapped struct {
	net.Conn
	tap *tap
}

func (c tapped) Read(b []byte) (int, error) {
	n, err := c.Conn.Read(b)
	c.tap.record(b[:n])
	return n, err //nolint:wrapcheck // the stream's own error, as net.Conn returns it
}

func (c tapped) Write(b []byte) (int, error) {
	c.tap.record(b)
	return c.Conn.Write(b) //nolint:wrapcheck // the stream's own error, as net.Conn returns it
}

// quad runs a Quad whose relay runs another version than the rest, with
// both Workers holding a session to the relay.
func quad(t *testing.T, a answer) *linktest.Quad {
	t.Helper()
	q := linktest.NewQuad(t, a.side("0.0.0-a"), [2]linktest.Side{a.side("0.0.0-a"), a.side("0.0.0-a")}, a.side("0.0.0-b"))
	q.Connect(t)
	for _, w := range q.Workers {
		changes := w.Subscribe(t.Context())
		t.Cleanup(w.UseRelay())
		linktest.AwaitLive(t, changes, q.Relay.Key)
	}
	q.Workers[1].Trust.AllowLane(q.Workers[0].Key)
	return q
}

// Each row opens one stream, or one lane through the relay, across a
// session whose ends run different versions, and either reaches the far
// handler from the expected peer or is refused without touching it. A
// refusal ends only its stream: every session stays live.
func TestStreamKindsAcrossSessions(t *testing.T) {
	alpn := wire.LaneALPN("0.0.0-a")
	key, cert := stranger(t)
	for _, tc := range []struct {
		name string
		open func(t *testing.T, q *linktest.Quad) (net.Conn, error)
		// served is the peer the far handler sees, nil for a refusal.
		served func(q *linktest.Quad) *link.Key
	}{
		{
			name: "a Forward from the relay",
			open: func(t *testing.T, q *linktest.Quad) (net.Conn, error) {
				return q.Relay.OpenForward(t.Context(), q.Controller.Key, forward)
			},
			served: func(q *linktest.Quad) *link.Key { return &q.Relay.Key },
		},
		{
			name: "a Serve stream from the relay",
			open: func(t *testing.T, q *linktest.Quad) (net.Conn, error) {
				return q.Relay.OpenStream(t.Context(), q.Controller.Key, link.KindServe)
			},
			served: func(q *linktest.Quad) *link.Key { return &q.Relay.Key },
		},
		{
			name: "a stream of an unknown kind",
			open: func(t *testing.T, q *linktest.Quad) (net.Conn, error) {
				return q.Relay.RawStream(t.Context(), q.Controller.Key, 9)
			},
		},
		{
			name: "a lane spliced through the relay",
			open: func(t *testing.T, q *linktest.Quad) (net.Conn, error) {
				return q.Workers[0].SpliceLane(t.Context(), q.Workers[1].Key)
			},
			served: func(q *linktest.Quad) *link.Key { return &q.Workers[0].Key },
		},
		{
			name: "a splice to a key the relay has no session with",
			open: func(t *testing.T, q *linktest.Quad) (net.Conn, error) {
				return q.Workers[0].SpliceLane(t.Context(), key)
			},
		},
		{
			name: "a splice from a Node that isn't a listed relay",
			open: func(t *testing.T, q *linktest.Quad) (net.Conn, error) {
				q.Controller.Trust.AllowLane(key)
				return rawSplice(t, q.Workers[0], q.Controller.Key, &linkv1.Splice{To: q.Controller.Key[:], Use: linkv1.SpliceUse_SPLICE_USE_LANE, From: key[:]}, cert, alpn, &tap{})
			},
		},
		{
			name: "a splice whose inner key isn't the from the relay wrote",
			open: func(t *testing.T, q *linktest.Quad) (net.Conn, error) {
				q.Controller.Trust.AllowLane(key)
				return rawSplice(t, q.Relay, q.Controller.Key, &linkv1.Splice{To: q.Controller.Key[:], Use: linkv1.SpliceUse_SPLICE_USE_LANE, From: q.Workers[0].Key[:]}, cert, alpn, &tap{})
			},
		},
		{
			name: "a splice whose inner key is the from the relay wrote",
			open: func(t *testing.T, q *linktest.Quad) (net.Conn, error) {
				q.Controller.Trust.AllowLane(key)
				return rawSplice(t, q.Relay, q.Controller.Key, &linkv1.Splice{To: q.Controller.Key[:], Use: linkv1.SpliceUse_SPLICE_USE_LANE, From: key[:]}, cert, alpn, &tap{})
			},
			served: func(*linktest.Quad) *link.Key { return &key },
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				a := answer{peers: make(chan link.Key, 1)}
				q := quad(t, a)
				var want *link.Key
				if tc.served != nil {
					want = tc.served(q)
				}
				c, err := tc.open(t, q)
				expectServed(t, a, want, c, err)
				for _, n := range []*linktest.Node{q.Relay, q.Workers[0], q.Workers[1]} {
					if _, live := n.State(q.Controller.Key).(link.Live); !live {
						t.Fatal("a session to the Controller ended")
					}
				}
			})
		})
	}
}

// expectServed reads from c, which open returned with err, and checks
// the far end served it from want, or, with want nil, refused it without
// its handler running.
func expectServed(t *testing.T, a answer, want *link.Key, c net.Conn, err error) {
	t.Helper()
	if err == nil {
		_, err = io.ReadFull(c, make([]byte, 1))
	}
	switch {
	case want == nil && err == nil:
		t.Fatal("the far end served it")
	case want != nil && err != nil:
		t.Fatalf("reading from the far end = %v, want it served", err)
	case want != nil:
		if peer := <-a.peers; peer != *want {
			t.Fatalf("the far end saw %s, want %s", peer.Fingerprint(), want.Fingerprint())
		}
	default:
		expectNoPeer(t, a.peers)
	}
}

func TestASplicedSessionCarriesCalls(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		calls := make(chan link.Key, 1)
		q := linktest.NewQuad(t, linktest.Side{}, [2]linktest.Side{{}, {Lockstep: lockstep(calls)}}, linktest.Side{})
		q.Connect(t)
		w, peer := q.Workers[0], q.Workers[1]
		w.Trust.Set(peer.Key, link.Pinned{})
		peer.Trust.Set(w.Key, link.Pinned{})
		for _, n := range q.Workers {
			changes := n.Subscribe(t.Context())
			t.Cleanup(n.UseRelay())
			linktest.AwaitLive(t, changes, q.Relay.Key)
		}
		atPeer := peer.Subscribe(t.Context())
		if err := w.SpliceSession(t.Context(), peer.Key); err != nil {
			t.Fatal(err)
		}
		if seq, err := syncOnce(t.Context(), w.Link, peer.Key); err != nil || seq != 1 {
			t.Fatalf("a call over the spliced session = %d, %v", seq, err)
		}
		if caller := <-calls; caller != w.Key {
			t.Fatalf("the call came from %s, want the Worker", caller.Fingerprint())
		}
		live, _ := w.State(peer.Key).(link.Live)
		if live.Via != q.Relay.Key || !live.Dialed {
			t.Fatalf("the opener's session = %+v, want it dialed via the relay", live)
		}
		if live := linktest.AwaitLive(t, atPeer, w.Key); live.Via != q.Relay.Key || live.Dialed {
			t.Fatalf("the far end's session = %+v, want it accepted via the relay", live)
		}
	})
}

// The opener records every byte its splice stream carries, which are the
// bytes the relay's copier reads and writes, while a marker crosses the
// lane both ways.
func TestASplicedLaneCarriesOnlyCiphertext(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		marker := []byte("plaintext marker 6f1c")
		echo := func(_ context.Context, _ link.Key, c net.Conn) {
			b := make([]byte, len(marker))
			if _, err := io.ReadFull(c, b); err == nil {
				_, _ = c.Write(b)
			}
		}
		q := linktest.NewQuad(t, linktest.Side{}, [2]linktest.Side{{}, {Lanes: echo}}, linktest.Side{})
		q.Connect(t)
		w, peer := q.Workers[0], q.Workers[1]
		peer.Trust.AllowLane(w.Key)
		for _, n := range q.Workers {
			changes := n.Subscribe(t.Context())
			t.Cleanup(n.UseRelay())
			linktest.AwaitLive(t, changes, q.Relay.Key)
		}
		copied := &tap{}
		c, err := rawSplice(t, w, q.Relay.Key, &linkv1.Splice{To: peer.Key[:], Use: linkv1.SpliceUse_SPLICE_USE_LANE}, w.Certificate(), wire.LaneALPN("0.0.0-test"), copied)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := c.Write(marker); err != nil {
			t.Fatal(err)
		}
		back := make([]byte, len(marker))
		if _, err := io.ReadFull(c, back); err != nil || !bytes.Equal(back, marker) {
			t.Fatalf("the lane echoed %q, %v", back, err)
		}
		if copied.contains(marker) {
			t.Fatal("the relay copied the marker in plaintext")
		}
	})
}

// spliceable connects q and has its Workers pin each other.
func spliceable(t *testing.T, q *linktest.Quad) (w, peer *linktest.Node) {
	t.Helper()
	q.Connect(t)
	w, peer = q.Workers[0], q.Workers[1]
	w.Trust.Set(peer.Key, link.Pinned{})
	peer.Trust.Set(w.Key, link.Pinned{})
	return w, peer
}

// useRelays opens a relay use on n and waits until each of relays is live.
func useRelays(t *testing.T, n *linktest.Node, relays ...link.Key) {
	t.Helper()
	changes := n.Subscribe(t.Context())
	t.Cleanup(n.UseRelay())
	for c := range changes {
		if _, live := c.State.(link.Live); live {
			relays = slices.DeleteFunc(relays, func(k link.Key) bool { return k == c.Key })
		}
		if len(relays) == 0 {
			return
		}
	}
}

// The Worker keeps its peer as Spliceable while the direct path refuses.
// Once direct attempts have failed for DirectAfter its keeper splices
// through the relay, and once the path opens a direct attempt replaces
// the spliced session and the keeper lets go of the relay.
func TestADirectSessionReplacesASplicedOne(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		q := linktest.NewQuad(t, linktest.Side{}, [2]linktest.Side{{}, {}}, linktest.Side{})
		w, peer := spliceable(t, q)
		useRelays(t, peer, q.Relay.Key)
		path := q.Net.Path(linktest.WorkerAddr, linktest.OtherWorkerAddr)
		if _, err := path.Set(fault.Rule{Fault: fault.Refuse{}}); err != nil {
			t.Fatal(err)
		}
		changes := w.Subscribe(t.Context())
		start := time.Now()
		w.Keep(link.Target{Key: peer.Key, Addresses: peer.Target().Addresses, Spliceable: true})
		live := linktest.AwaitLive(t, changes, peer.Key)
		if live.Via != q.Relay.Key || time.Since(start) < linktest.DirectAfter {
			t.Fatalf("%v after the first attempt the session is %+v, want it spliced through the relay no sooner than %v", time.Since(start), live, linktest.DirectAfter)
		}
		path.Clear("")
		if live := linktest.AwaitLive(t, changes, peer.Key); live.Via != (link.Key{}) {
			t.Fatalf("after the path opened the session is %+v, want it direct", live)
		}
		for c := range changes {
			if c.Key == q.Relay.Key && c.State == (link.Down{}) {
				break
			}
		}
		if live, ok := peer.State(w.Key).(link.Live); !ok || live.Via != (link.Key{}) {
			t.Fatalf("the peer's session is %+v, want it direct", peer.State(w.Key))
		}
	})
}

// Each row opens sessions between the Workers in order, through the
// current relay, the draining one or direct, and reads which one both
// sides keep: a higher rank wins whichever came first, and between equal
// ranks the session the lower key dialed.
func TestBothSidesKeepTheBestRankedSession(t *testing.T) {
	type open int
	const (
		direct open = iota
		current
		draining
		currentFromPeer
	)
	for _, tc := range []struct {
		name  string
		opens []open
		via   func(current, draining link.Key) link.Key
		// byLower: the kept session is the one the lower key dialed, else
		// the one the first Worker dialed.
		byLower bool
	}{
		{name: "a splice doesn't replace a direct session", opens: []open{direct, current}, via: func(_, _ link.Key) link.Key { return link.Key{} }},
		{name: "the current relay replaces the draining one", opens: []open{draining, current}, via: func(c, _ link.Key) link.Key { return c }},
		{name: "the draining relay doesn't replace the current one", opens: []open{current, draining}, via: func(c, _ link.Key) link.Key { return c }},
		{name: "two splices through one relay keep the lower key's", opens: []open{current, currentFromPeer}, via: func(c, _ link.Key) link.Key { return c }, byLower: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				q := linktest.NewQuad(t, linktest.Side{}, [2]linktest.Side{{}, {}}, linktest.Side{})
				drainer := linktest.Start(t, q.Net, "draining relay", []netip.Addr{netip.MustParseAddr("127.0.0.6")}, linktest.Side{})
				drainer.RelaySplices(func(link.Key, link.Key) bool { return true })
				cur, drain := q.Relay.Target(), drainer.Target()
				w, peer := spliceable(t, q)
				for _, n := range []*linktest.Node{w, peer} {
					n.Trust.Set(drainer.Key, link.Pinned{})
					drainer.Trust.Set(n.Key, link.Pinned{})
					n.SetRelays(link.Relays{Current: &cur, Draining: &drain})
					useRelays(t, n, cur.Key, drain.Key)
				}
				for _, o := range tc.opens {
					switch o {
					case direct:
						changes := w.Subscribe(t.Context())
						w.Keep(peer.Target())
						linktest.AwaitLive(t, changes, peer.Key)
					case current:
						_ = w.SpliceSessionVia(t.Context(), peer.Key, cur.Key)
					case draining:
						_ = w.SpliceSessionVia(t.Context(), peer.Key, drain.Key)
					case currentFromPeer:
						_ = peer.SpliceSessionVia(t.Context(), w.Key, cur.Key)
					}
				}
				synctest.Wait()
				wantVia := tc.via(cur.Key, drain.Key)
				wDialed := !tc.byLower || bytes.Compare(w.Key[:], peer.Key[:]) < 0
				atW, okW := w.State(peer.Key).(link.Live)
				atPeer, okPeer := peer.State(w.Key).(link.Live)
				if !okW || !okPeer || atW.Via != wantVia || atPeer.Via != wantVia || atW.Dialed != wDialed || atPeer.Dialed == wDialed {
					t.Fatalf("the Worker keeps %+v and its peer %+v, want both via %s with the Worker dialing %v", atW, atPeer, wantVia.Fingerprint(), wDialed)
				}
			})
		})
	}
}

// header is a stream that reads b and nothing else.
type header struct {
	link.Stream
	r *bytes.Reader
}

func (h header) Read(b []byte) (int, error)    { return h.r.Read(b) } //nolint:wrapcheck // the reader's own error
func (header) SetReadDeadline(time.Time) error { return nil }

// A Forward header either fails with ErrHeader or a read error, or parses
// to a Forward that reads only its frame, holds plain addresses and a
// transport, and encodes back to itself.
func FuzzReadForward(f *testing.F) {
	addr := func(ap string) *linkv1.Address {
		a := netip.MustParseAddrPort(ap)
		return &linkv1.Address{Ip: a.Addr().AsSlice(), Port: uint32(a.Port())}
	}
	id := make([]byte, 16)
	for _, h := range []*linkv1.Forward{
		{ForwardId: id, Client: addr("203.0.113.7:51000"), Public: addr("198.51.100.8:443"), Transport: linkv1.Transport_TRANSPORT_TCP},
		{ForwardId: id, Client: addr("[::ffff:203.0.113.7]:51000"), Public: addr("[2001:db8:8::8]:32400"), Transport: linkv1.Transport_TRANSPORT_UDP},
		{ForwardId: id[:15], Client: addr("203.0.113.7:1"), Public: addr("198.51.100.8:443"), Transport: linkv1.Transport_TRANSPORT_TCP},
		{ForwardId: id, Client: addr("203.0.113.7:1"), Public: addr("198.51.100.8:443")},
		{ForwardId: id, Client: &linkv1.Address{Ip: []byte{1, 2, 3}, Port: 1}, Public: addr("198.51.100.8:443"), Transport: linkv1.Transport_TRANSPORT_TCP},
		{ForwardId: id, Client: addr("203.0.113.7:1"), Public: &linkv1.Address{Ip: id[:4], Port: 1 << 16}, Transport: linkv1.Transport_TRANSPORT_TCP},
	} {
		f.Add(append(frame(f, h), 0xff))
	}
	f.Add([]byte{0x04, 0x01})
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, in []byte) {
		r := bytes.NewReader(in)
		got, err := link.ReadForward(header{r: r})
		if err != nil {
			return
		}
		if size := int(binary.BigEndian.Uint16(in)); size > 1<<10 || r.Len() != len(in)-2-size {
			t.Fatalf("parsed a frame of %d bytes and left %d of %d", size, r.Len(), len(in))
		}
		for _, ap := range []netip.AddrPort{got.Client, got.Public} {
			if !ap.Addr().IsValid() || ap.Addr().Is4In6() {
				t.Fatalf("parsed address %v", ap)
			}
		}
		if got.Transport != link.TCP && got.Transport != link.UDP {
			t.Fatalf("parsed transport %d", got.Transport)
		}
		again, err := link.ReadForward(header{r: bytes.NewReader(frame(t, &linkv1.Forward{
			ForwardId: got.ID[:],
			Client:    &linkv1.Address{Ip: got.Client.Addr().AsSlice(), Port: uint32(got.Client.Port())},
			Public:    &linkv1.Address{Ip: got.Public.Addr().AsSlice(), Port: uint32(got.Public.Port())},
			Transport: linkv1.Transport(got.Transport),
		}))})
		if err != nil || again != got {
			t.Fatalf("%+v encodes back to %+v, %v", got, again, err)
		}
	})
}
