package requests

import (
	"context"
	"slices"
	"time"

	"github.com/jatassi/slipstream/internal/history/entry"
	"github.com/jatassi/slipstream/internal/requests/internal/db"
	"github.com/jatassi/slipstream/internal/storage"
)

// stamp is one of a Request's two once-only stamps: when it is due, the
// conditional write that sets it, the History it records, whether its
// notice waits in the Request's notice window, and whether it is quiet
// for a brought-in Request.
type stamp struct {
	due   func(r *Row) bool
	mark  func(ctx context.Context, q *db.Queries, id ID, at storage.Time) (int64, error)
	kind  entry.Row[Facts]
	waits bool
	quiet func(r *Row) bool
}

var stamps = [...]stamp{
	{
		due: func(r *Row) bool { return r.Reading.Ready && r.AvailableAt.IsZero() },
		mark: func(ctx context.Context, q *db.Queries, id ID, at storage.Time) (int64, error) {
			return q.MarkAvailable(ctx, db.MarkAvailableParams{At: at, ID: id})
		},
		kind:  readyToWatch,
		waits: true,
		quiet: func(r *Row) bool { return len(r.fetched) == 0 },
	},
	{
		due: func(r *Row) bool { return r.Reading.Delayed != 0 && r.DelayedAt.IsZero() },
		mark: func(ctx context.Context, q *db.Queries, id ID, at storage.Time) (int64, error) {
			return q.MarkDelayed(ctx, db.MarkDelayedParams{At: at, ID: id})
		},
		kind:  requestDelayed,
		quiet: func(*Row) bool { return true },
	},
}

// bySlipStream is the actor of what the loop writes on its own.
var bySlipStream = entry.Actor{Name: "SlipStream"}

// stampDue is whether r is due a stamp or a level stamp.
func stampDue(r *Row) bool {
	return len(levelsDue(r)) > 0 || slices.ContainsFunc(stamps[:], func(st stamp) bool { return st.due(r) })
}

// stampIn re-derives ids in tx and sets each stamp and level stamp still
// due, recording History only when a write changed a row. It stamps
// nothing while Reconciling.
func (s *Requests) stampIn(ctx context.Context, tx *storage.Tx[storage.Library], old *snapshot, ids []ID, read settingsRead) error {
	if len(ids) == 0 {
		return nil
	}
	in, err := s.derive(ctx, tx, old, touch{requests: ids}, read.DelayedAfter)
	if err != nil || in.reconciling {
		return err
	}
	brought, err := s.cfg.BroughtIn(ctx, tx, ids)
	if err != nil {
		return err
	}
	q, at := db.New(tx), storage.FromTime(s.cfg.Clock())
	for _, r := range in.rows {
		for _, st := range stamps {
			if err := s.markIn(ctx, tx, q, st, r, at, read.ReadyWait, brought[r.ID]); err != nil {
				return err
			}
		}
		if err := s.levelStampIn(ctx, tx, q, r, read.ReadyWait, brought[r.ID]); err != nil {
			return err
		}
	}
	return nil
}

// markIn sets st on r while it is due, recording its History when the
// write changed the row: in r's notice window on History's clock when st
// waits, and quiet when st is for r brought in.
func (s *Requests) markIn(ctx context.Context, tx *storage.Tx[storage.Library], q *db.Queries, st stamp, r *Row, at storage.Time, wait time.Duration, brought bool) error {
	if !st.due(r) {
		return nil
	}
	changed, err := st.mark(ctx, q, r.ID, at)
	if err != nil || changed == 0 {
		return err
	}
	var w window
	if st.waits {
		w = windowOf(r.ID, r.Levels, storage.Now().Time(), wait)
	}
	n, err := s.noticeIn(ctx, tx, st.kind, r.ID, byLoop, w)
	if err != nil {
		return err
	}
	n.facts.After = slices.ContainsFunc(r.Levels, func(l Level) bool { return l.NoticeDue.Before(w.due) })
	if brought && st.quiet(r) {
		n = n.quiet()
	}
	return n.recordIn(ctx, tx, s.cfg.History)
}
