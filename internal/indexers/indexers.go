// Package indexers owns every Indexer, its status, its sessions on each
// Node, its limits, the Indexer catalog and the Trackers Indexers reach.
// The Controller keeps all of it. Every protocol runs on the Node an
// Indexer routes to (package searching): this package sends that Node a
// job and records the typed answer. It never parses a site's response
// (ADR 0017).
//
// Each record has one writer. Status is written only by record, from a
// job's answer, through the pure next. A session is upserted only when it
// was earned later than the stored one. A limit is a count of reserved
// indexers_query rows, reserved inside a Write, so concurrent calls never
// pass it.
package indexers

import (
	"cmp"
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/jatassi/slipstream/internal/cardigann"
	"github.com/jatassi/slipstream/internal/indexerfields"
	"github.com/jatassi/slipstream/internal/indexers/internal/db"
	"github.com/jatassi/slipstream/internal/live"
	"github.com/jatassi/slipstream/internal/newznab"
	"github.com/jatassi/slipstream/internal/node/endpoint"
	"github.com/jatassi/slipstream/internal/ports/port"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/rpc"
	"github.com/jatassi/slipstream/internal/searching"
	"github.com/jatassi/slipstream/internal/secret"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/works"
)

type file = storage.Library

//go:embed schema/*.sql
var schemaFiles embed.FS

func Schema() storage.Schema[file] { return storage.NewSchema[file]("indexers", schemaFiles) }

type (
	ID        = db.IndexerID
	TrackerID = db.TrackerID
	QueryID   = db.QueryID
)

// Kind is how an Indexer is reached.
type Kind string

const (
	Catalog Kind = "catalog"
	Torznab Kind = "torznab"
	RSS     Kind = "rss"
	Native  Kind = "native"
)

// DefaultPriority is an Indexer's priority until an Admin sets one.
const DefaultPriority = 25

// DefaultSearchesAtOnce is an Indexer's Searches at once until an Admin
// sets it.
const DefaultSearchesAtOnce = 2

// Indexer is one Indexer as the Controller keeps it.
type Indexer struct {
	ID            ID
	Name          string
	Kind          Kind
	Home          role.NodeID
	On            bool
	AutoSearch    bool
	RSS           bool
	AllowFailover bool
	// Priority is 1 to 50, lower wins.
	Priority int
	// Categories is nil for every category the Indexer advertises.
	Categories []newznab.ID
	// Media is the Content Types an RSS feed serves, nil for every other
	// kind.
	Media    []works.TypeID
	Searches Limit
	Grabs    Limit
	// SearchesAtOnce is 1 to 10: how many background searches go to the
	// Indexer at a time. A press gets one more.
	SearchesAtOnce int
	// QueryTimeout bounds each request to the Indexer, 10 s to 300 s, or
	// zero for the Node's own request timeout.
	QueryTimeout time.Duration
	Source       Source
	// Secrets is one sealed Secrets.
	Secrets secret.Sealed
	// FeedHost is shown in place of a feed's sealed address.
	FeedHost string
	// Pasted is true while a browser cookie an Admin pasted is stored for
	// it on some Node.
	Pasted bool
	Caps   Caps
	// Notes are what a pin move changed, for the Indexer page.
	Notes    []string
	Revision int64
	Created  time.Time
}

// Limit is how many calls an Indexer takes in a sliding window. A zero
// Count is no limit.
type Limit struct {
	Count int
	Per   Window
}

type Window string

const (
	Hour Window = "hour"
	Day  Window = "day"
)

func (w Window) Duration() time.Duration {
	if w == Day {
		return 24 * time.Hour
	}
	return time.Hour
}

// Source is a Definition, a Feed or a Port.
type Source interface{ source() }

type Origin string

const (
	FromCatalog Origin = "catalog"
	FromCustom  Origin = "custom"
	FromPort    Origin = "native"
)

// Definition is the definition version a catalog Indexer pins and its
// plain settings.
type Definition struct {
	ID, SHA string
	// Fetched is when SlipStream downloaded the pinned version.
	Fetched     time.Time
	BaseAddress string
	// Plain is the select and checkbox values and the username.
	Plain map[string]string
	// Name, Privacy, Login, Captcha and Key are the pinned version's,
	// read from its summary: zero while that version doesn't load.
	Name    string
	Privacy cardigann.Privacy
	Login   cardigann.LoginClass
	Captcha bool
	// Key names the fields a stateless sign-in sends, for its stops: "API
	// key". It is "" for any other sign-in.
	Key string
}

