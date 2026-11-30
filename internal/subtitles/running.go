package subtitles

import (
	"context"

	"github.com/jatassi/slipstream/internal/jobs"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/subtitles/internal/db"
	"github.com/jatassi/slipstream/internal/works"
)

// Running is every subtitle search that holds its want's lease, which an
// update waits on.
func Running(ctx context.Context, r storage.Reader[storage.Library]) ([]jobs.Job, error) {
	ws, err := db.New(r).ListLeasedWorks(ctx)
	if err != nil {
		return nil, err
	}
	titles, err := works.SummariesOf(ctx, r, ws)
	if err != nil {
		return nil, err
	}
	out := make([]jobs.Job, len(ws))
	for i, w := range ws {
		out[i] = jobs.Job{Kind: "subtitle-search", Label: titles[w].Label}
	}
	return out, nil
}
