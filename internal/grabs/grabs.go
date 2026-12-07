// Package grabs owns search runs, the decision and Grabs. It is the only
// package that knows the whole walk from a search to a placed file, and
// nothing imports it but its API and the composition root.
package grabs

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"slices"
	"time"

	"github.com/jatassi/slipstream/internal/bencode"
	"github.com/jatassi/slipstream/internal/downloadclients"
	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/grabs/internal/db"
	"github.com/jatassi/slipstream/internal/history/entry"
	"github.com/jatassi/slipstream/internal/indexers"
	"github.com/jatassi/slipstream/internal/jobs"
	"github.com/jatassi/slipstream/internal/live"
	"github.com/jatassi/slipstream/internal/magnet"
	"github.com/jatassi/slipstream/internal/release"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/roots"
	"github.com/jatassi/slipstream/internal/searching"
	"github.com/jatassi/slipstream/internal/secret"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/storing"
	"github.com/jatassi/slipstream/internal/targets"
	"github.com/jatassi/slipstream/internal/works"
)

type file = storage.Library

//go:embed schema/*.sql
var schemaFiles embed.FS

func Schema() storage.Schema[file] { return storage.NewSchema[file]("grabs", schemaFiles) }

type (
	GrabID         = db.GrabID
	SearchID       = db.SearchID
	Stage          = db.Stage
	Code           = db.Code
	Outcome        = db.Outcome
	ReleaseOutcome = db.ReleaseOutcome
	Step           = db.Step
	ManualID       = db.ManualID
	Source         = db.Source
	FoundBy        = db.FoundBy
	BlockCause     = db.BlockCause
	Settled        = db.Settled
)

const (
	// FromSearch is a Grab a search's decision took.
	FromSearch Source = "search"
	// FromManual is a Grab an Admin picked in a Manual search.
	FromManual Source = "manual"
	// FromRSS is a Grab RSS sync's decision took from an Indexer's new
	// uploads.
	FromRSS Source = "rss"
)

// Sources is every Source, in the order the wire lists them.
var Sources = []Source{FromSearch, FromManual, FromRSS}

const (
	FoundBySearch     FoundBy = "search"
	FoundByBacklog    FoundBy = "backlog"
	FoundByRSS        FoundBy = "rss"
	FoundByFailedGrab FoundBy = "failed_grab"
	FoundByManual     FoundBy = "manual"
)

// FoundBys is every FoundBy.
var FoundBys = []FoundBy{FoundBySearch, FoundByBacklog, FoundByRSS, FoundByFailedGrab, FoundByManual}

const (
	CauseUnregistered BlockCause = "unregistered"
	CauseNoPayload    BlockCause = "no_payload"
	CauseEngineError  BlockCause = "engine_error"
	CauseMarkedFailed BlockCause = "marked_failed"
	CauseByHand       BlockCause = "by_hand"
	CauseNoVideo      BlockCause = "no_video"
	CauseUnreadable   BlockCause = "unreadable"
	CauseMisdescribed BlockCause = "misdescribed"
)

const (
	Fetching    = db.Fetching
	Downloading = db.Downloading
	Importing   = db.Importing
	Imported    = db.Imported
	Failed      = db.Failed
)

// Stages is every Stage, in the order a Grab walks them.
var Stages = []Stage{Fetching, Downloading, Importing, Imported, Failed}

const (
	SettledPlaced   = db.SettledPlaced
	SettledNone     = db.SettledNone
	SettledDeclined = db.SettledDeclined
)

const (
	IndexerUnavailable Code = "indexer_unavailable"
	IndexerRemoved     Code = "indexer_removed"
	IndexerStopped     Code = "indexer_stopped"
	HomeOffline        Code = "home_offline"
	TorrentUnreachable Code = "torrent_unreachable"
	TorrentInvalid     Code = "torrent_invalid"
	InfohashMismatch   Code = "infohash_mismatch"
	TorrentV2Only      Code = "torrent_v2_only"
	DownloadFailed     Code = "download_failed"
	MarkedFailed       Code = "marked_failed"
	Removed            Code = "removed"
	ClientRemoved      Code = "client_removed"
	ClientDeleted      Code = "client_deleted"
	GoalMet            Code = "goal_met"
	NoVideoFile        Code = "no_video_file"
	ProbeFailed        Code = "probe_failed"
	NameTaken          Code = "name_taken"
	NameTooLong        Code = "name_too_long"
	TransferFailed     Code = "transfer_failed"
	ImportFailed       Code = "import_failed"
	NodeWrittenOff     Code = "node_written_off"
	RootChanged        Code = "root_changed"
	Canceled           Code = "canceled"
	Blocklisted        Code = "blocklisted"
	ReleaseFault       Code = "release_fault"
	ClientError        Code = "client_error"
	Declined           Code = "declined"
	Unreadable         Code = "unreadable"
	// Restored: after a restore, no Node had the Grab's torrent.
	Restored Code = "restored"
)

