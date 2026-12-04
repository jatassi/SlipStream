package requests

import (
	"context"

	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/requests/internal/db"
	"github.com/jatassi/slipstream/internal/storage"
)

// SetEmails stores whether by is emailed when a Request of theirs, or one
// they follow, is ready to watch.
func (s *Requests) SetEmails(ctx context.Context, by identity.Account, on bool) error {
	id := by.Profile().ID
	err := s.cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		return db.New(tx).SetEmailWhenReady(ctx, db.SetEmailWhenReadyParams{AccountID: id, EmailWhenReady: on})
	})
	if err != nil {
		return err
	}
	s.cfg.Mine.Publish(ctx, id.UUID, MyChanged{})
	return nil
}

// emailWhenReadyIn is each of ids' choice to be emailed when a Request is
// ready to watch, on for an Account that never chose.
func emailWhenReadyIn(ctx context.Context, r storage.Reader[storage.Library], ids []identity.AccountID) (map[identity.AccountID]bool, error) {
	rows, err := db.New(r).ListEmailWhenReady(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make(map[identity.AccountID]bool, len(ids))
	for _, id := range ids {
		out[id] = true
	}
	for _, row := range rows {
		out[row.AccountID] = row.EmailWhenReady
	}
	return out, nil
}