// definitionOf is the Definition of the pinned version that s summarizes.
func definitionOf(id, sha, baseAddress string, s cardigann.Summary) Definition {
	d := Definition{ID: id, SHA: sha, BaseAddress: baseAddress, Name: s.Name, Privacy: s.Privacy, Login: s.Login, Captcha: s.Captcha}
	if s.Login == cardigann.StatelessLogin {
		d.Key = indexerfields.Words(slices.DeleteFunc(slices.Clone(s.Fields), func(f indexerfields.Field) bool {
			return f.Type != indexerfields.Text && f.Type != indexerfields.Password
		}))
	}
	return d
}

// Feed is a Torznab or RSS feed.
type Feed struct {
	// Tracker is the name of the Tracker that a feed item naming no
	// source reaches.
	Tracker     string
	AllowNoSize bool
	// Reading is how an RSS feed's items are read, from its last passing
	// Test.
	Reading searching.RSSReading
}

// Port is the ported site a native Indexer runs, the address it reaches
// the site at and its plain settings. Entry and Retired are read from the
// registry with the row, as a Definition reads its pinned summary: Entry is
// zero for a port the binary no longer carries, and Retired is set for one
// SlipStream retired because its site died.
type Port struct {
	ID      port.ID
	Address string
	Plain   map[string]string
	Entry   port.Entry
	Retired *port.Retired
}

// Site is the ported site's name.
func (p Port) Site() string {
	if p.Retired != nil {
		return p.Retired.Name
	}
	return cmp.Or(p.Entry.Name, string(p.ID))
}

func (Definition) source() {}
func (Feed) source()       {}
func (Port) source()       {}

// Secrets are an Indexer's sealed values, opened only to put on the wire.
type Secrets struct {
	// Address is a feed's whole address, which may carry a passkey.
	Address string            `json:"address,omitempty"`
	APIKey  string            `json:"apiKey,omitempty"`
	Fields  map[string]string `json:"fields,omitempty"`
}

var secretsColumn = secret.NewColumn("indexers_indexer.secrets_sealed")

// Caps are an Indexer's search modes, keyed by their t= value, each with
// the parameters it takes in the order the Indexer lists them, and its
// categories.
type Caps struct {
	Modes      map[string][]string `json:"modes"`
	Categories []newznab.ID        `json:"categories,omitempty"`
	// RecentPaging is whether the Indexer lists older uploads by offset, so
	// RSS sync can page back to where it last read.
	RecentPaging bool `json:"recentPaging,omitempty"`
}

type Timings struct {
	// Job is a fetch, Test or captcha job's deadline from when its Node
	// started it. A search job waits SearchWait, a stored setting.
	Job time.Duration `yaml:"job"`
	// Poll is the least gap between two Run calls of one job.
	Poll time.Duration `yaml:"poll"`
	// Limited is how long a limited Indexer waits when the site gave no
	// Retry-After.
	Limited time.Duration `yaml:"limited"`
	// Ladder is how long a failing Indexer backs off at each rung.
	Ladder []time.Duration `yaml:"ladder"`
	// PackageShare is the percent of the catalog's files that, once
	// changed, a refresh fetches as package.zip in place of one by one.
	PackageShare int `yaml:"package_share"`
	// CatalogRequest is how long one request to the Indexer catalog may
	// take.
	CatalogRequest time.Duration `yaml:"catalog_request"`
	// Captcha is how long a captcha attempt stays open for its answer.
	Captcha time.Duration `yaml:"captcha"`
	// KeepQueries is how long Housekeeping keeps a query row.
	KeepQueries time.Duration `yaml:"keep_queries"`
	// Unanswered is how long after its reservation Housekeeping completes
	// a query row whose job never answered as lost. It is longer than a
	// Node runs a job and keeps its answer.
	Unanswered time.Duration `yaml:"unanswered"`
	// RSSPages is how many pages one RSS fetch reads back at most.
	RSSPages int `yaml:"rss_pages"`
	// RSSPageItems is the most uploads a Searching Worker's page may hold:
	// a longer one is cut and read as a gap.
	RSSPageItems int `yaml:"rss_page_items"`
	// GUIDBytes is the longest GUID kept. A longer one is dropped, since it
	// can't be stored as a feed position.
	GUIDBytes int `yaml:"guid_bytes"`
}

