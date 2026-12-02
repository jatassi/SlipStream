package relaying

import (
	"context"
	"io"
	"net"
	"sync"
	"time"
)

// Release stops accepting, waits up to Drain for open connections, closes
// the rest and stops relaying splices.
func (r *Relay) Release(ctx context.Context) error {
	r.cfg.Link.RelaySplices(nil)
	r.admit.Store(&keySet{})
	r.routes.Store(&routes{})
	r.mu.Lock()
	r.draining = true
	for _, l := range r.listeners {
		if l.flows != nil {
			l.flows.refuseNew()
		} else {
			l.close()
		}
	}
	var idle chan struct{}
	if len(r.conns) > 0 {
		idle = make(chan struct{})
		r.idle = idle
	}
	r.mu.Unlock()
	if idle != nil {
		wait := time.NewTimer(r.cfg.Timings.Drain)
		select {
		case <-idle:
		case <-wait.C:
		case <-ctx.Done():
		}
		wait.Stop()
	}
	r.mu.Lock()
	open := make([]io.Closer, 0, len(r.conns))
	for c := range r.conns {
		open = append(open, c)
	}
	for b, l := range r.listeners {
		l.close()
		delete(r.listeners, b)
	}
	r.idle = nil
	r.mu.Unlock()
	for _, c := range open {
		_ = c.Close()
	}
	r.end()
	r.mu.Lock()
	r.life, r.end = context.WithCancel(context.Background())
	r.draining = false
	r.mu.Unlock()
	return nil
}

// hold counts c as open until untrack, false while Release runs.
func (r *Relay) hold(c io.Closer) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.draining {
		return false
	}
	r.conns[c] = struct{}{}
	return true
}

func (r *Relay) untrack(c io.Closer) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.conns, c)
	if len(r.conns) == 0 && r.idle != nil {
		close(r.idle)
		r.idle = nil
	}
}

// track holds a client connection, which counts as open until it closes.
// A connection that arrives while Release runs is closed.
func (r *Relay) track(c net.Conn) (net.Conn, bool) {
	t := &trackedConn{Conn: c, r: r}
	if !r.hold(t) {
		_ = c.Close()
		return nil, false
	}
	return t, true
}

type trackedConn struct {
	net.Conn
	r    *Relay
	once sync.Once
}

func (t *trackedConn) Close() error {
	var err error
	t.once.Do(func() {
		err = t.Conn.Close()
		t.r.untrack(t)
	})
	return err //nolint:wrapcheck // Close returns net.Conn's own error
}
