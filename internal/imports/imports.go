// Package imports owns the Import: a set of video files from one source
// brought into one Work. A library scan's root Imports hold what it finds
// and can't place, which wait in Pending imports for the Admin's actions.
// It also owns each root's last comparison, the Library Health category
// and the scan's settings.
package imports

import (
	"context"
	"embed"
	"log/slog"
	"math/rand/v2"
	"strings"
	"sync"
	"time"

	"github.com/jatassi/slipstream/internal/conversions"
	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/grabs"
	"github.com/jatassi/slipstream/internal/history/entry"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/jobs"
	"github.com/jatassi/slipstream/internal/library"
	"github.com/jatassi/slipstream/internal/live"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/roots"
	"github.com/jatassi/slipstream/internal/scanning"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/storing"
	"github.com/jatassi/slipstream/internal/targets"
	"github.com/jatassi/slipstream/internal/tasks"
	"github.com/jatassi/slipstream/internal/transfers"
	"github.com/jatassi/slipstream/internal/works"
)

type file = storage.Library

//go:embed schema/*.sql
var schemaFiles embed.FS

func Schema() storage.Schema[file] { return storage.NewSchema[file]("imports", schemaFiles) }

const TaskID tasks.TaskID = "library-scan"

type Changed struct {
	RootIDs []string `json:"rootIds" nullable:"false"`
}

func changedOf(ids ...roots.ID) Changed {
	out := Changed{RootIDs: make([]string, len(ids))}
	for i, id := range ids {
		out.RootIDs[i] = id.String()
	}
	return out
}

// ChangedEvent names the roots whose pending imports changed.
var ChangedEvent = live.AdminEvent[Changed]("imports.changed")

type Publisher[T any] interface {
	Publish(ctx context.Context, v T)
}

type Config struct {
	Library *storage.DB[file]
	Remote  storing.Remote
	Roots   *roots.Roots
	Files   *files.Files
	Works   *works.Works
	Targets *targets.Targets
	Facets  map[works.TypeID]scanning.Facet
	// Add is library.Add. The library is built after imports, which is its
	// Leaver.
	Add func(ctx context.Context, by identity.Admin, a library.Adding) (library.Added, error)
	// Start and Steps are the Scheduler's, which opens after imports.
	Start        func(ctx context.Context, st tasks.Start) (tasks.Started, error)
	Steps        func(task tasks.TaskID) (run tasks.RunID, steps map[tasks.UnitKey]tasks.Step, open bool)
	Hub          *live.Hub
	Changed      Publisher[Changed]
	FilesChanged Publisher[files.Changed]
	// Probes reads a file's media record where its bytes are. Transfers
	// sends a file to another Node's root, and is asked what live
	// Transfers still send to a volume.
	Probes    storing.Probes
	Transfers *transfers.Transfers
	// OtherCopies is the copies S48 (Moves) granted on a volume, none when
	// nil.
	OtherCopies OtherCopies
	// Grabs is told how each download's Import goes, through Follow, and
	// Conversions how each conversion Import ends.
	Grabs       *grabs.Grabs
	Conversions Conversions
	Timings     Timings
	Rand        *rand.Rand
	// BeforeStep sees each root's unit before each phase, and BeforeImport
	// each Import file's IO before it runs, in tests.
	BeforeStep   func(ctx context.Context, root roots.ID, phase Phase)
	BeforeImport func(ctx context.Context, at Step)
	// History records Imported, Upgraded and Works added by a Library
	// scan.
	History entry.Recorder
	// Subtitles hears each file that lands, in the landing Write,
	// NoSubtitles when nil.
	Subtitles Subtitles
	// Gate holds the pipeline while a restored Controller is Reconciling
	// and while this Node updates.
	Gate jobs.Gate
	// Reconciling is a restored Controller's scans, NotReconciling when
	// nil.
	Reconciling Reconciling
	// Intake is what an Intake asks of Library scans, NoIntake when nil.
	Intake Intake
	Log    *slog.Logger
}

// Intake is what an Intake asks of Library scans: none runs while it holds
// them, and a carried-only root's comparison adopts no Work.
type Intake interface {
	// Held is whether Library scans wait for first setup's Intake step.
	Held(ctx context.Context, r storage.Reader[file]) (bool, error)
	Carried(ctx context.Context, r storage.Reader[file], root roots.ID) (Carried, error)
	// Compared runs in the Write that records the end of root's
	// carried-only comparison.
	Compared(ctx context.Context, tx *storage.Tx[file], root roots.ID) error
	// Events are what may end the hold.
	Events() []live.Event
}

