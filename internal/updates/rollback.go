package updates

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/jatassi/slipstream/internal/atomicfile"
	"github.com/jatassi/slipstream/internal/install"
	"github.com/jatassi/slipstream/internal/lifecycle"
	"github.com/jatassi/slipstream/internal/semver"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/updates/internal/db"
)

type RolledBack struct{ lifecycle.RolledBack }

// RolledBackOf turns a run's record into its rollback: To is From, the
// moves are put-backs of the run's moves in reverse. space is set only
// for backup_failed with a full Backups folder.
func RolledBackOf(u lifecycle.Update, why lifecycle.RollbackReason, space *lifecycle.Shortfall) RolledBack {
	moves := make([]lifecycle.Move, 0, len(u.Moves))
	for _, m := range slices.Backward(u.Moves) {
		moves = append(moves, lifecycle.Move{From: m.To + oldSuffix, To: m.To})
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

// UndoSwap puts back every move of a swap a crash stopped, last first, each by
// the files it finds, then ends the run. It writes no record before the
// Finish, so a crash during it undoes again.
func UndoSwap(_ context.Context, d lifecycle.Dir, u lifecycle.Update, before func(UpdateStep) error) error {
	from, err := semver.Parse(u.From)
	if err != nil {
		return err
	}
	for i, m := range RolledBackOf(u, "", nil).Moves {
		if err := putBack(m, from, d.Retry, func(p string) error { return before(UpdateStep{Stage: u.Stage, Move: i, Primitive: p}) }); err != nil {
			return fmt.Errorf("put %s back at %s: %w", m.From, m.To, err)
		}
	}
	if err := before(UpdateStep{Stage: u.Stage, Move: -1}); err != nil {
		return err
	}
	return d.Finish()
}

// Reapply applies the moves of a swap that finished, each finding itself
// done, for a From binary started by hand before its successor.
func Reapply(_ context.Context, d lifecycle.Dir, u lifecycle.Update, before func(UpdateStep) error) error {
	to, err := semver.Parse(u.To)
	if err != nil {
		return err
	}
	for i, m := range u.Moves {
		if err := swapIn(m, to, d.Retry, func(p string) error { return before(UpdateStep{Stage: u.Stage, Move: i, Primitive: p}) }); err != nil {
			return fmt.Errorf("move %s to %s: %w", m.From, m.To, err)
		}
	}
	return nil
}

// Leftovers deletes what a run left beside the program with no record to
// own it: staging folders, and the .old and .new files beside the program
// files, except the running binary, which the Windows trampoline starts
// from slipstream.exe.old between an update's two renames. kind is the
// install's, and Docker and development builds hold none.
func Leftovers(kind install.Kind, l install.Layout, dataDir string, retry time.Duration) error {
	row := kinds[kind]
	if row.Replaces == Nothing {
		return nil
	}
	root, err := row.Root(l, dataDir)
	if err != nil {
		return err
	}
	var paths []string
	if row.Replaces != Files {
		paths = []string{root + oldSuffix, root + newSuffix}
	}
	entries, err := os.ReadDir(root)
	if err != nil && row.Replaces == Files {
		return fmt.Errorf("read the program folder %s: %w", root, err)
	}
	for _, e := range entries {
		name, path := e.Name(), filepath.Join(root, e.Name())
		aside := row.Replaces == Files && (strings.HasSuffix(name, oldSuffix) || strings.HasSuffix(name, newSuffix))
		if aside || strings.HasPrefix(name, stagingPrefix) {
			paths = append(paths, path)
		}
	}
	for _, p := range paths {
		if l.Running == p || strings.HasPrefix(l.Running, p+string(filepath.Separator)) {
			continue
		}
		if err := atomicfile.Retried(retry, func() error { return os.RemoveAll(p) }); err != nil {
			return fmt.Errorf("delete %s: %w", p, err)
		}
	}
	return nil
}

// stagingPrefix names the folder staging writes a version's changed files
// into, inside the program folder.
const stagingPrefix = ".update-"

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
