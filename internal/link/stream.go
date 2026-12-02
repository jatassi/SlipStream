package link

import (
	"context"
	"fmt"
	"time"

	"github.com/jatassi/slipstream/internal/link/internal/mux"
	"github.com/jatassi/slipstream/internal/link/internal/wire"
)

// Kind names what a stream carries. The link serves kind 1, its RPC, itself.
type Kind byte

const (
	KindTransfer Kind = 2
	// KindServe is one HTTP/1.1 connection from a Serving Worker to the
	// Controller. It is frozen, and admitted on a mismatched session, so a
	// Serving Worker keeps serving through an update (ADR 0003).
	KindServe Kind = 3
	// KindForward carries one client connection from the Relay Node to the
	// Node a forward names. Frozen: its header is slipstream.link.v1.Forward.
	KindForward Kind = 4
	// KindSplice carries a Node link session or a Transfer lane through the
	// Relay Node. Frozen: its header is slipstream.link.v1.Splice.
	KindSplice Kind = 5
)

// crossesVersions reports whether kind is admitted on a session with a
// peer on another version: the frozen kinds are.
func crossesVersions(kind Kind) bool {
	return kind == KindServe || kind == KindForward || kind == KindSplice
}

// framed reports whether kind's stream opens with a header, which its
// handler reads within handshake.
func framed(kind Kind) bool { return kind == KindForward || kind == KindSplice }

// Stream is one stream of a session. Reset abandons it in both directions.
type Stream = mux.Stream

// OpenStream opens a stream of kind on key's live session. It fails before
// sending with ErrDisconnected, or, for every kind but the frozen ones,
// with ErrMismatched when the peer runs another version.
func (l *Link) OpenStream(ctx context.Context, key Key, kind Kind) (Stream, error) {
	l.mu.Lock()
	s := l.live[key]
	l.mu.Unlock()
	switch {
	case s == nil:
		return nil, ErrDisconnected
	case !s.matched && !crossesVersions(kind):
		return nil, ErrMismatched
	}
	st, err := wire.Open(ctx, s.mux, wire.Kind(kind))
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrDisconnected, err)
	}
	return st, nil
}

// HandleStream serves kind with h, given the peer's key. The link resets a
// stream from a session that isn't live, or, for every kind but the frozen
// ones, whose peer runs another version, before h sees it. A Forward
// stream reaches h with a read deadline handshake away. Call it before
// Serve and before any dial.
func (l *Link) HandleStream(kind Kind, h func(peer Key, s Stream)) {
	k := wire.Kind(kind)
	if k == wire.RPC {
		panic("link: kind 1 is the link's own RPC")
	}
	if l.kinds[k] != nil {
		panic(fmt.Sprintf("link: kind %d already has a handler", kind))
	}
	across := crossesVersions(kind)
	l.kinds[k] = func(s *session, st Stream) {
		if l.admitted(l.ctx, s, across) != nil {
			_ = st.Reset()
			return
		}
		if framed(kind) {
			_ = st.SetReadDeadline(time.Now().Add(l.cfg.Timings.Handshake))
		}
		h(s.key, st)
	}
}
