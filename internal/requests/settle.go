package requests

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/jatassi/slipstream/internal/conversions"
	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/grabs"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/imports"
	"github.com/jatassi/slipstream/internal/live"
	"github.com/jatassi/slipstream/internal/reconciling"
	"github.com/jatassi/slipstream/internal/roots"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/targets"
	"github.com/jatassi/slipstream/internal/works"
)

// ErrStopped is a command's wait on the loop after Run returned.
var ErrStopped = errors.New("the Requests loop has stopped")

// touch is what a pass re-derives: every Request on all, else the ones
// named and the active ones of the Works named.
type touch struct {
	all      bool
	works    []works.WorkID
	requests []ID
}

func (t *touch) add(o touch) {
	t.all = t.all || o.all
	t.works = append(t.works, o.works...)
	t.requests = append(t.requests, o.requests...)
}

// urgent is a command's touch; the pass that settled it closes done.
type urgent struct {
	touch
	done chan struct{}
}

// loop is Run's own state: what the window gathered, the commands waiting
// on it, the window's timer, nil while none is armed, and the timer of the
// earliest deadline.
type loop struct {
	gather   touch
	waiting  []chan struct{}
	window   <-chan time.Time
	deadline *time.Timer
}

// Run is the settle loop. The start pass's error fails the Node.
func (s *Requests) Run(ctx context.Context) error {
	defer close(s.stopped)
	tap := s.cfg.Hub.Tap(ctx, settleEvents()...)
	if err := s.pass(ctx, touch{all: true}); err != nil {
		return err
	}
	close(s.ready)
	l := loop{deadline: time.NewTimer(0)}
	defer l.deadline.Stop()
	s.arm(&l)
	for {
		select {
		case <-ctx.Done():
			return nil
		case u := <-s.urgent:
			l.gather.add(u.touch)
			l.waiting = append(l.waiting, u.done)
			s.run(ctx, &l)
		case <-tap.Woken():
			msgs, lost := tap.Take()
			l.gather.add(touchOf(msgs, lost, s.snap()))
			if l.window == nil {
				l.window = time.After(s.cfg.Timings.Settle)
			}
		case <-l.window:
			l.window = nil
			s.run(ctx, &l)
		case <-l.deadline.C:
			l.gather.add(touch{requests: s.snap().due(s.cfg.Clock())})
			s.run(ctx, &l)
		}
	}
}

// run passes over what l gathered. On success it clears the gather,
// releases every waiting command and arms the next deadline. On an error
// it widens the gather to every Request, keeps the waiters and arms the
// window, so the next try comes one Settle window later.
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
	l.gather, l.window = touch{}, nil
	for _, done := range l.waiting {
		close(done)
	}
	l.waiting = nil
	s.arm(l)
}

// arm sets l's deadline timer to the snapshot's earliest deadline, on the
// Requests' clock.
func (s *Requests) arm(l *loop) {
	l.deadline.Stop()
	if d := s.snap().deadlines; len(d) > 0 {
		l.deadline.Reset(max(d[0].At.Sub(s.cfg.Clock()), 0))
	}
}

// due is each Request whose deadline has come by now.
func (s *snapshot) due(now time.Time) []ID {
	var out []ID
	for _, d := range s.deadlines {
		if d.At.After(now) {
			break
		}
		out = append(out, d.ID)
	}
	return out
}

// settle is one row of the settle table: an event the loop follows, and
// the Requests a message of it touches.
type settle struct {
	on    live.Event
	touch func(data any, old *snapshot) touch
}

var settles = []settle{
	payload(grabs.ChangedEvent, func(c grabs.Changed, _ *snapshot) touch { return worksTouch([]string{c.WorkID}) }),
	payload(files.ChangedEvent, func(c files.Changed, _ *snapshot) touch { return worksTouch([]string{c.WorkID}) }),
	payload(works.ChangedEvent, func(c works.Changed, _ *snapshot) touch { return worksTouch(c.WorkIDs) }),
	payload(targets.ChangedEvent, func(c targets.Changed, _ *snapshot) touch { return worksTouch(c.WorkIDs) }),
	payload(conversions.ChangedEvent, func(c conversions.Changed, _ *snapshot) touch { return worksTouch(c.WorkIDs) }),
	payload(works.RemovedEvent, func(r works.Removed, old *snapshot) touch {
		var t touch
		for _, w := range parsed[works.WorkID](r.WorkIDs) {
			t.requests = append(t.requests, old.byWork[w]...)
		}
		return t
	}),
	{works.TypeChangedEvent, everyRequest},
	{imports.ChangedEvent, everyRequest},
	{roots.ChangedEvent, everyRequest},
	{reconciling.ChangedEvent, everyRequest},
	{identity.AccountsChangedEvent, everyRequest},
}

// payload is the row of an event whose payload of type T names what it
// touches. A payload of another type touches every Request.
func payload[T any](on live.Event, f func(T, *snapshot) touch) settle {
	return settle{on: on, touch: func(data any, old *snapshot) touch {
		v, ok := data.(T)
		if !ok {
			return touch{all: true}
		}
		return f(v, old)
	}}
}

func everyRequest(any, *snapshot) touch { return touch{all: true} }

// worksTouch touches the Works ids name, every Request when they name
// none.
func worksTouch(ids []string) touch {
	if len(ids) == 0 {
		return touch{all: true}
	}
	return touch{works: parsed[works.WorkID](ids)}
}

func settleEvents() []live.Event {
	out := make([]live.Event, len(settles))
	for i, row := range settles {
		out[i] = row.on
	}
	return out
}

// touchOf is what msgs touch through the settle table, every Request when
// the Tap lost some.
func touchOf(msgs []live.Message, lost bool, old *snapshot) touch {
	t := touch{all: lost}
	for _, m := range msgs {
		i := slices.IndexFunc(settles, func(row settle) bool { return row.on.Name() == m.Name })
		t.add(settles[i].touch(m.Data, old))
	}
	return t
}

// parsed is each of ss that parses as an id of type T.
func parsed[T ~struct{ storage.UUID }](ss []string) []T {
	var out []T
	for _, s := range ss {
		if id, err := storage.ParseUUID(s); err == nil {
			out = append(out, T{UUID: id})
		}
	}
	return out
}

// settleNow hands the loop t and waits for a pass that settled it. It
// gives up when ctx ends or the loop has stopped.
func (s *Requests) settleNow(ctx context.Context, t touch) error {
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
