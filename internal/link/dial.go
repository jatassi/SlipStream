package link

import (
	"context"
	"crypto/ed25519"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"sync"
	"time"

	"github.com/jatassi/slipstream/internal/backoff"
	"github.com/jatassi/slipstream/internal/joincode"
	"github.com/jatassi/slipstream/internal/link/internal/wire"
	linkv1 "github.com/jatassi/slipstream/internal/pb/slipstream/link/v1"
)

// atCeiling is a retry count whose backoff is redial_max.
const atCeiling = 64

type keeper struct {
	cancel context.CancelFunc
	// The rest is guarded by the link's lock. held is set by Keep, and
	// relay while a relay use is open and the key is a listed relay.
	target      Target
	refused     linkv1.RefusedReason
	held, relay bool
}

// Keep holds a session to t, re-dialing after every end until Drop or
// Close. Keeping a kept key again replaces its addresses for the next dial.
func (l *Link) Keep(t Target) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if k := l.keeperOf(t); k != nil {
		k.target, k.held = t, true
	}
}

// keeperOf is t's keeper, started if t has none, or nil once the link is
// closed. Callers hold l.mu.
func (l *Link) keeperOf(t Target) *keeper {
	if l.closed {
		return nil
	}
	if k := l.kept[t.Key]; k != nil {
		return k
	}
	ctx, cancel := context.WithCancel(l.ctx)
	k := &keeper{cancel: cancel, target: t}
	l.kept[t.Key] = k
	l.wg.Go(func() { l.keep(ctx, k) })
	return k
}

// Drop stops keeping key and closes its session, unless a relay use still
// keeps it.
func (l *Link) Drop(key Key) {
	l.mu.Lock()
	k := l.kept[key]
	if k == nil {
		l.mu.Unlock()
		l.Reset(key)
		return
	}
	k.held = false
	stopped := l.release(k)
	l.mu.Unlock()
	if stopped {
		l.Reset(key)
	}
}

// release stops k once neither Keep nor a relay use holds it, and reports
// whether it did. Callers hold l.mu and close the key's session.
func (l *Link) release(k *keeper) bool {
	if k.held || k.relay {
		return false
	}
	key := k.target.Key
	k.cancel()
	delete(l.kept, key)
	if k.refused != 0 && l.live[key] == nil {
		l.publish(Change{Key: key, State: Down{}})
	}
	return true
}

// Reset closes key's live session and leaves its keeper, which dials
// again.
func (l *Link) Reset(key Key) {
	l.mu.Lock()
	s := l.live[key]
	l.mu.Unlock()
	if s != nil {
		_ = s.mux.Close()
	}
}

// answered records the peer's refusal of k's last Hello, which Down
// carries while no session is live. welcome clears it on a Welcome.
func (l *Link) answered(k *keeper, refused linkv1.RefusedReason) {
	l.mu.Lock()
	defer l.mu.Unlock()
	key := k.target.Key
	if l.kept[key] != k || k.refused == refused {
		return
	}
	k.refused = refused
	if l.live[key] == nil {
		l.publish(Change{Key: key, State: Down{Refused: refused}})
	}
}

// down is key's state with no live session. Callers hold l.mu.
func (l *Link) down(key Key) Down {
	if k := l.kept[key]; k != nil {
		return Down{Refused: k.refused}
	}
	return Down{}
}

// keep dials, says Hello, awaits the session's end and backs off. A
// Welcome resets the attempt count, and a refused Hello waits at
// redial_max, logged once per change.
func (l *Link) keep(ctx context.Context, k *keeper) {
	var st keeping
	defer st.holdRelay(l, false)
	for {
		if s := l.reach(ctx, k, &st); s != nil && !s.spliced() {
			st.n = 0
			select {
			case <-s.mux.Done():
			case <-ctx.Done():
				return
			}
		}
		wait := time.NewTimer(backoff.Delay(l.cfg.Timings.RedialMin, l.cfg.Timings.RedialMax, st.n, l.cfg.Rand))
		st.n++
		select {
		case <-wait.C:
		case <-ctx.Done():
			wait.Stop()
			return
		}
	}
}

// keeping is one keeper's loop state.
type keeping struct {
	// n counts attempts since the last direct session.
	n       int
	refusal string
	// failingSince is the first failed direct attempt since the last
	// direct session, zero while one is live.
	failingSince time.Time
	// releaseRelay is set while the keeper holds a relay use.
	releaseRelay func()
}

