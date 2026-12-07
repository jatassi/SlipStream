package engine

import (
	"context"
	"errors"

	"github.com/jatassi/slipstream/internal/firstrun"
	"github.com/jatassi/slipstream/internal/intake/engine/internal/db"
	"github.com/jatassi/slipstream/internal/live"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/works"
)

// Step is first setup's SlipStream v1 step, done only by Continue on the
// report. It shows while no Work exists, and stays once a run is bringing
// in or brought in.
func (in *Intake) Step() firstrun.Step {
	return firstrun.Step{
		ID:     firstrun.SlipStreamV1ID,
		Shows:  stepShows,
		Events: []live.Event{ChangedEvent, works.ChangedEvent, works.RemovedEvent, works.TypeChangedEvent},
		Leave:  in.leave,
	}
}

func stepShows(ctx context.Context, r storage.Reader[file]) (bool, error) {
	row, err := db.New(r).GetCurrentRun(ctx)
	switch {
	case err == nil && !State(row.State).discardable():
		return true, nil
	case err != nil && !errors.Is(err, storage.ErrNoRows):
		return false, err
	}
	held, err := works.AnyIn(ctx, r)
	return !held, err
}

// leave refuses while the open run is bringing in, and otherwise discards
// it. Its snapshot goes at the Intake's next pass.
func (in *Intake) leave(ctx context.Context, tx *storage.Tx[file]) error {
	run, ok, err := OpenIn(ctx, tx)
	if err != nil || !ok {
		return err
	}
	if run.State == BringingIn {
		return firstrun.ErrBusy
	}
	return db.New(tx).DeleteRun(ctx, run.ID.UUID)
}
