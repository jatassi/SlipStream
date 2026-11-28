package grabs

import (
	"context"
	"slices"

	"github.com/jatassi/slipstream/internal/grabs/internal/db"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/works"
)

// ProgressIn is the progress of each of ids that has one, read in r: a
// downloading Grab's live while its Torrent is sampled, else as its Node
// last reported it.
func (gr *Grabs) ProgressIn(ctx context.Context, r storage.Reader[file], ids []GrabID) (map[GrabID]Progress, error) {
	q := db.New(r)
	var rows []db.GrabsGrab
	for chunk := range slices.Chunk(ids, works.Batch) {
		of, err := q.ListGrabsByID(ctx, chunk)
		if err != nil {
			return nil, err
		}
		rows = append(rows, of...)
	}
	grabs, err := loadAll(ctx, r, rows)
	if err != nil {
		return nil, err
	}
	out := map[GrabID]Progress{}
	for id, p := range gr.progress(grabs) {
		out[id] = *p
	}
	return out, nil
}
