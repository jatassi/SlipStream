package jobs

import (
	"context"

	"github.com/jatassi/slipstream/internal/live"
	"github.com/jatassi/slipstream/internal/storage"
)

// Job is one piece of work an update waits on and names in its preview.
type Job struct {
	// Kind is "search", "import", "move", "transfer", "conversion",
	// "subtitle-search", "task" or "intake".
	Kind  string
	Label string
	Node  string
}

// Owner is one feature's read of what it runs, and its put-back for what
// a stop doesn't checkpoint.
type Owner struct {
	Name    string
	Running func(ctx context.Context, r storage.Reader[storage.Library]) ([]Job, error)
	// PutBack is nil when a stop already checkpoints the owner's work.
	PutBack func(ctx context.Context, tx *storage.Tx[storage.Library]) error
	Changed live.Event
}

type Owners []Owner

// Running is every owner's running jobs, read in one read.
func (o Owners) Running(ctx context.Context, lib *storage.DB[storage.Library]) ([]Job, error) {
	var out []Job
	err := lib.Read(ctx, func(ctx context.Context, r storage.Reader[storage.Library]) error {
		for _, owner := range o {
			jobs, err := owner.Running(ctx, r)
			if err != nil {
				return err
			}
			out = append(out, jobs...)
		}
		return nil
	})
	return out, err
}

// PutBack runs every owner's put-back in one Write.
func (o Owners) PutBack(ctx context.Context, lib *storage.DB[storage.Library]) error {
	return lib.Write(ctx, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		for _, owner := range o {
			if owner.PutBack == nil {
				continue
			}
			if err := owner.PutBack(ctx, tx); err != nil {
				return err
			}
		}
		return nil
	})
}
