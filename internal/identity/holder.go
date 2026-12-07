package identity

import (
	"context"
	"errors"

	"github.com/jatassi/slipstream/internal/identity/internal/db"
	"github.com/jatassi/slipstream/internal/storage"
)

// EmailHolder is the Account whose email is email, compared as sign-in
// compares it, false for none.
func EmailHolder(ctx context.Context, r storage.Reader[file], email string) (holder AccountID, held bool, err error) {
	row, err := db.New(r).GetAccountByEmail(ctx, normalizeEmail(email))
	if errors.Is(err, storage.ErrNoRows) {
		return AccountID{}, false, nil
	}
	if err != nil {
		return AccountID{}, false, err
	}
	return row.ID, true, nil
}
