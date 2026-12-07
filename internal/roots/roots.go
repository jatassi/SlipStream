// Package roots owns the library roots: folders on a Node that hold a
// Content Type's Works, one of each type its default, and the root each
// Work lives in.
package roots

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"sync"
	"time"

	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/live"
	"github.com/jatassi/slipstream/internal/media"
	"github.com/jatassi/slipstream/internal/nodes"
	storagev1 "github.com/jatassi/slipstream/internal/pb/slipstream/storage/v1"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/roots/internal/db"
	"github.com/jatassi/slipstream/internal/rpc"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/storing"
	"github.com/jatassi/slipstream/internal/works"
)

type file = storage.Library

//go:embed schema/*.sql
var schemaFiles embed.FS

func Schema() storage.Schema[file] { return storage.NewSchema[file]("roots", schemaFiles) }

type ID = db.RootID

type Root struct {
	ID          ID
	ContentType works.TypeID
	Node        role.NodeID
	// Path is the Node's own string, as the Node cleaned it. The Controller
	// never joins, splits or compares it.
	Path string
	// Default is where its type's new Works go.
	Default bool
	// Place counts the root's homes; a re-home bumps it, so facts about an
	// earlier home can't confirm this one.
	Place int64
}

func rootOf(row db.RootsRoot) Root {
	return Root{ID: row.ID, ContentType: row.ContentType, Node: row.NodeID, Path: row.Path, Default: row.IsDefault, Place: row.Place}
}

// State is a root as the Controller sees it now: from the roster first,
// then from its Node's facts.
type State string

const (
	Ready        State = "ready"
	Missing      State = "missing"
	Unmounted    State = "unmounted"
	Foreign      State = "foreign"
	Unwritable   State = "unwritable"
	Unresponsive State = "unresponsive"
	// Checking: its Node holds it but hasn't reported it at its place yet.
	Checking State = "checking"
	// Offline: its Node is out of step.
	Offline State = "offline"
	// WrittenOff: the Admin wrote off its Node's Storage.
	WrittenOff State = "written_off"
)

type View struct {
	Root
	State State
	// VolumeID is the volume its Node last found it ready on, empty before
	// it did at its place.
	VolumeID string
	Works    int64
	Use      Use
	// Rehome is the re-home checking its files now, nil while none is.
	Rehome *Progress
}

type Progress struct{ Checked, Total int64 }

// Use is the files a root holds, doomed ones counted, and the bytes of the
// live ones.
type Use struct{ Files, Bytes int64 }

type NewRoot struct {
	ContentType works.TypeID
	Node        role.NodeID
	Path        string
	// MakeDefault makes it its type's default; a type's first root is
	// whatever it says.
	MakeDefault bool
}

// Changed names the roots whose row, Works or state changed.
type Changed struct {
	RootIDs []string `json:"rootIds" nullable:"false"`
}

func changedOf(ids []ID) Changed {
	out := Changed{RootIDs: make([]string, len(ids))}
	for i, id := range ids {
		out.RootIDs[i] = id.String()
	}
	return out
}

var ChangedEvent = live.AdminEvent[Changed]("roots.changed")

type Publisher interface {
	Publish(ctx context.Context, v Changed)
}

var (
	ErrNoType     = errors.New("no Content Type has that id")
	ErrNoRoot     = errors.New("the Work has no root")
	ErrNotFound   = errors.New("no root has that id")
	ErrNotStorage = errors.New("the Node doesn't have the Storage Role")
	ErrNoNode     = errors.New("no Node has that id")
	ErrNodeAway   = errors.New("the Node is offline")
	ErrWrongType  = errors.New("the root holds another Content Type's Works")
	ErrHasFiles   = errors.New("the Work has files, so changing its root is a Move")
	ErrIsDefault  = errors.New("the root is the default for its kind of media, and another root exists")
	ErrWorksTo    = errors.New("the root's Works need another root of their Content Type to go to")
)

// Reason is why a folder can't serve its purpose: one of storing's
// reasons, or NodeOffline.
type Reason string

const NodeOffline Reason = "node_offline"

// Refusal is why a folder can't serve its purpose, and the root it is
// inside, contains or carries the marker of.
type Refusal struct {
	Reason Reason
	Root   *ID
}

