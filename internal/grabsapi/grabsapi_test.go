package grabsapi_test

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jatassi/slipstream/internal/api"
	"github.com/jatassi/slipstream/internal/api/ownertest"
	"github.com/jatassi/slipstream/internal/contenttype/contenttypetest"
	"github.com/jatassi/slipstream/internal/conversions"
	"github.com/jatassi/slipstream/internal/downloadclients"
	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/grabs"
	"github.com/jatassi/slipstream/internal/grabs/grabstest"
	"github.com/jatassi/slipstream/internal/grabsapi"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/imports"
	"github.com/jatassi/slipstream/internal/indexers"
	"github.com/jatassi/slipstream/internal/indexers/indexerstest"
	"github.com/jatassi/slipstream/internal/jobs"
	"github.com/jatassi/slipstream/internal/jobs/jobstest"
	"github.com/jatassi/slipstream/internal/magnet"
	"github.com/jatassi/slipstream/internal/metadata/artwork"
	"github.com/jatassi/slipstream/internal/moves"
	"github.com/jatassi/slipstream/internal/newznab"
	"github.com/jatassi/slipstream/internal/nodes"
	"github.com/jatassi/slipstream/internal/nodes/nodestest"
	"github.com/jatassi/slipstream/internal/release"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/roots"
	"github.com/jatassi/slipstream/internal/roots/rootstest"
	"github.com/jatassi/slipstream/internal/searching"
	"github.com/jatassi/slipstream/internal/secret"
	"github.com/jatassi/slipstream/internal/secret/secrettest"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/storage/storagetest"
	"github.com/jatassi/slipstream/internal/targets"
	"github.com/jatassi/slipstream/internal/trackers"
	"github.com/jatassi/slipstream/internal/transfers"
	"github.com/jatassi/slipstream/internal/works"
)

var admin identity.Admin

type discard[T any] struct{}

func (discard[T]) Publish(context.Context, T) {}

type sent[T any] chan T

func (s sent[T]) Publish(_ context.Context, v T) { s <- v }

type pipeline struct {
	g *grabs.Grabs
	c *conversions.Conversions
}

func (p pipeline) Grabs() (*grabs.Grabs, bool) { return p.g, true }

func (p pipeline) Conversions() (*conversions.Conversions, bool) { return p.c, true }

func (pipeline) Minter() (artwork.Minter, bool) {
	return artwork.NewMinter([]byte("grabsapi test key")), true
}

// terms is a Content Type's search terms, empty until set.
type terms struct{ t indexers.Terms }

func (s *terms) Expect(context.Context, storage.Reader[storage.Library], works.WorkID) (indexers.Expect, error) {
	return s.t.Expect, nil
}

func (s *terms) SearchTerms(context.Context, storage.Reader[storage.Library], works.ItemID) (indexers.Terms, error) {
	return s.t, nil
}

func (*terms) Groups(_ context.Context, _ storage.Reader[storage.Library], _ works.WorkID, items []works.ItemID) ([]indexers.Group, error) {
	return indexers.Singles(items, "The Attic"), nil
}

func (s *terms) GroupTerms(context.Context, storage.Reader[storage.Library], works.WorkID, indexers.Group) (indexers.Terms, error) {
	return s.t, nil
}

func (*terms) Categories() []newznab.ID { return newznab.Family(2000) }

// alone is a roster of one Node holding every Role.
type alone struct{ self role.NodeID }

func (a alone) Self() role.NodeID                                  { return a.self }
func (a alone) Pick(role.Name, role.NodeID) (role.NodeID, bool)    { return a.self, true }
func (a alone) Route(role.Name, role.NodeID) (role.NodeID, error)  { return a.self, nil }
func (alone) Away(role.Name, role.NodeID) (nodes.Absence, bool)    { return nodes.Absence{}, false }
func (alone) InStep(role.NodeID) bool                              { return true }
func (alone) WrittenOff(role.Name, role.NodeID) bool               { return false }
func (a alone) Holding(role.Name) []role.NodeID                    { return []role.NodeID{a.self} }
func (alone) PickOther(role.Name, role.NodeID) (role.NodeID, bool) { return role.NodeID{}, false }
func (alone) Name(role.NodeID) string                              { return "home" }
func (alone) Changed() <-chan struct{}                             { return nil }
func (alone) Touch(...role.NodeID)                                 {}
func (a alone) Holds(_ role.Name, n role.NodeID) bool              { return n == a.self }
func (alone) Retargeted(downloadclients.Retargeted)                {}
func (alone) Moved() <-chan struct{}                               { return nil }
func (alone) Sample(downloadclients.ID) (downloadclients.Sample, bool) {
	return downloadclients.Sample{}, false
}

func (alone) Touched(...downloadclients.Touched) {}

func (alone) RemoveIn(context.Context, *storage.Tx[storage.Library], []downloadclients.ID, downloadclients.RemoveReason, bool) ([]downloadclients.Result, downloadclients.Touched, error) {
	panic("nothing removes a Torrent in this test")
}

func (alone) Resolve(context.Context, role.NodeID, magnet.Link, time.Time) (downloadclients.Resolution, error) {
	panic("a .torrent link needs no metadata search")
}

type lapsing struct{ lapsed atomic.Bool }

