package updates

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jatassi/slipstream/internal/install"
	"github.com/jatassi/slipstream/internal/lifecycle"
	"github.com/jatassi/slipstream/internal/setting"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/tasks"
	"github.com/jatassi/slipstream/internal/updates/internal/db"
)

// NodeName is a Node's name, as the lead and the preview say it.
type NodeName string

type DueFacts struct {
	Self        Self
	Install     install.Kind
	Trigger     tasks.Trigger
	Settings    Settings
	Candidate   *Candidate
	Now         time.Time
	Reconciling bool
	// Busy is a lifecycle record existing.
	Busy bool
	// Converting is the Nodes of running Conversions.
	Converting []NodeName
}

type Decision interface{ decision() }

type (
	Start struct{ Cause lifecycle.UpdateCause }
	// Skip is a task outcome with its own tasks.SkipOwned sentence.
	Skip struct{ Why SkipReason }
	Wait struct{ Until time.Time }
	// Hold is the Write that sets held_at.
	Hold struct{ Nodes []NodeName }
)

func (Start) decision() {}
func (Skip) decision()  {}
func (Wait) decision()  {}
func (Hold) decision()  {}

type SkipReason uint8

const (
	SkipDevelopment SkipReason = iota + 1
	SkipDocker
	SkipNoCandidate
	SkipOnlyTellMe
	SkipSkipped
	SkipReconciling
	SkipBusy
)

// Due is the automatic install's decision, top row first. Run now on the
// Tasks page is Update now, after the rows that leave nothing to install.
func Due(f DueFacts) Decision {
	switch {
	case f.Self.Development():
		return Skip{Why: SkipDevelopment}
	case f.Install == install.Docker:
		return Skip{Why: SkipDocker}
	case f.Candidate == nil:
		return Skip{Why: SkipNoCandidate}
	case f.Trigger == tasks.ByRunNow:
		return Start{Cause: lifecycle.CauseNow}
	case f.Settings.Install == InstallTell:
		return Skip{Why: SkipOnlyTellMe}
	case f.Candidate.Skipped:
		return Skip{Why: SkipSkipped}
	case f.Now.Before(f.Candidate.Published.Add(f.Settings.Wait)):
		return Wait{Until: f.Candidate.Published.Add(f.Settings.Wait)}
	case f.Reconciling:
		return Skip{Why: SkipReconciling}
	case f.Busy:
		return Skip{Why: SkipBusy}
	case len(f.Converting) > 0 && f.Candidate.HeldAt == nil:
		return Hold{Nodes: f.Converting}
	}
	return Start{Cause: lifecycle.CauseWindow}
}

const InstallTaskID tasks.TaskID = "update-install"

// InstallTask is Install update: one unit that asks Due and starts the
// run it allows. Missed windows wait for the next one.
func (u *Updates) InstallTask() tasks.Task {
	return tasks.Task{
		ID:               InstallTaskID,
		Name:             "Install update",
		About:            "Installs the newest version of SlipStream on every Node, once it has been published for the wait set in Settings > Updates.",
		Group:            tasks.ControllerGroup,
		Cadence:          tasks.InWindow{Days: InstallDays},
		Overdue:          tasks.Wait,
		FixedOverdue:     true,
		WhileReconciling: tasks.Runs,
		Noun:             setting.Noun{One: "install", Many: "installs"},
		Units: func(context.Context, storage.Reader[storage.Library]) ([]tasks.Unit, error) {
			return []tasks.Unit{{Key: "install", Label: "SlipStream", Place: tasks.OnController()}}, nil
		},
		Run: u.runInstall,
		Off: func(ctx context.Context, r storage.Reader[storage.Library]) (bool, error) {
			row, err := storedSettings(ctx, r)
			return u.cfg.Self.Development() || u.cfg.Install == install.Docker || settingsOf(row).Install == InstallTell, err
		},
	}
}

func (u *Updates) runInstall(ctx context.Context, _ tasks.Unit, p *tasks.Progress) error {
	if p.Trigger() != tasks.ByRunNow {
		if err := u.windowOpened(ctx); err != nil {
			return err
		}
	}
	f, err := u.dueFacts(ctx, p.Trigger())
	if err != nil {
		return err
	}
	switch d := Due(f).(type) {
	case Skip:
		return tasks.SkipOwned(d.Why.sentence(f.Candidate))
	case Wait:
		return tasks.SkipOwned("Skipped because " + f.Candidate.Version.String() + " was published less than " + setting.Words(f.Settings.Wait) + " ago.")
	case Hold:
		if err := u.write(ctx, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
			return db.New(tx).SetHeld(ctx, db.SetHeldParams{Version: f.Candidate.Version.String(), At: u.now()})
		}); err != nil {
			return err
		}
		return tasks.SkipOwned("Skipped because " + f.Candidate.Version.String() + " waits for a Conversion on " + string(d.Nodes[0]) + " to finish. It installs in the next Maintenance window.")
	case Start:
		err := u.start(ctx, Run{ID: newRunID(), From: u.cfg.Self.Version, To: f.Candidate.Version, Cause: d.Cause})
		if errors.Is(err, ErrRunning) || errors.Is(err, lifecycle.ErrBusy) {
			return tasks.SkipOwned(SkipBusy.sentence(f.Candidate))
		}
		return err
	}
	return nil
}

func (u *Updates) dueFacts(ctx context.Context, trigger tasks.Trigger) (DueFacts, error) {
	by := Automatic
	if trigger == tasks.ByRunNow {
		by = Admin
	}
	f := DueFacts{Self: u.cfg.Self, Install: u.cfg.Install, Trigger: trigger, Now: u.cfg.Clock()}
	_, busy, err := u.cfg.Dir.Read()
	if err != nil {
		return DueFacts{}, err
	}
	f.Busy = busy
	err = u.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[storage.Library]) error {
		row, err := storedSettings(ctx, r)
		if err != nil {
			return err
		}
		f.Settings = settingsOf(row)
		c, ok, err := u.candidateIn(ctx, r, by)
		if err != nil {
			return err
		}
		if ok {
			f.Candidate = &c
		}
		if f.Reconciling, err = u.cfg.Reconciling(ctx, r); err != nil {
			return err
		}
		f.Converting, err = u.cfg.Converting(ctx, r)
		return err
	})
	return f, err
}

func (w SkipReason) sentence(c *Candidate) string {
	switch w {
	case SkipDevelopment:
		return "Skipped because this is a development build. It doesn't update itself."
	case SkipDocker:
		return "Skipped because this Node runs in Docker. Pull the new image and recreate the container."
	case SkipNoCandidate:
		return "Skipped because SlipStream is up to date."
	case SkipOnlyTellMe:
		return "Skipped because Install updates is set to Only tell me."
	case SkipSkipped:
		return "Skipped because SlipStream won't install " + c.Version.String() + " automatically."
	case SkipReconciling:
		return "Skipped because " + c.Version.String() + " installs once Reconciling finishes."
	case SkipBusy:
		return "Skipped because SlipStream is already restoring a Backup, updating or changing the Controller."
	}
	return ""
}

// newRunID is a run's id, which the record, updates_runs and the
// rollback's restore share.
func newRunID() string { return strings.ToLower(storage.NewUUID().String()) }