// Codes is every Code, in the order the wire lists them.
var Codes = []Code{
	IndexerUnavailable, IndexerRemoved, IndexerStopped, HomeOffline, TorrentUnreachable, MagnetInvalid, NoMetadata, NoPeerSource,
	TorrentInvalid, InfohashMismatch, TorrentV2Only, DownloadFailed, MarkedFailed, Removed, ClientRemoved, ClientDeleted, GoalMet,
	NoVideoFile, ProbeFailed, NameTaken, NameTooLong, TransferFailed, ImportFailed, NodeWrittenOff, RootChanged,
	Canceled, Blocklisted, ReleaseFault, ClientError, Declined, Unreadable, Restored,
}

const (
	Grabbed Outcome = "grabbed"
	// Waiting is a run that holds a cell for a better Release.
	Waiting Outcome = "waiting"
	// NothingFound is a run that found no Release.
	NothingFound Outcome = "nothing_found"
	// NothingAcceptable is a run whose Releases fit no Target.
	NothingAcceptable Outcome = "nothing_acceptable"
	// NoIndexer is a run that no Indexer it asked responded to, or that no
	// Indexer serves.
	NoIndexer Outcome = "no_indexer"
	// NoRoot is a run whose Work had no reachable root when it would
	// start.
	NoRoot Outcome = "no_root"
	// ManualListed is a Manual run's outcome: it finished and took nothing
	// by design.
	ManualListed Outcome = "listed"
)

// Outcomes is every Outcome, in the order the wire lists them.
var Outcomes = []Outcome{Grabbed, Waiting, NothingFound, NothingAcceptable, NoIndexer, NoRoot, ManualListed}

type Timings struct {
	// RetryMin and RetryMax bound the backoff before a step retries after
	// a link outage.
	RetryMin time.Duration `yaml:"retry_min"`
	RetryMax time.Duration `yaml:"retry_max"`
	// Progress is the least time between two grabs.changed for one Grab's
	// download progress.
	Progress time.Duration `yaml:"progress"`
	// DrainBatch is the most nudged Works one drain Write turns into queue
	// rows, so a bulk change never holds the writer long.
	DrainBatch int `yaml:"drain_batch"`
	// StartsPerPass is the most runs one dispatch Write starts.
	StartsPerPass int `yaml:"starts_per_pass"`
	// BacklogChunk is the most queue rows one Backlog search Write
	// reconciles.
	BacklogChunk int `yaml:"backlog_chunk"`
}

func DefaultTimings() Timings {
	return Timings{
		RetryMin: time.Second, RetryMax: time.Minute, Progress: time.Second,
		DrainBatch: 100, StartsPerPass: 50, BacklogChunk: 500,
	}
}

type Changed struct {
	GrabID   string `json:"grabId" format:"uuid"`
	WorkID   string `json:"workId" format:"uuid"`
	Progress bool   `json:"progress" doc:"True when only the download's progress moved"`
}

type SearchChanged struct {
	SearchID       string  `json:"searchId" format:"uuid"`
	WorkID         string  `json:"workId" format:"uuid"`
	ManualSearchID *string `json:"manualSearchId" format:"uuid" doc:"The Manual search the run belongs to; null for an automatic run"`
}

// BlocklistChanged is the Blocklist gaining or losing entries.
type BlocklistChanged struct{}

// QueueChanged is the Works whose queued searches, dispatch or last
// result changed in one of grabs' Writes.
type QueueChanged struct {
	WorkIDs []string `json:"workIds" nullable:"false"`
}

