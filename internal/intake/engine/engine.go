// Package engine brings another media manager's data into SlipStream:
// one stored run that takes a snapshot of its database, reads it into a
// neutral Snapshot, plans one row per source row, takes the Admin's
// mappings and brings in what they keep.
//
// The snapshot file is the only copy of the source's data. A run's rows
// keep only each row's outcome, its reason, what it became and where its
// folder is; Plan derives them again from the snapshot and the mappings.
package engine

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"sync"
	"time"

	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/intake"
	"github.com/jatassi/slipstream/internal/intake/engine/internal/db"
	"github.com/jatassi/slipstream/internal/jobs"
	"github.com/jatassi/slipstream/internal/live"
	"github.com/jatassi/slipstream/internal/nodes"
	"github.com/jatassi/slipstream/internal/pb/slipstream/intake/v1/intakev1connect"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/setting"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/storing"
	"github.com/jatassi/slipstream/internal/works"
)

type file = storage.Library

//go:embed schema/*.sql
var schemaFiles embed.FS

func Schema() storage.Schema[file] { return storage.NewSchema[file]("intake", schemaFiles) }

// Source is what a run reads.
type Source string

const SourceV1 Source = "slipstream-v1"

type RunID struct{ storage.UUID }

type State string

const (
	Reading    State = "reading"
	Refused    State = "refused"
	Fetching   State = "fetching"
	Ready      State = "ready"
	BringingIn State = "bringing-in"
	BroughtIn  State = "brought-in"
)

// moves are the only legal changes of a run's state. A run before
// BringingIn may instead be discarded, which deletes it.
var moves = map[State][]State{
	Reading:    {Refused, Fetching},
	Fetching:   {Ready},
	Ready:      {BringingIn},
	BringingIn: {BroughtIn},
}

func (s State) discardable() bool { return s != BringingIn && s != BroughtIn }

// Refusal is why a file isn't read.
type Refusal string

const (
	NotV1         Refusal = "not_v1"
	V1TooOld      Refusal = "v1_too_old"
	V1TooNew      Refusal = "v1_too_new"
	V1Developer   Refusal = "v1_developer"
	WALWithoutSHM Refusal = "wal_without_shm"
	Unreadable    Refusal = "unreadable"
)

type Run struct {
	ID     RunID
	Source Source
	Node   role.NodeID
	// Path is the file's path in the Node's own style, never compared on
	// the Controller.
	Path       string
	SnapshotAt storage.Time
	State      State
	Refusal    Refusal
	Mappings   Mappings
	// CreatedBy is the Admin who chose the file, zero for the API key.
	CreatedBy identity.AccountID
	StartedAt storage.Time
	EndedAt   storage.Time
}

var (
	ErrNoRun           = errors.New("no Intake run has that id")
	ErrNotFirstSetup   = errors.New("first setup is finished")
	ErrLibraryNotEmpty = errors.New("the library already has a Work")
	ErrRunStarted      = errors.New("the run is bringing in or brought in")
	ErrNotReady        = errors.New("the run's preview isn't ready")
	ErrNodeAway        = errors.New("the Node isn't Ready")
)

// Changed is intake.changed: a run's state, none once discarded or
// replaced, and while records are read how many are done.
type Changed struct {
	Run      storage.UUID `json:"run"`
	State    State        `json:"state,omitempty"`
	Progress *Progress    `json:"progress,omitempty"`
}

type Progress struct {
	Done  int `json:"done"`
	Total int `json:"total"`
}

var ChangedEvent = live.AdminEvent[Changed]("intake.changed")

type Publisher interface {
	Publish(ctx context.Context, v Changed)
}

// Catalog fetches the records a preview reads, and names each type's
// Works.
type Catalog interface {
	Prepare(ctx context.Context, t works.TypeID, key works.Key, purpose works.Purpose) (works.Prepared, error)
	// Record reads the record even when the library holds the Work.
	Record(ctx context.Context, t works.TypeID, key works.Key, purpose works.Purpose) (works.Prepared, error)
	Describe(t works.TypeID) (works.Description, bool)
	AddedMany(ctx context.Context, ps []works.Prepared)
	SetAddDefaultsIn(ctx context.Context, tx *storage.Tx[file], t works.TypeID, p setting.Patch) error
}

// Roster is the Nodes a file may be found on.
type Roster interface {
	List(ctx context.Context) ([]nodes.Node, error)
	InStep(node role.NodeID) bool
}

