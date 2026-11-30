package transfers

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"path"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/jatassi/slipstream/internal/bencode"
	"github.com/jatassi/slipstream/internal/jobs"
	"github.com/jatassi/slipstream/internal/live"
	"github.com/jatassi/slipstream/internal/nodes"
	tv1 "github.com/jatassi/slipstream/internal/pb/slipstream/transfer/v1"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/roots"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/storing"
	"github.com/jatassi/slipstream/internal/transfers/internal/ledger"
	"github.com/jatassi/slipstream/internal/transfers/source"
)

// Def is the Node-wide channel every claimed Node sends and receives
// Transfers on.
var Def = role.WideDef[*tv1.Intent, *tv1.Facts, *tv1.Result]{Name: role.Transfers}

// PurposeKind is a registered purpose: the kind of job that asks for
// Transfers.
type PurposeKind string

const (
	Import PurposeKind = "import"
	// Backup copies a Backup to a Backup destination, or pulls one back
	// into the Controller's Backups folder.
	Backup PurposeKind = "backup"
	// Move copies a Work's files to another library root, or a torrent's
	// payload to another Download Client's folder.
	Move PurposeKind = "move"
	// Conversion copies a Conversion's source into a Node's scratch
	// folder, and its made file back to its root.
	Conversion PurposeKind = "conversion"
)

// Destination is where a Transfer's files go. A root's Node is never
// stored: judge reads it from the root each time, so a re-home moves it.
// The two Backup kinds and DownloadFolder are never re-homed, so their
// record stores their Node.
type Destination interface{ kind() string }

// Root is a library root destination. Its receiver stages file position
// at StagedRel(id, position) in the root.
type Root struct{ ID roots.ID }

// BackupDestination is a Backup destination: Folder on Node, as the Admin
// typed it. Its receiver stages in the folder and renames the Backup into
// place under its name once it verifies.
type BackupDestination struct {
	ID     [16]byte
	Node   role.NodeID
	Folder string
}

// BackupsFolder is the Controller's Backups folder, which a restore pulls
// a copy back into, as a BackupDestination receives it.
type BackupsFolder struct {
	Node   role.NodeID
	Folder string
}

// DownloadFolder is a torrent payload's folder in a Download Client on
// Node: the built-in client's when Client is nil, else the external
// client's, resolved on Node. ContentType is "" for an adopted torrent.
// Its receiver stages in the client's folder.
type DownloadFolder struct {
	Node        role.NodeID
	Client      *[16]byte
	ContentType string
	InfoHash    bencode.InfoHash
}

// Scratch is a file named Name, '/' separated, under Node's scratch
// folder, where a Conversion reads its source. Its receiver stages in the
// folder's .transfers/ and renames the file into place once it verifies.
// It has no space step: placement's room check is its admission.
type Scratch struct {
	Node role.NodeID
	Name string
}

func (Root) kind() string              { return rootKind }
func (BackupDestination) kind() string { return backupKind }
func (BackupsFolder) kind() string     { return backupsFolderKind }
func (DownloadFolder) kind() string    { return downloadFolderKind }
func (Scratch) kind() string           { return scratchKind }

const (
	rootKind           = "root"
	backupKind         = "backup"
	backupsFolderKind  = "backups_folder"
	downloadFolderKind = "download_folder"
	scratchKind        = "scratch"
)

// backupPlace is the place of a Backup kind and of a download folder,
// which never moves.
const backupPlace = 1

// Priority is a Transfer's place in its pair's line.
type Priority string

const (
	Normal Priority = "normal"
	// Low starts on its pair only while no Normal Transfer waits there,
	// and runs as Normal once it has waited LowWait.
	Low Priority = "low"
)

// FileRequest is one file a purpose asks to copy.
type FileRequest struct {
	// Group is the purpose's key for the files Verified fires for
	// together, empty for one group.
	Group string
	// Name is the file's name in words, such as "Heat (1995).mkv".
	Name   string
	Source source.Ref
	Size   int64
}