var (
	ChangedEvent          = live.AdminEvent[Changed]("grabs.changed")
	SearchChangedEvent    = live.AdminEvent[SearchChanged]("grabs.search-changed")
	BlocklistChangedEvent = live.AdminEvent[BlocklistChanged]("grabs.blocklist-changed")
	QueueChangedEvent     = live.AdminEvent[QueueChanged]("grabs.queue-changed")
)

type Publisher[T any] interface {
	Publish(ctx context.Context, v T)
}

var (
	ErrNoWork        = works.ErrNoWork
	ErrNothingWanted = errors.New("the Work has nothing to search for")
	ErrNoIndexer     = errors.New("no Indexer is set up")
	ErrNoRoot        = roots.ErrNoRoot
	ErrNotSearchable = errors.New("the Work's Content Type can't be searched")
	ErrNoGrab        = errors.New("no Grab has that id")
	ErrReconciling   = downloadclients.ErrReconciling
	ErrUpdating      = jobs.ErrUpdating
)

type RootUnreachableError = roots.UnreachableError

// Roster is the Nodes and the Roles they hold.
type Roster interface {
	// Route is where r work homed on home goes now. It fails with
	// *nodes.Unrouted while no Node may take it.
	Route(r role.Name, home role.NodeID) (role.NodeID, error)
	// InStep reports whether node's Sync session is attached.
	InStep(node role.NodeID) bool
	// Changed is closed at the roster's next change.
	Changed() <-chan struct{}
	// WrittenOff reports whether the Admin wrote off what node holds for
	// r, so its owner gives that work up.
	WrittenOff(r role.Name, node role.NodeID) bool
	// Holds reports whether node is assigned r, in step or not.
	Holds(r role.Name, node role.NodeID) bool
}

// Downloads is the Downloading Role's Controller half.
type Downloads interface {
	Touch(nodes ...role.NodeID)
	// Moved is closed once a Node's reports that may move a Torrent's
	// outcome commit.
	Moved() <-chan struct{}
	// Sample is a Torrent's live sample, false while it has none.
	Sample(id downloadclients.ID) (downloadclients.Sample, bool)
	// Resolve is one long poll of node's search for link's metadata,
	// which ends at endsAt unless a peer sent it.
	Resolve(ctx context.Context, node role.NodeID, link magnet.Link, endsAt time.Time) (downloadclients.Resolution, error)
	// Retargeted tells the readers once a send-to's Write commits.
	Retargeted(downloadclients.Retargeted)
	// RemoveIn removes ids for reason in the caller's Write, and Touched
	// tells their Nodes once it commits.
	RemoveIn(ctx context.Context, tx *storage.Tx[file], ids []downloadclients.ID, reason downloadclients.RemoveReason, deleteFiles bool) ([]downloadclients.Result, downloadclients.Touched, error)
	Touched(ts ...downloadclients.Touched)
}

// Router chooses the client a Grab's download goes to, as
// downloadclients.Router does. It reads in the caller's tx.
type Router interface {
	Route(ctx context.Context, r storage.Reader[file], a downloadclients.Ask) (downloadclients.Target, error)
}

// Roots is the library roots as a Grab reaches them: bytes go into a
// root only through the Node that holds it.
type Roots interface {
	// Reachable is nil when root's Node may take new downloads into it.
	Reachable(ctx context.Context, r storage.Reader[file], root roots.Root) error
	// Watch is closed at the next change of a root's report.
	Watch() <-chan struct{}
	Place(ctx context.Context, root roots.ID, to storing.Rel, from storing.Source, allowCopy bool) (storing.Placed, error)
	Move(ctx context.Context, root roots.ID, from, to storing.Rel, carry bool) (storing.Placed, error)
}

