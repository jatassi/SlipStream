package firstrun

import (
	"context"

	"github.com/jatassi/slipstream/internal/firstrun/internal/db"
	"github.com/jatassi/slipstream/internal/storage"
)

// OpenIn is whether first setup is still open, read in r.
func OpenIn(ctx context.Context, r storage.Reader[file]) (bool, error) {
	finishedAt, err := db.New(r).GetFinishedAt(ctx)
	return finishedAt.IsZero(), err
}