// Request is what a purpose asks to copy. Its files go in the order
// given.
type Request struct {
	Purpose     PurposeKind
	Job         string
	Source      role.NodeID
	Destination Destination
	// Priority is Normal when empty.
	Priority Priority
	Files    []FileRequest
}

type Transfer struct {
	ID          ID
	Purpose     PurposeKind
	Job         string
	Source      role.NodeID
	Destination Destination
	Priority    Priority
	Created     time.Time
	Files       []File
	Failure     *Failure
}

type File struct {
	Position int
	Group    string
	Name     string
	Source   source.Ref
	Size     int64
	// Verified is at the destination's current place.
	Verified bool
	Placed   bool
}

// Code is a stored failure's kind.
type Code string

const (
	SourceGone       Code = "source_gone"
	SourceFailed     Code = "source_failed"
	Damaged          Code = "damaged"
	SourceWrittenOff Code = "source_written_off"
	Rerouted         Code = "rerouted"
	// FolderFailed is a Backup kind's receiver that couldn't write the
	// Backup into its folder, out of space or refused: a copy fails rather
	// than waiting for room. A scratch destination's receiver fails with it
	// when it can't rename the file into place.
	FolderFailed Code = "folder_failed"
)

// readBack is a damaged failure's detail when only the receiver's read of
// its own staged file failed the check.
const readBack = "read_back"

// Failure is a Transfer's stored failure.
type Failure struct {
	Code Code
	// Position is the file it names, -1 for none.
	Position int
	// Detail is the engine's text, or "read_back".
	Detail string
	// Sentence is its words, with the names it reads in the Write that
	// set it.
	Sentence string
}

// Purpose is a registered kind and its hooks. The hooks run inside a
// library Write, write only their own purpose's rows, may Want their own
// Transfer, do no IO, and treat a state they don't expect as nothing to
// do.
type Purpose struct {
	Kind PurposeKind
	// Verified fires once per group, in the Write that verified its last
	// file, so groups fire in the order they complete.
	Verified func(ctx context.Context, tx *storage.Tx[storage.Library], t Transfer, group string) error
	// Failed fires once, in the Write that sets the failure.
	Failed func(ctx context.Context, tx *storage.Tx[storage.Library], t Transfer, f Failure) error
	// After runs once that Write commits, with the jobs whose hooks fired.
	// It must not block.
	After func(jobs []string)
	// Names is each of jobs' name in words, such as "Heat (1995)", read
	// in rd. A job it leaves out has no name.
	Names func(ctx context.Context, rd storage.Reader[storage.Library], jobs []string) (map[string]string, error)
	// Yields steps a running Transfer of it behind a Normal one queued on
	// its pair. It resumes from its verified chunks.
	Yields bool
}

// Publisher publishes transfers.changed.
type Publisher interface {
	Publish(ctx context.Context, ev Changed)
}

// Changed is transfers.changed's payload: the Transfers whose view moved
// and the Nodes whose send limit changed.
type Changed struct {
	TransferIDs []string `json:"transferIds" nullable:"false"`
	NodeIDs     []string `json:"nodeIds" nullable:"false"`
}

var ChangedEvent = live.AdminEvent[Changed]("transfers.changed")

