package updates

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/jatassi/slipstream/internal/lifecycle"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/updates/internal/db"
)

// Old is the suffix a swapped-out file keeps beside its live path.
const Old = ".old"

type RolledBack struct{ lifecycle.RolledBack }

// RolledBackOf turns a run's record into its rollback: To is From, the
// moves are put-backs of the run's moves in reverse. space is set only
// for backup_failed with a full Backups folder.
func RolledBackOf(u lifecycle.Update, why lifecycle.RollbackReason, space *lifecycle.Shortfall) RolledBack {
	moves := make([]lifecycle.Move, 0, len(u.Moves))
	for _, m := range slices.Backward(u.Moves) {
		moves = append(moves, lifecycle.Move{From: m.To + Old, To: m.To})
	}
	return RolledBack{lifecycle.RolledBack{
		RunID: u.ID, From: u.To, To: u.From, Cause: u.Cause, StartedAt: u.At[lifecycle.Quiescing],
		Reason: why, TimedOut: u.TimedOut, Space: space, Moves: moves,
	}}
}

// Restore is the rollback's restore record, cause automatic_rollback or
// manual_rollback. Its id is the run's, which the R5 Write keys on.
func (rb RolledBack) Restore(backup lifecycle.Backup) *lifecycle.Restore {
	cause := lifecycle.AutomaticRollback
	if rb.Reason == lifecycle.ByAdmin {
		cause = lifecycle.ManualRollback
	}
	r := rb.RolledBack
	return &lifecycle.Restore{ID: rb.RunID, Stage: lifecycle.Staged, Cause: cause, Backup: backup, RolledBack: &r}
}

// WriteRolledBack is the From binary's one Write after an automatic
// rollback (R5): the run rolled back and not yet announced, its version
// skipped when its start-up check failed, and a full Backups folder's
// shortfall for the space item. It runs once: the run's insert is keyed on
// its id.
func WriteRolledBack(ctx context.Context, lib *storage.DB[storage.Library], r *lifecycle.Restore, now time.Time) error {
	rb := r.RolledBack
	at := storage.FromTime(now)
	reason := string(rb.Reason)
	run := db.InsertRunParams{
		ID: db.RunID(rb.RunID), FromVersion: rb.To, ToVersion: rb.From, Cause: string(rb.Cause),
		StartedAt: storage.FromTime(rb.StartedAt), EndedAt: at, Outcome: "rolled_back", Reason: &reason, TimedOut: rb.TimedOut,
	}
	if r.Backup.Name != "" {
		run.Backup = &r.Backup.Name
	}
	if s := rb.Space; s != nil {
		run.SpaceFolder, run.SpaceShort = &s.Folder, &s.Short
	}
	err := lib.Write(ctx, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		q := db.New(tx)
		if inserted, err := q.InsertRun(ctx, run); err != nil || inserted == 0 {
			return err
		}
		if rb.Reason == lifecycle.TrialFailed {
			if err := q.SkipVersion(ctx, db.SkipVersionParams{Version: rb.From, At: at}); err != nil {
				return err
			}
		}
		if s := rb.Space; s != nil {
			return q.SetSpace(ctx, db.SetSpaceParams{Version: &rb.From, Short: &s.Short, Folder: &s.Folder, At: at})
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("record the rollback from %s: %w", rb.From, err)
	}
	return nil
}
