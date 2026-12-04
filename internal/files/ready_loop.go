package files

import (
	"context"
	"hash/fnv"
	"maps"
	"slices"
	"time"

	"github.com/jatassi/slipstream/internal/live"
	"github.com/jatassi/slipstream/internal/roots"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/works"
)

type readyView map[works.WorkID]uint64 // a hash of the sorted playable Item ids

// readyTouch is what a coalesce window gathered: every Work, or the Works
// named.
type readyTouch struct {
	all   bool
	works []works.WorkID
}

func (t *readyTouch) add(msgs []live.Message, lost bool) {
	t.all = t.all || lost
	for _, m := range msgs {
		switch d := m.Data.(type) {
		case Changed:
			t.works = append(t.works, parsedWorks(d.WorkID)...)
		case works.Removed:
			t.works = append(t.works, parsedWorks(d.WorkIDs...)...)
		case roots.Changed:
			t.all = true
		}
	}
}

func parsedWorks(ss ...string) []works.WorkID {
	var out []works.WorkID
	for _, s := range ss {
		if id, err := storage.ParseUUID(s); err == nil {
			out = append(out, works.WorkID{UUID: id})
		}
	}
	return out
}

// RunReady seeds its view from playableItemsIn, then follows
// files.changed, roots.changed and works.removed, and publishes one
// files.ready-changed per ReadyCoalesce window in which a Work's playable
// Item set changed.
func (f *Files) RunReady(ctx context.Context) error {
	tap := f.cfg.Hub.Tap(ctx, ChangedEvent, roots.ChangedEvent, works.RemovedEvent)
	view := readyView{}
	if _, err := f.refreshReady(ctx, view, readyTouch{all: true}); err != nil {
		return err
	}
	var gather readyTouch
	var window <-chan time.Time
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-tap.Woken():
			gather.add(tap.Take())
			if window == nil {
				window = time.After(f.cfg.Timings.ReadyCoalesce)
			}
		case <-window:
			window = nil
			moved, err := f.refreshReady(ctx, view, gather)
			if err != nil {
				if ctx.Err() == nil {
					f.cfg.Log.Warn("reading the Works ready to watch", "err", err)
				}
				continue
			}
			gather = readyTouch{}
			if moved {
				f.cfg.Ready.Publish(ctx, ReadyChanged{})
			}
		}
	}
}

// refreshReady reads t's Works' playable Item sets into view and answers
// whether any of them moved.
func (f *Files) refreshReady(ctx context.Context, view readyView, t readyTouch) (bool, error) {
	if !t.all && len(t.works) == 0 {
		return false, nil
	}
	var items map[works.WorkID][]works.ItemID
	err := f.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[file]) error {
		lost, err := roots.LostIn(ctx, r)
		if err != nil {
			return err
		}
		var only []works.WorkID
		if !t.all {
			only = t.works
		}
		items, err = playableItemsIn(ctx, r, only, lost)
		return err
	})
	if err != nil {
		return false, err
	}
	touched := t.works
	if t.all {
		touched = slices.Concat(slices.Collect(maps.Keys(view)), slices.Collect(maps.Keys(items)))
	}
	moved := false
	for _, w := range touched {
		was, had := view[w]
		set, has := items[w]
		if !has {
			moved = moved || had
			delete(view, w)
			continue
		}
		now := hashOf(set)
		moved = moved || !had || was != now
		view[w] = now
	}
	return moved, nil
}

// hashOf hashes items, which playableItemsIn answers in id order.
func hashOf(items []works.ItemID) uint64 {
	h := fnv.New64a()
	for _, it := range items {
		_, _ = h.Write(it.Bytes())
	}
	return h.Sum64()
}