// Carried is a root's comparison as an Intake sees it. While Only, the
// comparison adopts no Work, and each of Folders, a folder under the root
// as on disk, joins the Work an Intake brought in from it.
type Carried struct {
	Only    bool
	Folders map[string]works.WorkID
}

// NoIntake is the Intake of a library nothing brings in.
type NoIntake struct{}

func (NoIntake) Held(context.Context, storage.Reader[file]) (bool, error) { return false, nil }

func (NoIntake) Carried(context.Context, storage.Reader[file], roots.ID) (Carried, error) {
	return Carried{}, nil
}

func (NoIntake) Compared(context.Context, *storage.Tx[file], roots.ID) error { return nil }

func (NoIntake) Events() []live.Event { return nil }

// Reconciling is what a restored Controller's Reconciling asks of the
// pipeline's scans: a root left for later in the re-home step isn't
// scanned, and the Write that finishes a root's scan ends Reconciling's
// wait on it.
type Reconciling interface {
	Later(ctx context.Context, r storage.Reader[file], root roots.ID) (bool, error)
	Scanned(ctx context.Context, tx *storage.Tx[file], root roots.ID) error
	// ScanEnded runs once the Write that called Scanned committed.
	ScanEnded()
}

// NotReconciling is the Reconciling of a library never restored.
type NotReconciling struct{}

func (NotReconciling) Later(context.Context, storage.Reader[file], roots.ID) (bool, error) {
	return false, nil
}

func (NotReconciling) Scanned(context.Context, *storage.Tx[file], roots.ID) error { return nil }

func (NotReconciling) ScanEnded() {}

// Subtitles is what subtitles hears of a landing: each file, then a made
// file with the file it was made from.
type Subtitles interface {
	Landed(ctx context.Context, tx *storage.Tx[file], f files.File) error
	Derived(ctx context.Context, tx *storage.Tx[file], source, made files.ID) error
}

// NoSubtitles is the Subtitles of a library nothing subtitles.
type NoSubtitles struct{}

func (NoSubtitles) Landed(context.Context, *storage.Tx[file], files.File) error { return nil }

func (NoSubtitles) Derived(context.Context, *storage.Tx[file], files.ID, files.ID) error { return nil }

// Conversions is what a conversion Import tells its Conversion: Follow
// in the Write that ends it, and Followed once that Write commits.
type Conversions interface {
	Follow(ctx context.Context, tx *storage.Tx[file], id conversions.ID, r conversions.Report) (conversions.Followed, error)
	Followed(ctx context.Context, fs ...conversions.Followed)
}

// Timings are the reconciler's, the grabs backoff: an import wait retries
// after RetryMin, doubling to RetryMax, and a pass runs at least every
// RetryMax.
type Timings struct {
	RetryMin, RetryMax time.Duration
}

type Imports struct {
	cfg    Config
	probes *slots
	wake   chan struct{}

	mu sync.Mutex
	// hooked is what each job's Transfers hooks changed, published once
	// their Write commits.
	hooked map[string]after

	runMu sync.Mutex
	// running is each job the reconciler runs now.
	running map[job]bool
}

// New builds the pipeline and registers its Transfers purpose.
func New(cfg Config) *Imports {
	if cfg.Subtitles == nil {
		cfg.Subtitles = NoSubtitles{}
	}
	if cfg.Reconciling == nil {
		cfg.Reconciling = NotReconciling{}
	}
	if cfg.Intake == nil {
		cfg.Intake = NoIntake{}
	}
	if cfg.OtherCopies == nil {
		cfg.OtherCopies = func(context.Context, storage.Reader[file], role.NodeID, string) (int64, error) { return 0, nil }
	}
	im := &Imports{cfg: cfg, probes: newSlots(), wake: make(chan struct{}, 1), hooked: map[string]after{}, running: map[job]bool{}}
	cfg.Transfers.Register(im.purpose())
	return im
}

// Touch has the reconciler pass soon.
func (im *Imports) Touch() {
	select {
	case im.wake <- struct{}{}:
	default:
	}
}

func unitKey(root roots.ID) tasks.UnitKey { return tasks.UnitKey("root:" + root.String()) }

// folderOf is a path's Work folder: its first folder, or the path itself
// when it lies loose at the root's top.
func folderOf(path string) (folder string, loose bool) {
	if folder, _, ok := strings.Cut(path, "/"); ok {
		return folder, false
	}
	return path, true
}

// inside is a path inside its Work folder, as a Placer reads it: a loose
// file's own name.
func inside(path string) string {
	if _, rest, ok := strings.Cut(path, "/"); ok {
		return rest
	}
	return path
}