type Config struct {
	Library  *storage.DB[file]
	Works    *works.Works
	Targets  *targets.Targets
	Files    *files.Files
	Indexers *indexers.Indexers
	// Sealer seals each Grab's release link.
	Sealer *secret.Sealer
	Terms  map[works.TypeID]indexers.Facet
	// Names read each Content Type's release titles.
	Names     map[works.TypeID]release.Names
	Roster    Roster
	Downloads Downloads
	// Router chooses the client each Grab's download goes to.
	Router Router
	Roots  Roots
	// Imports reads each Grab's Import for its view.
	Imports       Imports
	Timings       Timings
	Rand          *rand.Rand
	Changed       Publisher[Changed]
	SearchChanged Publisher[SearchChanged]
	FilesChanged  Publisher[files.Changed]
	// BlocklistChanged publishes once a Write that adds or removes
	// Blocklist entries commits.
	BlocklistChanged Publisher[BlocklistChanged]
	// Reconciling is whether a restored Controller is Reconciling, read in
	// the caller's snapshot by the sites only Reconciling stops.
	Reconciling func(ctx context.Context, r storage.Reader[file]) (bool, error)
	// Gate is the start gate each search or grab start reads in its
	// Write.
	Gate jobs.Gate
	// BeforeStep sees each step before it runs: the simulation tier's
	// hook, nil in production.
	BeforeStep func(context.Context, Stage)
	// Tasks stores the cadences of Backlog search and RSS sync. It is read
	// once the Scheduled tasks open.
	Tasks Cadences
	// GapCap is the longest a group's Backlog gap may grow for work's
	// items, zero for no cap of its own.
	GapCap func(ctx context.Context, r storage.Reader[file], work works.WorkID, items []works.ItemID) (time.Duration, error)
	// Requested is whether an approved Request that isn't Available yet
	// names any of items of work, which puts its Grab first in its stop
	// on Home.
	Requested func(work works.WorkID, items []works.ItemID) bool
	// Waits is whether work waits for its root's first comparison after
	// an Intake brought it in: only a search an Admin starts runs for it.
	Waits func(ctx context.Context, r storage.Reader[file], work works.WorkID) (bool, error)
	// QueueChanged publishes once a Write that changes a Work's queued
	// searches, dispatch or last result commits.
	QueueChanged Publisher[QueueChanged]
	// Clock is the time now: time.Now, which testing/synctest drives in
	// tests.
	Clock func() time.Time
	// Today is the time now in the Controller's zone, whose calendar date
	// decides which Items have aired.
	Today func() time.Time
	// History records Grabbed and Grab failed.
	History entry.Recorder
	Log     *slog.Logger
}

// NoGapCap is GapCap with no cap: a group's gap grows to the longest gap.
func NoGapCap(context.Context, storage.Reader[file], works.WorkID, []works.ItemID) (time.Duration, error) {
	return 0, nil
}

// NoneRequested is Requested with no Requests.
func NoneRequested(works.WorkID, []works.ItemID) bool { return false }

// NoneWait is Waits of a library nothing brought in.
func NoneWait(context.Context, storage.Reader[file], works.WorkID) (bool, error) { return false, nil }

type Grabs struct {
	cfg       Config
	poke      chan struct{}
	searching metadataPeers
	routes    routes
	// runs cancels each Manual run's goroutine, so a Search again stops
	// the runs it replaced.
	runs runs
	// decoded is the decoded Releases of the Manual search read last.
	decoded decodedRuns

	// importer takes each Grab from its download on, set by Register.
	importer Importer
	// restored is the Grabs DecideFetching failed, told by Reconciled.
	// Both run in Reconciling's one goroutine, the second once the
	// first's Write commits.
	restored []Grab
}

// New builds the Grab pipeline. Its Importer registers before Run.
func New(cfg Config) *Grabs {
	return &Grabs{
		cfg: cfg, poke: make(chan struct{}, 1), searching: metadataPeers{peers: map[GrabID]int{}},
		routes: routes{changed: make(chan struct{})}, runs: runs{cancel: map[SearchID]context.CancelFunc{}},
	}
}

// Release is the release a Grab took, as the Indexer answered it.
type Release struct {
	Title string
	Size  int64
	// InfoHash is the Indexer's infohash attribute, nil when it sent none.
	InfoHash *bencode.InfoHash
	// link is the sealed .torrent link the Grab fetches, else magnet.
	link   secret.Sealed
	magnet string
}

var linkColumn = secret.NewColumn("grabs_grab.release_link_sealed")

// link is the link g fetches: its .torrent link opened, else its magnet
// link.
func (gr *Grabs) link(g Grab) (searching.Link, error) {
	if !g.Release.link.Set() {
		return searching.LinkOf(g.Release.magnet), nil
	}
	raw, err := gr.cfg.Sealer.Open(g.Release.link, linkColumn.Row(g.ID.String()))
	if err != nil {
		return searching.Link{}, fmt.Errorf("grab %s: open the release link: %w", g.ID, err)
	}
	return searching.LinkOf(string(raw)), nil
}

