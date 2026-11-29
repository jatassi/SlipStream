package grabs

import (
	"context"
	"slices"

	"github.com/jatassi/slipstream/internal/jobs"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/works"
)

// Running is every queue run with a line an Indexer hasn't answered yet,
// which an update waits on. A run whose lines all answered decides once
// the update ends.
func Running(ctx context.Context, r storage.Reader[file]) ([]jobs.Job, error) {
	lines, err := inFlight(ctx, r)
	if err != nil {
		return nil, err
	}
	var runs []SearchID
	var ws []works.WorkID
	for _, l := range lines {
		if !slices.Contains(runs, l.run) {
			runs, ws = append(runs, l.run), append(ws, l.work)
		}
	}
	titles, err := works.SummariesOf(ctx, r, ws)
	if err != nil {
		return nil, err
	}
	out := make([]jobs.Job, len(ws))
	for i, w := range ws {
		out[i] = jobs.Job{Kind: "search", Label: titles[w].Label}
	}
	return out, nil
}
