package certificates

import (
	"context"
	"fmt"

	"github.com/jatassi/slipstream/internal/certificates/internal/db"
	"github.com/jatassi/slipstream/internal/storage"
)

// Forget deletes the served certificate, its key and the ACME accounts. A
// Worker carries none, so every Worker start runs it.
func Forget(ctx context.Context, local *storage.DB[storage.Local]) error {
	err := local.Write(ctx, func(ctx context.Context, tx *storage.Tx[storage.Local]) error {
		q := db.New(tx)
		if err := q.DeleteState(ctx); err != nil {
			return err
		}
		return q.DeleteAccounts(ctx)
	})
	if err != nil {
		return fmt.Errorf("forget the certificate: %w", err)
	}
	return nil
}
