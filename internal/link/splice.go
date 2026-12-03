package link

import (
	"context"
	"crypto/ed25519"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"slices"
	"sync"

	"github.com/jatassi/slipstream/internal/link/internal/wire"
	linkv1 "github.com/jatassi/slipstream/internal/pb/slipstream/link/v1"
)

type SpliceUse uint8

const (
	SpliceSession SpliceUse = iota + 1
	SpliceLane
)

var ErrNoRelay = errors.New("link: no relay session")

// Relays is the Relay Node this Node reaches others through, and the one
// draining during a move. Either may be nil.
type Relays struct{ Current, Draining *Target }

// listed is the current relay, then the draining one, each when set.
func (r Relays) listed() []Target {
	var out []Target
	for _, t := range []*Target{r.Current, r.Draining} {
		if t != nil {
			out = append(out, *t)
		}
	}
	return out
}

// SetRelays replaces the relays from this Node's Network intent. A kept
// relay session stays while a use is open and the relay is still listed.
func (l *Link) SetRelays(r Relays) {
	l.mu.Lock()
	l.relays = r
	stopped := l.keepRelays()
	l.mu.Unlock()
	for _, key := range stopped {
		l.Reset(key)
	}
}

// UseRelay keeps a session to every listed relay until release. Uses are
// counted; release is idempotent.
func (l *Link) UseRelay() (release func()) {
	l.mu.Lock()
	l.relayUses++
	l.keepRelays()
	l.mu.Unlock()
	var once sync.Once
	return func() {
		once.Do(func() {
			l.mu.Lock()
			l.relayUses--
			stopped := l.keepRelays()
			l.mu.Unlock()
			for _, key := range stopped {
				l.Reset(key)
			}
		})
	}
}

// keepRelays keeps every listed relay while a use is open and lets go of
// the rest, returning the keys whose keepers stopped so the caller closes
// their sessions. Callers hold l.mu.
func (l *Link) keepRelays() []Key {
	listed := map[Key]Target{}
	if l.relayUses > 0 {
		for _, t := range l.relays.listed() {
			listed[t.Key] = t
		}
	}
	var stopped []Key
	for key, k := range l.kept {
		if _, ok := listed[key]; k.relay && !ok {
			k.relay = false
			if l.release(k) {
				stopped = append(stopped, key)
			}
		}
	}
	for _, t := range listed {
		if k := l.keeperOf(t); k != nil {
			if !k.held {
				k.target = t
			}
			k.relay = true
		}
	}
	return stopped
}

// isRelay reports whether key is the current or the draining relay.
func (l *Link) isRelay(key Key) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return slices.ContainsFunc(l.relays.listed(), func(t Target) bool { return t.Key == key })
}

// SpliceLane opens a Transfer lane to peer through the current relay, else
// the draining one, whichever has a live session. It returns the lane's
// TLS conn after the handshake, counted like a dialed lane.
// ErrNoRelay when neither has a live session.
func (l *Link) SpliceLane(ctx context.Context, peer Key) (net.Conn, error) {
	ctx, cancel := context.WithTimeout(ctx, l.cfg.Timings.Handshake)
	defer cancel()
	stop := context.AfterFunc(l.ctx, cancel)
	defer stop()
	pin := pinned(peer)
	c, tc, err := l.spliceTLS(ctx, l.relaySession(), peer, SpliceLane, wire.LaneConfig(l.cert, l.lane, func(pub ed25519.PublicKey, _ string) error { return pin(Key(pub)) }))
	if err != nil {
		return nil, fmt.Errorf("splice a lane to %s: %w", peer.Fingerprint(), err)
	}
	return l.countLane(c, tc, peer), nil
}

// spliceSession opens a session to t through the relay and says Hello,
// all within handshake.
func (l *Link) spliceSession(ctx context.Context, t Target) (*session, error) {
	return l.spliceSessionVia(ctx, l.relaySession(), t)
}

// spliceSessionVia is spliceSession through relay's session, nil when
// relay has none.
func (l *Link) spliceSessionVia(ctx context.Context, relay *session, t Target) (*session, error) {
	ctx, cancel := context.WithTimeout(ctx, l.cfg.Timings.Handshake)
	defer cancel()
	pin := pinned(t.Key)
	c, tc, err := l.spliceTLS(ctx, relay, t.Key, SpliceSession, wire.ClientConfig(l.cert, func(pub ed25519.PublicKey, _ string) error { return pin(Key(pub)) }))
	if err != nil {
		return nil, fmt.Errorf("splice a session to %s: %w", t.Key.Fingerprint(), err)
	}
	s, err := l.start(c, tc, true, relay.key)
	if err != nil {
		return nil, err
	}
	if err := l.hello(ctx, s, t.Redirect); err != nil {
		_ = s.mux.Close()
		return nil, err
	}
	return s, nil
}

