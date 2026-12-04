package requests

import (
	"context"

	"github.com/jatassi/slipstream/internal/history/entry"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/requests/internal/db"
	"github.com/jatassi/slipstream/internal/storage"
)

// passIn makes to the requester of row, a Request whose requester is
// leaving it, and to's Watcher row goes. A row whose requester moved
// meanwhile is left as it is.
func (s *Requests) passIn(ctx context.Context, tx *storage.Tx[storage.Library], row stored, to identity.AccountID, by entry.Actor) error {
	f, err := factsIn(ctx, tx, row.ID)
	if err != nil {
		return err
	}
	var from identity.AccountID
	if row.RequesterID != nil {
		from = *row.RequesterID
	}
	q := db.New(tx)
	n, err := q.Pass(ctx, db.PassParams{To: to, PassedAt: storage.FromTime(s.cfg.Clock()), ID: row.ID, From: from})
	if err != nil || n == 0 {
		return err
	}
	if _, err := q.DeleteWatcher(ctx, db.DeleteWatcherParams{RequestID: row.ID, AccountID: to}); err != nil {
		return err
	}
	c, err := identity.Contact(ctx, tx, to)
	if err != nil {
		return err
	}
	f.By, f.To = by, &c.Name
	return passedOn.Record(ctx, tx, s.cfg.History, f)
}

// deleteIn deletes row with its picks and Watchers, recording it as by's.
func (s *Requests) deleteIn(ctx context.Context, tx *storage.Tx[storage.Library], row stored, by entry.Actor) error {
	f, err := factsIn(ctx, tx, row.ID)
	if err != nil {
		return err
	}
	if err := db.New(tx).DeleteRequest(ctx, row.ID); err != nil {
		return err
	}
	f.By = by
	return requestDeleted.Record(ctx, tx, s.cfg.History, f)
}
