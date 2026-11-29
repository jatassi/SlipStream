package imports

import (
	"context"
	"slices"

	"github.com/jatassi/slipstream/internal/imports/internal/db"
	"github.com/jatassi/slipstream/internal/jobs"
	"github.com/jatassi/slipstream/internal/storage"
)

// Running is every file IO the reconciler runs now, which an update
// waits on. A file the gate keeps from starting waits for the update to
// end.
func (im *Imports) Running(ctx context.Context, r storage.Reader[file]) ([]jobs.Job, error) {
	im.runMu.Lock()
	running := map[ImportID][]int{}
	for j := range im.running {
		if j.position >= 0 {
			running[j.id] = append(running[j.id], j.position)
		}
	}
	im.runMu.Unlock()
	if len(running) == 0 {
		return nil, nil
	}
	rows, err := db.New(r).ListUnfinished(ctx)
	if err != nil {
		return nil, err
	}
	imps, err := allImports(ctx, r, rows)
	if err != nil {
		return nil, err
	}
	var out []jobs.Job
	for _, imp := range imps {
		for _, f := range imp.Files {
			if slices.Contains(running[imp.ID], f.Position) {
				out = append(out, jobs.Job{Kind: "import", Label: f.SourceName})
			}
		}
	}
	return out, nil
}
