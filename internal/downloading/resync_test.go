package downloading_test

import (
	"testing"
	"testing/synctest"
	"time"

	dlv1 "github.com/jatassi/slipstream/internal/pb/slipstream/downloading/v1"
	"github.com/jatassi/slipstream/internal/torrent/engine"
	"github.com/jatassi/slipstream/internal/torrent/engine/enginetest"
)

// lagging passes its engine's events on only when the client calls
// PostUpdates or Resume, so the test decides what the client reads
// together. A Recheck floods the engine until it drops events. The
// Updates the client asks for once it reads Dropped wait until its next
// Resume and come just before that Resume's events, as libtorrent's do
// when it read the statuses before it ran the Resume.
type lagging struct {
	engine.Engine
	out     chan engine.Event
	dropped bool
	held    []engine.Event
}

func newLagging(e engine.Engine) engine.Engine {
	return &lagging{Engine: e, out: make(chan engine.Event, 1024)}
}

func (l *lagging) Events() <-chan engine.Event { return l.out }

func (l *lagging) Recheck(h engine.Handle) error {
	err := l.Engine.Recheck(h)
	for len(l.Engine.Events()) < cap(l.Engine.Events()) {
		if err := l.Engine.PostUpdates(); err != nil {
			return err
		}
	}
	return err
}

func (l *lagging) PostUpdates() error {
	err := l.Engine.PostUpdates()
	if l.dropped {
		l.dropped, l.held = false, l.queued()
		return err
	}
	l.pass(l.queued())
	return err
}

func (l *lagging) Resume(h engine.Handle) error {
	l.pass(l.held)
	l.held = nil
	err := l.Engine.Resume(h)
	l.pass(l.queued())
	return err
}

func (l *lagging) queued() []engine.Event {
	var evs []engine.Event
	for {
		select {
		case ev := <-l.Engine.Events():
			evs = append(evs, ev)
		default:
			return evs
		}
	}
}

func (l *lagging) pass(evs []engine.Event) {
	for _, ev := range evs {
		l.dropped = l.dropped || ev == engine.Dropped{}
		l.out <- ev
	}
}

// TestAResumedTorrentKeepsRunningThroughAResyncThatReadItPaused drops
// the engine's events just before the client resumes a new private
// torrent, and the statuses it reads after the drop are from before the
// Resume. The torrent runs on: the client reports no hold rather than
// starting it again into the window its started opened.
func TestAResumedTorrentKeepsRunningThroughAResyncThatReadItPaused(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		n := newNode(t, enginetest.TrackerRules{Interval: 30 * time.Minute, MinInterval: 2 * time.Minute})
		n.wrap = newLagging
		f := newPrivateFile(t, "Orchard.mkv")
		n.world.Payload(f.hash, f.payload)
		id := n.hold(f)
		c := n.start()
		start := time.Now()
		c.send(live(f.started(id, 1)))
		time.Sleep(5 * time.Second)
		synctest.Wait()

		if r := c.h.latest(t, id); r.GetHold() != dlv1.Hold_HOLD_UNSPECIFIED {
			t.Errorf("the resumed torrent reports %v after the resync, want no hold", r)
		}
		if at := startedAnnounces(n.world, f.hash, start); len(at) != 1 {
			t.Errorf("the torrent announced started %v, want once", at)
		}
	})
}