// ControllerConfig builds the Controller half. Each function field reads
// another feature's state, so a test can stand in for it.
type ControllerConfig struct {
	Library *storage.DB[storage.Library]
	// Touch and Facts reach Def's Control, which is served after New.
	Touch func(nodes ...role.NodeID)
	Facts func(node role.NodeID) (*tv1.Facts, bool)
	// Board is the roster now.
	Board func() Board
	// Destinations is each root of ids with its State and volume, read in
	// rd. RootsMoved closes when a State it reads moves.
	Destinations func(ctx context.Context, rd storage.Reader[storage.Library], ids []roots.ID) (map[roots.ID]roots.Destination, error)
	RootsMoved   func() <-chan struct{}
	// Readiness is each of refs' readiness on node, read in rd. Moved
	// closes when it changes.
	Readiness func(ctx context.Context, rd storage.Reader[storage.Library], node role.NodeID, refs []source.Ref) (map[source.Ref]source.Readiness, error)
	Moved     func() <-chan struct{}
	// LowWait is how long a Low Transfer waits behind Normal ones before
	// it runs as Normal, read in rd.
	LowWait func(ctx context.Context, rd storage.Reader[storage.Library]) (time.Duration, error)
	// Gate is read in rd: while Reconciling nothing becomes active, and
	// while this Node updates only what its receiver runs stays active.
	// Every Transfer keeps its staging.
	Gate jobs.Gate
	// Folders is node's Backup folders for its intent. It reads no
	// library: backups answers it from backups.json, and Touches the
	// Nodes whose folders change.
	Folders func(node role.NodeID) []BackupFolder
	// FoldersNoted is told each time node reports facts, which carry its
	// Backup folders' facts. It must not block.
	FoldersNoted func(node role.NodeID)
	// Sample asks node for a fresh sample of its volumes.
	Sample func(ctx context.Context, node role.NodeID) error
	// ScratchVolume is the id of the volume that holds node's scratch
	// folder, and whether it is known.
	ScratchVolume func(node role.NodeID) (string, bool)
	// Hub wakes the loop on the events of the inputs above that publish
	// one: roots, volumes, Health and Nodes.
	Hub     *live.Hub
	Changed Publisher
	Timings Timings
	Log     *slog.Logger
}

// Transfers is the Controller half: the record of every Transfer, the
// one loop that judges them, and the sync channel's derive and apply.
type Transfers struct {
	cfg      ControllerConfig
	purposes map[PurposeKind]Purpose
	poke     chan struct{}

	mu sync.Mutex
	// fullAt is when a receiver first reported each Transfer's disk full,
	// so only a volume sample newer than it lifts the wait.
	fullAt map[ID]time.Time
	// fired is each Node's jobs whose hooks fired in its Results batch,
	// for After once the batch commits.
	fired map[role.NodeID]map[PurposeKind][]string
	// limited is the Nodes whose send limit changed since the last
	// transfers.changed.
	limited []role.NodeID
	// judged is every Node's intent as the loop last judged it, and
	// strayed the Nodes served another intent since.
	judged  intents
	strayed map[role.NodeID]bool
}

func New(cfg ControllerConfig) *Transfers {
	return &Transfers{
		cfg:      cfg,
		purposes: map[PurposeKind]Purpose{},
		poke:     make(chan struct{}, 1),
		fullAt:   map[ID]time.Time{},
		fired:    map[role.NodeID]map[PurposeKind][]string{},
		strayed:  map[role.NodeID]bool{},
	}
}

// Register adds a purpose. Call it before Run. A kind registered twice,
// or with a hook missing, panics.
func (t *Transfers) Register(p Purpose) {
	if _, dup := t.purposes[p.Kind]; dup {
		panic("transfers: purpose " + string(p.Kind) + " is registered twice")
	}
	if p.Verified == nil || p.Failed == nil || p.After == nil || p.Names == nil {
		panic("transfers: purpose " + string(p.Kind) + " is missing a hook")
	}
	t.purposes[p.Kind] = p
}

// Touch tells the loop the library changed. Call it after any commit that
// called Want or Placed.
func (t *Transfers) Touch() {
	select {
	case t.poke <- struct{}{}:
	default:
	}
}