func DefaultTimings() Timings {
	return Timings{
		Job: 2 * time.Minute, Poll: time.Second, Limited: time.Minute,
		Ladder: []time.Duration{
			time.Minute, 5 * time.Minute, 15 * time.Minute, 30 * time.Minute, time.Hour,
			3 * time.Hour, 6 * time.Hour, 12 * time.Hour, 24 * time.Hour,
		},
		PackageShare: 25, CatalogRequest: 2 * time.Minute, Captcha: 5 * time.Minute,
		KeepQueries: 30 * 24 * time.Hour, Unanswered: time.Hour,
		RSSPages: 10, RSSPageItems: 1000, GUIDBytes: 512,
	}
}

// Endpoints is read on the Controller only. A Worker's value is unused.
type Endpoints struct {
	// Catalog is the Indexer catalog's base address, to which SlipStream
	// adds the schema version it reads.
	Catalog endpoint.URL `yaml:"catalog"`
}

func DefaultEndpoints() Endpoints {
	return Endpoints{Catalog: endpoint.MustParseURL("https://indexers.prowlarr.com/master")}
}

type Changed struct {
	IndexerID string `json:"indexerId" format:"uuid"`
}

type StatusChanged struct {
	IndexerID string `json:"indexerId" format:"uuid"`
}

type TrackerChanged struct {
	TrackerID string `json:"trackerId" format:"uuid"`
}

// RSSChanged is a feed whose RSS position or gap changed.
type RSSChanged struct {
	IndexerID string `json:"indexerId" format:"uuid"`
}

// SettingsChanged tells Admins that the Indexer settings changed.
type SettingsChanged struct{}

type CatalogChanged struct {
	RefreshedAt *time.Time `json:"refreshedAt" doc:"Null until a refresh has read the catalog"`
}

var (
	ChangedEvent         = live.AdminEvent[Changed]("indexers.changed")
	StatusChangedEvent   = live.AdminEvent[StatusChanged]("indexers.status-changed")
	CatalogChangedEvent  = live.AdminEvent[CatalogChanged]("indexers.catalog-changed")
	SettingsChangedEvent = live.AdminEvent[SettingsChanged]("indexers.settings-changed")
	TrackersEvent        = live.AdminEvent[TrackerChanged]("trackers.changed")
	RSSChangedEvent      = live.AdminEvent[RSSChanged]("indexers.rss-changed")
)

type Publisher[T any] interface {
	Publish(ctx context.Context, v T)
}

var (
	ErrNameTaken       = errors.New("another Indexer has that name")
	ErrNoSearchingNode = errors.New("no Node has the Searching Role")
	ErrNoIndexer       = errors.New("no such Indexer")
	ErrNotSearching    = errors.New("that Node doesn't have the Searching Role")
	// ErrLate is a job that passed its deadline.
	ErrLate = errors.New("the Indexer didn't respond in time")
	// ErrAway is a line asked again while no Node may take its query.
	ErrAway = errors.New("no Node can take the Indexer's search now")
)

// UnavailableError is a call that didn't reach the Indexer's site: its
// Node's link was down, mismatched or lost the call, or the Node no longer
// holds Searching.
type UnavailableError struct {
	// Wait is true when the same call may succeed once the roster changes.
	Wait bool
	Err  error
}

func (e *UnavailableError) Error() string {
	return "the Indexer is unavailable: " + rpc.MessageOf(e.Err)
}

// Reason is the cause alone as a sentence a person reads, for a problem's
// detail or a failure's Detail, whose title already says the Indexer is
// unavailable.
func (e *UnavailableError) Reason() string {
	m := rpc.MessageOf(e.Err)
	return strings.ToUpper(m[:1]) + m[1:] + "."
}

func (e *UnavailableError) Unwrap() error { return e.Err }

// WaitError is a call the Indexer can't take now, and why: it is limited
// or failing, its home Node is away, or its job ran late.
type WaitError struct{ Outcome Outcome }

func (e *WaitError) Error() string {
	return "the Indexer can't take a request now: " + string(e.Outcome.Kind)
}

