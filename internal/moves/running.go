package moves

import (
	"context"

	"github.com/jatassi/slipstream/internal/jobs"
	"github.com/jatassi/slipstream/internal/moves/internal/db"
	"github.com/jatassi/slipstream/internal/storage"
)

// Running is every unit whose steps run now, which an update waits on. A
// queued or waiting unit resumes from its row after the update.
func (m *Moves) Running(ctx context.Context, r storage.Reader[file]) ([]jobs.Job, error) {
	q := db.New(r)
	rows, err := q.ListStepping(ctx)
	if err != nil {
		return nil, err
	}
	us, err := unitsOf(ctx, q, rows)
	if err != nil {
		return nil, err
	}
	vs, err := m.views(ctx, r, us)
	if err != nil {
		return nil, err
	}
	out := make([]jobs.Job, len(vs))
	for i, v := range vs {
		out[i] = jobs.Job{Kind: "move", Label: v.Label}
	}
	return out, nil
}
