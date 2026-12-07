package identity

import (
	"context"

	"github.com/jatassi/slipstream/internal/identity/internal/db"
	"github.com/jatassi/slipstream/internal/storage"
)

// NewAccount is an Account another subsystem brings in: no PIN, and Email
// "" for none.
type NewAccount struct {
	Email       string
	DisplayName string
	Admin       bool
	Disabled    bool
}

// BringInIn writes a in tx. It signs in only once a Reset link sets its PIN.
// The caller publishes AccountsChangedEvent after commit.
func BringInIn(ctx context.Context, tx *storage.Tx[file], a NewAccount) (AccountID, error) {
	id := AccountID{UUID: storage.NewUUID()}
	now := storage.Now()
	p := db.BringInAccountParams{ID: id, DisplayName: a.DisplayName, Admin: a.Admin, CreatedAt: now}
	if a.Email != "" {
		email := normalizeEmail(a.Email)
		p.Email = &email
	}
	if a.Disabled {
		p.DisabledAt = now
	}
	return id, db.New(tx).BringInAccount(ctx, p)
}