// Torrent is the Torrent a Grab downloads, as the Grab reads it.
type Torrent struct {
	ID downloadclients.ID
	downloadclients.Attached
}

type Failure struct {
	Stage   Stage
	Code    Code
	Message string
}

// Entered is when a Grab entered a stage.
type Entered struct {
	Stage Stage
	At    time.Time
}

// Cell is one cell a Grab holds: the Admin may have forced it, and it is
// settled, nil until it is, once the Grab is done with it.
type Cell struct {
	Key     files.CellKey
	Forced  bool
	Settled *Settled
}

type Grab struct {
	ID     GrabID
	WorkID works.WorkID
	ItemID works.ItemID
	// Items is every Item its Release covers in its Work, in tree order.
	Items []works.ItemID
	// Edition is what its cells want: its release's cut, or any.
	Edition targets.Edition
	// Targets is its cells, in plan order.
	Targets []Cell
	Release Release
	// Ticket is the Grab's Indexer, zero once the Indexer is deleted, the
	// grab Take reserved on it and the Tracker its Release reached, zero
	// for a Grab older than Trackers.
	Ticket indexers.Ticket
	// Node downloads the release: the Indexer's home Node until the fetch,
	// then the Downloading Node the fetch handed the .torrent to.
	Node role.NodeID
	// FetchNode is the Node that fetched the .torrent: the Indexer's
	// Searching Node, or the Downloading Node that got a magnet link's
	// metadata from peers. Zero until one did.
	FetchNode role.NodeID
	// MetadataSince is when the Grab first asked for its magnet link's
	// metadata, zero until it did.
	MetadataSince time.Time
	// Sent is the client an Admin sent the Grab to before its fetch, nil
	// for none.
	Sent  *downloadclients.Choice
	Stage Stage
	// Torrent is nil until the fetch attached one.
	Torrent *Torrent
	Failed  *Failure
	History []Entered
	Created time.Time
	// Source is how it was chosen: by a search's decision, or by an Admin
	// in a Manual search.
	Source Source
	// FoundBy is what found its Release: the trigger of the run that made
	// it, or a Manual search.
	FoundBy FoundBy
	// Manual is the Manual search it came from, zero for an automatic Grab
	// and once that search is replaced.
	Manual ManualID
	// By is the Admin who grabbed it, nil for an automatic Grab.
	By        *Actor
	Overrides Overrides
	// GUID is its Release's GUID, "" when its Indexer sent none.
	GUID string
	// ChosenFills is the Items it was chosen to fill when the
	// fewer-Releases step decided, 0 otherwise.
	ChosenFills int
}

// Done reports whether the Grab has no step left.
func (g Grab) Done() bool { return g.Stage == Imported || g.Stage == Failed }

// NeedsYou reports whether g failed in a way the Admin didn't choose. A
// cancel was the Admin's choice, and so is a Manual Grab whose Release the
// Blocklist held after its fetch, which its sheet already said.
func (g Grab) NeedsYou() bool {
	if g.Failed == nil || g.Failed.Code == Canceled {
		return false
	}
	return g.Failed.Code != Blocklisted || g.Source != FromManual
}

// related is every Grab's Items, cells, fills and history, by Grab, and
// the Torrents of the Grabs read.
type related struct {
	items    map[GrabID][]works.ItemID
	targets  map[GrabID][]db.GrabsTarget
	history  map[GrabID][]Entered
	torrents map[downloadclients.ID]downloadclients.Attached
}

// readRelated reads the Items, cells and history of rows' Grabs only,
// works.Batch Grabs at a time.
func readRelated(ctx context.Context, r storage.Reader[file], rows []db.GrabsGrab) (related, error) {
	q := db.New(r)
	rel := related{items: map[GrabID][]works.ItemID{}, targets: map[GrabID][]db.GrabsTarget{}, history: map[GrabID][]Entered{}}
	var ids []downloadclients.ID
	grabs := make([]GrabID, len(rows))
	for i, row := range rows {
		grabs[i] = row.ID
		if !row.TorrentID.IsZero() {
			ids = append(ids, row.TorrentID)
		}
	}
	var err error
	if rel.torrents, err = downloadclients.Outcomes(ctx, r, ids); err != nil {
		return related{}, err
	}
	for chunk := range slices.Chunk(grabs, works.Batch) {
		is, err := q.ListGrabItemsOf(ctx, chunk)
		if err != nil {
			return related{}, err
		}
		for _, i := range is {
			rel.items[i.GrabID] = append(rel.items[i.GrabID], i.ItemID)
		}
		ts, err := q.ListTargetsOf(ctx, chunk)
		if err != nil {
			return related{}, err
		}
		for _, t := range ts {
			rel.targets[t.GrabID] = append(rel.targets[t.GrabID], t)
		}
		ss, err := q.ListStagesOf(ctx, chunk)
		if err != nil {
			return related{}, err
		}
		for _, s := range ss {
			rel.history[s.GrabID] = append(rel.history[s.GrabID], Entered{Stage: s.Stage, At: s.EnteredAt.Time()})
		}
	}
	return rel, nil
}

