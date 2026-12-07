package engine

import (
	"context"
	"errors"

	"github.com/jatassi/slipstream/internal/firstrun"
	"github.com/jatassi/slipstream/internal/imports"
	"github.com/jatassi/slipstream/internal/intake/engine/internal/db"
	"github.com/jatassi/slipstream/internal/jobs"
	"github.com/jatassi/slipstream/internal/live"
	"github.com/jatassi/slipstream/internal/requests"
	"github.com/jatassi/slipstream/internal/roots"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/works"
)

// Scans is what Library scans read of the Intake: imports.Intake.
type Scans struct{}

// Held holds every Library scan while first setup is open, the
// SlipStream v1 step has no stored outcome and still shows, and no run is
// brought in.
func (Scans) Held(ctx context.Context, r storage.Reader[file]) (bool, error) {
	open, stored, err := firstrun.StateIn(ctx, r, firstrun.SlipStreamV1ID)
	if err != nil || !open || stored != "" {
		return false, err
	}
	brought, err := db.New(r).AnyBroughtIn(ctx)
	if err != nil || brought > 0 {
		return false, err
	}
	return stepShows(ctx, r)
}

// Carried is root's comparison while it is carried-only: every folder a
// brought-in Work of root was found in.
func (Scans) Carried(ctx context.Context, r storage.Reader[file], root roots.ID) (imports.Carried, error) {
	only, err := carriedOnly(ctx, r, root)
	if err != nil || !only {
		return imports.Carried{}, err
	}
	rows, err := db.New(r).ListBroughtFolders(ctx)
	if err != nil {
		return imports.Carried{}, err
	}
	folders := make(map[works.WorkID]string, len(rows))
	ids := make([]works.WorkID, 0, len(rows))
	for _, row := range rows {
		id := works.WorkID{UUID: *row.TargetID}
		folders[id] = *row.Folder
		ids = append(ids, id)
	}
	homes, err := roots.HomesOf(ctx, r, works.Only(ids))
	if err != nil {
		return imports.Carried{}, err
	}
	out := imports.Carried{Only: true, Folders: map[string]works.WorkID{}}
	for id, folder := range folders {
		if homes[id] == root {
			out.Folders[folder] = id
		}
	}
	return out, nil
}

// Compared ends root's carried-only state, in the Write that records its
// comparison.
func (Scans) Compared(ctx context.Context, tx *storage.Tx[file], root roots.ID) error {
	return db.New(tx).SetCompared(ctx, db.SetComparedParams{ComparedAt: storage.Now(), RootID: root})
}

// Events are what may end the hold: a run brought in, and a Skip or
// Finish of first setup.
func (Scans) Events() []live.Event { return []live.Event{ChangedEvent, firstrun.ChangedEvent} }

func carriedOnly(ctx context.Context, r storage.Reader[file], root roots.ID) (bool, error) {
	row, err := db.New(r).GetRoot(ctx, root)
	if errors.Is(err, storage.ErrNoRows) {
		return false, nil
	}
	return err == nil && row.ComparedAt.IsZero(), err
}

// Waits is whether work waits for its root's first comparison: an Intake
// brought it in and its root is carried-only.
func Waits(ctx context.Context, r storage.Reader[file], work works.WorkID) (bool, error) {
	n, err := db.New(r).IsBroughtWork(ctx, &work.UUID)
	if err != nil || n == 0 {
		return false, err
	}
	root, err := roots.OfWork(ctx, r, work)
	if err != nil {
		return false, err
	}
	return carriedOnly(ctx, r, root.ID)
}

// RequestsBroughtIn is which of ids an Intake brought in.
func RequestsBroughtIn(ctx context.Context, r storage.Reader[file], ids []requests.ID) (map[requests.ID]bool, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	in := make([]*storage.UUID, len(ids))
	for i := range ids {
		in[i] = &ids[i].UUID
	}
	got, err := db.New(r).ListBroughtRequests(ctx, in)
	if err != nil {
		return nil, err
	}
	out := make(map[requests.ID]bool, len(got))
	for _, id := range got {
		out[requests.ID{UUID: *id}] = true
	}
	return out, nil
}

// Running is the run bringing in, which an update waits for.
func Running(ctx context.Context, r storage.Reader[file]) ([]jobs.Job, error) {
	run, err := db.New(r).GetBringingIn(ctx)
	if errors.Is(err, storage.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return []jobs.Job{{Kind: "intake", Label: "Bringing in SlipStream v1 from " + run.Path}}, nil
}
