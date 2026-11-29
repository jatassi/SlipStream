package updates

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/jatassi/slipstream/internal/atomicfile"
	"github.com/jatassi/slipstream/internal/lifecycle"
	"github.com/jatassi/slipstream/internal/live"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/updates/internal/db"
)

// quiesce asks GitHub again whether the version still stands, holds the gate,
// begins the record, then waits for the running jobs to finish. The gate
// is held before the record, so no start slips in between.
func (u *Updates) quiesce(ctx context.Context, a *active) error {
	if err := u.unpulled(ctx, a); err != nil {
		return err
	}
	started := u.cfg.Clock()
	u.cfg.Gate.Hold(ctx, a.ID)
	rec := a.Record(lifecycle.Quiescing, started)
	if err := u.cfg.Dir.Begin(rec); err != nil {
		u.cfg.Gate.Release(ctx, a.ID)
		return err
	}
	u.mu.Lock()
	a.Started, a.record = started, rec
	u.mu.Unlock()
	u.step(a, StepFinishingJobs)
	return u.finishJobs(ctx, a)
}

// unpulled refuses a version GitHub no longer lists, and keeps that in
// one Write so it is never chosen again.
func (u *Updates) unpulled(ctx context.Context, a *active) error {
	pulled, err := u.cfg.Feed.Pulled(ctx, a.To)
	if err != nil || !pulled {
		return err
	}
	if err := u.write(ctx, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		return db.New(tx).SetPulled(ctx, db.SetPulledParams{Version: a.To.String(), At: u.now()})
	}); err != nil {
		return err
	}
	return errPulled
}

// finishJobs waits until no owner runs a job, waking on each owner's
// change. At timings.updates.quiesce it puts back what a stop doesn't
// checkpoint and goes on.
func (u *Updates) finishJobs(ctx context.Context, a *active) error {
	events := make([]live.Event, 0, len(u.cfg.Jobs))
	for _, o := range u.cfg.Jobs {
		events = append(events, o.Changed)
	}
	woken := u.cfg.Hub.Watch(ctx, events...)
	limit := time.NewTimer(u.cfg.Timings.Quiesce)
	defer limit.Stop()
	for {
		running, err := u.cfg.Jobs.Running(ctx, u.cfg.Library)
		if err != nil {
			return err
		}
		u.mu.Lock()
		a.jobs = running
		u.mu.Unlock()
		if len(running) == 0 {
			return nil
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("finish the running jobs: %w", ctx.Err())
		case <-a.cancel:
			return errCanceled
		case <-woken:
		case <-limit.C:
			u.cfg.Log.Info("putting back the jobs still running after "+u.cfg.Timings.Quiesce.String(), "jobs", len(running))
			return u.cfg.Jobs.PutBack(ctx, u.cfg.Library)
		}
	}
}

// endQuiesced ends a run whose record was begun and whose swap wasn't
// asked for: the record ends, the gate lifts and the staging folder goes.
func (u *Updates) endQuiesced(ctx context.Context, a *active) error {
	if _, _, err := lifecycle.UpdateStep(lifecycle.Quiescing, lifecycle.Canceled); err != nil {
		return err
	}
	if err := u.cfg.Dir.Finish(); err != nil {
		return err
	}
	u.cfg.Gate.Release(ctx, a.ID)
	if a.staged.Root == "" {
		return nil
	}
	return atomicfile.Retried(u.cfg.Timings.WindowsRetry, func() error { return os.RemoveAll(a.staged.Root) })
}