// load parses a row. The schema's checks guarantee each stage's columns,
// so a row that parses holds what its stage needs.
func load(row db.GrabsGrab, rel related) (Grab, error) {
	g := Grab{
		ID: row.ID, WorkID: row.WorkID, ItemID: row.ItemID, Items: rel.items[row.ID], Edition: row.Edition,
		Release: Release{Title: row.ReleaseTitle, Size: row.ReleaseSize, link: row.ReleaseLinkSealed, magnet: deref(row.ReleaseMagnet)},
		Ticket:  indexers.Ticket{Indexer: row.IndexerID, Query: row.FetchQueryID, Tracker: row.TrackerID},
		Node:    row.NodeID, FetchNode: row.FetchNodeID, MetadataSince: row.MetadataStartedAt.Time(), Stage: row.Stage,
		History: rel.history[row.ID], Created: row.CreatedAt.Time(), Source: row.Source, FoundBy: row.FoundBy,
		Manual: row.ManualID, GUID: deref(row.ReleaseGuid),
	}
	if row.ChosenFills != nil {
		g.ChosenFills = int(*row.ChosenFills)
	}
	for _, t := range rel.targets[row.ID] {
		g.Targets = append(g.Targets, Cell{
			Key: files.CellKey{Item: t.ItemID, Edition: row.Edition, Target: t.TargetID}, Forced: t.Forced, Settled: t.Settled,
		})
	}
	if row.Source == FromManual {
		g.By = &Actor{Name: deref(row.GrabbedByName)}
		if !row.GrabbedBy.IsZero() {
			g.By.Account = &row.GrabbedBy
		}
		if err := json.Unmarshal([]byte(row.Overrides), &g.Overrides); err != nil {
			return Grab{}, fmt.Errorf("grab %s: overrides: %w", row.ID, err)
		}
	}
	switch {
	case row.SentClientID != nil:
		g.Sent = &downloadclients.Choice{Client: row.SentClientID}
	case row.SentBuiltInOn != nil:
		g.Sent = &downloadclients.Choice{BuiltInOn: *row.SentBuiltInOn}
	}
	if row.ReleaseInfoHash != nil {
		h := bencode.InfoHash(row.ReleaseInfoHash)
		g.Release.InfoHash = &h
	}
	if !row.TorrentID.IsZero() {
		g.Torrent = &Torrent{ID: row.TorrentID, Attached: rel.torrents[row.TorrentID]}
	}
	if row.FailureCode != nil {
		g.Failed = &Failure{Stage: *row.FailedStage, Code: *row.FailureCode, Message: *row.FailureMessage}
	}
	return g, nil
}

// grabIn reads Grab id in r, ErrNoGrab when none has it.
func grabIn(ctx context.Context, r storage.Reader[file], id GrabID) (Grab, error) {
	row, err := db.New(r).GetGrab(ctx, id)
	if errors.Is(err, storage.ErrNoRows) {
		return Grab{}, ErrNoGrab
	}
	if err != nil {
		return Grab{}, err
	}
	rel, err := readRelated(ctx, r, []db.GrabsGrab{row})
	if err != nil {
		return Grab{}, err
	}
	return load(row, rel)
}

func loadAll(ctx context.Context, r storage.Reader[file], rows []db.GrabsGrab) ([]Grab, error) {
	rel, err := readRelated(ctx, r, rows)
	if err != nil {
		return nil, err
	}
	out := make([]Grab, len(rows))
	for i, row := range rows {
		if out[i], err = load(row, rel); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