type Config struct {
	Library *storage.DB[file]
	// Sealer opens an Indexer's secrets and sessions only to put them on
	// the wire.
	Sealer *secret.Sealer
	Roster Roster
	// Searching reaches the Searching service on a Node.
	Searching func(role.NodeID) searching.Remote
	// Ports are the ported sites this build carries, the same registry
	// the Nodes run. Nil carries none.
	Ports port.Catalog
	// Types are how each Content Type is searched.
	Types map[works.TypeID]Facet
	// Works names each Content Type's Works in sentences.
	Works    *works.Works
	Changed  Publisher[Changed]
	Status   Publisher[StatusChanged]
	Catalogs Publisher[CatalogChanged]
	Trackers Publisher[TrackerChanged]
	Settings Publisher[SettingsChanged]
	// RSSChanged is told of each feed whose position or gap Saw wrote.
	RSSChanged Publisher[RSSChanged]
	// Repoints move the rows naming a Tracker when it merges into another.
	Repoints []Repoint
	// HTTP reaches the Indexer catalog from the Controller.
	HTTP      *http.Client
	Endpoints Endpoints
	// CatalogNext is when the Indexer catalog refresh runs next, zero when
	// it isn't waiting for a slot.
	CatalogNext func(context.Context) (time.Time, error)
	Timings     Timings
	// JobCap is searching's: the longest a job runs on its Node, so a
	// search query reserved longer ago is no longer in flight.
	JobCap time.Duration
	// RSS is RSS sync's cadence and whether it is on, read in r. Nil is
	// off, so RSS sync keeps no slots of any search limit.
	RSS func(ctx context.Context, r storage.Reader[file]) (every time.Duration, on bool, err error)
	// Zone is the zone of the times inside sentences. Nil is UTC.
	Zone func() *time.Location
	Log  *slog.Logger
}

type Indexers struct {
	cfg      Config
	late     background
	attempts attempts

	mu   sync.Mutex
	next chan struct{}
}

func New(cfg Config) *Indexers {
	if cfg.Ports == nil {
		cfg.Ports = port.NewRegistry(nil, nil, nil)
	}
	return &Indexers{cfg: cfg, next: make(chan struct{}), attempts: attempts{byID: map[string]attempt{}}}
}

// Changed is closed at the next change of an Indexer or its status.
func (x *Indexers) Changed() <-chan struct{} {
	x.mu.Lock()
	defer x.mu.Unlock()
	return x.next
}

func (x *Indexers) moved() {
	x.mu.Lock()
	defer x.mu.Unlock()
	close(x.next)
	x.next = make(chan struct{})
}

// Run moves the Indexers of ported sites the catalog took over, then
// keeps late jobs polled until ctx ends and waits for the ones still
// polling, which end with ctx.
func (x *Indexers) Run(ctx context.Context) error {
	if err := x.moveMoved(ctx); err != nil {
		return err
	}
	x.late.run(ctx)
	return nil
}

// background runs work on the Indexers' own context while Run runs, so a
// shutdown waits for it rather than leaking it.
type background struct {
	mu  sync.Mutex
	ctx context.Context
	wg  sync.WaitGroup
}

func (b *background) run(ctx context.Context) {
	b.mu.Lock()
	b.ctx = ctx
	b.mu.Unlock()
	<-ctx.Done()
	b.mu.Lock()
	b.ctx = nil
	b.mu.Unlock()
	b.wg.Wait()
}

// goOn runs f on Run's context, reporting false when Run isn't running.
func (b *background) goOn(f func(ctx context.Context)) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.ctx == nil {
		return false
	}
	ctx := b.ctx
	b.wg.Go(func() { f(ctx) })
	return true
}

