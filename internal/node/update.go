package node

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/jatassi/slipstream/internal/backups"
	"github.com/jatassi/slipstream/internal/lifecycle"
	"github.com/jatassi/slipstream/internal/semver"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/updates"
)

// UpdatesDir is the data dir's folder for what updates keeps outside
// library.db: state.json and the cache.
const UpdatesDir = "updates"

func (n *Node) self() updates.Self { return updates.SelfOf(n.env.Build, n.env.Build.Version != "") }

func (n *Node) lifecycleDir() lifecycle.Dir {
	return n.env.DataDir.lifecycle(n.cfg.Timings.Backups.WindowsRetry)
}

func (n *Node) stateFile() updates.StateFile {
	return updates.NewStateFile(filepath.Join(n.env.DataDir.Path(), UpdatesDir, "state.json"), n.cfg.Timings.Updates.WindowsRetry)
}

func (n *Node) updatesCache() updates.Cache {
	return updates.NewCache(filepath.Join(n.env.DataDir.Path(), UpdatesDir), n.cfg.Timings.Updates.WindowsRetry)
}

// swapForUpdate stops the Node so its last stop but the log's and the
// lock's swaps the program files.
func (n *Node) swapForUpdate(plan updates.Swap) error {
	n.pendingSwap.Store(&plan)
	return n.Restart()
}

// swapOnStop runs with every subsystem stopped, the log open and the data
// dir lock held.
func (n *Node) swapOnStop(ctx context.Context) error {
	plan := n.pendingSwap.Load()
	if plan == nil {
		return nil
	}
	return updates.SwapFiles(ctx, n.lifecycleDir(), *plan, n.env.Test.beforeUpdateStep)
}

// trial is this start's attempt at an update's start-up check, which
// passes when the Node is ready within timings.updates.trial.
type trial struct {
	run    *lifecycle.Update
	passed chan struct{}
	// deadline is when the clock runs out. A ready after it never passes,
	// even when the clock's goroutine hasn't yet seen its timer fire.
	deadline time.Time
	// clock closes once the clock's goroutine has returned.
	clock chan struct{}
	// err is what the clock's goroutine returned, set before clock
	// closes: why the run never passes, or nil.
	err error
}

var (
	ErrTrialTimedOut = errors.New("the start-up check didn't finish within its limit")
	errTrialCue      = errors.New("the manifest's trial-exits cue stopped the start-up check")
)

// execTarget is a start that ends by starting the binary now at the path,
// once the stack has unwound and released the data dir (R7). cause is the
// start error that rolled back, nil for a resume that only moved files.
type execTarget struct{ cause error }

func (e *execTarget) Error() string {
	if e.cause == nil {
		return "the program files belong to another version, which starts next"
	}
	return "the program files are back on the previous version, which starts next: " + e.cause.Error()
}

func (e *execTarget) Unwrap() error { return e.cause }

// resumeUpdate runs right after the disk opens and before the torrent
// engine, Storage and Converting (R6): whatever the record names that
// moves program files or execs another binary happens before anything
// else opened. Finishing a rollback's restore is resumeLifecycle's.
func (n *Node) resumeUpdate(ctx context.Context) error {
	d := n.lifecycleDir()
	step, err := n.decide(d)
	if err != nil {
		return err
	}
	before := n.env.Test.beforeUpdateStep
	switch s := step.(type) {
	case updates.Clean:
		return n.programLeftovers()
	case updates.EndRun:
		return n.endRun(d, s.Run, before)
	case updates.Abandon:
		return n.endRun(d, s.Run, before)
	case updates.Undo:
		if err := updates.UndoSwap(ctx, d, s.Run, before); err != nil {
			return err
		}
		return errors.Join(n.programLeftovers(), n.execUnless(s.Run.From))
	case updates.Forward:
		if err := updates.Reapply(ctx, d, s.Run, before); err != nil {
			return err
		}
		return &execTarget{}
	case updates.Passed:
		n.updating.Hold(ctx, s.Run.ID)
		n.passing = &s.Run
	case updates.TrialStart:
		return n.trialStart(ctx, d, s.Run, before)
	case updates.Rollback:
		return n.rollBackTrial(ctx, s.Run, s.Why)
	case updates.PutBackLeft:
		to := s.R.RolledBack.To
		if err := updates.PutBack(ctx, d, s.R, semver.MustParse(to), before); err != nil {
			return err
		}
		return n.execUnless(to)
	}
	return nil
}

