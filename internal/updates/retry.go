package updates

import (
	"context"
	"errors"
	"fmt"

	"github.com/jatassi/slipstream/internal/nodes"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/updates/internal/db"
)

var ErrNoNode = errors.New("no Node has this id")

// Retry deletes the Node's failure, so its next ask is served.
func (u *Updates) Retry(ctx context.Context, node nodes.ID) error {
	if v, ok := u.cfg.Roster.Board().Node(node); !ok || v.Removed {
		return ErrNoNode
	}
	err := u.cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		return db.New(tx).ClearNodeFailure(ctx, node)
	})
	if err != nil {
		return fmt.Errorf("clear a Node's failed update: %w", err)
	}
	return nil
}

// windowOpened clears the failures a Maintenance window tries again: no
// space, a failed download and a failed swap.
func (u *Updates) windowOpened(ctx context.Context) error {
	return u.write(ctx, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		return db.New(tx).ClearRetryingFailures(ctx)
	})
}