// All reads every Indexer in r, by name. A native Indexer's Port has no
// registry entry: the Indexers' own reads fill it.
func All(ctx context.Context, r storage.Reader[file]) ([]Indexer, error) {
	rows, err := db.New(r).ListIndexers(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]Indexer, len(rows))
	for i, row := range rows {
		if out[i], err = indexerOf(row.IndexersIndexer, row.DefinitionSummary, row.DefinitionFetchedAt, row.Pasted); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// Get reads Indexer id in r, as All does: ErrNoIndexer when there is
// none.
func Get(ctx context.Context, r storage.Reader[file], id ID) (Indexer, error) {
	row, err := db.New(r).GetIndexer(ctx, id)
	if errors.Is(err, storage.ErrNoRows) {
		return Indexer{}, ErrNoIndexer
	}
	if err != nil {
		return Indexer{}, err
	}
	return indexerOf(row.IndexersIndexer, row.DefinitionSummary, row.DefinitionFetchedAt, row.Pasted)
}

func (x *Indexers) all(ctx context.Context, r storage.Reader[file]) ([]Indexer, error) {
	all, err := All(ctx, r)
	for i := range all {
		all[i] = x.ported(all[i])
	}
	return all, err
}

func (x *Indexers) get(ctx context.Context, r storage.Reader[file], id ID) (Indexer, error) {
	idx, err := Get(ctx, r, id)
	return x.ported(idx), err
}

// ported is idx with its port's registry entry, or its retired record.
func (x *Indexers) ported(idx Indexer) Indexer {
	p, ok := idx.Source.(Port)
	if !ok {
		return idx
	}
	p.Entry, _ = x.cfg.Ports.Lookup(p.ID)
	if r, ok := x.cfg.Ports.Retired(p.ID); ok {
		p.Retired = &r
	}
	idx.Source = p
	return idx
}

// indexerOf is row as an Indexer, with its pinned definition's summary,
// nil for a feed or a version that doesn't load, and whether a pasted
// cookie is stored for it.
func indexerOf(row db.IndexersIndexer, summary *string, fetched storage.Time, pasted bool) (Indexer, error) {
	idx := Indexer{
		ID: row.ID, Name: row.Name, Kind: Kind(row.Kind), Home: row.HomeNodeID, On: row.IsOn, AutoSearch: row.AutoSearch,
		RSS: row.Rss, AllowFailover: row.AllowFailover, Priority: int(row.Priority), SearchesAtOnce: int(row.SearchesAtOnce),
		QueryTimeout: time.Duration(deref(row.QueryTimeoutSeconds)) * time.Second,
		Searches:     Limit{Count: int(row.SearchLimit), Per: Window(row.SearchWindow)},
		Grabs:        Limit{Count: int(row.GrabLimit), Per: Window(row.GrabWindow)},
		Secrets:      row.SecretsSealed, FeedHost: deref(row.FeedHost), Pasted: pasted, Revision: row.Revision, Created: row.CreatedAt.Time(),
	}
	var err error
	if idx.Source, err = sourceOf(row, summary, fetched); err != nil {
		return Indexer{}, fmt.Errorf("indexer %s: %w", row.ID, err)
	}
	for _, f := range []struct {
		raw *string
		v   any
	}{{row.Categories, &idx.Categories}, {row.Media, &idx.Media}, {&row.Caps, &idx.Caps}, {&row.Notes, &idx.Notes}} {
		if f.raw == nil {
			continue
		}
		if err := decode(*f.raw, f.v); err != nil {
			return Indexer{}, fmt.Errorf("indexer %s: %w", row.ID, err)
		}
	}
	return idx, nil
}

func sourceOf(row db.IndexersIndexer, summary *string, fetched storage.Time) (Source, error) {
	switch {
	case row.DefinitionID != nil:
		var s cardigann.Summary
		if summary != nil {
			if err := decode(*summary, &s); err != nil {
				return nil, fmt.Errorf("definition summary: %w", err)
			}
		}
		d := definitionOf(*row.DefinitionID, deref(row.DefinitionSha), deref(row.BaseAddress), s)
		d.Fetched = fetched.Time()
		if err := decode(row.Plain, &d.Plain); err != nil {
			return nil, fmt.Errorf("plain: %w", err)
		}
		return d, nil
	case row.PortID != nil:
		p := Port{ID: port.ID(*row.PortID), Address: deref(row.BaseAddress)}
		if err := decode(row.Plain, &p.Plain); err != nil {
			return nil, fmt.Errorf("plain: %w", err)
		}
		return p, nil
	}
	f := Feed{Tracker: deref(row.TrackerName), AllowNoSize: row.AllowNoSize}
	if row.RssReading != nil {
		if err := decode(*row.RssReading, &f.Reading); err != nil {
			return nil, fmt.Errorf("rss reading: %w", err)
		}
	}
	return f, nil
}

// row is idx as indexers_indexer holds it.
func row(idx Indexer, updated storage.Time) (db.InsertIndexerParams, error) {
	p := db.InsertIndexerParams{
		ID: idx.ID, Name: idx.Name, Kind: string(idx.Kind), HomeNodeID: idx.Home, IsOn: idx.On, AutoSearch: idx.AutoSearch,
		Rss: idx.RSS, AllowFailover: idx.AllowFailover, Priority: int64(idx.Priority),
		SearchLimit: int64(idx.Searches.Count), SearchWindow: string(window(idx.Searches.Per)),
		GrabLimit: int64(idx.Grabs.Count), GrabWindow: string(window(idx.Grabs.Per)), SearchesAtOnce: int64(idx.SearchesAtOnce),
		QueryTimeoutSeconds: orNil(int64(idx.QueryTimeout / time.Second)), SecretsSealed: idx.Secrets, FeedHost: orNil(idx.FeedHost), Plain: "{}", Notes: "[]",
		Revision: idx.Revision, CreatedAt: storage.FromTime(idx.Created), UpdatedAt: updated,
	}
	switch s := idx.Source.(type) {
	case Definition:
		p.DefinitionID, p.DefinitionSha, p.BaseAddress = &s.ID, &s.SHA, &s.BaseAddress
		plain, err := encode(s.Plain)
		if err != nil {
			return db.InsertIndexerParams{}, err
		}
		p.Plain = *plain
	case Port:
		id := string(s.ID)
		p.PortID, p.BaseAddress = &id, &s.Address
		plain, err := encode(s.Plain)
		if err != nil {
			return db.InsertIndexerParams{}, err
		}
		p.Plain = *plain
	case Feed:
		p.TrackerName, p.AllowNoSize = orNil(s.Tracker), s.AllowNoSize
		if idx.Kind == RSS {
			reading, err := encode(s.Reading)
			if err != nil {
				return db.InsertIndexerParams{}, err
			}
			p.RssReading = reading
		}
	}
	var err error
	if p.Categories, err = encode(idx.Categories); err != nil {
		return db.InsertIndexerParams{}, err
	}
	if p.Media, err = encode(idx.Media); err != nil {
		return db.InsertIndexerParams{}, err
	}
	caps, err := json.Marshal(idx.Caps)
	if err != nil {
		return db.InsertIndexerParams{}, fmt.Errorf("encode the caps: %w", err)
	}
	p.Caps = string(caps)
	if len(idx.Notes) > 0 {
		notes, err := encode(idx.Notes)
		if err != nil {
			return db.InsertIndexerParams{}, err
		}
		p.Notes = *notes
	}
	return p, nil
}

func window(w Window) Window {
	if w == "" {
		return Hour
	}
	return w
}

// encode is v as JSON, nil for a nil slice or map.
func encode[T any](v T) (*string, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("encode %T: %w", v, err)
	}
	if string(b) == "null" {
		return nil, nil
	}
	s := string(b)
	return &s, nil
}