func (n *Node) decide(d lifecycle.Dir) (updates.Step, error) {
	op, ok, err := readLifecycle(d)
	if err != nil {
		return nil, err
	}
	state, err := n.stateFile().Read()
	if err != nil {
		return nil, err
	}
	return updates.Decide(op, ok, n.self(), updates.Facts{Library: n.hasLibrary(), Limit: n.cfg.Timings.Updates.TrialAttempts, State: state}), nil
}

func (n *Node) hasLibrary() bool {
	_, err := os.Stat(n.env.DataDir.LibraryDB())
	return err == nil
}

func (n *Node) programLeftovers() error {
	return updates.Leftovers(n.env.Install, n.env.Layout, n.env.DataDir.Path(), n.cfg.Timings.Updates.WindowsRetry)
}

// execUnless is nil when this binary is v, and otherwise the exec of the
// binary at the path.
func (n *Node) execUnless(v string) error {
	if n.self().Is(v) {
		return nil
	}
	return &execTarget{}
}

// endRun ends a run nothing swapped yet, or one a third version found: the
// record goes, then everything the run left beside the program.
func (n *Node) endRun(d lifecycle.Dir, run lifecycle.Update, before func(updates.UpdateStep) error) error {
	if err := before(updates.UpdateStep{Stage: run.Stage, Move: -1}); err != nil {
		return err
	}
	if err := d.Finish(); err != nil {
		return err
	}
	return n.programLeftovers()
}

// trialStart counts the attempt and holds the gate before anything opens
// (R12). A Node without library.db starts the clock now; one with it
// starts it once library.db opens.
func (n *Node) trialStart(ctx context.Context, d lifecycle.Dir, run lifecycle.Update, before func(updates.UpdateStep) error) error {
	stage, _, err := lifecycle.UpdateStep(run.Stage, lifecycle.Started)
	if err != nil {
		return err
	}
	if err := before(updates.UpdateStep{Stage: stage, Move: -1}); err != nil {
		return err
	}
	run.Attempts++
	if run.At == nil {
		run.At = map[lifecycle.UpdateStage]time.Time{}
	}
	if _, ok := run.At[stage]; !ok {
		run.At[stage] = time.Now()
	}
	run.Stage = stage
	if err := d.Advance(&run); err != nil {
		return err
	}
	n.updating.Hold(ctx, run.ID)
	n.trial = &trial{run: &run, passed: make(chan struct{}), clock: make(chan struct{})}
	n.passing = &run
	if n.hasLibrary() {
		return nil
	}
	return n.trialOpened(ctx)
}

// trialOpened starts the trial's clock and honors the manifest's cues.
func (n *Node) trialOpened(ctx context.Context) error {
	t := n.trial
	limit := n.cfg.Timings.Updates.Trial
	t.deadline = time.Now().Add(limit)
	n.stack.Go("start-up check", func(ctx context.Context) (err error) {
		defer func() {
			t.err = err
			close(t.clock)
		}()
		timer := time.NewTimer(limit)
		defer timer.Stop()
		select {
		case <-ctx.Done():
			return nil
		case <-t.passed:
			select {
			case <-timer.C:
			default:
				return nil
			}
		case <-timer.C:
		}
		t.run.TimedOut = true
		if err := n.env.Test.beforeUpdateStep(updates.UpdateStep{Stage: t.run.Stage, Move: -1}); err != nil {
			return err
		}
		if err := n.lifecycleDir().Advance(t.run); err != nil {
			return err
		}
		return &TrialError{Err: ErrTrialTimedOut}
	})
	cues, err := n.trialCues()
	if err != nil {
		return err
	}
	switch {
	case slices.Contains(cues, "trial-exits"):
		return &TrialError{Err: errTrialCue}
	case slices.Contains(cues, "trial-hangs"):
		select {
		case <-n.stack.Failed():
		case <-n.stopping:
		case <-ctx.Done():
		}
		return n.checkpoint()
	}
	return nil
}

