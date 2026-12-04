package requests

import (
	"context"
	"errors"

	"github.com/jatassi/slipstream/internal/history/entry"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/requests/internal/db"
	"github.com/jatassi/slipstream/internal/storage"
)

// Cancel takes back by's Pending Request, passing it to its earliest
// Watcher when it has one. It works while taking Requests is off.
func (s *Requests) Cancel(ctx context.Context, by identity.Account, id ID) error {
	err := s.cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		row, err := rowIn(ctx, tx, id)
		switch {
		case err != nil:
			return err
		case row.RequesterID == nil || *row.RequesterID != by.Profile().ID:
			return ErrNotYours
		case row.Decision != Pending:
			return &NotPendingError{Decision: row.Decision}
		}
		actor := entry.Actor{Name: by.Profile().DisplayName}
		next, err := db.New(tx).EarliestWatcher(ctx, id)
		switch {
		case errors.Is(err, storage.ErrNoRows):
			return s.deleteIn(ctx, tx, row, actor)
		case err != nil:
			return err
		}
		return s.passIn(ctx, tx, row, next, actor)
	})
	if err != nil {
		return err
	}
	return s.settleNow(ctx, touch{requests: []ID{id}})
}
