package updates

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/jatassi/slipstream/internal/atomicfile"
	"github.com/jatassi/slipstream/internal/backups"
	"github.com/jatassi/slipstream/internal/backups/archive"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/install"
	"github.com/jatassi/slipstream/internal/lifecycle"
	"github.com/jatassi/slipstream/internal/semver"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/updates/internal/db"
)

// RollBack starts a manual rollback to v, the version the preview
// showed, once typed is it.
func (u *Updates) RollBack(ctx context.Context, by identity.Account, v, typed semver.Version) error {
	offer, err := Offer(ctx, u.offerSource())
	if err != nil {
		return err
	}
	if !offer.Offered {
		return &RollbackUnavailableError{Reason: offer.Reason}
	}
	if typed.Compare(v) != 0 || v.Compare(offer.Version) != 0 {
		return ErrTypedMismatch
	}
	return u.start(ctx, Run{ID: newRunID(), From: u.cfg.Self.Version, To: v, Cause: lifecycle.CauseRollback, By: by, Old: &offer})
}

// rollBack is the loop's manual rollback: the gate and the record as an
// update quiesces, the steps with the same Finishing jobs, then the
// restart the next start finishes from. StageOld's copies sit beside the
// live files, so they never become the run's staging folder.
func (u *Updates) rollBack(ctx context.Context, a *active) error {
	root, err := ProgramRoot(u.cfg.Install, u.cfg.Layout, u.cfg.DataDir)
	if err != nil {
		return err
	}
	stager, err := u.cfg.Stager()
	if err != nil {
		return err
	}
	stager.Before = BeforeRestore(stager)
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
	m := ManualRollback{Dir: u.cfg.Dir, Cache: u.cfg.Cache, Platform: u.platform(), Root: root, Stager: stager, Before: func(UpdateStep) error { return nil }}
	if err := m.Commit(ctx, a.Run, func(ctx context.Context) error { return u.finishJobs(ctx, a) }); err != nil {
		u.cfg.Gate.Release(ctx, a.ID)
		return err
	}
	u.mu.Lock()
	a.swapping = true
	a.steps = append(a.steps, Stepped{Step: StepRestart, At: u.cfg.Clock()})
	u.mu.Unlock()
	return u.cfg.Restart()
}

// BeforeRestore is a manual rollback's safety Backup of the live
// library, taken by the engine itself: the gate the rollback holds pauses
// the Backups task.
func BeforeRestore(s *backups.Stager) func(context.Context) error {
	return func(ctx context.Context) error {
		_, err := s.Engine.TakeOffline(ctx, s.Live, s.Keys, archive.BeforeRestore)
		return err
	}
}

// ProgramRoot is the folder, bundle or AppImage an install of kind
// replaces.
func ProgramRoot(kind install.Kind, l install.Layout, dataDir string) (string, error) {
	return kinds[kind].Root(l, dataDir)
}

// ManualRollback is a manual rollback's steps once its update record is
// begun at quiescing, the same on the dashboard and from the host
// command: the old files as .old, the Backup staged, the jobs finished,
// then CommitOver. Every step before the commit ends the run on failure.
type ManualRollback struct {
	Dir      lifecycle.Dir
	Cache    Cache
	Platform Platform
	// Root is the program folder.
	Root   string
	Stager *backups.Stager
	// Before is the test hook, asked before each step.
	Before func(UpdateStep) error
}

// Commit runs r's steps, finished between the staging and the commit.
func (m ManualRollback) Commit(ctx context.Context, r Run, finished func(context.Context) error) error {
	step := func() error { return m.Before(UpdateStep{Stage: lifecycle.Quiescing, Move: -1}) }
	if err := step(); err != nil {
		return err
	}
	old, err := m.Cache.StageOld(r.Old.Manifest, m.Platform, m.Root)
	if err != nil {
		return errors.Join(err, m.end(old))
	}
	if err := step(); err != nil {
		return err
	}
	staged, err := m.Stager.StageListed(ctx, r.Old.Backup.Name.String(), lifecycle.ManualRollback)
	if err != nil {
		return errors.Join(err, m.end(old))
	}
	if err := finished(ctx); err != nil {
		return errors.Join(err, m.Stager.Discard(), m.end(old))
	}
	if err := step(); err != nil {
		return err
	}
	if err := staged.CommitOver(ctx, m.Stager, backups.Confirm{}, r.RolledBack(old)); err != nil {
		return errors.Join(err, m.Stager.Discard(), m.end(old))
	}
	return nil
}

// end is Canceled at quiescing: the record goes, then the .old copies
// StageOld wrote.
func (m ManualRollback) end(old Staged) error {
	if _, _, err := lifecycle.UpdateStep(lifecycle.Quiescing, lifecycle.Canceled); err != nil {
		return err
	}
	if err := m.Dir.Finish(); err != nil {
		return err
	}
	for _, mv := range old.Moves {
		err := atomicfile.Retried(m.Dir.Retry, func() error { return os.RemoveAll(mv.From) })
		if err != nil {
			return fmt.Errorf("delete %s: %w", mv.From, err)
		}
	}
	return nil
}

// RecordManualRollback is a manual rollback's part of the restore's
// Write: the version it left skipped, and its run recorded as announced,
// so no Update failed is recorded for it.
func RecordManualRollback(ctx context.Context, tx *storage.Tx[storage.Library], r *lifecycle.Restore, now time.Time) error {
	rb := r.RolledBack
	at := storage.FromTime(now)
	reason := string(rb.Reason)
	q := db.New(tx)
	_, err := q.InsertRun(ctx, db.InsertRunParams{
		ID: db.RunID(rb.RunID), FromVersion: rb.From, ToVersion: rb.To, Cause: string(rb.Cause),
		StartedAt: storage.FromTime(rb.StartedAt), EndedAt: at, Outcome: "rolled_back", Reason: &reason, Backup: &r.Backup.Name, AnnouncedAt: at,
	})
	if err != nil {
		return fmt.Errorf("record the rollback from %s: %w", rb.From, err)
	}
	if err := q.SkipVersion(ctx, db.SkipVersionParams{Version: rb.From, At: at}); err != nil {
		return fmt.Errorf("skip %s: %w", rb.From, err)
	}
	return nil
}