type Config struct {
	Library *storage.DB[file]
	// Dir is the Controller's own folder for snapshots, which only the
	// Intake writes.
	Dir string
	// Parts is each Content Type's part of SlipStream v1.
	Parts   map[works.TypeID]intake.V1Part
	Catalog Catalog
	Nodes   func(role.NodeID) intakev1connect.IntakeServiceHandler
	Folders storing.Folders
	Remote  storing.Remote
	Roster  Roster
	Owners  Owners
	// Gate is read in the Write that starts bringing in.
	Gate    jobs.Gate
	Changed Publisher
	// Parallel is how many records are read at once.
	Parallel int
	// Retry is how long a run waits for a Node or provider that didn't
	// answer.
	Retry time.Duration
	Log   *slog.Logger
	// BeforeBatch, when set, sees each batch of kind before its Write. An
	// error stops the run there, as a crash would.
	BeforeBatch func(ctx context.Context, kind string) error
}

type Intake struct {
	cfg  Config
	wake chan struct{}

	mu       sync.Mutex
	progress map[RunID]Progress
	// waiting is the Content Type of each fetching run whose source
	// didn't answer its last read.
	waiting map[RunID]works.TypeID
}

func New(cfg Config) *Intake {
	return &Intake{cfg: cfg, wake: make(chan struct{}, 1), progress: map[RunID]Progress{}, waiting: map[RunID]works.TypeID{}}
}

// Describe is t's Description, false for a type the binary doesn't
// register.
func (in *Intake) Describe(t works.TypeID) (works.Description, bool) {
	return in.cfg.Catalog.Describe(t)
}

func (in *Intake) poke() {
	select {
	case in.wake <- struct{}{}:
	default:
	}
}

func (in *Intake) publish(ctx context.Context, r Run) {
	c := Changed{Run: r.ID.UUID, State: r.State}
	if p, ok := in.progressOf(r.ID); ok {
		c.Progress = &p
	}
	in.cfg.Changed.Publish(ctx, c)
}

func (in *Intake) progressOf(id RunID) (Progress, bool) {
	in.mu.Lock()
	defer in.mu.Unlock()
	p, ok := in.progress[id]
	return p, ok
}

func (in *Intake) setProgress(id RunID, p *Progress) {
	in.mu.Lock()
	defer in.mu.Unlock()
	if p == nil {
		delete(in.progress, id)
		return
	}
	in.progress[id] = *p
}

func runOf(row db.IntakeRun) (Run, error) {
	r := Run{
		ID: RunID{row.ID}, Source: Source(row.Source), Node: row.NodeID, Path: row.Path,
		SnapshotAt: row.SnapshotAt, State: State(row.State), StartedAt: row.StartedAt, EndedAt: row.EndedAt,
	}
	if row.CreatedBy != nil {
		r.CreatedBy = *row.CreatedBy
	}
	if row.Reason != nil {
		r.Refusal = Refusal(*row.Reason)
	}
	if err := json.Unmarshal([]byte(row.Mappings), &r.Mappings); err != nil {
		return Run{}, fmt.Errorf("read run %s's mappings: %w", row.ID, err)
	}
	return r, nil
}

// OpenIn is the run before brought-in, false for none.
func OpenIn(ctx context.Context, r storage.Reader[file]) (Run, bool, error) {
	row, err := db.New(r).GetOpenRun(ctx)
	if errors.Is(err, storage.ErrNoRows) {
		return Run{}, false, nil
	}
	if err != nil {
		return Run{}, false, err
	}
	run, err := runOf(row)
	return run, err == nil, err
}

func getIn(ctx context.Context, r storage.Reader[file], id RunID) (Run, error) {
	row, err := db.New(r).GetRun(ctx, id.UUID)
	if errors.Is(err, storage.ErrNoRows) {
		return Run{}, ErrNoRun
	}
	if err != nil {
		return Run{}, err
	}
	return runOf(row)
}

// move changes run's state from what it read, by moves alone, and is
// errMoved when the run moved meanwhile.
func move(ctx context.Context, tx *storage.Tx[file], run Run, to State, refusal Refusal) error {
	if !slices.Contains(moves[run.State], to) {
		return fmt.Errorf("intake: no move from %s to %s", run.State, to)
	}
	var reason *string
	if to == Refused {
		s := string(refusal)
		reason = &s
	}
	n, err := db.New(tx).MoveRun(ctx, db.MoveRunParams{State: string(to), Reason: reason, ID: run.ID.UUID, FromState: string(run.State)})
	if err != nil {
		return err
	}
	if n == 0 {
		return errMoved
	}
	return nil
}

// errMoved is a run that changed state or was discarded since it was read.
var errMoved = errors.New("intake: the run moved since it was read")
