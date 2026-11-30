package updates

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/jatassi/slipstream/internal/backups"
	"github.com/jatassi/slipstream/internal/history/entry"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/install"
	"github.com/jatassi/slipstream/internal/jobs"
	"github.com/jatassi/slipstream/internal/lifecycle"
	"github.com/jatassi/slipstream/internal/live"
	"github.com/jatassi/slipstream/internal/nodes"
	"github.com/jatassi/slipstream/internal/semver"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/storing"
	"github.com/jatassi/slipstream/internal/tasks"
)

// Run is one update or manual rollback on this Node, in memory until the
// record takes over at Quiesce.
type Run struct {
	ID    string
	From  semver.Version
	To    semver.Version
	Cause lifecycle.UpdateCause
	// By is zero for the window.
	By identity.Account
	// Old is a rollback's version, its cached files and the Backup.
	Old *RollbackOffer
	// Started is when the run began its record, zero before Quiesce.
	Started time.Time
}

// Record is the run's update record at stage s, begun at now.
func (r Run) Record(s lifecycle.UpdateStage, now time.Time) *lifecycle.Update {
	return &lifecycle.Update{
		ID: r.ID, From: r.From.String(), To: r.To.String(), Cause: r.Cause, Stage: s,
		At: map[lifecycle.UpdateStage]time.Time{s: now},
	}
}

// RolledBack is a manual rollback's block: reason admin, By the Admin's
// name, the put-backs of the .old copies StageOld wrote. Its cause and
// start are the run's record's, which the restored binary records the
// run with.
func (r Run) RolledBack(old Staged) lifecycle.RolledBack {
	return lifecycle.RolledBack{
		RunID: r.ID, From: r.From.String(), To: r.To.String(), Cause: r.Cause, StartedAt: r.Started,
		Reason: lifecycle.ByAdmin, By: r.By.Profile().DisplayName, Moves: old.Moves,
	}
}

// Swap is what the Node's stop runs and how its successor starts.
type Swap struct {
	Record *lifecycle.Update
	Moves  []lifecycle.Move
	// Want is the stamp a bundle at .old must carry to be exchanged in.
	Want    semver.Version
	Restart Successor
}

type Successor struct {
	// Path is layout.Executable, $APPIMAGE, or the trampoline in the new
	// bundle.
	Path string
	How  Restarter
}

type Restarter uint8

const (
	Exec Restarter = iota
	Supervised
)

// Playing is the streams one Node would drop while it restarts.
type Playing struct {
	Node    NodeName
	Playing int
}

// Config is the Controller's Updates service, built in startController
// after History and before the catalog seals.
type Config struct {
	Library     *storage.DB[storage.Library]
	Dir         lifecycle.Dir
	State       StateFile
	Cache       Cache
	Feed        Feed
	Trust       Trust
	Self        Self
	Install     install.Kind
	Layout      install.Layout
	Gate        *jobs.UpdateHold
	Jobs        jobs.Owners
	Streams     func(ctx context.Context) ([]Playing, error)
	Reconciling func(ctx context.Context, r storage.Reader[storage.Library]) (bool, error)
	Converting  func(ctx context.Context, r storage.Reader[storage.Library]) ([]NodeName, error)
	Estimate    func(ctx context.Context) (int64, error)
	// Volume is the volume that holds a path, which preflight counts the
	// program folder's and the Backups folder's free space on.
	Volume        func(ctx context.Context, path string) (storing.Volume, error)
	BackupsFolder string
	DataDir       string
	Mode          Mode
	Supervisor    Supervisor
	Backups       *backups.Backups
	Roster        *nodes.Service
	// Tasks stores the cadences of the Update check and the automatic
	// install, and starts Check now's run.
	Tasks   Scheduled
	History entry.Recorder
	// Swap is the Node's swapForUpdate.
	Swap func(Swap) error
	// Restart is the Node's Restart, for a manual rollback's commit.
	Restart func() error
	// Stager stages a manual rollback's Backup over the live library.
	Stager func() (*backups.Stager, error)
	// Previous returns once the process this one followed has exited, so
	// the program file it ran from may move (R13).
	Previous func(ctx context.Context) error
	Hub      *live.Hub
	Clock    func() time.Time
	Timings  Timings
	Log      *slog.Logger
}

// Scheduled is the Scheduled tasks as Updates reads and starts them.
type Scheduled interface {
	tasks.Cadences
	Start(ctx context.Context, st tasks.Start) (tasks.Started, error)
}

type Updates struct {
	cfg  Config
	runs chan *active
	// mu guards run, each active's swapping and steps, and holds a pass
	// until its cacheOld returns.
	mu  sync.Mutex
	run *active
	// serving is the UpdateService Workers call.
	serving *service
}

// active is the run the loop owns, from start until it ends or asks the
// Node to swap.
type active struct {
	Run
	record   *lifecycle.Update
	staged   Staged
	cancel   chan struct{}
	cancels  sync.Once
	done     chan struct{}
	swapping bool
	steps    []Stepped
	jobs     []jobs.Job
}

// RunStep is how far a run has gone before its record's stages take over.
type RunStep uint8

const (
	StepPreflight RunStep = iota + 1
	StepDownload
	StepFinishingJobs
	StepRestart
	StepStartupCheck
	StepPassed
)

type Stepped struct {
	Step RunStep
	At   time.Time
}