// trialCues is the cues this version's cached manifest names for this
// Node, honored only when the local extra key verified it, so only a
// test can make a release binary fail its check.
func (n *Node) trialCues() ([]string, error) {
	self := n.self()
	set, ok, err := n.updatesCache().Manifest(self.Version)
	if err != nil || !ok {
		return nil, err
	}
	trust, err := updates.NewTrust(n.cfg.Updates.ExtraKey)
	if err != nil {
		return nil, err
	}
	m, by, err := trust.Admit(set, updates.Want{Tag: self.Version.Tag(), Exempt: updates.ControllersVersion})
	if err != nil || !by.Extra {
		return nil, err
	}
	var cues []string
	for _, c := range m.Cues {
		cue, node, named := strings.Cut(c, ":")
		if !named || node == n.cfg.Name {
			cues = append(cues, cue)
		}
	}
	return cues, nil
}

// openTrialLibrary is a trial's open of library.db: the run's update
// Backup first, through its own unmigrated open, its name in the record
// before the open that migrates (R3), then the open with the key check
// only.
func (n *Node) openTrialLibrary(ctx context.Context) (*libraryDB, error) {
	t := n.trial
	if t.run.Backup == "" {
		name, err := backups.ForUpdate(ctx, n.backups, n.env.DataDir.LibraryDB(), n.cfg.Timings.Storage, n.backingUp)
		if err != nil {
			return nil, n.trialBackupFailed(ctx, err)
		}
		if err := n.env.Test.beforeUpdateStep(updates.UpdateStep{Stage: t.run.Stage, Move: -1}); err != nil {
			return nil, err
		}
		t.run.Backup = name
		if err := n.lifecycleDir().Advance(t.run); err != nil {
			return nil, err
		}
	}
	keyOnly := backups.KeyCheckOnly(n.backups)
	lib, err := n.openLibraryWith(ctx, func(ctx context.Context, u *storage.Unmigrated, p storage.Plan) error {
		if err := keyOnly(ctx, u, p); err != nil {
			return err
		}
		n.setPhase(PhaseMigrating)
		return nil
	})
	n.migrated()
	if err != nil {
		return nil, err
	}
	return lib, n.trialOpened(ctx)
}

// trialBackupFailed rolls back a trial whose update Backup failed with
// exit 7, whatever the cause, so no trial stays down at 7 under systemd.
// Any other error, the key check's 5 among them, is a failed attempt. A
// stop that canceled the Backup is neither: the next start resumes the
// trial.
func (n *Node) trialBackupFailed(ctx context.Context, cause error) error {
	if err := n.checkpoint(); err != nil {
		return err
	}
	if ExitCode(cause) != ExitBackupFailed {
		return cause
	}
	var short *lifecycle.Shortfall
	if hook, _ := errors.AsType[*backups.HookError](cause); hook.Space != nil {
		short = &lifecycle.Shortfall{Folder: hook.Space.Folder, Short: hook.Space.Need - hook.Space.Free}
	}
	rb := updates.RolledBackOf(*n.trial.run, lifecycle.BackupFailed, short)
	return n.rollBackTo(ctx, *n.trial.run, rb, lifecycle.Backup{}, cause)
}

