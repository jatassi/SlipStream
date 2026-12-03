// Package link is the Node link: one pinned TLS 1.3 session per peer key,
// multiplexed into streams that carry ConnectRPC both ways. It owns the
// Node key, dialing and re-dialing, the frozen Pair and Hello, and the
// lockstep gate that closes every other service between versions. Its
// listener also accepts lanes, pinned TLS connections with no mux that
// carry a Transfer's chunks, told apart from sessions by ALPN.
package link

import (
	"context"
	"crypto/ed25519"
	"crypto/tls"
	"fmt"
	"log/slog"
	"maps"
	"math/rand/v2"
	"net"
	"net/http"
	"net/netip"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"

	"github.com/jatassi/slipstream/internal/link/internal/mux"
	"github.com/jatassi/slipstream/internal/link/internal/wire"
	linkv1 "github.com/jatassi/slipstream/internal/pb/slipstream/link/v1"
	"github.com/jatassi/slipstream/internal/pb/slipstream/link/v1/linkv1connect"
)

// Network is where the link dials. Production passes the OS network and
// the simulation tier a fault.Host.
type Network interface {
	// Listen takes "tcp", "tcp4", "tcp6" and "unix".
	Listen(network, address string) (net.Listener, error)
	DialContext(ctx context.Context, network, address string) (net.Conn, error)
	// DialFrom dials from local. A local address the host no longer holds
	// fails the dial.
	DialFrom(ctx context.Context, network string, local netip.Addr, address string) (net.Conn, error)
}

// PairFunc answers a peer's Pair. The link calls it for a peer admitted as
// Pairing or Pinned and answers every other peer NOT_A_CONTROLLER itself.
type PairFunc func(ctx context.Context, peer Key, req *linkv1.PairRequest) (*linkv1.PairResponse, error)

type Config struct {
	Key PrivateKey
	// Node is this Node's build. Hello sends Advertised as its addresses.
	Node    NodeInfo
	Timings Timings
	// DirectAfter is how long direct attempts to a Spliceable target fail
	// before its keeper splices, timings.relaying.direct_after.
	DirectAfter time.Duration
	Settings    Settings
	Net         Network
	// Rand is the Node's seeded link stream, safe for concurrent draws.
	Rand  *rand.Rand
	Trust Trust
	// Lockstep serves every path outside slipstream.link.v1, on sessions
	// whose peer runs this version.
	Lockstep http.Handler
	// Update serves slipstream.link.v1.UpdateService on admitted sessions
	// of any version. Nil answers it 404.
	Update linkv1connect.UpdateServiceHandler
	Pair   PairFunc
	// Told is called when a pinned peer says this Node was superseded,
	// answering this Node's Hello or in its own. The link never checks the
	// proof. It must not block.
	Told func(from Key, s Superseded)
	// Redirected hears a pinned peer's notice of this Node's new
	// Controller, answering this Node's Hello or in its own. The link never
	// reads the notice. It must not block.
	Redirected func(from Key, r Redirect)
	// Unknown is called when a Node whose key this Node doesn't know says
	// Hello, before it is refused. It must not block.
	Unknown func(key Key, peer NodeInfo, from netip.AddrPort)
	Log     *slog.Logger
}

// Link holds this Node's sessions, at most one live per peer key.
type Link struct {
	cfg       Config
	self      Key
	cert      tls.Certificate
	mux       mux.Config
	advertise Addresses
	// kinds serves an accepted stream by the kind it opens with. A kind
	// with no entry is reset.
	kinds map[wire.Kind]func(*session, Stream)
	// lane is the ALPN of this build's lanes, and lanes serves them.
	lane  string
	lanes LaneHandler
	rpc   *wire.Conns
	http  *http.Server

	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup

	mu       sync.Mutex
	closed   bool
	bound    netip.AddrPort
	sessions map[*session]struct{}
	live     map[Key]*session
	kept     map[Key]*keeper
	subs     map[*subscriber]struct{}
	awaits   map[*await]struct{}
	// laneTraffic is every lane's bytes by peer key since the link
	// started. An entry is never removed.
	laneTraffic map[Key]*traffic
	relays      Relays
	relayUses   int
	dialing     Dialing

	spliceAdmit atomic.Pointer[SpliceAdmit]
}

