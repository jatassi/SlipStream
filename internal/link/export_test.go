package link

import (
	"context"
	"crypto/tls"
	"net/http"

	"connectrpc.com/connect/v2"

	"github.com/jatassi/slipstream/internal/link/internal/wire"
)

// RawStream opens a stream of kind on key's live session whatever the
// peer's version, as a peer that skipped OpenStream's check could.
func (l *Link) RawStream(ctx context.Context, key Key, kind Kind) (Stream, error) {
	l.mu.Lock()
	s := l.live[key]
	l.mu.Unlock()
	return wire.Open(ctx, s.mux, wire.Kind(kind))
}

// Certificate is the link's TLS certificate, for a test that runs the
// inner TLS of a splice itself.
func (l *Link) Certificate() tls.Certificate { return l.cert }

// SpliceSession opens a session to key through the relay and makes it
// live, as the keeper falls back to.
func (l *Link) SpliceSession(ctx context.Context, key Key) error {
	_, err := l.spliceSession(ctx, Target{Key: key})
	return err
}

// SpliceSessionVia opens a session to key through relay, which this Node
// must hold a live session to, and makes it live.
func (l *Link) SpliceSessionVia(ctx context.Context, key, relay Key) error {
	l.mu.Lock()
	s := l.live[relay]
	l.mu.Unlock()
	_, err := l.spliceSessionVia(ctx, s, Target{Key: key})
	return err
}

// UnwelcomedStream dials t and opens a stream of kind over that session
// with no Pair or Hello.
func (l *Link) UnwelcomedStream(ctx context.Context, t Target, kind Kind) (Stream, error) {
	s, err := l.dialSession(ctx, t.Addresses, func(Key) error { return nil })
	if err != nil {
		return nil, err
	}
	return wire.Open(ctx, s.mux, wire.Kind(kind))
}

// UnwelcomedClient dials t and calls over that session with no Pair or
// Hello: what a key the peer admits only to Pair could send.
func (l *Link) UnwelcomedClient(ctx context.Context, t Target) (*connect.Client, error) {
	s, err := l.dialSession(ctx, t.Addresses, func(Key) error { return nil })
	if err != nil {
		return nil, err
	}
	return connect.NewClient(s.rpc), nil
}

// HTTPClient sends raw HTTP over key's live session, as any h2c client on
// the link could.
func (l *Link) HTTPClient(key Key) *http.Client {
	l.mu.Lock()
	defer l.mu.Unlock()
	return &http.Client{Transport: l.live[key].http}
}
