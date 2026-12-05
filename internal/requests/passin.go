package requests

import (
	"context"

	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/requests/internal/db"
	"github.com/jatassi/slipstream/internal/storage"
)

// passIn makes to the requester of row, a Request whose requester is
// leaving it, and to's Watcher row goes. A row whose requester moved
// meanwhile is left as it is.
func (s *Requests) passIn(ctx context.Context, tx *storage.Tx[storage.Library], row stored, to identity.AccountID, by actor) error {
	n, err := s.noticeIn(ctx, tx, passedOn, row.ID, by, window{})
	if err != nil {
		return err
	}
	var from identity.AccountID
	if row.RequesterID != nil {
		from = *row.RequesterID
	}
	q := db.New(tx)
	passed, err := q.Pass(ctx, db.PassParams{To: to, PassedAt: storage.FromTime(s.cfg.Clock()), ID: row.ID, From: from})
	if err != nil || passed == 0 {
		return err
	}
	if _, err := q.DeleteWatcher(ctx, db.DeleteWatcherParams{RequestID: row.ID, AccountID: to}); err != nil {
		return err
	}
	c, err := identity.Contact(ctx, tx, to)
	if err != nil {
		return err
	}
	n.facts.To = &c.Name
	return n.recordIn(ctx, tx, s.cfg.History)
}

// deleteIn deletes row with its picks and Watchers, recording it as by's.
// Before row is Available, the delete replaces its latest level notice
// still waiting.
func (s *Requests) deleteIn(ctx context.Context, tx *storage.Tx[storage.Library], row stored, by actor) error {
	var w window
	if row.AvailableAt.IsZero() && len(row.Levels) > 0 {
		w.fold = foldOf(row.ID, latestDue(row.Levels))
	}
	n, err := s.noticeIn(ctx, tx, requestDeleted, row.ID, by, w)
	if err != nil {
		return err
	}
	set, err := settingsIn(ctx, tx)
	if err != nil {
		return err
	}
	n.facts.Closed = !set.Open
	if err := db.New(tx).DeleteRequest(ctx, row.ID); err != nil {
		return err
	}
	return n.recordIn(ctx, tx, s.cfg.History)
}