func (*lapsing) Holds(role.Name, role.NodeID) bool { return true }
func (l *lapsing) InStep(role.NodeID) bool         { return !l.lapsed.Load() }

// atticIDs are The Attic's ids, which its Releases carry.
var atticIDs = map[string]string{"tmdbid": "1"}

// atticTerms are The Attic's search terms, item its one Item.
func atticTerms(item works.ItemID) indexers.Terms {
	return indexers.Terms{Expect: indexers.Expect{Claim: release.Claim{IDs: atticIDs}, Covers: indexers.CoversOnly(item)}, Mode: "search", Query: "The Attic"}
}

// site answers every search with a 1080p and a 720p release of The Attic,
// and every .torrent fetch with bytes that aren't bencode.
type site struct{}

func (site) ReachSolver(context.Context, searching.Solver) (int, error) {
	return 0, errors.New("the site has no Challenge solver")
}

func (site) Run(_ context.Context, job searching.Job) (searching.Poll, error) {
	var a searching.Answer
	switch job.Call.(type) {
	case searching.SearchCall:
		a.Releases = []searching.Release{
			{Title: "The.Attic.1080p.WEB", Size: 4096, Link: searching.LinkOf("https://site.test/dl/1"), Seeders: 5, IDs: atticIDs},
			{Title: "The.Attic.720p.WEB", Size: 2048, Link: searching.LinkOf("https://site.test/dl/2"), Seeders: 50, IDs: atticIDs},
		}
	case searching.FetchCall:
		a.Got = searching.Torrent{Raw: []byte("not bencode")}
	}
	return searching.Poll{Answer: &a}, nil
}