func refusalOf(r storing.Refusal) *Refusal {
	out := &Refusal{Reason: Reason(r.Reason.String())}
	if !r.Root.IsZero() {
		out.Root = &ID{UUID: r.Root}
	}
	return out
}

// UnusableError is a folder that can't be a root, and why.
type UnusableError struct{ Refusal Refusal }

func (e *UnusableError) Error() string {
	return "the folder can't be a root: " + string(e.Refusal.Reason)
}

// Verdict is a folder's fitness for a purpose, judged on its Node. Refusal
// is nil when it serves.
type Verdict struct {
	// Path is the folder as its Node cleaned it.
	Path    string
	Volume  *storing.Volume
	Refusal *Refusal
}

// Contents is what files knows about roots. files.RootContents implements
// it. A gone file, one a library scan found absent, counts for none of
// Use, HasFiles, Proof and Recorded.
type Contents interface {
	Use(ctx context.Context, r storage.Reader[file], ids []ID) (map[ID]Use, error)
	HasFiles(ctx context.Context, r storage.Reader[file], work works.WorkID) (bool, error)
	// Proof is up to three root-relative paths where root's files record
	// their bytes, none while it has no files.
	Proof(ctx context.Context, r storage.Reader[file], root ID) ([]string, error)
	// Recorded is each file of root by its path, with where its bytes are
	// and their size: its path, or while a move is pending its move's
	// place or the disk queue's next one.
	Recorded(ctx context.Context, r storage.Reader[file], root ID) ([]storing.Recorded, error)
	// Forget deletes root's files recorded at paths, so their cells read
	// missing and wanted. It does no IO.
	Forget(ctx context.Context, tx *storage.Tx[file], root ID, paths []storing.Rel) error
	// ForgetGone deletes root's gone files, in the Write that deletes root.
	ForgetGone(ctx context.Context, tx *storage.Tx[file], root ID) error
	// ForgetGoneOf deletes work's gone files, in the Write that changes its
	// root.
	ForgetGoneOf(ctx context.Context, tx *storage.Tx[file], work works.WorkID) error
}

// Inflight is what imports knows about roots. imports.RootImports
// implements it.
type Inflight interface {
	// Into counts the unfinished Imports of ws, or into root.
	Into(ctx context.Context, r storage.Reader[file], root ID, ws []works.WorkID) (int64, error)
	// Release unties root's finished Imports from it, so it can go and
	// they stay.
	Release(ctx context.Context, tx *storage.Tx[file], root ID) error
}

// Busy is how many open Moves, unfinished Imports and live Transfers use
// a root.
type Busy struct{ Moves, Imports, Transfers int }

func (b Busy) Zero() bool { return b == Busy{} }

// Rehomed is what follows a root to its new place: mediaservers
// unconfirms the root's Path mappings.
type Rehomed interface {
	Rehomed(ctx context.Context, tx *storage.Tx[file], root ID) error
}

type Roster interface {
	Holds(r role.Name, node role.NodeID) bool
	InStep(node role.NodeID) bool
}

type Storage interface {
	Touch(nodes ...role.NodeID)
	Facts(node role.NodeID) (*storagev1.Facts, bool)
}

type Config struct {
	Library *storage.DB[file]
	// Types is every Content Type this binary registers.
	Types   []works.TypeID
	Roster  Roster
	Storage Storage
	Remote  storing.Remote
	Folders storing.Folders
	// Videos is the Admin's video extensions, which each move and survey
	// sends, so the companion rule reads them: imports.Videos.
	Videos   func(ctx context.Context, r storage.Reader[file]) (media.Videos, error)
	Arrivals *Arrivals
	Contents Contents
	Inflight Inflight
	// Busy is what uses root, read in r: composed of the moves, imports
	// and transfers counts.
	Busy func(ctx context.Context, r storage.Reader[file], root ID) (Busy, error)
	// Reconciling is whether Reconciling runs, read in r. Every Move,
	// Import and Transfer waits while it does, so none keeps a root busy.
	Reconciling func(ctx context.Context, r storage.Reader[file]) (bool, error)
	// Rehomed is told, in the Write that moves a root, that it moved.
	Rehomed Rehomed
	Changed Publisher
	Volumes VolumesPublisher
	// Cadence tells the torrent clients, which sample their downloads
	// volume at Storage's cadence, that it changed.
	Cadence func()
	// Names is every Node's name, a removed one's too, and Describe each
	// Content Type's nouns: the words of Health's items.
	Names    func(ctx context.Context) (map[role.NodeID]nodes.Named, error)
	Describe func(works.TypeID) (works.Description, bool)
	Log      *slog.Logger
}