func New(cfg Config) *Updates {
	u := &Updates{cfg: cfg, runs: make(chan *active, 1)}
	u.serving = newService(u)
	return u
}

// start refuses a Docker install, a run in memory and a lifecycle record,
// then hands r to the loop.
func (u *Updates) start(ctx context.Context, r Run) error {
	if u.cfg.Install == install.Docker {
		return ErrDocker
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.run != nil || u.serving.converging(u.cfg.Roster.Board(), u.cfg.Self.Version) {
		return ErrRunning
	}
	_, open, err := u.cfg.Dir.Read()
	if err != nil {
		return err
	}
	if open {
		return lifecycle.ErrBusy
	}
	a := &active{Run: r, cancel: make(chan struct{}), done: make(chan struct{})}
	u.run = a
	u.runs <- a
	ChangedEvent.Bind(u.cfg.Hub).Publish(ctx, Changed{})
	return nil
}

// Run is the loop, one run at a time. A run that asked for its swap
// keeps the loop until the Node stops.
func (u *Updates) Run(ctx context.Context) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case a := <-u.runs:
			u.execute(ctx, a)
		}
	}
}

func (u *Updates) execute(ctx context.Context, a *active) {
	defer close(a.done)
	err := u.carry(ctx, a)
	u.mu.Lock()
	swapping := a.swapping
	if !swapping {
		u.run = nil
	}
	u.mu.Unlock()
	switch {
	case swapping:
	case err == nil, errors.Is(err, errCanceled), errors.Is(err, errShort), errors.Is(err, errPulled):
		ChangedEvent.Bind(u.cfg.Hub).Publish(ctx, Changed{})
	case ctx.Err() == nil:
		u.cfg.Log.Error("the update to "+a.To.String()+" stopped", "err", err.Error())
		ChangedEvent.Bind(u.cfg.Hub).Publish(ctx, Changed{})
	}
	if err != nil && !swapping {
		u.cleanStaging(a)
	}
}

var (
	errCanceled = errors.New("the update was canceled")
	errShort    = errors.New("not enough space to update")
	errPulled   = errors.New("the version was pulled from GitHub")
)

// carry is a manual rollback's steps, or an update's: preflight and staging hold no lock and write
// no record, a version GitHub pulled ends the run before and after them,
// Quiesce begins the record, and the swap stops the Node.
func (u *Updates) carry(ctx context.Context, a *active) error {
	if a.Cause == lifecycle.CauseRollback {
		return u.rollBack(ctx, a)
	}
	u.step(a, StepPreflight)
	if err := u.unpulled(ctx, a); err != nil {
		return err
	}
	if err := u.prepare(ctx, a); err != nil {
		return err
	}
	if a.canceled() {
		return errCanceled
	}
	if err := u.quiesce(ctx, a); err != nil {
		if a.record != nil && ctx.Err() == nil {
			return errors.Join(err, u.endQuiesced(ctx, a))
		}
		return err
	}
	if err := u.swap(a); err != nil {
		return errors.Join(err, u.endQuiesced(ctx, a))
	}
	return nil
}

// swap asks the Node to stop and replace its files. From here Cancel
// answers ErrTooLateToCancel.
func (u *Updates) swap(a *active) error {
	u.mu.Lock()
	if a.canceled() {
		u.mu.Unlock()
		return errCanceled
	}
	a.swapping = true
	a.steps = append(a.steps, Stepped{Step: StepRestart, At: u.cfg.Clock()})
	u.mu.Unlock()
	return u.cfg.Swap(Swap{
		Record: a.record, Moves: a.staged.Moves, Want: a.To,
		Restart: kinds[u.cfg.Install].Restart(u.cfg.Layout, u.cfg.Mode, u.cfg.Supervisor),
	})
}

// Cancel ends the run before its swap and waits until the gate lifts. It
// answers ErrNotUpdating with no run, and ErrTooLateToCancel once the swap
// was asked for.
func (u *Updates) Cancel(ctx context.Context) error {
	u.mu.Lock()
	a := u.run
	switch {
	case a == nil:
		u.mu.Unlock()
		return ErrNotUpdating
	case a.swapping:
		u.mu.Unlock()
		return ErrTooLateToCancel
	}
	a.cancels.Do(func() { close(a.cancel) })
	u.mu.Unlock()
	select {
	case <-a.done:
		return nil
	case <-ctx.Done():
		return fmt.Errorf("wait for the update to cancel: %w", ctx.Err())
	}
}

func (a *active) canceled() bool {
	select {
	case <-a.cancel:
		return true
	default:
		return false
	}
}

func (u *Updates) step(a *active, s RunStep) {
	u.mu.Lock()
	a.steps = append(a.steps, Stepped{Step: s, At: u.cfg.Clock()})
	u.mu.Unlock()
	ChangedEvent.Bind(u.cfg.Hub).Publish(context.Background(), Changed{})
}

var (
	ErrNoUpdate        = errors.New("SlipStream is up to date")
	ErrRunning         = errors.New("an update is already running")
	ErrNotUpdating     = errors.New("no update is running")
	ErrTooLateToCancel = errors.New("the files are already replaced")
	ErrDocker          = errors.New("this Node runs in Docker")
	ErrTypedMismatch   = errors.New("the typed version differs")
	ErrDevelopment     = errors.New("this is a development build")
)
