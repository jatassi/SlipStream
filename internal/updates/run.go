package updates

import (
	"context"
	"errors"
	"log/slog"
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
}

func (r Run) Record(lifecycle.UpdateStage, time.Time) *lifecycle.Update { return nil }

// RolledBack is a manual rollback's block: reason admin, By the Admin's
// name, the put-backs of the .old copies StageOld wrote.
func (r Run) RolledBack(Staged) lifecycle.RolledBack { return lifecycle.RolledBack{} }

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

type RollbackOffer struct{}

// Playing is the streams one Node would drop while it restarts.
type Playing struct{}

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
	Backups     *backups.Backups
	Roster      *nodes.Service
	// Tasks stores the cadences of the Update check and the automatic
	// install.
	Tasks   tasks.Cadences
	History entry.Recorder
	// Swap is the Node's swapForUpdate.
	Swap func(Swap) error
	// Restart is the Node's Restart, for a manual rollback's commit.
	Restart func() error
	// Previous returns once the process this one followed has exited, so
	// the program file it ran from may move (R13).
	Previous func(ctx context.Context) error
	Hub      *live.Hub
	Clock    func() time.Time
	Timings  Timings
	Log      *slog.Logger
}

type Updates struct{ cfg Config }

func New(cfg Config) *Updates { return &Updates{cfg: cfg} }

// Run is the loop, one run at a time.
func (u *Updates) Run(context.Context) error { return errNotBuilt }

// Cancel answers ErrTooLateToCancel once the swap was asked for.
func (u *Updates) Cancel(context.Context) error { return errNotBuilt }

var (
	ErrNoUpdate        = errors.New("SlipStream is up to date")
	ErrRunning         = errors.New("an update is already running")
	ErrTooLateToCancel = errors.New("the files are already replaced")
	ErrDocker          = errors.New("this Node runs in Docker")
	ErrTypedMismatch   = errors.New("the typed version differs")
)