type Roots struct {
	cfg Config
	// mu orders the checks and writes that create roots, so two can't
	// claim one folder.
	mu sync.Mutex
	// last is what each root's Node last reported of it, and at which
	// place. Only Run reads and writes it.
	last map[ID]placed
	// watch is closed and replaced when a report moves.
	watch struct {
		sync.Mutex
		ch chan struct{}
	}
	// passed is the stamp of each Node's newest pass the recorder wrote;
	// ch is closed and replaced when one rises.
	passed struct {
		sync.Mutex
		at map[role.NodeID]time.Time
		ch chan struct{}
	}
	// rehoming is each running re-home's progress, under its own lock so a
	// list never waits for a re-home.
	rehoming struct {
		sync.Mutex
		of map[ID]Progress
	}
}

// Open homes, in one Write, every rootless Work whose type has a default
// root, as the first root of a type does, and publishes only when it
// wrote.
func Open(ctx context.Context, cfg Config) (*Roots, error) {
	var homed []ID
	err := cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[file]) error {
		var err error
		homed, err = homeRootless(ctx, tx)
		return err
	})
	if err != nil {
		return nil, err
	}
	if len(homed) > 0 {
		cfg.Changed.Publish(ctx, changedOf(homed))
	}
	r := &Roots{cfg: cfg, last: map[ID]placed{}}
	r.watch.ch = make(chan struct{})
	r.passed.at, r.passed.ch = map[role.NodeID]time.Time{}, make(chan struct{})
	r.rehoming.of = map[ID]Progress{}
	return r, nil
}

// Create makes a folder on n's Node a root of n's type once the Node, which
// must hold Storage, judges it usable apart from the Node's other roots. A
// type's first root is its default and homes the type's rootless Works in
// the same Write.
func (r *Roots) Create(ctx context.Context, _ identity.Admin, n NewRoot) (View, error) {
	if !slices.Contains(r.cfg.Types, n.ContentType) {
		return View{}, ErrNoType
	}
	if !r.cfg.Roster.Holds(role.Storage, n.Node) {
		return View{}, ErrNotStorage
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	v, err := r.check(ctx, n.Node, n.Path, nil)
	if err != nil {
		return View{}, err
	}
	if v.Refusal != nil {
		return View{}, &UnusableError{Refusal: *v.Refusal}
	}
	root := Root{ID: ID{UUID: storage.NewUUID()}, ContentType: n.ContentType, Node: n.Node, Path: v.Path}
	var view View
	err = r.cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[file]) error {
		if err := insert(ctx, tx, root, n.MakeDefault); err != nil {
			return err
		}
		made, err := Get(ctx, tx, root.ID)
		if err != nil {
			return err
		}
		views, err := r.views(ctx, tx, []Root{made})
		if err != nil {
			return err
		}
		view = views[0]
		return nil
	})
	if err != nil {
		return View{}, err
	}
	r.cfg.Changed.Publish(ctx, changedOf([]ID{root.ID}))
	r.cfg.Storage.Touch(root.Node)
	return view, nil
}

func insert(ctx context.Context, tx *storage.Tx[file], root Root, makeDefault bool) error {
	q := db.New(tx)
	others, err := q.CountRootsOf(ctx, root.ContentType)
	if err != nil {
		return err
	}
	isDefault := others == 0 || makeDefault
	if isDefault {
		if err := q.ClearDefaultRoot(ctx, root.ContentType); err != nil {
			return err
		}
	}
	err = q.InsertRoot(ctx, db.InsertRootParams{ID: root.ID, ContentType: root.ContentType, NodeID: root.Node, Path: root.Path, IsDefault: isDefault})
	if err != nil || others > 0 {
		return err
	}
	_, err = homeRootless(ctx, tx)
	return err
}

