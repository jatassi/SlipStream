package requests

import (
	"context"
	"time"

	"github.com/jatassi/slipstream/internal/history/entry"
	"github.com/jatassi/slipstream/internal/requests/internal/db"
	"github.com/jatassi/slipstream/internal/storage"
)

// stamp is one of a Request's two once-only stamps: when it is due, the
// conditional write that sets it, and the History it records.
type stamp struct {
	due  func(r *Row) bool
	mark func(ctx context.Context, q *db.Queries, id ID, at storage.Time) (int64, error)
	kind entry.Row[Facts]
}

var stamps = [...]stamp{
	{
		due: func(r *Row) bool { return r.Reading.Ready && r.AvailableAt.IsZero() },
		mark: func(ctx context.Context, q *db.Queries, id ID, at storage.Time) (int64, error) {
			return q.MarkAvailable(ctx, db.MarkAvailableParams{At: at, ID: id})
		},
		kind: readyToWatch,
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
// its History only when the write changed a row. It stamps nothing while
// Reconciling.
func (s *Requests) stampIn(ctx context.Context, tx *storage.Tx[storage.Library], old *snapshot, ids []ID, delayed time.Duration) error {
	if len(ids) == 0 {
		return nil
	}
	in, err := s.derive(ctx, tx, old, touch{requests: ids}, delayed)
	if err != nil || in.reconciling {
		return err
	}
	q, at := db.New(tx), storage.FromTime(s.cfg.Clock())
	for _, r := range in.rows {
		for _, st := range stamps {
			if !st.due(r) {
				continue
			}
			n, err := st.mark(ctx, q, r.ID, at)
			if err != nil {
				return err
			}
			if n == 0 {
				continue
			}
			if err := s.recordIn(ctx, tx, st.kind, r.ID, bySlipStream); err != nil {
				return err
			}
		}
	}
	return nil
}
