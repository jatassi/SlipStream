package link

import (
	"bytes"
	"context"
	"crypto/tls"
	"net"
	"net/http"
	"net/netip"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"

	"github.com/jatassi/slipstream/internal/bencode"
	"github.com/jatassi/slipstream/internal/link/internal/mux"
	"github.com/jatassi/slipstream/internal/link/internal/wire"
	linkv1 "github.com/jatassi/slipstream/internal/pb/slipstream/link/v1"
	"github.com/jatassi/slipstream/internal/pb/slipstream/link/v1/linkv1connect"
)

// MaxMessage is the largest message a call over the link reads: a
// .torrent at bencode.MaxTorrent, or its info dictionary, with room for
// the rest of the message.
const MaxMessage = bencode.MaxTorrent + 6<<20

// session is one authenticated connection to a peer. It is live once it
// is the peer table's entry for its key.
type session struct {
	key           Key
	mux           *mux.Session
	conn          *counted
	local, remote netip.AddrPort
	dialed        bool
	via           Key
	http          *http.Transport
	rpc           connect.Transport
	// welcomed is closed once the session is live. peer, matched and
	// generation are set before, under the link's lock, and never change
	// after.
	welcomed   chan struct{}
	peer       NodeInfo
	matched    bool
	generation uint64
}

func (s *session) state() Live {
	return Live{Peer: s.peer, Matched: s.matched, Local: s.local, Remote: s.remote, Dialed: s.dialed, Via: s.via, Generation: s.generation}
}

func (s *session) spliced() bool { return s.via != Key{} }

func (s *session) linkService() linkv1connect.LinkServiceClient {
	return linkv1connect.NewLinkServiceClient(connect.NewClient(s.rpc))
}

// start runs a mux session over tc, the authenticated TLS connection over
// c, and serves its streams until it ends. via is the relay c is spliced
// through, zero when c is direct.
func (l *Link) start(c *counted, tc *tls.Conn, dialed bool, via Key) (*session, error) {
	pub, err := wire.PeerKey(tc.ConnectionState())
	if err != nil {
		_ = tc.Close()
		return nil, err
	}
	side := mux.Server
	if dialed {
		side = mux.Client
	}
	ms, err := side(unnotified{tc, c}, l.mux)
	if err != nil {
		_ = tc.Close()
		return nil, err
	}
	s := &session{
		key:      Key(pub),
		mux:      ms,
		conn:     c,
		local:    addrPort(tc.LocalAddr()),
		remote:   addrPort(tc.RemoteAddr()),
		dialed:   dialed,
		via:      via,
		welcomed: make(chan struct{}),
	}
	s.http = wire.Transport(l.cfg.Settings.StreamWindow, func(ctx context.Context) (net.Conn, error) {
		return wire.Open(ctx, ms, wire.RPC)
	})
	s.rpc = connecthttp.NewTransport(&http.Client{Transport: s.http}, "http://"+s.key.String(), connecthttp.WithReadMaxBytes(MaxMessage))
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.closed {
		_ = ms.Close()
		return nil, net.ErrClosed
	}
	l.sessions[s] = struct{}{}
	l.wg.Go(func() { l.run(s) })
	return s, nil
}

// unnotified is a session's or a lane's TLS connection, closed by closing
// its TCP connection. The mux and the chunk protocol frame what they
// carry, so a close_notify adds nothing, and writing one could hold the
// close for 5 s on a peer that stopped reading.
type unnotified struct {
	*tls.Conn
	tcp net.Conn
}

func (c unnotified) Close() error { return c.tcp.Close() } //nolint:wrapcheck // the connection's own error

// run serves s's streams by kind, then retires s once it ends.
func (l *Link) run(s *session) {
	for {
		st, err := s.mux.Accept()
		if err != nil {
			break
		}
		l.wg.Go(func() {
			k, err := wire.ReadKind(st)
			if serve := l.kinds[k]; err == nil && serve != nil {
				serve(s, st)
				return
			}
			_ = st.Reset()
		})
	}
	s.http.CloseIdleConnections()
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.sessions, s)
	if l.live[s.key] == s {
		delete(l.live, s.key)
		l.publish(Change{Key: s.key, State: l.down(s.key)})
	}
}