func decode(raw string, v any) error {
	if err := json.Unmarshal([]byte(raw), v); err != nil {
		return fmt.Errorf("decode %T: %w", v, err)
	}
	return nil
}

func deref[T any](p *T) T {
	if p == nil {
		var zero T
		return zero
	}
	return *p
}

func orNil[T comparable](v T) *T {
	var zero T
	if v == zero {
		return nil
	}
	return &v
}

// open is idx's secrets in clear.
func (x *Indexers) open(idx Indexer) (Secrets, error) {
	plain, err := x.cfg.Sealer.Open(idx.Secrets, secretsColumn.Row(idx.ID.String()))
	if err != nil {
		return Secrets{}, fmt.Errorf("indexer %s: open the secrets: %w", idx.ID, err)
	}
	var s Secrets
	err = decode(string(plain), &s)
	return s, err
}

func (x *Indexers) seal(id ID, s Secrets) (secret.Sealed, error) {
	b, err := json.Marshal(s) //nolint:gosec // G117: sealed below
	if err != nil {
		return secret.Sealed{}, fmt.Errorf("encode the secrets: %w", err)
	}
	return x.cfg.Sealer.Seal(b, secretsColumn.Row(id.String())), nil
}

func (x *Indexers) changed(ctx context.Context, id ID) {
	x.moved()
	x.cfg.Changed.Publish(ctx, Changed{IndexerID: id.String()})
}