// Check judges path on node as a folder for purpose without saving
// anything. A root's folder needs node to hold Storage and stays apart from
// every other root but except, which a downloads or client folder ignores.
func (r *Roots) Check(ctx context.Context, _ identity.Admin, node role.NodeID, path string, purpose storing.Purpose, except *ID) (Verdict, error) {
	switch purpose {
	case storing.PurposeRoot:
		if !r.cfg.Roster.Holds(role.Storage, node) {
			return Verdict{}, ErrNotStorage
		}
		return r.check(ctx, node, path, except)
	case storing.PurposeDownloads, storing.PurposeClientFolder, storing.PurposeImport, storing.PurposeBackups, storing.PurposeConverting, storing.PurposeDatabase:
		v, _, err := r.judged(ctx, node, path, purpose, nil)
		return v, err
	}
	panic(fmt.Sprintf("roots: purpose %s has no check", purpose))
}

// check asks node to judge path apart from node's roots but except. A
// folder whose marker names another root is inside that root, whichever
// Node holds it; an offline Node's verdict is NodeOffline.
func (r *Roots) check(ctx context.Context, node role.NodeID, path string, except *ID) (Verdict, error) {
	var others []storing.Other
	known := map[storage.UUID]bool{}
	err := r.cfg.Library.Read(ctx, func(ctx context.Context, rd storage.Reader[file]) error {
		all, err := All(ctx, rd)
		if err != nil {
			return err
		}
		for _, root := range all {
			if except != nil && root.ID == *except {
				continue
			}
			known[root.ID.UUID] = true
			if root.Node == node {
				others = append(others, storing.Other{ID: root.ID.UUID, Path: root.Path})
			}
		}
		return nil
	})
	if err != nil {
		return Verdict{}, err
	}
	v, marker, err := r.judged(ctx, node, path, storing.PurposeRoot, others)
	if err == nil && v.Refusal == nil && known[marker] {
		v.Refusal = refusalOf(storing.Refusal{Reason: storing.ReasonInsideRoot, Root: marker})
	}
	return v, err
}

// judged is node's verdict on path for purpose, and the root id its marker
// names; an offline Node's verdict is NodeOffline.
func (r *Roots) judged(ctx context.Context, node role.NodeID, path string, purpose storing.Purpose, others []storing.Other) (Verdict, storage.UUID, error) {
	c, err := r.cfg.Folders.Check(ctx, node, path, purpose, others)
	switch err := reached(err); {
	case errors.Is(err, ErrNodeAway):
		return Verdict{Path: path, Refusal: &Refusal{Reason: NodeOffline}}, storage.UUID{}, nil
	case err != nil:
		return Verdict{}, storage.UUID{}, err
	}
	v := Verdict{Path: c.Path, Volume: c.Volume}
	if c.Refusal != nil {
		v.Refusal = refusalOf(*c.Refusal)
	}
	return v, c.Marker, nil
}

// reached is a Node call's error as roots reads it: a Node the roster
// doesn't know is ErrNoNode, one that doesn't hold Storage ErrNotStorage,
// and one the call never reached, or lost on the way, ErrNodeAway.
func reached(err error) error {
	if why, ok := rpc.NotSent(err); ok {
		switch {
		case why == rpc.NotHolder && rpc.Unheld(err) == "":
			return fmt.Errorf("%w: %w", ErrNoNode, err)
		case why == rpc.NotHolder:
			return fmt.Errorf("%w: %w", ErrNotStorage, err)
		}
		return fmt.Errorf("%w: %w", ErrNodeAway, err)
	}
	if err != nil && rpc.Lost(err) {
		return fmt.Errorf("%w: %w", ErrNodeAway, err)
	}
	return err
}

// MakeDefault makes root id its Content Type's default.
func (r *Roots) MakeDefault(ctx context.Context, _ identity.Admin, id ID) error {
	var changed []ID
	err := r.cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[file]) error {
		var err error
		changed, err = MakeDefaultIn(ctx, tx, id)
		return err
	})
	if err != nil {
		return err
	}
	r.Publish(ctx, changed)
	return nil
}