// Want makes the record of r's (purpose, job) hold exactly r's files, in
// tx, and returns its id. A file r names that the record lacks is added
// at the next position, in r's order. An unplaced file the record holds
// that r doesn't name is dropped: its receiver deletes its staged bytes,
// and it counts as done for its group and the record. A dropped file r
// names again is added again, and sent from the start. The record goes
// once no file is left unplaced and undropped, so a Request with no files
// ends the Transfer, and Want returns the zero ID. Its source and
// destination are the ones of the Request that recorded it, and a stored
// failure stays. A failed record takes no new file: a file r adds waits
// until the record's last file goes, and then starts a record of its
// own. Wanting the same files again changes nothing. Call Touch after the
// commit.
func (t *Transfers) Want(ctx context.Context, tx *storage.Tx[storage.Library], r Request) (ID, error) {
	if _, ok := t.purposes[r.Purpose]; !ok {
		panic("transfers: purpose " + string(r.Purpose) + " isn't registered")
	}
	q := ledger.New(tx)
	id, failed, ok, err := record(ctx, q, r)
	if err != nil || !ok {
		return ID{}, err
	}
	if err := hold(ctx, q, id, r.Files, !failed); err != nil {
		return ID{}, err
	}
	left, err := q.CountUnplaced(ctx, id)
	if err != nil || left > 0 {
		return id, err
	}
	if err := q.DeleteTransfer(ctx, id); err != nil || !failed {
		return ID{}, err
	}
	return t.Want(ctx, tx, r)
}

// record is r's record and whether it failed, made when r has files and
// none exists. False is no record, for a Request of no files.
func record(ctx context.Context, q *ledger.Queries, r Request) (id ID, failed, ok bool, err error) {
	id, err = q.TransferOfJob(ctx, ledger.TransferOfJobParams{Purpose: string(r.Purpose), Job: r.Job})
	switch {
	case err == nil:
		row, err := q.GetTransfer(ctx, id)
		return id, row.FailureCode != nil, err == nil, err
	case !errors.Is(err, storage.ErrNoRows):
		return ID{}, false, false, err
	case len(r.Files) == 0:
		return ID{}, false, false, nil
	}
	id = ID{UUID: storage.NewUUID()}
	priority := r.Priority
	if priority == "" {
		priority = Normal
	}
	row := ledger.InsertTransferParams{ID: id, Purpose: string(r.Purpose), Job: r.Job, SourceNode: r.Source, DestinationKind: r.Destination.kind(), Priority: string(priority), CreatedAt: storage.Now()}
	switch d := r.Destination.(type) {
	case Root:
		row.DestinationRoot = &d.ID
	case BackupDestination:
		row.DestinationBackup, row.DestinationNode, row.DestinationFolder = d.ID[:], d.Node, &d.Folder
	case BackupsFolder:
		row.DestinationNode, row.DestinationFolder = d.Node, &d.Folder
	case DownloadFolder:
		row.DestinationNode, row.DestinationContentType, row.DestinationInfoHash = d.Node, &d.ContentType, d.InfoHash[:]
		if d.Client != nil {
			row.DestinationClient = d.Client[:]
		}
	case Scratch:
		row.DestinationNode, row.DestinationName = d.Node, &d.Name
	}
	if err = q.InsertTransfer(ctx, row); err != nil {
		return ID{}, false, false, fmt.Errorf("record the Transfer: %w", err)
	}
	return id, false, true, nil
}

// hold adds each of files id's record lacks at its next position, when
// adding, and drops each unplaced file it holds that files doesn't name.
func hold(ctx context.Context, q *ledger.Queries, id ID, files []FileRequest, adding bool) error {
	rows, err := q.FilesOf(ctx, id)
	if err != nil {
		return err
	}
	keys := make([]FileRequest, len(rows))
	var held []FileRequest
	for i, row := range rows {
		ref, err := refOf(row)
		if err != nil {
			return err
		}
		keys[i] = FileRequest{Group: row.GroupKey, Source: ref}
		if !row.Dropped {
			held = append(held, keys[i])
		}
	}
	next := len(rows)
	for _, f := range files {
		if !adding || slices.ContainsFunc(held, f.same) {
			continue
		}
		if err := q.InsertFile(ctx, fileRow(id, next, f)); err != nil {
			return fmt.Errorf("record the Transfer's file %d: %w", next, err)
		}
		held = append(held, f)
		next++
	}
	for i, row := range rows {
		if row.Placed || row.Dropped || slices.ContainsFunc(files, keys[i].same) {
			continue
		}
		if err := q.SetDropped(ctx, ledger.SetDroppedParams{TransferID: id, Position: row.Position}); err != nil {
			return fmt.Errorf("drop the Transfer's file %d: %w", row.Position, err)
		}
	}
	return nil
}