// welcome makes s its key's live session, closing the one it replaces.
// generation is the peer's Welcome's, 0 on the side that accepted s. It is
// false when s has already ended, or when s doesn't replace the live
// session.
func (l *Link) welcome(s *session, peer NodeInfo, generation uint64) bool {
	l.mu.Lock()
	select {
	case <-s.mux.Done():
		l.mu.Unlock()
		return false
	default:
	}
	old := l.live[s.key]
	if old == s {
		l.mu.Unlock()
		return true
	}
	if old != nil && !l.replaces(s, old) {
		l.mu.Unlock()
		return false
	}
	s.peer, s.matched, s.generation = peer, peer.Version == l.cfg.Node.Version, generation
	l.live[s.key] = s
	if k := l.kept[s.key]; k != nil && s.dialed {
		k.refused = 0
	}
	close(s.welcomed)
	l.publish(Change{Key: s.key, State: s.state()})
	l.mu.Unlock()
	if old != nil {
		_ = old.mux.Close()
	}
	return true
}

// replaces reports whether s takes over from old, the live session to
// the same key. A higher rank wins. Between equal ranks the newer session
// wins, unless the two were dialed by opposite sides and s loses the
// tie-break. Callers hold l.mu.
func (l *Link) replaces(s, old *session) bool {
	if rs, ro := rank(s, l.relays), rank(old, l.relays); rs != ro {
		return rs > ro
	}
	return old.dialed == s.dialed || l.dialedByLower(s)
}

// rank orders sessions to one peer: direct, then spliced through the
// current relay, then spliced through any other.
func rank(s *session, r Relays) int {
	switch {
	case !s.spliced():
		return 2
	case r.Current != nil && s.via == r.Current.Key:
		return 1
	}
	return 0
}

// dialedByLower reports whether the lower of the two keys dialed s. When
// both sides dial, each side keeps the session this picks, so both keep
// the same one: the dialer drops the other on Welcome and the acceptor
// answers its Hello Unavailable.
func (l *Link) dialedByLower(s *session) bool {
	if s.dialed {
		return bytes.Compare(l.self[:], s.key[:]) < 0
	}
	return bytes.Compare(s.key[:], l.self[:]) < 0
}

// rpcConn is an RPC-kind stream, carrying its session to the handlers.
type rpcConn struct {
	net.Conn
	s *session
}

type sessionKey struct{}

func withSession(ctx context.Context, c net.Conn) context.Context {
	if rc, ok := c.(rpcConn); ok {
		return context.WithValue(ctx, sessionKey{}, rc.s)
	}
	return ctx
}

func sessionOf(ctx context.Context) *session {
	s, _ := ctx.Value(sessionKey{}).(*session)
	return s
}

// PeerOf is the key of the peer whose call ctx serves.
func PeerOf(ctx context.Context) (Key, bool) {
	if s := sessionOf(ctx); s != nil {
		return s.key, true
	}
	return Key{}, false
}

// PeerInfoOf is the caller's NodeInfo from its Hello, on a handler the
// link mounted.
func PeerInfoOf(ctx context.Context) (NodeInfo, bool) {
	if s := sessionOf(ctx); s != nil {
		return s.peer, true
	}
	return NodeInfo{}, false
}

// routes serves Pair and Hello itself, admits UpdateService across
// versions to its handler, refuses the rest of slipstream.link.v1, and
// gates the lockstep handler.
func (l *Link) routes() http.Handler {
	srv := connect.NewServer()
	linkv1connect.RegisterLinkServiceHandler(srv, linkService{l})
	if l.cfg.Update != nil {
		linkv1connect.RegisterUpdateServiceHandler(srv, updateService{l})
	}
	m := http.NewServeMux()
	connecthttp.Mount(m, srv)
	m.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if frozen(r.URL.Path) {
			http.NotFound(w, r)
			return
		}
		if err := l.admitted(r.Context(), sessionOf(r.Context()), false); err != nil {
			_ = errorWriter.Write(w, r, err)
			return
		}
		l.cfg.Lockstep.ServeHTTP(w, r)
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !l.enter() {
			_ = errorWriter.Write(w, r, rpcError(connect.CodeUnavailable, errClosed))
			return
		}
		defer l.wg.Done()
		m.ServeHTTP(w, r)
	})
}

// enter counts a handler Close waits for, unless the link is closed.
func (l *Link) enter() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.closed {
		return false
	}
	l.wg.Add(1)
	return true
}

