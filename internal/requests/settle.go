package requests

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jatassi/slipstream/internal/works"
)

// ErrStopped is a command's wait on the loop after Run returned.
var ErrStopped = errors.New("the Requests loop has stopped")

// touch is what a pass re-derives: every Request on all, else the ones
// named and the active ones of the Works named.
type touch struct {
	all bool
	// accounts re-reads names and runs pass-ons.
	accounts bool
	works    []works.WorkID
	requests []ID
}

func (t *touch) add(o touch) {
	t.all = t.all || o.all
	t.accounts = t.accounts || o.accounts
	t.works = append(t.works, o.works...)
	t.requests = append(t.requests, o.requests...)
}

// urgent is a command's touch; the pass that settled it closes done.
type urgent struct {
	touch
	done chan struct{}
}

// loop is Run's own state: what the window gathered, the commands waiting
// on it, and the window's timer, nil while none is armed.
type loop struct {
	gather  touch
	waiting []chan struct{}
	window  <-chan time.Time
}

// Run is the settle loop. The start pass's error fails the Node.
func (s *Requests) Run(ctx context.Context) error {
	defer close(s.stopped)
	if err := s.pass(ctx, touch{all: true, accounts: true}); err != nil {
		return err
	}
	close(s.ready)
	var l loop
	for {
		select {
		case <-ctx.Done():
			return nil
		case u := <-s.urgent:
			l.gather.add(u.touch)
			l.waiting = append(l.waiting, u.done)
			s.run(ctx, &l)
		case <-l.window:
			l.window = nil
			s.run(ctx, &l)
		}
	}
}

// run passes over what l gathered. On success it clears the gather and
// releases every waiting command. On an error it widens the gather to
// every Request, keeps the waiters and arms the window, so the next try
// comes one Settle window later.
func (s *Requests) run(ctx context.Context, l *loop) {
	if err := s.pass(ctx, l.gather); err != nil {
		if ctx.Err() == nil {
			s.cfg.Log.Warn("settling Requests", "err", err)
		}
		l.gather.add(touch{all: true})
		if l.window == nil {
			l.window = time.After(s.cfg.Timings.Settle)
		}
		return
	}
	l.gather = touch{}
	for _, done := range l.waiting {
		close(done)
	}
	l.waiting = nil
}

// settleNow hands the loop t and waits for a pass that settled it. It
// gives up when ctx ends or the loop has stopped.
func (s *Requests) settleNow(ctx context.Context, t touch) error { //nolint:unused // the commands that settle their writes aren't built yet
	u := urgent{touch: t, done: make(chan struct{})}
	select {
	case s.urgent <- u:
	case <-ctx.Done():
		return fmt.Errorf("hand the Requests loop a change: %w", ctx.Err())
	case <-s.stopped:
		return ErrStopped
	}
	select {
	case <-u.done:
		return nil
	case <-ctx.Done():
		return fmt.Errorf("wait for the Requests loop to settle a change: %w", ctx.Err())
	case <-s.stopped:
		return ErrStopped
	}
}

// wait is the snapshot once the start pass has stored it.
func (s *Requests) wait(ctx context.Context) (*snapshot, error) {
	select {
	case <-s.ready:
		return s.snap(), nil
	case <-ctx.Done():
		return nil, fmt.Errorf("wait for the first Requests pass: %w", ctx.Err())
	case <-s.stopped:
		return nil, ErrStopped
	}
}

func (s *Requests) snap() *snapshot { return s.current.Load() }
