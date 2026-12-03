package mediaservers

import (
	"context"
	"fmt"

	"github.com/jatassi/slipstream/internal/mediaservers/internal/db"
	"github.com/jatassi/slipstream/internal/storage"
)

// ResetFallbacks marks every Media Server's fallback untested, since the
// Controller that tested it is another machine now.
func ResetFallbacks(ctx context.Context, tx *storage.Tx[storage.Library]) error {
	if err := db.New(tx).ResetFallbacks(ctx); err != nil {
		return fmt.Errorf("mark the Media Server fallbacks untested: %w", err)
	}
	return nil
}