// rollBackTrial is the attempts running out: the run's update Backup
// staged when this Node holds library.db and the record names one, with
// no safety Backup of the library that failed, then the rollback.
func (n *Node) rollBackTrial(ctx context.Context, run lifecycle.Update, why lifecycle.RollbackReason) error {
	var b lifecycle.Backup
	if run.Backup != "" && n.hasLibrary() {
		engine, err := backupsEngine(n.env.DataDir, n.cfg, n.disk, n.key.Public(), n.env.Version, n.librarySchemas(), n.rootLog.With("subsystem", "backups"))
		if err != nil {
			return err
		}
		st, err := backups.StageRollback(ctx, engine, n.env.DataDir.LibraryDB(), run.Backup, n.cfg.Timings.Storage)
		if err != nil {
			return err
		}
		b = st.Backup()
	}
	return n.rollBackTo(ctx, run, updates.RolledBackOf(run, why, nil), b, nil)
}

// rollBackTo turns the update record into its rollback's restore in one
// Advance (R4), puts the program files back, and execs the binary now at
// the path.
func (n *Node) rollBackTo(ctx context.Context, run lifecycle.Update, rb updates.RolledBack, b lifecycle.Backup, cause error) error {
	if _, _, err := lifecycle.UpdateStep(run.Stage, lifecycle.RollsBack); err != nil {
		return err
	}
	before := n.env.Test.beforeUpdateStep
	if err := before(updates.UpdateStep{Stage: run.Stage, Move: -1}); err != nil {
		return err
	}
	d := n.lifecycleDir()
	r := rb.Restore(b)
	if err := d.Advance(r); err != nil {
		return err
	}
	if err := updates.PutBack(ctx, d, r, semver.MustParse(rb.To), before); err != nil {
		return err
	}
	return &execTarget{cause: cause}
}

// finishFiles ends a rollback that restored no Backup: on the Controller
// the R5 Write over its untouched library, on a Worker the failure
// state.json reports at its next ask.
func (n *Node) finishFiles(ctx context.Context, d lifecycle.Dir, r *lifecycle.Restore) error {
	if n.hasLibrary() {
		lib, err := n.openLibraryWith(ctx, nil)
		if err != nil {
			return err
		}
		if err := updates.WriteRolledBack(ctx, lib.db, r, time.Now()); err != nil {
			return err
		}
	} else if err := n.stateFile().Fail(semver.MustParse(r.RolledBack.From), workerFailure[r.RolledBack.Reason]); err != nil {
		return err
	}
	if err := n.env.Test.beforeUpdateStep(updates.UpdateStep{Move: -1}); err != nil {
		return err
	}
	return d.Finish()
}

var workerFailure = map[lifecycle.RollbackReason]updates.Failure{
	lifecycle.TrialFailed: updates.TrialFailed,
	lifecycle.NotStarted:  updates.SwapFailed,
}

// endTrial stops a trial's clock before the Node says it is ready, so a
// trial whose clock ran out exits without a ready line. A Node with no
// half to pass the run leaves the clock running until it runs out.
func (n *Node) endTrial() error {
	t := n.trial
	if t == nil {
		return nil
	}
	if time.Now().Before(t.deadline) {
		h := n.half.Load()
		if h == nil || (h.updates == nil && h.follower == nil) {
			return nil
		}
		close(t.passed)
	}
	<-t.clock
	return t.err
}

// afterReady ends a trial that reached ready, or a pass a crash stopped:
// its Pass, then on the Controller Update failed for each rollback not
// yet announced.
func (n *Node) afterReady(ctx context.Context) error {
	h := n.half.Load()
	if h == nil || (h.updates == nil && h.follower == nil) {
		return nil
	}
	if run := n.passing; run != nil {
		pass := h.updates.Pass
		if h.updates == nil {
			pass = h.follower.Pass
		}
		if err := pass(ctx, run); err != nil {
			return err
		}
	}
	if h.updates == nil {
		return nil
	}
	if err := h.updates.Announce(ctx); err != nil {
		n.log.Error("SlipStream couldn't record the failed update in History", "err", err.Error())
	}
	return nil
}
