package requests

import (
	"context"
	"time"

	"github.com/jatassi/slipstream/internal/history/entry"
	"github.com/jatassi/slipstream/internal/requests/internal/db"
	"github.com/jatassi/slipstream/internal/storage"
)

// stamp is one of a Request's two once-only stamps: when it is due, the
// conditional write that sets it, the History it records, and whether it
// stamps the Request Available.
type stamp struct {
	due       func(r *Row) bool
	mark      func(ctx context.Context, q *db.Queries, id ID, at storage.Time) (int64, error)
	kind      entry.Row[Facts]
	available bool
}

var stamps = [...]stamp{
	{
		due: func(r *Row) bool { return r.Reading.Ready && r.AvailableAt.IsZero() },
		mark: func(ctx context.Context, q *db.Queries, id ID, at storage.Time) (int64, error) {
			return q.MarkAvailable(ctx, db.MarkAvailableParams{At: at, ID: id})
		},
		kind:      readyToWatch,
		available: true,
	},
	{
		due: func(r *Row) bool { return r.Reading.Delayed != 0 && r.DelayedAt.IsZero() },
		mark: func(ctx context.Context, q *db.Queries, id ID, at storage.Time) (int64, error) {
			return q.MarkDelayed(ctx, db.MarkDelayedParams{At: at, ID: id})
		},
		kind: requestDelayed,
	},
}

// bySlipStream is the actor of what the loop writes on its own.
var bySlipStream = entry.Actor{Name: "SlipStream"}

// stampIn re-derives ids in tx and sets each stamp still due, recording
// its History only when the write changed a row, and is the ids it
// stamped Available. It stamps nothing while Reconciling.
func (s *Requests) stampIn(ctx context.Context, tx *storage.Tx[storage.Library], old *snapshot, ids []ID, delayed time.Duration) (available []ID, err error) {
	if len(ids) == 0 {
		return nil, nil
	}
	in, err := s.derive(ctx, tx, old, touch{requests: ids}, delayed)
	if err != nil || in.reconciling {
		return nil, err
	}
	q, at := db.New(tx), storage.FromTime(s.cfg.Clock())
	for _, r := range in.rows {
		for _, st := range stamps {
			stamped, err := s.markIn(ctx, tx, q, st, r, at)
			if err != nil {
				return nil, err
			}
			if stamped && st.available {
				available = append(available, r.ID)
			}
		}
	}
	return available, nil
}

// markIn sets st on r while it is due, and is whether the write changed
// the row, which records its History.
func (s *Requests) markIn(ctx context.Context, tx *storage.Tx[storage.Library], q *db.Queries, st stamp, r *Row, at storage.Time) (bool, error) {
	if !st.due(r) {
		return false, nil
	}
	n, err := st.mark(ctx, q, r.ID, at)
	if err != nil || n == 0 {
		return false, err
	}
	return true, s.recordIn(ctx, tx, st.kind, r.ID, bySlipStream)
}