// MakeDefaultIn makes root id its Content Type's default in tx, writing
// only when it isn't already. changed is the roots whose default mark
// moved, none when it was the default. Its caller publishes them after
// commit.
func MakeDefaultIn(ctx context.Context, tx *storage.Tx[file], id ID) (changed []ID, err error) {
	root, err := Get(ctx, tx, id)
	if err != nil || root.Default {
		return nil, err
	}
	q := db.New(tx)
	changed = []ID{id}
	was, err := found(q.GetDefaultRoot(ctx, root.ContentType))
	switch {
	case err == nil:
		changed = append(changed, was.ID)
	case !errors.Is(err, ErrNotFound):
		return nil, err
	}
	if err := q.ClearDefaultRoot(ctx, root.ContentType); err != nil {
		return nil, err
	}
	return changed, q.SetDefaultRoot(ctx, id)
}

// Publish sends roots.changed naming ids, for a change committed in
// another owner's Write. It sends nothing for none.
func (r *Roots) Publish(ctx context.Context, ids []ID) {
	if len(ids) > 0 {
		r.cfg.Changed.Publish(ctx, changedOf(ids))
	}
}

// List lists every root by Content Type, oldest first in each.
func (r *Roots) List(ctx context.Context, _ identity.Admin) ([]View, error) {
	var out []View
	err := r.cfg.Library.Read(ctx, func(ctx context.Context, rd storage.Reader[file]) error {
		all, err := All(ctx, rd)
		if err != nil {
			return err
		}
		out, err = r.views(ctx, rd, all)
		return err
	})
	return out, err
}

func (r *Roots) views(ctx context.Context, rd storage.Reader[file], roots []Root) ([]View, error) {
	q := db.New(rd)
	counts, err := q.CountWorksByRoot(ctx)
	if err != nil {
		return nil, err
	}
	lost, err := LostIn(ctx, rd)
	if err != nil {
		return nil, err
	}
	seenRows, err := q.ListSeen(ctx)
	if err != nil {
		return nil, err
	}
	seen := make(map[ID]db.RootsSeen, len(seenRows))
	for _, row := range seenRows {
		seen[row.RootID] = row
	}
	homed := make(map[ID]int64, len(counts))
	for _, c := range counts {
		homed[c.RootID] = c.Works
	}
	ids := make([]ID, len(roots))
	for i, root := range roots {
		ids[i] = root.ID
	}
	use, err := r.cfg.Contents.Use(ctx, rd, ids)
	if err != nil {
		return nil, err
	}
	states, err := r.judge(roots, lost)
	if err != nil {
		return nil, err
	}
	out := make([]View, len(roots))
	for i, root := range roots {
		v := View{Root: root, State: states[i].state, Works: homed[root.ID], Use: use[root.ID]}
		if s, ok := seen[root.ID]; ok && s.Place == root.Place {
			v.VolumeID = string(s.VolumeID)
		}
		v.Rehome = r.progressOf(root.ID)
		out[i] = v
	}
	return out, nil
}

// All lists every root in r by Content Type, oldest first in each.
func All(ctx context.Context, r storage.Reader[file]) ([]Root, error) {
	rows, err := db.New(r).ListRoots(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]Root, len(rows))
	for i, row := range rows {
		out[i] = rootOf(row)
	}
	return out, nil
}

// Get reads root id in r, ErrNotFound when no root has it.
func Get(ctx context.Context, r storage.Reader[file], id ID) (Root, error) {
	return found(db.New(r).GetRoot(ctx, id))
}

// OfWork reads the root work lives in, ErrNoRoot while it is rootless.
func OfWork(ctx context.Context, r storage.Reader[file], work works.WorkID) (Root, error) {
	row, err := db.New(r).GetRootOfWork(ctx, work)
	if errors.Is(err, storage.ErrNoRows) {
		return Root{}, ErrNoRoot
	}
	if err != nil {
		return Root{}, err
	}
	return rootOf(row), nil
}

func found(row db.RootsRoot, err error) (Root, error) {
	if errors.Is(err, storage.ErrNoRows) {
		return Root{}, ErrNotFound
	}
	if err != nil {
		return Root{}, err
	}
	return rootOf(row), nil
}