// same is whether f and o name one file: the same group and source.
func (f FileRequest) same(o FileRequest) bool { return f.Group == o.Group && f.Source == o.Source }

func fileRow(id ID, position int, f FileRequest) ledger.InsertFileParams {
	p := ledger.InsertFileParams{TransferID: id, Position: int64(position), GroupKey: f.Group, Name: f.Name, SourceKind: string(f.Source.Kind()), Size: f.Size}
	switch s := f.Source.(type) {
	case source.Torrent:
		p.InfoHash, p.FileIndex = s.Hash[:], new(int64(s.File))
	case source.Path:
		p.Path = &s.Abs
	case source.Backup:
		p.SourceFolder = &s.Folder
	case source.Library:
		p.Path, p.SourceRoot = &s.Rel, s.Root[:]
	case source.Scratch:
		p.Path = &s.Name
	}
	return p
}

// Placed marks file position of id placed. The record goes with its last
// file neither placed nor dropped. A Transfer or file it doesn't have is
// nothing to do.
func (t *Transfers) Placed(ctx context.Context, tx *storage.Tx[storage.Library], id ID, position int) error {
	q := ledger.New(tx)
	if err := q.SetPlaced(ctx, ledger.SetPlacedParams{TransferID: id, Position: int64(position)}); err != nil {
		return err
	}
	left, err := q.CountUnplaced(ctx, id)
	if err != nil || left > 0 {
		return err
	}
	return q.DeleteTransfer(ctx, id)
}

// Find is p's record for job, false when it has none.
func (t *Transfers) Find(ctx context.Context, rd storage.Reader[storage.Library], p PurposeKind, job string) (Transfer, bool, error) {
	q := ledger.New(rd)
	id, err := q.TransferOfJob(ctx, ledger.TransferOfJobParams{Purpose: string(p), Job: job})
	if errors.Is(err, storage.ErrNoRows) {
		return Transfer{}, false, nil
	}
	if err != nil {
		return Transfer{}, false, err
	}
	tr, err := load(ctx, rd, id)
	return tr, err == nil, err
}

// OfPurpose is every record of p in rd, in (Created, ID) order, each
// failure with its Sentence.
func (t *Transfers) OfPurpose(ctx context.Context, rd storage.Reader[storage.Library], p PurposeKind) ([]Transfer, error) {
	ids, err := ledger.New(rd).TransfersOfPurpose(ctx, string(p))
	if err != nil {
		return nil, err
	}
	peers, err := nodes.PeersIn(ctx, rd)
	if err != nil {
		return nil, err
	}
	names := make(map[role.NodeID]string, len(peers))
	for id, p := range peers {
		names[id] = p.Name
	}
	out := make([]Transfer, 0, len(ids))
	for _, id := range ids {
		tr, err := load(ctx, rd, id)
		if err != nil {
			return nil, err
		}
		if f := tr.Failure; f != nil {
			dest, _, err := destinationIn(ctx, rd, tr)
			if err != nil {
				return nil, err
			}
			f.Sentence = sentence(tr, dest, f.Code, f.Position, f.Detail, names)
		}
		out = append(out, tr)
	}
	return out, nil
}

// LiveIn is every Transfer id with a record, for the files sweep.
func LiveIn(ctx context.Context, rd storage.Reader[storage.Library]) (map[ID]bool, error) {
	ids, err := ledger.New(rd).ListTransferIDs(ctx)
	if err != nil {
		return nil, err
	}
	out := make(map[ID]bool, len(ids))
	for _, id := range ids {
		out[id] = true
	}
	return out, nil
}

// StagedRel is where a root destination stages file position of id,
// relative to the root.
func StagedRel(id ID, position int) storing.Rel {
	rel, err := storing.ParseRel(path.Join(storing.StagingDir, id.String(), strconv.Itoa(position)+".part"))
	if err != nil {
		panic(fmt.Sprintf("transfers: staged path: %v", err))
	}
	return rel
}