func must[T any](t *testing.T) func(T, error) T {
	return func(v T, err error) T {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
}

var stamps = regexp.MustCompile(`"\d{4}-\d{2}-\d{2}T[0-9:.]+Z"`)

func expect(t *testing.T, s *ownertest.Owner, method, path string, status int, want string) {
	t.Helper()
	code, got := s.Call(t, method, path, "")
	if got = stamps.ReplaceAllString(got, `"T"`); code != status || got != want+"\n" {
		t.Fatalf("%s %s = %d %s, want %d %s", method, path, code, got, status, want)
	}
}

// atticFixture is a Work of the fixture Content Type to search, with one
// Item, the Target HD for it and a Grabs whose Indexers ask remote. It has
// no Node, Indexer or root yet, and its terms are empty.
type atticFixture struct {
	ctx               context.Context
	lib               *storage.DB[storage.Library]
	sealer            *secret.Sealer
	home              role.NodeID
	tree, unmonitored works.Tree
	hd                targets.Target
	terms             *terms
	storageNodes      *lapsing
	xs                *indexers.Indexers
	g                 *grabs.Grabs
	changed           sent[grabs.Changed]
	searched          sent[grabs.SearchChanged]
	blocklisted       sent[grabs.BlocklistChanged]
	s                 *ownertest.Owner
	search            string
}

func searchable(t *testing.T, remote searching.Remote) *atticFixture {
	t.Helper()
	ctx := t.Context()
	lib := storagetest.Library(t, secret.Schema(), identity.Schema(), nodes.Schema(), works.Schema(), targets.Schema(),
		roots.Schema(), downloadclients.Schema(), grabs.Schema(), indexers.Schema(), trackers.Schema(), files.Schema(), conversions.Schema(), transfers.LibrarySchema(), imports.Schema())
	fx := contenttypetest.New()
	w := must[*works.Works](t)(works.Open(ctx, works.Config{
		Library: lib, Catalogs: map[works.TypeID]works.Catalog{contenttypetest.ID: fx}, Source: fx.Source(), Artwork: fx,
		Changed: discard[works.Changed]{}, TypesChanged: discard[works.ContentTypesChanged]{},
	}))
	goals := must[*targets.Targets](t)(targets.Open(ctx, targets.Config{
		Library: lib, Works: w, Types: map[works.TypeID]targets.Facet{contenttypetest.ID: fx}, Changed: discard[targets.Changed]{},
	}))
	hd := must[targets.Target](t)(goals.CreateTarget(ctx, admin, targets.Spec{Scores: targets.Scores{Increment: 1}, Name: "HD", Tiers: [][]release.Quality{{release.WEBDL1080p}}, Cutoff: release.WEBDL1080p}))
	standard := must[targets.Profile](t)(goals.CreateProfile(ctx, admin, targets.ProfileSpec{
		Name: "Standard", ContentType: contenttypetest.ID, Entries: []targets.Entry{{Target: hd.ID, Sourcing: targets.Download}},
	}))
	must[targets.Profile](t)(goals.MakeDefault(ctx, admin, standard.ID))
	assign := func(ctx context.Context, tx *storage.Tx[storage.Library], w works.Summary) error {
		if err := targets.Assign(ctx, tx, w, nil); err != nil {
			return err
		}
		return roots.Assign(ctx, tx, w, nil)
	}
	attic := works.Fetched{Label: "The Attic", Children: []works.Entry{
		{Key: "b1", Label: "Winter", Children: []works.Entry{{Key: "c1", Label: "Scarf"}}},
	}}
	fx.Put("w1", contenttypetest.Record{Tree: attic})
	fx.Put("w2", contenttypetest.Record{Tree: attic})
	tree, _, err := w.Add(ctx, admin, contenttypetest.ID, "w1", works.Adding{Monitor: true, Also: assign})
	if err != nil {
		t.Fatal(err)
	}
	unmonitored, _, err := w.Add(ctx, admin, contenttypetest.ID, "w2", works.Adding{Also: assign})
	if err != nil {
		t.Fatal(err)
	}
	terms := &terms{}
	changed, searched, blocklisted := make(sent[grabs.Changed], 4), make(sent[grabs.SearchChanged], 4), make(sent[grabs.BlocklistChanged], 4)
	sealer := secrettest.Sealer(t)
	home := storage.NewUUID()
	roster := alone{role.NodeID{UUID: home}}
	storageNodes := &lapsing{}
	shelves := rootstest.Config(t, lib, contenttypetest.ID)
	shelves.Roster = storageNodes
	library, err := roots.Open(ctx, shelves)
	if err != nil {
		t.Fatal(err)
	}
	xs := indexers.New(indexers.Config{
		Library: lib, Sealer: sealer, Roster: roster, Searching: func(role.NodeID) searching.Remote { return remote },
		Types: map[works.TypeID]indexers.Facet{contenttypetest.ID: terms}, Works: w,
		Changed: discard[indexers.Changed]{}, Status: discard[indexers.StatusChanged]{}, Trackers: discard[indexers.TrackerChanged]{}, Timings: indexers.DefaultTimings(), Log: slog.New(slog.DiscardHandler),
	})
	router := downloadclients.Router{Roster: roster, Routes: trackers.Routing{Roster: roster}}
	shelf, err := files.Open(ctx, files.Config{Library: lib, Targets: goals, Grabs: imports.Cells{Grabs: grabs.GrabCells{InStep: func(role.NodeID) bool { return true }, Router: router}}, Today: time.Now})
	if err != nil {
		t.Fatal(err)
	}
	g := grabs.New(grabs.Config{
		Library: lib, Sealer: sealer, Works: w, Targets: goals, Files: shelf,
		Indexers: xs,
		Terms:    map[works.TypeID]indexers.Facet{contenttypetest.ID: terms}, Names: map[works.TypeID]release.Names{contenttypetest.ID: fx},
		Roster: roster, Downloads: roster, Roots: library, Imports: imports.GrabImports{},
		Router:  router,
		Timings: grabs.DefaultTimings(), Today: time.Now, Rand: rand.New(rand.NewPCG(1, 2)), //nolint:gosec // seeded on purpose so tests replay
		Changed: changed, SearchChanged: searched, FilesChanged: discard[files.Changed]{}, BlocklistChanged: blocklisted,
		QueueChanged: discard[grabs.QueueChanged]{},
		Tasks:        &grabstest.StoredCadences{}, GapCap: grabs.NoGapCap, Waits: grabs.NoneWait,
		Reconciling: notReconciling,
		Gate:        jobs.Gate{Reconciling: notReconciling, Updating: jobstest.Hold()},
		Log:         slog.New(slog.DiscardHandler),
		History:     grabstest.History(),
	})
	return &atticFixture{
		ctx: ctx, lib: lib, sealer: sealer, home: role.NodeID{UUID: home}, tree: tree, unmonitored: unmonitored, hd: hd, terms: terms,
		storageNodes: storageNodes, xs: xs, g: g, changed: changed, searched: searched, blocklisted: blocklisted,
		s: ownertest.Serve(t, lib, func(r *api.Router) {
			grabsapi.Routes(r, pipeline{g, conversions.New(conversions.Config{Library: lib, Moves: moves.FilesHooks{}})})
		}), search: "/api/v1/works/" + tree.ID.String() + "/search",
	}
}

// running runs the Grabs until the test ends.
func (f *atticFixture) running(t *testing.T) {
	runCtx, stop := context.WithCancel(f.ctx)
	ran := make(chan error)
	go func() { ran <- f.g.Run(runCtx) }()
	t.Cleanup(func() {
		stop()
		if err := <-ran; err != nil {
			t.Error(err)
		}
	})
}

func TestSearchingAWorkAnswersEachProblemThenGrabs(t *testing.T) {
	f := searchable(t, site{})
	ctx, lib, sealer, home, tree, hd, s, search, changed, searched := f.ctx, f.lib, f.sealer, f.home.UUID, f.tree, f.hd, f.s, f.search, f.changed, f.searched
	indexer := indexers.ID{UUID: storage.NewUUID()}

	expect(t, s, http.MethodGet, "/api/v1/grabs", http.StatusOK, `{"grabs":[]}`)
	expect(t, s, http.MethodGet, "/api/v1/grabs/"+storage.NewUUID().String(), http.StatusNotFound,
		`{"status":404,"code":"grab_not_found","title":"No Grab has that id"}`)
	ofIndexer := "/api/v1/indexers/" + indexer.String() + "/grabs"
	expect(t, s, http.MethodGet, ofIndexer, http.StatusNotFound,
		`{"status":404,"code":"indexer_not_found","title":"No Indexer has that id"}`)
	none := storage.NewUUID().String()
	expect(t, s, http.MethodPost, "/api/v1/works/"+none+"/search", http.StatusNotFound,
		`{"status":404,"code":"work_not_found","title":"No Work has that id"}`)
	expect(t, s, http.MethodGet, "/api/v1/works/"+none+"/searches", http.StatusNotFound,
		`{"status":404,"code":"work_not_found","title":"No Work has that id"}`)
	expect(t, s, http.MethodPost, search, http.StatusConflict,
		`{"status":409,"code":"not_searchable","title":"The Work's Content Type can't be searched"}`)
	f.terms.t = atticTerms(f.tree.Items[0].ID)
	expect(t, s, http.MethodPost, search, http.StatusConflict,
		`{"status":409,"code":"no_indexer","title":"No Indexer is set up"}`)

	err := lib.Write(ctx, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		if err := nodestest.Insert(ctx, tx, role.NodeID{UUID: home}, "home"); err != nil {
			return err
		}
		return indexerstest.Torznab(ctx, tx, sealer, indexer, "Fixture Site", role.NodeID{UUID: home}, "https://site.test/api", "k")
	})
	if err != nil {
		t.Fatal(err)
	}
	expect(t, s, http.MethodPost, search, http.StatusConflict,
		`{"status":409,"code":"no_root","title":"The Work's Content Type has no library root"}`)
	rootstest.Root(t, lib, role.NodeID{UUID: home}, contenttypetest.ID, t.TempDir())
	f.storageNodes.lapsed.Store(true)
	expect(t, s, http.MethodPost, search, http.StatusConflict,
		`{"status":409,"code":"root_unreachable","title":"SlipStream can't put new files in this library root now","detail":"home is offline, so SlipStream can't put new files in its library root."}`)
	f.storageNodes.lapsed.Store(false)
	expect(t, s, http.MethodPost, "/api/v1/works/"+f.unmonitored.ID.String()+"/search", http.StatusConflict,
		`{"status":409,"code":"nothing_wanted","title":"Nothing to search for. Every monitored, released file meets its Target or is downloading."}`)

	group := indexers.ItemGroup(tree.Items[0].ID)
	for _, state := range []string{"queued", "merged"} {
		if code, body := s.Call(t, http.MethodPost, search, ""); code != http.StatusAccepted || body != `{"groups":[{"key":"`+string(group)+`","label":"The Attic","itemIds":["`+tree.Items[0].ID.String()+`"],"state":"`+state+`"}]}`+"\n" {
			t.Fatalf("searchWork = %d %s, want 202 with the Item's group %s", code, body, state)
		}
	}
	expect(t, s, http.MethodGet, search+"es", http.StatusOK, `{"searches":[]}`)
	var queued string
	if err := lib.QueryRowContext(ctx, `SELECT group_key || ' ' || lane || ' ' || trigger || ' ' || include_gone FROM grabs_due`).Scan(&queued); err != nil ||
		queued != string(group)+" 10 search 1" {
		t.Fatalf("the press queued %q (%v), want the Item's group %s in the now lane with gone cells", queued, err, group)
	}
	expect(t, s, http.MethodGet, "/api/v1/searches/"+none+"/releases", http.StatusNotFound,
		`{"status":404,"code":"search_not_found","title":"No search run has that id"}`)

	f.running(t)
	started := <-searched
	if finished := <-searched; finished != started || started.WorkID != tree.ID.String() {
		t.Fatalf("grabs.search-changed = %+v then %+v, want one run of the Work starting then finishing", started, finished)
	}
	run, item := started.SearchID, tree.Items[0].ID.String()
	run1 := `{"id":"` + run + `","groupKey":"` + string(group) + `","groupLabel":null,"lane":"now","trigger":"search","itemIds":["` + item + `"],"startedAt":"T","indexers":[{"indexerId":"` + indexer.String() + `","name":"Fixture Site",`
	grab := (<-changed).GrabID
	if failed := <-changed; failed.GrabID != grab || failed.WorkID != tree.ID.String() {
		t.Fatalf("grabs.changed = %+v, want the Grab %s failing", failed, grab)
	}
	expect(t, s, http.MethodGet, search+"es", http.StatusOK,
		`{"searches":[`+run1+`"outcome":"found","releases":2,"sentence":"Found 2 Releases"}],"finishedAt":"T","outcome":"grabbed","candidates":2,`+
			`"grabs":1,"grabIds":["`+grab+`"],"notes":[{"code":"size_not_checked","targetId":"`+hd.ID.String()+`","soft":false}]}]}`)
	attic := `"indexerId":"` + indexer.String() + `","indexerName":"Fixture Site",`
	scored := `"covers":["` + item + `"],"scores":[{"targetId":"` + hd.ID.String() + `","score":0}],"formatIds":[],`
	expect(t, s, http.MethodGet, "/api/v1/searches/"+run+"/releases", http.StatusOK, `{"releases":[`+
		`{"position":0,"title":"The.Attic.1080p.WEB","facts":{"quality":"webdl-1080p"},`+attic+`"size":4096,"seeders":5,"outcome":"grabbed","rank":1,"copyOf":null,`+
		scored+`"reasons":[{"code":"size_not_checked","targetId":"`+hd.ID.String()+`","soft":false,`+
		`"words":"Its size isn't checked at HD because its name has no size or the runtime is unknown."}],"lostAt":null},`+
		`{"position":1,"title":"The.Attic.720p.WEB","facts":{"quality":"webdl-720p"},`+attic+`"size":2048,"seeders":50,"outcome":"refused","rank":null,"copyOf":null,`+
		scored+`"reasons":[{"code":"quality_not_in_target","targetId":"`+hd.ID.String()+`","value":"webdl-720p","soft":false,"words":"HD doesn't accept WEBDL-720p."}],"lostAt":null}]}`)
	reached, err := f.xs.Trackers(ctx, admin)
	if err != nil || len(reached) != 1 || reached[0].Name != "Fixture Site" {
		t.Fatalf("Trackers = %+v, %v; want the Fixture Site one the Grab reached", reached, err)
	}
	want := `{"id":"` + grab + `","workId":"` + tree.ID.String() + `","items":["` + item + `"],"edition":"any","targetIds":["` + hd.ID.String() + `"],` +
		`"targets":[{"targetId":"` + hd.ID.String() + `","itemId":"` + item + `","forced":false,"settled":null}],"releaseTitle":"The.Attic.1080p.WEB","releaseFacts":{"quality":"webdl-1080p"},"releaseSize":4096,"indexerId":"` + indexer.String() + `",` +
		`"trackerId":"` + reached[0].ID.String() + `","nodeId":"` + home.String() + `","fetchNodeId":null,"torrentId":null,"downloadClient":null,"infoHash":null,` +
		`"stage":"failed","inFlight":false,"failure":{"stage":"fetching","code":"torrent_invalid","message":"The Indexer sent a .torrent file SlipStream can't read.","cause":"SlipStream can't read the release's .torrent file, or the metadata peers sent for its magnet link.","recovery":"Search again to pick another release.","needsYou":false,"current":true},"import":null,` +
		`"history":[{"stage":"fetching","at":"T"},{"stage":"failed","at":"T"}],"createdAt":"T","source":"search","searchId":"` + run + `","foundBy":"search","rssIndexerName":null,"chosenBecause":null,"grabbedBy":null,"manualSearchId":null,` +
		`"overrides":[],"actions":{"cancel":false,"blocklistable":false,"sendTo":false},"conversion":null}`
	expect(t, s, http.MethodGet, "/api/v1/grabs/"+grab, http.StatusOK, want)
	expect(t, s, http.MethodGet, "/api/v1/grabs", http.StatusOK, `{"grabs":[`+want+`]}`)
	expect(t, s, http.MethodGet, ofIndexer, http.StatusOK, `{"grabs":[`+want+`],"nextOffset":null}`)
	expect(t, s, http.MethodGet, ofIndexer+"?offset=1", http.StatusOK, `{"grabs":[],"nextOffset":null}`)
}