// relaySession is the current relay's live session, else the draining
// one's, else nil.
func (l *Link) relaySession() *session {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, t := range l.relays.listed() {
		if s := l.live[t.Key]; s != nil {
			return s
		}
	}
	return nil
}

// spliceTLS opens a Splice for to and use on relay's session and runs the
// dial side of TLS with cfg over it. ErrNoRelay when relay is nil.
func (l *Link) spliceTLS(ctx context.Context, relay *session, to Key, use SpliceUse, cfg *tls.Config) (*counted, *tls.Conn, error) {
	if relay == nil {
		return nil, nil, ErrNoRelay
	}
	st, err := wire.Open(ctx, relay.mux, wire.Kind(KindSplice))
	if err != nil {
		return nil, nil, fmt.Errorf("%w: %w", ErrDisconnected, err)
	}
	if err := writeHeader(st, &linkv1.Splice{To: to[:], Use: linkv1.SpliceUse(use)}); err != nil {
		_ = st.Reset()
		return nil, nil, err
	}
	c := newCounted(st)
	tc := tls.Client(c, cfg)
	if err := tc.HandshakeContext(ctx); err != nil {
		_ = st.Reset()
		return nil, nil, fmt.Errorf("handshake through %s: %w", relay.key.Fingerprint(), err)
	}
	return c, tc, nil
}

// SpliceAdmit is the Relaying holder's check of one splice: from is the
// session it arrived on, to the key the opener named. It must not block.
type SpliceAdmit func(from, to Key) bool

// RelaySplices lets this Node copy splices that admit allows. Nil stops
// relaying new splices; copies in flight run until either end closes.
func (l *Link) RelaySplices(admit SpliceAdmit) {
	if admit == nil {
		l.spliceAdmit.Store(nil)
		return
	}
	l.spliceAdmit.Store(&admit)
}

// splice serves kind 5. A Splice to this Node must come from a listed
// relay, and its inner TLS must pin the from the relay wrote; any other is
// relayed under the SpliceAdmit, with from set to the arriving session's
// key.
func (l *Link) splice(peer Key, st Stream) {
	var h linkv1.Splice
	to, err := readSplice(st, &h)
	if err != nil {
		_ = st.Reset()
		return
	}
	if to == l.self {
		l.acceptSplice(peer, st, h.GetFrom())
		return
	}
	l.relaySplice(peer, to, h.GetUse(), st)
}

func readSplice(st Stream, h *linkv1.Splice) (Key, error) {
	if err := readHeader(st, h); err != nil {
		return Key{}, err
	}
	to, err := KeyFromBytes(h.GetTo())
	if err != nil {
		return Key{}, fmt.Errorf("%w: %w", ErrHeader, err)
	}
	return to, nil
}

func (l *Link) acceptSplice(relay Key, st Stream, rawFrom []byte) {
	from, err := KeyFromBytes(rawFrom)
	if err != nil || !l.isRelay(relay) {
		_ = st.Reset()
		return
	}
	l.acceptVia(st, relay, func(pub ed25519.PublicKey, alpn string) error {
		if k := Key(pub); k != from {
			return fmt.Errorf("peer key %s isn't the key %s the relay spliced from", k.Fingerprint(), from.Fingerprint())
		}
		return l.admit(pub, alpn)
	})
}

func (l *Link) relaySplice(from, to Key, use linkv1.SpliceUse, in Stream) {
	admit := l.spliceAdmit.Load()
	l.mu.Lock()
	s := l.live[to]
	l.mu.Unlock()
	if admit == nil || s == nil || !(*admit)(from, to) {
		_ = in.Reset()
		return
	}
	ctx, cancel := context.WithTimeout(l.ctx, l.cfg.Timings.Handshake)
	defer cancel()
	out, err := wire.Open(ctx, s.mux, wire.Kind(KindSplice))
	if err != nil {
		_ = in.Reset()
		return
	}
	if err := writeHeader(out, &linkv1.Splice{To: to[:], Use: use, From: from[:]}); err != nil {
		_ = out.Reset()
		_ = in.Reset()
		return
	}
	var wg sync.WaitGroup
	wg.Go(func() { copyHalf(out, in) })
	copyHalf(in, out)
	wg.Wait()
}

// copyHalf copies src to dst and half-closes dst at src's end, or resets
// both when either fails.
func copyHalf(dst, src Stream) {
	if _, err := io.Copy(dst, src); err != nil {
		_ = src.Reset()
		_ = dst.Reset()
		return
	}
	_ = dst.Close()
}