func New(cfg Config) (*Link, error) {
	mc := mux.Config{Keepalive: cfg.Timings.Keepalive, WriteTimeout: cfg.Timings.WriteTimeout, StreamWindow: cfg.Settings.StreamWindow}
	if err := mc.Check(); err != nil {
		return nil, fmt.Errorf("link: %w", err)
	}
	cert, err := wire.Certificate(cfg.Key.key)
	if err != nil {
		return nil, err
	}
	var advertise Addresses
	if len(cfg.Settings.Advertise) > 0 {
		if advertise, err = ParseAddresses(cfg.Settings.Advertise); err != nil {
			return nil, fmt.Errorf("link.advertise: %w", err)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	l := &Link{
		cfg:         cfg,
		self:        cfg.Key.Public(),
		cert:        cert,
		mux:         mc,
		advertise:   advertise,
		lane:        wire.LaneALPN(cfg.Node.Version),
		rpc:         wire.NewConns(),
		ctx:         ctx,
		cancel:      cancel,
		sessions:    map[*session]struct{}{},
		live:        map[Key]*session{},
		kept:        map[Key]*keeper{},
		subs:        map[*subscriber]struct{}{},
		awaits:      map[*await]struct{}{},
		laneTraffic: map[Key]*traffic{},
	}
	l.kinds = map[wire.Kind]func(*session, Stream){
		wire.RPC: func(s *session, c Stream) { l.rpc.Push(rpcConn{c, s}) },
	}
	l.HandleStream(KindSplice, l.splice)
	l.http = wire.Server(cfg.Settings.StreamWindow, l.routes(), withSession, cfg.Log)
	l.wg.Go(func() { _ = l.http.Serve(l.rpc) })
	return l, nil
}

// Close ends every session and dial and waits for the link's goroutines
// and in-flight handlers.
func (l *Link) Close() error {
	l.mu.Lock()
	if l.closed {
		l.mu.Unlock()
		return nil
	}
	l.closed = true
	sessions := slices.Collect(maps.Keys(l.sessions))
	l.mu.Unlock()
	l.cancel()
	for _, s := range sessions {
		_ = s.mux.Close()
	}
	_ = l.rpc.Close()
	_ = l.http.Close()
	l.wg.Wait()
	return nil
}

// spawn runs fn on a goroutine Close waits for, unless the link is closed.
func (l *Link) spawn(fn func()) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.closed {
		return false
	}
	l.wg.Go(fn)
	return true
}

// Serve has the link advertise ln's address from now on, and returns the
// loop that accepts sessions on ln until ctx ends or Close.
func (l *Link) Serve(ln net.Listener) func(context.Context) error {
	l.mu.Lock()
	l.bound = addrPort(ln.Addr())
	l.mu.Unlock()
	return func(ctx context.Context) error { return l.accepting(ctx, ln) }
}

func (l *Link) accepting(ctx context.Context, ln net.Listener) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	stopLink := context.AfterFunc(l.ctx, cancel)
	defer stopLink()
	stopListener := context.AfterFunc(ctx, func() { _ = ln.Close() })
	defer stopListener()
	for {
		c, err := ln.Accept()
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return fmt.Errorf("link: accept: %w", err)
		}
		if !l.spawn(func() { l.acceptVia(c, Key{}, l.admit) }) {
			_ = c.Close()
			return nil
		}
	}
}

// acceptVia runs TLS on c with admit as the pin check. A lane goes to the
// lane handler. A session runs the mux, then gives the peer handshake to
// say Hello before closing the session. A session from an awaited
// Controller pairs and says Hello itself within that handshake. via is the
// relay c is spliced through, zero for a connection on the listener.
func (l *Link) acceptVia(raw net.Conn, via Key, admit wire.Accept) {
	ctx, cancel := context.WithTimeout(l.ctx, l.cfg.Timings.Handshake)
	defer cancel()
	c := newCounted(raw)
	tc := tls.Server(c, wire.ServerConfig(l.cert, l.lane, admit))
	if err := tc.HandshakeContext(ctx); err != nil {
		l.cfg.Log.Debug("link handshake failed", "remote", c.RemoteAddr().String(), "err", err)
		_ = c.Close()
		return
	}
	if tc.ConnectionState().NegotiatedProtocol == l.lane {
		l.serveLane(c, tc)
		return
	}
	s, err := l.start(c, tc, false, via)
	if err != nil {
		return
	}
	if l.pairAwaited(ctx, s) {
		return
	}
	select {
	case <-s.welcomed:
	case <-s.mux.Done():
	case <-ctx.Done():
		_ = s.mux.Close()
	}
}

// admit is the accepting side's pin check. A lane admits only a key the
// lane handler admits, and never asks Trust, so a key Trust admits only
// to Pair can't open one. A session admits an awaited Controller's key,
// or any key Trust does not refuse.
func (l *Link) admit(pub ed25519.PublicKey, alpn string) error {
	k := Key(pub)
	if alpn == l.lane {
		if l.lanes == nil || !l.lanes.Admit(k) {
			return fmt.Errorf("peer key %s is refused a lane", k.Fingerprint())
		}
		return nil
	}
	if l.isAwaited(k) {
		return nil
	}
	if _, refused := l.cfg.Trust.Admit(k).(Refused); refused {
		return fmt.Errorf("peer key %s is refused", k.Fingerprint())
	}
	return nil
}