type failedGrab struct {
	ID        string `json:"id"`
	IndexerID string `json:"indexerId"`
	Stage     string `json:"stage"`
	Failure   struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"failure"`
}

// failed reads the Grabs at each grabs.changed until n of them failed,
// and returns them by Indexer.
func (f *atticFixture) failed(t *testing.T, n int) map[string]failedGrab {
	t.Helper()
	for {
		<-f.changed
		_, got := f.s.Call(t, http.MethodGet, "/api/v1/grabs", "")
		var list struct {
			Grabs []failedGrab `json:"grabs"`
		}
		if err := json.Unmarshal([]byte(got), &list); err != nil {
			t.Fatal(err)
		}
		byIndexer := map[string]failedGrab{}
		for _, g := range list.Grabs {
			if g.Stage == "failed" {
				byIndexer[g.IndexerID] = g
			}
		}
		if len(byIndexer) == n {
			return byIndexer
		}
	}
}

// mirrors answers each Indexer's search with its own 1080p Release, which
// carries The Attic's ids when its title names The Attic, a fetch from
// stopped with a refused account, and any other fetch with bytes that
// aren't bencode.
type mirrors struct {
	titles  map[string]string
	stopped string
}

func (mirrors) ReachSolver(context.Context, searching.Solver) (int, error) {
	return 0, errors.New("the mirrors have no Challenge solver")
}

func (m mirrors) Run(_ context.Context, job searching.Job) (searching.Poll, error) {
	var a searching.Answer
	switch job.Call.(type) {
	case searching.SearchCall:
		r := searching.Release{Title: m.titles[job.Indexer], Size: 4096, Link: searching.LinkOf("https://site.test/dl/" + job.Indexer), Seeders: 5}
		if strings.HasPrefix(r.Title, "The.Attic.") {
			r.IDs = atticIDs
		}
		a.Releases = []searching.Release{r}
	case searching.FetchCall:
		if job.Indexer == m.stopped {
			a.Outcome = &searching.Stopped{Cause: searching.AccountRefused, Text: "Account suspended"}
		} else {
			a.Got = searching.Torrent{Raw: []byte("not bencode")}
		}
	}
	return searching.Poll{Answer: &a}, nil
}

// mirrored searches The Attic across Better Site, at priority 10 with
// edit, listing betterTitle, and Other Site listing otherTitle. A fetch
// from Better Site has its account refused when stops. The first failed
// Grab stops its cell, so a failure leaves the press's run the only one.
func mirrored(t *testing.T, betterTitle, otherTitle string, stops bool, edit indexers.Edit) (f *atticFixture, better, other indexers.ID) {
	t.Helper()
	better, other = indexers.ID{UUID: storage.NewUUID()}, indexers.ID{UUID: storage.NewUUID()}
	m := mirrors{titles: map[string]string{better.String(): betterTitle, other.String(): otherTitle}}
	if stops {
		m.stopped = better.String()
	}
	f = searchable(t, m)
	f.terms.t = atticTerms(f.tree.Items[0].ID)
	err := f.lib.Write(f.ctx, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		if err := nodestest.Insert(ctx, tx, f.home, "home"); err != nil {
			return err
		}
		if err := indexerstest.Torznab(ctx, tx, f.sealer, better, "Better Site", f.home, "https://site.test/api", "k"); err != nil {
			return err
		}
		return indexerstest.Torznab(ctx, tx, f.sealer, other, "Other Site", f.home, "https://site.test/api", "k")
	})
	if err != nil {
		t.Fatal(err)
	}
	edit.Priority = new(10)
	if _, err := f.xs.Update(f.ctx, admin, better, edit, indexers.Typed{}); err != nil {
		t.Fatal(err)
	}
	rootstest.Root(t, f.lib, f.home, contenttypetest.ID, t.TempDir())
	if code, body := f.s.Call(t, http.MethodPatch, "/api/v1/search-settings", `{"values":{"search.stopCount":1}}`); code != http.StatusOK {
		t.Fatalf("updateSearchSettings = %d %s, want 200", code, body)
	}
	return f, better, other
}

func (f *atticFixture) searchAttic(t *testing.T) {
	t.Helper()
	code, body := f.s.Call(t, http.MethodPost, f.search, "")
	if code != http.StatusAccepted {
		t.Fatalf("searchWork = %d %s, want 202", code, body)
	}
	f.running(t)
}

type searchRun struct {
	ID         string   `json:"id"`
	Outcome    string   `json:"outcome"`
	Candidates int      `json:"candidates"`
	GrabIDs    []string `json:"grabIds"`
}

// onlyRun is the one search run of The Attic.
func (f *atticFixture) onlyRun(t *testing.T) searchRun {
	t.Helper()
	_, got := f.s.Call(t, http.MethodGet, f.search+"es", "")
	var runs struct {
		Searches []searchRun `json:"searches"`
	}
	if err := json.Unmarshal([]byte(got), &runs); err != nil || len(runs.Searches) != 1 {
		t.Fatalf("listSearches = %s, %v; want one run", got, err)
	}
	return runs.Searches[0]
}

func (f *atticFixture) onlyRunID(t *testing.T) string {
	t.Helper()
	return f.onlyRun(t).ID
}

type listedRelease struct {
	Title   string          `json:"title"`
	Outcome string          `json:"outcome"`
	Reasons json.RawMessage `json:"reasons"`
}

// releases is the Releases run lists.
func (f *atticFixture) releases(t *testing.T, run string) []listedRelease {
	t.Helper()
	_, got := f.s.Call(t, http.MethodGet, "/api/v1/searches/"+run+"/releases", "")
	var list struct {
		Releases []listedRelease `json:"releases"`
	}
	if err := json.Unmarshal([]byte(got), &list); err != nil {
		t.Fatalf("listSearchReleases = %s, %v", got, err)
	}
	return list.Releases
}

// outcomes is each Release run lists and its outcome, in its order.
func (f *atticFixture) outcomes(t *testing.T, run string) []string {
	t.Helper()
	var out []string
	for _, r := range f.releases(t, run) {
		out = append(out, r.Title+" "+r.Outcome)
	}
	return out
}

func TestAGrabDroppedAtFetchingRerunsTheDecisionOverTheKeptReleases(t *testing.T) {
	f, stopping, other := mirrored(t, "The.Attic.1080p.WEB-STOP", "The.Attic.1080p.WEB-GO", true, indexers.Edit{})
	f.searchAttic(t)
	failed := f.failed(t, 2)
	dropped, rerun := failed[stopping.String()], failed[other.String()]
	if dropped.Failure.Code != "indexer_stopped" || dropped.Failure.Message != "The Indexer stopped searching before SlipStream fetched the .torrent file." || rerun.Failure.Code != "torrent_invalid" {
		t.Fatalf("the Grabs are %+v, want Better Site's dropped indexer_stopped and Other Site's from the rerun", failed)
	}
	if r := f.onlyRun(t); r.Outcome != "grabbed" || r.Candidates != 2 || !slices.Equal(r.GrabIDs, []string{rerun.ID}) {
		t.Fatalf("the run is %+v, want grabbed of 2 candidates with the rerun's Grab %s", r, rerun.ID)
	}
	var kept int
	if err := f.lib.QueryRowContext(f.ctx, `SELECT count(*) FROM grabs_release WHERE release IS NOT NULL OR link_sealed IS NOT NULL`).Scan(&kept); err != nil || kept != 0 {
		t.Fatalf("grabs_release keeps %d Releases for a rerun (%v) once the rerun's Grab failed, want none", kept, err)
	}
	if got, want := f.outcomes(t, f.onlyRunID(t)), []string{"The.Attic.1080p.WEB-STOP not_taken", "The.Attic.1080p.WEB-GO grabbed"}; !slices.Equal(got, want) {
		t.Fatalf("the run's Releases are %q, want %q: the dropped Release its Indexer stopped, ranked above the rerun's Grab", got, want)
	}
}

// TestASearchTakesTheSameReleaseFromAnotherIndexerWhenTheBetterOneIsAtItsGrabLimit
// has both Indexers list one Release, counted once from Better Site, whose
// one grab a day is taken: the search grabs Other Site's copy.
func TestASearchTakesTheSameReleaseFromAnotherIndexerWhenTheBetterOneIsAtItsGrabLimit(t *testing.T) {
	f, better, other := mirrored(t, "The.Attic.1080p.WEB", "The.Attic.1080p.WEB", false, indexers.Edit{Grabs: &indexers.Limit{Count: 1, Per: indexers.Day}})
	err := f.lib.Write(f.ctx, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		_, err := f.xs.Take(ctx, tx, indexers.Release{Indexer: better, Release: searching.Release{Link: searching.LinkOf("https://site.test/dl/earlier")}})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	f.searchAttic(t)
	failed := f.failed(t, 1)
	if g, ok := failed[other.String()]; !ok || g.Failure.Code != "torrent_invalid" {
		t.Fatalf("the Grabs are %+v, want Other Site's copy grabbed", failed)
	}
	if r := f.onlyRun(t); r.Outcome != "grabbed" || r.Candidates != 1 {
		t.Fatalf("the run is %+v, want grabbed of 1 candidate", r)
	}
}

// spring covers item with every title but one naming Spring, which is
// another Item.
func spring(item works.ItemID) func(release.Name) []works.ItemID {
	return func(n release.Name) []works.ItemID {
		if strings.Contains(n.Titles[0], ".Spring.") {
			return nil
		}
		return []works.ItemID{item}
	}
}

func TestASearchWithinLevelsAndItemsSearchesOnlyThem(t *testing.T) {
	f, _, _ := mirrored(t, "The.Attic.1080p.WEB", "The.Attic.1080p.WEB", false, indexers.Edit{})
	invalid := func(at, message string) string {
		return `{"status":422,"code":"invalid","title":"Some fields have values SlipStream can't accept","detail":"` + message + `","errors":[{"location":"` + at + `","message":"` + message + `"}]}` + "\n"
	}
	for _, tc := range []struct{ name, body, want string }{
		{"no id", `{"levelIds":[],"itemIds":[]}`, invalid("body.levelIds", "Send at least one level or Item id, or leave the body out to search the whole Work.")},
		{"another Work's Item", `{"levelIds":[],"itemIds":["` + f.unmonitored.Items[0].ID.String() + `"]}`, invalid("body.itemIds[0]", "The Work has no Item with that id.")},
		{"another Work's level", `{"levelIds":["` + f.unmonitored.Levels[0].ID.String() + `"],"itemIds":[]}`, invalid("body.levelIds[0]", "The Work has no level with that id.")},
	} {
		if code, got := f.s.Call(t, http.MethodPost, f.search, tc.body); code != http.StatusUnprocessableEntity || got != tc.want {
			t.Fatalf("searchWork with %s = %d %s, want 422 %s", tc.name, code, got, tc.want)
		}
	}
	for _, tc := range []struct{ body, state string }{
		{`{"levelIds":["` + f.tree.Levels[0].ID.String() + `"],"itemIds":[]}`, "queued"},
		{`{"levelIds":[],"itemIds":["` + f.tree.Items[0].ID.String() + `"]}`, "merged"},
	} {
		code, got := f.s.Call(t, http.MethodPost, f.search, tc.body)
		if want := `{"groups":[{"key":"` + string(indexers.ItemGroup(f.tree.Items[0].ID)) + `","label":"The Attic","itemIds":["` + f.tree.Items[0].ID.String() + `"],"state":"` + tc.state + `"}]}` + "\n"; code != http.StatusAccepted || got != want {
			t.Fatalf("searchWork with %s = %d %s, want 202 %s", tc.body, code, got, want)
		}
	}
}

func TestSightingNeedsCoverage(t *testing.T) {
	f, _, _ := mirrored(t, "The.Attic.1080p.WEB", "The.Attic.Spring.Extended.1080p.WEB", false, indexers.Edit{})
	f.terms.t.Covers = spring(f.tree.Items[0].ID)
	f.searchAttic(t)
	f.failed(t, 1)
	var seen map[works.ItemID][]release.CutKey
	err := f.lib.Read(f.ctx, func(ctx context.Context, r storage.Reader[storage.Library]) error {
		var err error
		seen, err = targets.SeenIn(ctx, r, works.Only([]works.ItemID{f.tree.Items[0].ID}))
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := seen[f.tree.Items[0].ID]; !slices.Equal(got, []release.CutKey{release.Standard}) {
		t.Fatalf("the Item's sighted cuts are %v, want only the standard cut of the release that covers it, not Spring's Extended", got)
	}
}

func TestARefusalSaysWhetherAManualSearchCanGrabPastIt(t *testing.T) {
	f, _, _ := mirrored(t, "The.Attic.1080p.WEB", "Another.Film.1080p.WEB", false, indexers.Edit{})
	f.searchAttic(t)
	f.failed(t, 1)
	var refused []string
	for _, r := range f.releases(t, f.onlyRunID(t)) {
		if r.Outcome == "refused" {
			refused = append(refused, r.Title+" "+string(r.Reasons))
		}
	}
	want := `Another.Film.1080p.WEB [{"code":"wrong_title","value":"Another.Film.1080p.WEB","soft":true,"words":"Its name is for Another.Film.1080p.WEB, a different shelf."},` +
		`{"code":"size_not_checked","targetId":"` + f.hd.ID.String() + `","soft":false,` +
		`"words":"Its size isn't checked at HD because its name has no size or the runtime is unknown."}]`
	if !slices.Equal(refused, []string{want}) {
		t.Fatalf("the run refused %q, want another film's release as a soft wrong_title in words, judged at the cell: %s", refused, want)
	}
}

// TestALaterRunOfAnItemPrunesItsEarlierRun searches The Attic twice. Each
// Grab fails at fetching, so the Item is wanted again, and the first run's
// Grab no longer holds it.
func TestALaterRunOfAnItemPrunesItsEarlierRun(t *testing.T) {
	f, better, _ := mirrored(t, "The.Attic.1080p.WEB", "The.Attic.720p.WEB", false, indexers.Edit{})
	f.searchAttic(t)
	f.failed(t, 1)
	first := f.onlyRunID(t)
	want := []string{"The.Attic.1080p.WEB grabbed", "The.Attic.720p.WEB refused"}
	if got := f.outcomes(t, first); !slices.Equal(got, want) {
		t.Fatalf("the first run lists %q, want %q", got, want)
	}
	if code, body := f.s.Call(t, http.MethodPost, f.search, ""); code != http.StatusAccepted {
		t.Fatalf("searchWork = %d %s, want 202", code, body)
	}
	for {
		<-f.changed
		var failed int
		if err := f.lib.QueryRowContext(f.ctx, `SELECT count(*) FROM grabs_grab WHERE stage = 'failed' AND indexer_id = ?`, better.UUID).Scan(&failed); err != nil {
			t.Fatal(err)
		}
		if failed == 2 {
			break
		}
	}
	_, got := f.s.Call(t, http.MethodGet, f.search+"es", "")
	var runs struct {
		Searches []searchRun `json:"searches"`
	}
	if err := json.Unmarshal([]byte(got), &runs); err != nil || len(runs.Searches) != 1 || runs.Searches[0].ID == first {
		t.Fatalf("listSearches = %s, %v; want only the second run", got, err)
	}
	if got := f.outcomes(t, runs.Searches[0].ID); !slices.Equal(got, want) {
		t.Fatalf("the second run lists %q, want %q", got, want)
	}
	if code, _ := f.s.Call(t, http.MethodGet, "/api/v1/searches/"+first+"/releases", ""); code != http.StatusNotFound {
		t.Fatalf("the first run's Releases answer %d once the second finished, want 404", code)
	}
	var rows int
	if err := f.lib.QueryRowContext(f.ctx, `SELECT count(*) FROM grabs_release`).Scan(&rows); err != nil || rows != 2 {
		t.Fatalf("grabs_release holds %d rows (%v), want the latest run's 2", rows, err)
	}
}

func TestRerunRedecidesWithCoverage(t *testing.T) {
	f, stopping, _ := mirrored(t, "The.Attic.1080p.WEB-STOP", "The.Attic.Spring.1080p.WEB", true, indexers.Edit{})
	f.terms.t.Covers = spring(f.tree.Items[0].ID)
	f.searchAttic(t)
	if g, ok := f.failed(t, 1)[stopping.String()]; !ok || g.Failure.Code != "indexer_stopped" {
		t.Fatalf("the failed Grab is %+v, want Better Site's dropped indexer_stopped", g)
	}
	if r := f.onlyRun(t); r.Outcome != "nothing_acceptable" || len(r.GrabIDs) != 0 {
		t.Fatalf("the run after the rerun is %+v, want nothing acceptable: the kept release names Spring, another Item", r)
	}
}

func TestSendToTakesExactlyOneClient(t *testing.T) {
	f := searchable(t, site{})
	path := "/api/v1/grabs/" + storage.NewUUID().String() + "/send-to"
	invalid := `{"status":422,"code":"invalid","title":"Some fields have values SlipStream can't accept",` +
		`"errors":[{"location":"body","message":"Send exactly one of clientId and builtInOn."}]}`
	for _, body := range []string{`{}`, `{"clientId":"` + storage.NewUUID().String() + `","builtInOn":"` + f.home.String() + `"}`} {
		f.s.Expect(t, http.MethodPost, path, body, http.StatusUnprocessableEntity, invalid)
	}
	f.s.Expect(t, http.MethodPost, path, `{"builtInOn":"`+f.home.String()+`"}`, http.StatusNotFound,
		`{"status":404,"code":"grab_not_found","title":"No Grab has that id"}`)
}

// notReconciling is a Controller that is never Reconciling.
func notReconciling(context.Context, storage.Reader[storage.Library]) (bool, error) {
	return false, nil
}
