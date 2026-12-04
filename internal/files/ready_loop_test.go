package files_test

import (
	"context"
	"fmt"
	"log/slog"
	"testing"
	"testing/synctest"
	"time"

	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/live"
	"github.com/jatassi/slipstream/internal/release"
	"github.com/jatassi/slipstream/internal/roots"
	"github.com/jatassi/slipstream/internal/works"
)

const coalesce = 2 * time.Second

// readyWorld is a ready loop over four Works, the first with a playable
// file on its first Item, and the hub it follows.
type readyWorld struct {
	l     *library
	trees []works.Tree
	hub   *live.Hub
}

func (w *readyWorld) land(t *testing.T, work int, path string) {
	t.Helper()
	tree := w.trees[work]
	w.l.place(t, tree.Items[0].ID, tree.ID, path, release.WEBDL1080p)
	files.ChangedEvent.Bind(w.hub).Publish(t.Context(), files.Changed{WorkID: tree.ID.String()})
}

func (w *readyWorld) remove(t *testing.T, work int) {
	t.Helper()
	id := w.trees[work].ID
	w.l.exec(t, `DELETE FROM works_work WHERE id = ?`, id)
	works.RemovedEvent.Bind(w.hub).Publish(t.Context(), works.RemovedOf(id))
}

func TestReadyChangedCoalesces(t *testing.T) {
	cases := []struct {
		name      string
		act       func(t *testing.T, w *readyWorld)
		publishes int
	}{
		{name: "the start", act: func(*testing.T, *readyWorld) {}},
		{name: "three landings in one window", publishes: 1, act: func(t *testing.T, w *readyWorld) {
			for i := 1; i <= 3; i++ {
				w.land(t, i, fmt.Sprintf("Shelf w%d/landed.mkv", i))
				time.Sleep(coalesce / 4)
			}
		}},
		{name: "a second file of a playable Item", act: func(t *testing.T, w *readyWorld) {
			w.land(t, 0, "Shelf w0/second.mkv")
		}},
		{name: "a root lost", publishes: 1, act: func(t *testing.T, w *readyWorld) {
			w.l.writeOff(t)
			roots.ChangedEvent.Bind(w.hub).Publish(t.Context(), roots.Changed{RootIDs: []string{w.l.root.ID.String()}})
		}},
		{name: "a Work removed with a Playable Item", publishes: 1, act: func(t *testing.T, w *readyWorld) { w.remove(t, 0) }},
		{name: "a Work removed with none", act: func(t *testing.T, w *readyWorld) { w.remove(t, 1) }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				w := &readyWorld{l: open(t), hub: live.NewHub([]live.Event{files.ChangedEvent, roots.ChangedEvent, works.RemovedEvent, files.ReadyChangedEvent})}
				for _, key := range []works.Key{"w0", "w1", "w2", "w3"} {
					w.trees = append(w.trees, w.l.work(t, key, true, nil))
				}
				svc, err := files.Open(t.Context(), files.Config{
					Library: w.l.lib, Timings: files.Timings{ReadyCoalesce: coalesce}, Log: slog.New(slog.DiscardHandler),
					Hub: w.hub, Ready: files.ReadyChangedEvent.Bind(w.hub),
				})
				if err != nil {
					t.Fatal(err)
				}
				w.l.place(t, w.trees[0].Items[0].ID, w.trees[0].ID, "Shelf w0/first.mkv", release.WEBDL1080p)
				ready := w.hub.Tap(t.Context(), files.ReadyChangedEvent)
				ctx, cancel := context.WithCancel(t.Context())
				done := make(chan error, 1)
				go func() { done <- svc.RunReady(ctx) }()
				defer func() {
					cancel()
					if err := <-done; err != nil {
						t.Error(err)
					}
				}()
				synctest.Wait()

				c.act(t, w)
				time.Sleep(coalesce)
				synctest.Wait()

				msgs, _ := ready.Take()
				if len(msgs) != c.publishes {
					t.Errorf("published files.ready-changed %d times, want %d", len(msgs), c.publishes)
				}
			})
		})
	}
}