// reach returns k's live session, attempting direct when it has none or a
// spliced one. Once direct attempts to a Spliceable target have failed for
// DirectAfter it holds a relay use and, with no session, splices one
// through the relay.
func (l *Link) reach(ctx context.Context, k *keeper, st *keeping) *session {
	l.mu.Lock()
	t := k.target
	s := l.live[t.Key]
	l.mu.Unlock()
	if s == nil || s.spliced() {
		direct, err := l.attempt(ctx, t)
		l.noteAttempt(k, st, err)
		if direct != nil {
			s = direct
		}
	}
	switch {
	case s != nil && !s.spliced():
		st.failingSince = time.Time{}
	case st.failingSince.IsZero():
		st.failingSince = time.Now()
	}
	splicing := t.Spliceable && !st.failingSince.IsZero() && time.Since(st.failingSince) >= l.cfg.DirectAfter
	st.holdRelay(l, splicing)
	if splicing && s == nil {
		var err error
		s, err = l.spliceSession(ctx, t)
		l.noteAttempt(k, st, err)
	}
	return s
}

// noteAttempt records how k's peer answered an attempt, waiting at
// redial_max after a refusal.
func (l *Link) noteAttempt(k *keeper, st *keeping, err error) {
	if l.turnedAway(k, err, &st.refusal) {
		st.n = atCeiling
	}
}

// holdRelay takes a relay use when hold and none is held, and releases
// the one held when not.
func (st *keeping) holdRelay(l *Link, hold bool) {
	switch {
	case hold && st.releaseRelay == nil:
		st.releaseRelay = l.UseRelay()
	case !hold && st.releaseRelay != nil:
		st.releaseRelay()
		st.releaseRelay = nil
	}
}

// turnedAway records how k's peer answered an attempt and logs a refused,
// superseded or redirected Hello once per change of refusal. It is true
// for those three answers.
func (l *Link) turnedAway(k *keeper, err error, refusal *string) bool {
	peer := k.target.Key.Fingerprint()
	var refused *RefusedError
	var superseded *SupersededError
	var redirect *RedirectError
	switch {
	case err == nil:
		*refusal = ""
	case errors.As(err, &refused) || errors.As(err, &superseded) || errors.As(err, &redirect):
		if err.Error() != *refusal {
			*refusal = err.Error()
			l.cfg.Log.Warn("link refused", "peer", peer, "err", err)
		}
		var reason linkv1.RefusedReason
		if refused != nil {
			reason = refused.Reason
		}
		l.answered(k, reason)
		if superseded != nil {
			l.told(k.target.Key, Superseded{By: superseded.By, Addresses: superseded.Addresses, Proof: superseded.Proof})
		}
		if redirect != nil {
			l.redirected(k.target.Key, redirect.Redirect)
		}
		return true
	default:
		l.cfg.Log.Debug("link dial failed", "peer", peer, "err", err)
	}
	return false
}

// attempt dials t and says Hello, all within handshake.
func (l *Link) attempt(ctx context.Context, t Target) (*session, error) {
	ctx, cancel := context.WithTimeout(ctx, l.cfg.Timings.Handshake)
	defer cancel()
	s, err := l.dialSession(ctx, t.Addresses, pinned(t.Key))
	if err != nil {
		return nil, err
	}
	if err := l.hello(ctx, s, t.Redirect); err != nil {
		_ = s.mux.Close()
		return nil, err
	}
	return s, nil
}

// Paired is a Pair the Controller accepted, with the session live.
type Paired struct {
	NodeID []byte
	// Name is this Node's name as the Controller recorded it.
	Name           string
	ControllerName string
	Controller     Key
	// Node is the Controller's, from its Welcome.
	Node NodeInfo
	// Remote is the Controller's address on the session Pair made live.
	Remote netip.AddrPort
	// Superseded is each old Controller key the Controller replaced, with
	// the proof that fences it.
	Superseded []SupersededProof
	// Generation is the Controller's, from its Welcome.
	Generation uint64
}