// load reads id's record in rd, its files verified at its destination's
// place.
func load(ctx context.Context, rd storage.Reader[storage.Library], id ID) (Transfer, error) {
	q := ledger.New(rd)
	row, err := q.GetTransfer(ctx, id)
	if err != nil {
		return Transfer{}, err
	}
	files, err := q.FilesOf(ctx, id)
	if err != nil {
		return Transfer{}, err
	}
	place := int64(backupPlace)
	if row.DestinationRoot != nil {
		root, err := roots.Get(ctx, rd, *row.DestinationRoot)
		if err != nil {
			return Transfer{}, err
		}
		place = root.Place
	}
	return transferOf(row, files, place)
}

func transferOf(row ledger.Transfer, files []ledger.File, place int64) (Transfer, error) {
	t := Transfer{
		ID: row.ID, Purpose: PurposeKind(row.Purpose), Job: row.Job, Source: row.SourceNode,
		Destination: destinationOf(row), Priority: Priority(row.Priority), Created: row.CreatedAt.Time(),
	}
	if row.FailureCode != nil {
		t.Failure = &Failure{Code: Code(*row.FailureCode), Position: -1, Detail: row.FailureDetail}
		if row.FailurePosition != nil {
			t.Failure.Position = int(*row.FailurePosition)
		}
	}
	for _, f := range files {
		if f.Dropped {
			continue
		}
		ref, err := refOf(f)
		if err != nil {
			return Transfer{}, err
		}
		t.Files = append(t.Files, File{
			Position: int(f.Position), Group: f.GroupKey, Name: f.Name, Source: ref, Size: f.Size,
			Verified: f.VerifiedPlace != nil && *f.VerifiedPlace == place, Placed: f.Placed,
		})
	}
	return t, nil
}

func destinationOf(row ledger.Transfer) Destination {
	switch row.DestinationKind {
	case rootKind:
		return Root{ID: *row.DestinationRoot}
	case backupKind:
		return BackupDestination{ID: [16]byte(row.DestinationBackup), Node: row.DestinationNode, Folder: *row.DestinationFolder}
	case backupsFolderKind:
		return BackupsFolder{Node: row.DestinationNode, Folder: *row.DestinationFolder}
	case downloadFolderKind:
		d := DownloadFolder{Node: row.DestinationNode, ContentType: *row.DestinationContentType, InfoHash: bencode.InfoHash(row.DestinationInfoHash)}
		if row.DestinationClient != nil {
			d.Client = (*[16]byte)(row.DestinationClient)
		}
		return d
	case scratchKind:
		return Scratch{Node: row.DestinationNode, Name: *row.DestinationName}
	}
	panic("transfers: a destination of no known kind")
}

// fromPath is whether f's source is a file the sender reads from its
// disk itself: a path, a library file or a scratch file.
func (f File) fromPath() bool {
	switch f.Source.(type) {
	case source.Path, source.Library, source.Scratch:
		return true
	}
	return false
}

func refOf(f ledger.File) (source.Ref, error) {
	switch source.Kind(f.SourceKind) {
	case source.TorrentKind:
		var t source.Torrent
		if copy(t.Hash[:], f.InfoHash) != len(t.Hash) {
			return nil, fmt.Errorf("file %d of Transfer %s has a %d-byte info hash", f.Position, f.TransferID, len(f.InfoHash))
		}
		t.File = int(*f.FileIndex)
		return t, nil
	case source.PathKind:
		return source.Path{Abs: *f.Path}, nil
	case source.BackupKind:
		return source.Backup{Folder: *f.SourceFolder, Name: f.Name}, nil
	case source.LibraryKind:
		return source.Library{Root: [16]byte(f.SourceRoot), Rel: *f.Path}, nil
	case source.ScratchKind:
		return source.Scratch{Name: *f.Path}, nil
	}
	return nil, fmt.Errorf("file %d of Transfer %s has the source kind %q", f.Position, f.TransferID, f.SourceKind)
}
