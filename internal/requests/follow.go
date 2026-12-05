package requests

import (
	"context"

	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/requests/internal/db"
	"github.com/jatassi/slipstream/internal/storage"
)

// Follow makes by a Watcher of id, or with on false stops it. Only an
// active Request someone else made can be followed, and only while
// taking Requests is on. Following a Request with no requester makes by
// its requester.
func (s *Requests) Follow(ctx context.Context, by identity.Account, id ID, on bool) error {
	if on {
		snap, err := s.wait(ctx)
		if err != nil {
			return err
		}
		if err := open(snap.settings, by); err != nil {
			return err
		}
	}
	err := s.cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		row, err := rowIn(ctx, tx, id)
		switch {
		case err != nil:
			return err
		case row.RequesterID != nil && *row.RequesterID == by.Profile().ID:
			return ErrOwnRequest
		case !row.active():
			return ErrNotActive
		}
		q := db.New(tx)
		if !on {
			_, err := q.DeleteWatcher(ctx, db.DeleteWatcherParams{RequestID: id, AccountID: by.Profile().ID})
			return err
		}
		if err := q.InsertWatcher(ctx, db.InsertWatcherParams{RequestID: id, AccountID: by.Profile().ID, WatchedAt: storage.FromTime(s.cfg.Clock())}); err != nil {
			return err
		}
		return s.passOnIn(ctx, tx, id)
	})
	if err != nil {
		return err
	}
	return s.settleNow(ctx, touch{requests: []ID{id}})
}

// active is whether r still waits on something: Pending, or approved and
// not Available with its Work in the library.
func (r stored) active() bool {
	return r.Decision == Pending || r.Decision == Approved && r.AvailableAt.IsZero() && r.Work != nil
}