// Pair dials code's Controller, checking its key against the code, sends
// Pair{secret, name} and then Hello, all within join_dial. It returns once
// the session is live.
// A Controller's refusal is a *RefusedError, and a peer whose key the
// code does not name fails with ErrKeyMismatch.
func (l *Link) Pair(ctx context.Context, code joincode.Code, name string) (Paired, error) {
	addrs, err := ParseAddresses(code.Addresses())
	if err != nil {
		return Paired{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, l.cfg.Timings.JoinDial)
	defer cancel()
	stop := context.AfterFunc(l.ctx, cancel)
	defer stop()
	s, err := l.dialSession(ctx, addrs, func(k Key) error {
		if !code.Names(k[:]) {
			return fmt.Errorf("%w: it holds key %s", ErrKeyMismatch, k.Fingerprint())
		}
		return nil
	})
	if err != nil {
		return Paired{}, err
	}
	return l.pairOn(ctx, s, code, name)
}

// pairOn sends Pair{secret, name} and then Hello on s, closing s unless
// both succeed.
func (l *Link) pairOn(ctx context.Context, s *session, code joincode.Code, name string) (Paired, error) {
	paired, err := l.pair(ctx, s, code.Secret(), name)
	var superseded []SupersededProof
	if err == nil {
		superseded, err = parseSupersededProofs(paired.GetSuperseded())
	}
	if err == nil {
		err = l.hello(ctx, s, nil)
	}
	if err != nil {
		_ = s.mux.Close()
		return Paired{}, err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return Paired{NodeID: paired.GetNodeId(), Name: paired.GetName(), ControllerName: paired.GetControllerName(), Controller: s.key, Node: s.peer, Remote: s.remote, Superseded: superseded, Generation: s.generation}, nil
}

func (l *Link) pair(ctx context.Context, s *session, secret [joincode.SecretSize]byte, name string) (*linkv1.Paired, error) {
	res, err := s.linkService().Pair(ctx, &linkv1.PairRequest{Secret: secret[:], Name: name})
	if err != nil {
		return nil, fmt.Errorf("pair: %w", err)
	}
	switch o := res.GetOutcome().(type) {
	case *linkv1.PairResponse_Paired:
		return o.Paired, nil
	case *linkv1.PairResponse_Refused:
		return nil, &RefusedError{Reason: o.Refused.GetReason()}
	}
	return nil, errors.New("pair: the peer responded with neither Paired nor Refused")
}

// hello says Hello on s, carrying redirect when set, and makes s live on a
// Welcome.
func (l *Link) hello(ctx context.Context, s *session, redirect *Redirect) error {
	req := &linkv1.HelloRequest{Node: l.info().proto()}
	if redirect != nil {
		req.Redirect = redirect.proto()
	}
	res, err := s.linkService().Hello(ctx, req)
	if err != nil {
		return fmt.Errorf("hello: %w", err)
	}
	switch o := res.GetOutcome().(type) {
	case *linkv1.HelloResponse_Welcome:
		peer, err := parseNodeInfo(o.Welcome.GetNode())
		if err != nil {
			return fmt.Errorf("hello: %w", err)
		}
		if !l.welcome(s, peer, o.Welcome.GetControllerGeneration()) {
			return ErrDisconnected
		}
		return nil
	case *linkv1.HelloResponse_Superseded:
		sup, err := parseSuperseded(o.Superseded)
		if err != nil {
			return fmt.Errorf("hello: %w", err)
		}
		return &SupersededError{By: sup.By, Addresses: sup.Addresses, Proof: sup.Proof}
	case *linkv1.HelloResponse_Redirect:
		return &RedirectError{Redirect: parseRedirect(o.Redirect)}
	case *linkv1.HelloResponse_Refused:
		return &RefusedError{Reason: o.Refused.GetReason()}
	}
	return fmt.Errorf("hello: the peer responded with %T, which this build doesn't support", res.GetOutcome())
}

// Tell dials t and says Hello carrying s, so that t's Node learns which
// key superseded it, and closes the session once t answers, never making
// it live. It returns nil once t answered, whatever the answer.
func (l *Link) Tell(ctx context.Context, t Target, s Superseded) error {
	ctx, cancel := context.WithTimeout(ctx, l.cfg.Timings.Handshake)
	defer cancel()
	stop := context.AfterFunc(l.ctx, cancel)
	defer stop()
	sess, err := l.dialSession(ctx, t.Addresses, pinned(t.Key))
	if err != nil {
		return err
	}
	defer func() { _ = sess.mux.Close() }()
	if _, err := sess.linkService().Hello(ctx, &linkv1.HelloRequest{Node: l.info().proto(), Superseded: s.proto()}); err != nil {
		return fmt.Errorf("hello: %w", err)
	}
	return nil
}

// told hands Told a pinned peer's word that s.By superseded this Node.
func (l *Link) told(from Key, s Superseded) {
	if _, pinned := l.cfg.Trust.Admit(from).(Pinned); pinned {
		l.cfg.Told(from, s)
	}
}

// redirected hands Redirected a pinned peer's notice of this Node's new
// Controller.
func (l *Link) redirected(from Key, r Redirect) {
	if _, pinned := l.cfg.Trust.Admit(from).(Pinned); pinned {
		l.cfg.Redirected(from, r)
	}
}

// dialSession races addrs with pin as the check of the peer's key, and
// starts a session on the connection that wins.
func (l *Link) dialSession(ctx context.Context, addrs Addresses, pin func(Key) error) (*session, error) {
	c, tc, err := l.race(ctx, addrs, wire.ClientConfig(l.cert, func(pub ed25519.PublicKey, _ string) error { return pin(Key(pub)) }))
	if err != nil {
		return nil, err
	}
	return l.start(c, tc, true, Key{})
}

// race dials every address of the families SetDialing allows, IPv6 at
// once and IPv4 after fallback_delay unless an IPv6 dial connected first,
// or at once when every IPv6 dial failed, and runs TLS with cfg on each.
// IPv6 dials leave from Dialing.Source6 when it is set, else from the
// Node's pick, and one that can't fails its leg. The first connection
// through TLS wins and the rest are closed.
func (l *Link) race(ctx context.Context, addrs Addresses, cfg *tls.Config) (*counted, *tls.Conn, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	l.mu.Lock()
	d := l.dialing
	l.mu.Unlock()
	v6, v4 := d.families(addrs)
	if len(v6)+len(v4) == 0 {
		return nil, nil, errNoFamily
	}
	source6 := d.Source6
	if !source6.IsValid() && d.Pick != nil {
		source6 = d.Pick()
	}
	r := &racer{l: l, ctx: ctx, cfg: cfg, source6: source6, results: make(chan dialed, len(v6)+len(v4)), connected6: make(chan struct{}, len(v6))}
	r.dial(v6, true)
	pending, failed6, connected := len(v6), 0, false
	startV4 := func() {
		pending += len(v4)
		r.dial(v4, false)
		v4 = nil
	}
	if len(v6) == 0 {
		startV4()
	}
	fallback := time.NewTimer(l.cfg.Timings.FallbackDelay)
	defer fallback.Stop()
	var errs []error
	for pending > 0 {
		select {
		case <-r.connected6:
			connected = true
		case <-fallback.C:
			if !connected {
				startV4()
			}
		case d := <-r.results:
			pending--
			if d.err == nil {
				return d.c, d.tc, nil
			}
			errs = append(errs, d.err)
			if d.ipv6 {
				failed6++
			}
			if d.ipv6 && failed6 == len(v6) {
				startV4()
			}
		}
	}
	return nil, nil, errors.Join(errs...)
}

// racer runs one race's dials. The first to finish TLS claims the race;
// any that finish after close their connection.
type racer struct {
	l          *Link
	ctx        context.Context
	cfg        *tls.Config
	source6    netip.Addr
	results    chan dialed
	connected6 chan struct{}

	mu  sync.Mutex
	won bool
}

type dialed struct {
	c    *counted
	tc   *tls.Conn
	err  error
	ipv6 bool
}

func (r *racer) dial(addrs []netip.AddrPort, ipv6 bool) {
	for _, a := range addrs {
		if !r.l.spawn(func() { r.results <- r.connect(a, ipv6) }) {
			r.results <- dialed{err: errClosed, ipv6: ipv6}
		}
	}
}

func (r *racer) connect(a netip.AddrPort, ipv6 bool) dialed {
	var raw net.Conn
	var err error
	if ipv6 && r.source6.IsValid() {
		raw, err = r.l.cfg.Net.DialFrom(r.ctx, "tcp6", r.source6, a.String())
	} else {
		raw, err = r.l.cfg.Net.DialContext(r.ctx, "tcp", a.String())
	}
	if err != nil {
		return dialed{err: fmt.Errorf("dial %s: %w", a, err), ipv6: ipv6}
	}
	if ipv6 {
		r.connected6 <- struct{}{}
	}
	c := newCounted(raw)
	tc := tls.Client(c, r.cfg)
	if err := tc.HandshakeContext(r.ctx); err != nil {
		_ = c.Close()
		return dialed{err: fmt.Errorf("handshake with %s: %w", a, err), ipv6: ipv6}
	}
	r.mu.Lock()
	lost := r.won
	r.won = true
	r.mu.Unlock()
	if lost {
		_ = c.Close()
		return dialed{err: errLostRace, ipv6: ipv6}
	}
	return dialed{c: c, tc: tc, ipv6: ipv6}
}

var (
	errLostRace = errors.New("another address connected first")
	errClosed   = errors.New("the link is closed")
	errNoFamily = errors.New("the peer has no address in the family this Node connects over")
)