// admitted waits for s's Hello, then reports whether s is live with a peer
// on this version, or on any version when acrossVersions. A peer may call
// before its own side has the Welcome.
func (l *Link) admitted(ctx context.Context, s *session, acrossVersions bool) error {
	select {
	case <-s.welcomed:
	case <-s.mux.Done():
	case <-ctx.Done():
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	switch {
	case l.live[s.key] != s:
		return rpcError(connect.CodeUnavailable, ErrDisconnected)
	case !s.matched && !acrossVersions:
		return rpcError(connect.CodeFailedPrecondition, ErrMismatched)
	}
	return nil
}

// updateService runs the configured UpdateService handler on sessions
// admitted across versions.
type updateService struct{ l *Link }

func (h updateService) GetManifest(ctx context.Context, req *linkv1.GetManifestRequest) (*linkv1.GetManifestResponse, error) {
	if err := h.l.admitted(ctx, sessionOf(ctx), true); err != nil {
		return nil, err
	}
	return h.l.cfg.Update.GetManifest(ctx, req)
}

func (h updateService) FetchArtifact(ctx context.Context, req *linkv1.FetchArtifactRequest, out linkv1connect.UpdateServiceFetchArtifactServerStream) error {
	if err := h.l.admitted(ctx, sessionOf(ctx), true); err != nil {
		return err
	}
	return h.l.cfg.Update.FetchArtifact(ctx, req, out)
}

type linkService struct{ l *Link }

func (h linkService) Pair(ctx context.Context, req *linkv1.PairRequest) (*linkv1.PairResponse, error) {
	s := sessionOf(ctx)
	switch h.l.cfg.Trust.Admit(s.key).(type) {
	case Pairing, Pinned, Removed:
		return h.l.cfg.Pair(ctx, s.key, req)
	}
	return &linkv1.PairResponse{Outcome: &linkv1.PairResponse_Refused{
		Refused: &linkv1.Refused{Reason: linkv1.RefusedReason_REFUSED_REASON_NOT_A_CONTROLLER},
	}}, nil
}

func (h linkService) Hello(ctx context.Context, req *linkv1.HelloRequest) (*linkv1.HelloResponse, error) {
	s := sessionOf(ctx)
	switch a := h.l.cfg.Trust.Admit(s.key).(type) {
	case Pinned:
		if req.GetSuperseded() != nil {
			return h.supersededBy(s, req.GetSuperseded())
		}
		if req.GetRedirect() != nil {
			return h.redirectedBy(s, req.GetRedirect()), nil
		}
		peer, err := parseNodeInfo(req.GetNode())
		if err != nil {
			return nil, rpcError(connect.CodeInvalidArgument, err)
		}
		if !h.l.welcome(s, peer, 0) {
			return nil, rpcError(connect.CodeUnavailable, ErrDisconnected)
		}
		return &linkv1.HelloResponse{Outcome: &linkv1.HelloResponse_Welcome{
			Welcome: &linkv1.Welcome{Node: h.l.info().proto(), ControllerGeneration: a.Generation},
		}}, nil
	case Superseded:
		return &linkv1.HelloResponse{Outcome: &linkv1.HelloResponse_Superseded{Superseded: a.proto()}}, nil
	case Redirect:
		return &linkv1.HelloResponse{Outcome: &linkv1.HelloResponse_Redirect{Redirect: a.proto()}}, nil
	case Removed:
		return &linkv1.HelloResponse{Outcome: &linkv1.HelloResponse_Refused{
			Refused: &linkv1.Refused{Reason: linkv1.RefusedReason_REFUSED_REASON_REMOVED},
		}}, nil
	}
	if peer, err := parseNodeInfo(req.GetNode()); err == nil {
		h.l.cfg.Unknown(s.key, peer, s.remote)
	}
	return &linkv1.HelloResponse{Outcome: &linkv1.HelloResponse_Refused{
		Refused: &linkv1.Refused{Reason: linkv1.RefusedReason_REFUSED_REASON_UNKNOWN_KEY},
	}}, nil
}

// supersededBy answers a pinned peer's Hello that says this Node was
// superseded: Told hears it, and the session is refused, never live.
func (h linkService) supersededBy(s *session, p *linkv1.Superseded) (*linkv1.HelloResponse, error) {
	sup, err := parseSuperseded(p)
	if err != nil {
		return nil, rpcError(connect.CodeInvalidArgument, err)
	}
	h.l.cfg.Told(s.key, sup)
	return &linkv1.HelloResponse{Outcome: &linkv1.HelloResponse_Refused{
		Refused: &linkv1.Refused{Reason: linkv1.RefusedReason_REFUSED_REASON_SUPERSEDED},
	}}, nil
}

// redirectedBy answers a pinned peer's Hello that carries the notice of
// this Node's new Controller: Redirected hears it, and the session is
// refused, never live.
func (h linkService) redirectedBy(s *session, p *linkv1.Redirect) *linkv1.HelloResponse {
	h.l.cfg.Redirected(s.key, parseRedirect(p))
	return &linkv1.HelloResponse{Outcome: &linkv1.HelloResponse_Refused{
		Refused: &linkv1.Refused{Reason: linkv1.RefusedReason_REFUSED_REASON_SUPERSEDED},
	}}
}