// State is key's session as this Node sees it.
func (l *Link) State(key Key) State {
	l.mu.Lock()
	defer l.mu.Unlock()
	if s := l.live[key]; s != nil {
		return s.state()
	}
	return l.down(key)
}

// Subscribe yields every Change in order until ctx ends or Close. The link
// never waits on a slow reader: changes queue for it.
func (l *Link) Subscribe(ctx context.Context) <-chan Change {
	out := make(chan Change)
	sub := &subscriber{wake: make(chan struct{}, 1)}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.closed {
		close(out)
		return out
	}
	l.subs[sub] = struct{}{}
	l.wg.Go(func() {
		defer close(out)
		defer func() {
			l.mu.Lock()
			delete(l.subs, sub)
			l.mu.Unlock()
		}()
		for {
			l.mu.Lock()
			batch := sub.queue
			sub.queue = nil
			l.mu.Unlock()
			for _, c := range batch {
				select {
				case out <- c:
				case <-ctx.Done():
					return
				case <-l.ctx.Done():
					return
				}
			}
			select {
			case <-sub.wake:
			case <-ctx.Done():
				return
			case <-l.ctx.Done():
				return
			}
		}
	})
	return out
}

type subscriber struct {
	queue []Change
	wake  chan struct{}
}

// publish queues c for every subscriber. Callers hold l.mu, so subscribers
// see changes in the order the peer table took them.
func (l *Link) publish(c Change) {
	for sub := range l.subs {
		sub.queue = append(sub.queue, c)
		select {
		case sub.wake <- struct{}{}:
		default:
		}
	}
}

// Advertised is the address record this Node gives out: link.advertise
// when it is set, else the bound link address, or for an unspecified one
// every up, non-loopback, non-link-local unicast address it covers. It is
// false before Serve or with no such address.
func (l *Link) Advertised() (Addresses, bool) {
	l.mu.Lock()
	bound := l.bound
	l.mu.Unlock()
	if !bound.IsValid() {
		return Addresses{}, false
	}
	if !l.advertise.IsZero() {
		return l.advertise, true
	}
	return advertiseBound(bound)
}

func (l *Link) info() NodeInfo {
	n := l.cfg.Node
	n.Addresses, _ = l.Advertised()
	return n
}

// Client calls key's services. A call with no live session fails with
// ErrDisconnected, and a lockstep call to a peer on another version with
// ErrMismatched, both before a byte leaves.
func (l *Link) Client(key Key) *connect.Client {
	return connect.NewClient(peerTransport{l, key})
}

// UpdateClient calls key's UpdateService, which stays open between
// versions so a Worker can update.
func (l *Link) UpdateClient(key Key) linkv1connect.UpdateServiceClient {
	return linkv1connect.NewUpdateServiceClient(l.Client(key))
}

// peerTransport sends each call on the peer's live session at call time.
type peerTransport struct {
	l   *Link
	key Key
}

func (t peerTransport) NewClientStream(ctx context.Context, spec connect.Spec) (connect.ClientStream, error) {
	t.l.mu.Lock()
	s := t.l.live[t.key]
	t.l.mu.Unlock()
	switch {
	case s == nil:
		return nil, rpcError(connect.CodeUnavailable, ErrDisconnected)
	case !s.matched && !frozen(spec.Procedure):
		return nil, rpcError(connect.CodeFailedPrecondition, ErrMismatched)
	}
	return s.rpc.NewClientStream(ctx, spec) //nolint:wrapcheck // the session's transport reports the call's own error
}

var frozenPrefix = "/" + string(linkv1.File_slipstream_link_v1_link_proto.Package()) + "."

func frozen(path string) bool { return strings.HasPrefix(path, frozenPrefix) }

var errorWriter = connecthttp.NewErrorWriter()

// rpcError is err as a Connect error with code, matching err under
// errors.Is on this side.
func rpcError(code connect.Code, err error) *connect.Error {
	return connect.NewError(code, err.Error()).WithCause(err)
}

func addrPort(a net.Addr) netip.AddrPort {
	ta, ok := a.(*net.TCPAddr)
	if !ok {
		return netip.AddrPort{}
	}
	ap := ta.AddrPort()
	return netip.AddrPortFrom(ap.Addr().Unmap(), ap.Port())
}
