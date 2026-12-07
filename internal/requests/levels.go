package requests

import (
	"context"
	"slices"
	"strconv"
	"time"

	"github.com/jatassi/slipstream/internal/history/entry"
	"github.com/jatassi/slipstream/internal/requests/internal/db"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/works"
)

// Level is one level stamped ready, with the due time of the notice window
// it joined.
type Level struct {
	Key       works.Key
	ReadyAt   time.Time
	NoticeDue time.Time
}

// levelsDue is the whole-picked levels Available now and not stamped, when
// at least two levels are picked whole, AvailableAt is zero and
// Reading.Ready is false.
func levelsDue(r *Row) []works.Key {
	if len(r.Picks.Levels) < 2 || !r.AvailableAt.IsZero() || r.Reading.Ready {
		return nil
	}
	var out []works.Key
	for _, l := range r.Reading.Levels {
		picked := slices.ContainsFunc(r.Picks.Levels, func(p Pick) bool { return p.Key == l.Key })
		stamped := slices.ContainsFunc(r.Levels, func(s Level) bool { return s.Key == l.Key })
		if l.Stage == StageAvailable && picked && !stamped {
			out = append(out, l.Key)
		}
	}
	return out
}

// latestDue is the latest NoticeDue of levels, zero for none.
func latestDue(levels []Level) time.Time {
	var out time.Time
	for _, l := range levels {
		if l.NoticeDue.After(out) {
			out = l.NoticeDue
		}
	}
	return out
}

// windowAt is the open window's due when now is before the latest
// NoticeDue, else now plus wait.
func windowAt(levels []Level, now time.Time, wait time.Duration) time.Time {
	if latest := latestDue(levels); now.Before(latest) {
		return latest
	}
	return now.Add(wait)
}

// foldOf is "request/{id}/{due in µs}".
func foldOf(id ID, due time.Time) entry.Fold {
	return entry.Fold("request/" + id.String() + "/" + strconv.FormatInt(due.UnixMicro(), 10))
}

// windowOf is the notice window of Request id, whose stamped levels are
// levels, that an entry recorded at now joins or opens.
func windowOf(id ID, levels []Level, now time.Time, wait time.Duration) window {
	due := windowAt(levels, now, wait)
	return window{due: due, wait: due.Sub(now), fold: foldOf(id, due)}
}

// levelStampIn stamps each of r's levels due, in the window it joins or
// opens on History's clock, and records the window's levels as one
// notice when it stamped any: quiet for r brought in when no level it
// stamped holds an Item a Grab or a Conversion filled.
func (s *Requests) levelStampIn(ctx context.Context, tx *storage.Tx[storage.Library], q *db.Queries, r *Row, wait time.Duration, brought bool) error {
	keys := levelsDue(r)
	if len(keys) == 0 {
		return nil
	}
	now := storage.Now()
	w := windowOf(r.ID, r.Levels, now.Time(), wait)
	levels := slices.Clone(r.Levels)
	for _, key := range keys {
		n, err := q.InsertLevel(ctx, db.InsertLevelParams{RequestID: r.ID, Level: key, ReadyAt: now, NoticeDueAt: storage.FromTime(w.due)})
		if err != nil {
			return err
		}
		if n > 0 {
			levels = append(levels, Level{Key: key, ReadyAt: now.Time(), NoticeDue: w.due})
		}
	}
	if len(levels) == len(r.Levels) {
		return nil
	}
	n, err := s.noticeIn(ctx, tx, levelReady, r.ID, byLoop, w)
	if err != nil {
		return err
	}
	n.facts.Levels = slices.DeleteFunc(slices.Clone(r.Picks.Levels), func(p Pick) bool {
		return !slices.ContainsFunc(levels, func(l Level) bool { return l.Key == p.Key && l.NoticeDue.Equal(w.due) })
	})
	if brought && !slices.ContainsFunc(keys, func(k works.Key) bool { return r.fetched[k] }) {
		n = n.quiet()
	}
	return n.recordIn(ctx, tx, s.cfg.History)
}
