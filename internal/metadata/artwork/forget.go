package artwork

import (
	"context"
	"fmt"

	"github.com/jatassi/slipstream/internal/metadata/artwork/internal/db"
	"github.com/jatassi/slipstream/internal/storage"
)

// Forget deletes the artwork store's index. A Worker carries no store, so
// every Worker start runs it; the step down deletes the folder itself.
func Forget(ctx context.Context, local *storage.DB[file]) error {
	err := local.Write(ctx, func(ctx context.Context, tx *storage.Tx[file]) error {
		q := db.New(tx)
		if err := q.DeleteEntries(ctx); err != nil {
			return err
		}
		return q.DeleteBlobs(ctx)
	})
	if err != nil {
		return fmt.Errorf("forget the artwork store: %w", err)
	}
	return nil
}
