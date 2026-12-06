package shellapi_test

import (
	"context"
	"log/slog"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/jatassi/slipstream/internal/api"
	"github.com/jatassi/slipstream/internal/api/ownertest"
	"github.com/jatassi/slipstream/internal/contenttype/contenttypetest"
	"github.com/jatassi/slipstream/internal/conversions"
	"github.com/jatassi/slipstream/internal/downloadclients"
	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/grabs"
	"github.com/jatassi/slipstream/internal/health"
	"github.com/jatassi/slipstream/internal/history"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/imports"
	"github.com/jatassi/slipstream/internal/indexers"
	"github.com/jatassi/slipstream/internal/link"
	"github.com/jatassi/slipstream/internal/live"
	"github.com/jatassi/slipstream/internal/moves"
	"github.com/jatassi/slipstream/internal/node/surface"
	"github.com/jatassi/slipstream/internal/nodes"
	"github.com/jatassi/slipstream/internal/nodes/nodestest"
	"github.com/jatassi/slipstream/internal/notifications"
	"github.com/jatassi/slipstream/internal/reconciling"
	"github.com/jatassi/slipstream/internal/requests"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/roots"
	"github.com/jatassi/slipstream/internal/secret"
	"github.com/jatassi/slipstream/internal/shellapi"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/storage/storagetest"
	"github.com/jatassi/slipstream/internal/subtitles"
	"github.com/jatassi/slipstream/internal/targets"
	"github.com/jatassi/slipstream/internal/transfers"
	"github.com/jatassi/slipstream/internal/works"
)

type discard[T any] struct{}

func (discard[T]) Publish(context.Context, T) {}

type shell struct {
	g  *grabs.Grabs
	n  *nodes.Service
	c  *downloadclients.Clients
	h  *health.Health
	im *imports.Imports
	rc *reconciling.Service
	cv *conversions.Conversions
	rq *requests.Requests
	sb *subtitles.Subtitles
}

// requestsOn is Requests over lib, running until the test ends.
func requestsOn(t *testing.T, lib *storage.DB[storage.Library]) *requests.Requests {
	t.Helper()
	hub := live.NewHub(surface.Events)
	t.Cleanup(hub.Close)
	rq := requests.New(requests.Config{Library: lib, Hub: hub, Mine: requests.MyChangedEvent.Bind(hub), Listed: requests.ListedEvent.Bind(hub), Timings: requests.Timings{Settle: 2 * time.Second}, Clock: time.Now, Zone: func() *time.Location { return time.UTC }, Log: slog.New(slog.DiscardHandler)})
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- rq.Run(ctx) }()
	t.Cleanup(func() {
		cancel()
		if err := <-done; err != nil {
			t.Errorf("Requests stopped with %v", err)
		}
	})
	return rq
}

// subtitlesOn is Subtitles over lib, which nothing runs.
func subtitlesOn(t *testing.T, lib *storage.DB[storage.Library]) *subtitles.Subtitles {
	t.Helper()
	sb, err := subtitles.Open(t.Context(), subtitles.Config{Library: lib})
	if err != nil {
		t.Fatal(err)
	}
	return sb
}

func (s shell) Grabs() (*grabs.Grabs, bool)                       { return s.g, true }
func (s shell) Nodes() (*nodes.Service, bool)                     { return s.n, true }
func (s shell) DownloadClients() (*downloadclients.Clients, bool) { return s.c, true }
func (s shell) Health() (*health.Health, bool)                    { return s.h, true }
func (s shell) Imports() (*imports.Imports, bool)                 { return s.im, true }
func (s shell) Reconciling() (*reconciling.Service, bool)         { return s.rc, true }
func (s shell) Conversions() (*conversions.Conversions, bool)     { return s.cv, true }
func (s shell) Requests() (*requests.Requests, bool)              { return s.rq, true }
func (s shell) Subtitles() (*subtitles.Subtitles, bool)           { return s.sb, true }

type unlinked struct{}

func (unlinked) State(link.Key) link.State                    { return link.Down{} }
func (unlinked) Subscribe(context.Context) <-chan link.Change { return nil }
func (unlinked) Advertised() (link.Addresses, bool)           { return link.Addresses{}, false }
func (unlinked) Reset(link.Key)                               {}
func (unlinked) Keep(link.Target)                             {}
func (unlinked) Drop(link.Key)                                {}
func (unlinked) Invite(context.Context, link.Target) error    { return nil }
func (unlinked) Stats(link.Key) (link.Stats, bool)            { return link.Stats{}, false }
func (unlinked) LaneBytes(link.Key) link.Stats                { return link.Stats{} }

// seed inserts one Grab in stage, with the columns the stage's CHECKs ask
// for, against the one Item in the library.
const seed = `INSERT INTO grabs_grab (id, work_id, item_id, edition, source, node_id,
	release_title, release_size, release_magnet, stage, torrent_id, failure_code, created_at, updated_at)
SELECT ?, work_id, id, 'standard', 'search', ?, 'The.Attic.1080p.WEB', 4096, 'magnet:?xt=urn:btih:0123456789abcdef0123456789abcdef01234567', ?,
	CASE WHEN ? = 'fetching' THEN NULL ELSE ? END,
	CASE WHEN ? = 'failed' THEN 'download_failed' END,
	0, 0
FROM works_item`

func TestActivityCountsTheGrabsNeitherImportedNorFailed(t *testing.T) {
	ctx := t.Context()
	lib := storagetest.Library(t, secret.Schema(), identity.Schema(), nodes.Schema(), role.LibrarySchema(), works.Schema(), targets.Schema(),
		roots.Schema(), downloadclients.Schema(), grabs.Schema(), indexers.Schema(), files.Schema(), conversions.Schema(), imports.Schema(), health.Schema(), reconciling.Schema(), history.Schema(), notifications.Schema(), requests.Schema(), subtitles.Schema())
	fx := contenttypetest.New()
	w, err := works.Open(ctx, works.Config{
		Library: lib, Catalogs: map[works.TypeID]works.Catalog{contenttypetest.ID: fx}, Source: fx.Source(), Artwork: fx,
		Changed: discard[works.Changed]{}, TypesChanged: discard[works.ContentTypesChanged]{},
	})
	if err != nil {
		t.Fatal(err)
	}
	fx.Put("w1", contenttypetest.Record{Tree: works.Fetched{Label: "The Attic", Children: []works.Entry{
		{Key: "b1", Label: "Winter", Children: []works.Entry{{Key: "c1", Label: "Scarf"}}},
	}}})
	var admin identity.Admin
	if _, _, err := w.Add(ctx, admin, contenttypetest.ID, "w1", works.Adding{Monitor: true}); err != nil {
		t.Fatal(err)
	}
	roster, err := nodes.Open(ctx, nodes.Config{Library: lib, Name: "home", Link: unlinked{}, Owners: nodestest.Unowned(), Log: slog.New(slog.DiscardHandler)})
	if err != nil {
		t.Fatal(err)
	}
	watch := openHealth(t, lib, roster)
	s := ownertest.Serve(t, lib, func(r *api.Router) {
		shellapi.Routes(r, shell{grabs.New(grabs.Config{Library: lib}), roster, downloadclients.New(downloadclients.Config{Library: lib}), watch, imports.New(imports.Config{Library: lib, Transfers: transfers.New(transfers.ControllerConfig{Library: lib})}), reconciling.New(reconciling.Config{Library: lib}), conversions.New(conversions.Config{Library: lib, Moves: moves.FilesHooks{}}), requestsOn(t, lib), subtitlesOn(t, lib)})
	})

	s.Expect(t, http.MethodGet, "/api/v1/counts", "", http.StatusOK, `{"activity":0,"downloads":{"done":0,"wanted":0,"allPaused":false},"alerts":{"nodes":null,"health":null,"tasks":null,"conversions":null},"pendingImports":0,"reconciling":null,"pendingRequests":0,"delayedRequests":0,"subtitleReports":{"waiting":0,"work":null}}`)
	home, torrent := roster.Self(), storage.NewUUID()
	err = lib.Write(ctx, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		if _, err := tx.ExecContext(ctx, `INSERT INTO downloadclients_torrent (id, node_id, info_hash, metainfo, name, size, private, trackers,
			content_type, wanted, added_order, added_at) VALUES (?, ?, randomblob(20), x'00', 'The.Attic.1080p.WEB', 4096, 1, '[]', 'fixture', 'started', 1, 0)`,
			torrent, home); err != nil {
			return err
		}
		for _, stage := range []string{"fetching", "fetching", "downloading", "downloading", "importing", "importing", "imported", "imported", "failed"} {
			if _, err := tx.ExecContext(ctx, seed, storage.NewUUID(), home, stage, stage, torrent, stage); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	s.Expect(t, http.MethodGet, "/api/v1/counts", "", http.StatusOK, `{"activity":6,"downloads":{"done":0,"wanted":4096,"allPaused":false},"alerts":{"nodes":null,"health":null,"tasks":null,"conversions":null},"pendingImports":0,"reconciling":null,"pendingRequests":0,"delayedRequests":0,"subtitleReports":{"waiting":0,"work":null}}`)

	// Each step adds rows to the ones before: running and paused
	// Conversions count as activity, an open cause warns and a failed
	// Conversion fails.
	for _, c := range []struct {
		stages     []string
		cause      bool
		activity   int
		conversion string
	}{
		{[]string{"running", "paused", "queued", "done"}, false, 8, "null"},
		{nil, true, 8, `"warn"`},
		{[]string{"failed"}, false, 8, `"fail"`},
	} {
		for _, stage := range c.stages {
			var node any
			if stage == "running" || stage == "paused" {
				node = home
			}
			insertConversion(t, lib, stage, node)
		}
		if c.cause {
			write(t, lib, `INSERT INTO conversions_cause (key, why, count, opened_at) VALUES ('no_holder||', 'no_holder', 1, 0)`)
		}
		s.Expect(t, http.MethodGet, "/api/v1/counts", "", http.StatusOK, `{"activity":`+strconv.Itoa(c.activity)+`,"downloads":{"done":0,"wanted":4096,"allPaused":false},"alerts":{"nodes":null,"health":null,"tasks":null,"conversions":`+c.conversion+`},"pendingImports":0,"reconciling":null,"pendingRequests":0,"delayedRequests":0,"subtitleReports":{"waiting":0,"work":null}}`)
	}
}

// insertConversion inserts a Conversion of the one Work at stage, placed
// on node.
func insertConversion(t *testing.T, lib *storage.DB[storage.Library], stage string, node any) {
	t.Helper()
	var finished, code, class, detail any
	switch stage {
	case "done":
		finished = 0
	case "failed":
		code, class, detail = "encoder_failed", "run", ""
	}
	write(t, lib, `INSERT INTO conversions_conversion (id, work_id, type, items, edition, version, lane, position, stage, node_id,
		not_before, failure_code, failure_class, failure_detail, snapshot, queued_at, finished_at)
		SELECT ?, id, 'fixture', '[]', 'any', 1, 'new', ?, ?, ?, 0, ?, ?, ?, '{}', 0, ? FROM works_work`,
		storage.NewUUID(), storage.NewUUID().String(), stage, node, code, class, detail, finished)
}

func write(t *testing.T, lib *storage.DB[storage.Library], query string, args ...any) {
	t.Helper()
	if err := lib.Write(t.Context(), func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		_, err := tx.ExecContext(ctx, query, args...)
		return err
	}); err != nil {
		t.Fatal(err)
	}
}

var quietLibrary = health.Category{
	About:  health.About{ID: health.LibraryID, Label: "Library", Phrase: "the library"},
	Source: health.Source{Answer: func(context.Context) (health.Answer, error) { return health.Answer{}, nil }},
}

var quietClients = health.Category{
	About:  health.About{ID: health.DownloadClientsID, Label: "Download Clients", Phrase: "download clients"},
	Source: health.Source{Answer: func(context.Context) (health.Answer, error) { return health.Answer{}, nil }},
}

var quietMediaServers = health.Category{
	About:  health.About{ID: health.MediaServersID, Label: "Media Servers", Phrase: "Media Servers"},
	Source: health.Source{Answer: func(context.Context) (health.Answer, error) { return health.Answer{}, nil }},
}

var quietRemoteAccess = health.Category{
	About:  health.About{ID: health.RemoteAccessID, Label: "Remote access", Phrase: "remote access"},
	Source: health.Source{Answer: func(context.Context) (health.Answer, error) { return health.Answer{}, nil }},
}

var quietSeeding = health.Category{
	About:  health.About{ID: health.SeedingID, Label: "Seeding", Phrase: "torrents that still need seeding"},
	Source: health.Source{Answer: func(context.Context) (health.Answer, error) { return health.Answer{}, nil }},
}

var quietIndexers = health.Category{
	About:  health.About{ID: health.IndexersID, Label: "Indexers", Phrase: "Indexers"},
	Source: health.Source{Answer: func(context.Context) (health.Answer, error) { return health.Answer{}, nil }},
}

var quietSubtitles = health.Category{
	About:  health.About{ID: health.SubtitlesID, Label: "Subtitles", Phrase: "subtitles"},
	Source: health.Source{Answer: func(context.Context) (health.Answer, error) { return health.Answer{}, nil }},
}

var quietBackups = health.Category{
	About:  health.About{ID: health.BackupsID, Label: "Backups", Phrase: "Backups"},
	Source: health.Source{Answer: func(context.Context) (health.Answer, error) { return health.Answer{}, nil }},
}

var quietUpdates = health.Category{
	About:  health.About{ID: health.UpdatesID, Label: "Updates", Phrase: "updates"},
	Source: health.Source{Answer: func(context.Context) (health.Answer, error) { return health.Answer{}, nil }},
}

var quietNotifications = health.Category{
	About:  health.About{ID: health.NotificationsID, Label: "Notifications", Phrase: "notification connections"},
	Source: health.Source{Answer: func(context.Context) (health.Answer, error) { return health.Answer{}, nil }},
}

var failedTask = health.Category{
	About: health.About{ID: health.ScheduledTasksID, Label: "Scheduled tasks", Phrase: "scheduled tasks"},
	Source: health.Source{Answer: func(context.Context) (health.Answer, error) {
		return health.Answer{Items: []health.Item{{Key: "housekeeping", Level: health.Warn, Says: health.Says{Subject: "Housekeeping", Text: "Housekeeping failed."}}}}, nil
	}},
}

func openHealth(t *testing.T, lib *storage.DB[storage.Library], roster *nodes.Service) *health.Health {
	t.Helper()
	hub := live.NewHub([]live.Event{nodes.ChangedEvent})
	t.Cleanup(hub.Close)
	h, err := health.Open(t.Context(), health.Config{
		Library:    lib,
		Hub:        hub,
		Changed:    discard[health.Changed]{},
		Categories: []health.Category{quietLibrary, {About: nodes.HealthAbout, Source: roster.HealthSource()}, quietClients, quietMediaServers, quietRemoteAccess, quietSeeding, quietIndexers, quietSubtitles, failedTask, quietBackups, quietUpdates, quietNotifications},
		Timings:    health.DefaultTimings(),
		Log:        slog.New(slog.DiscardHandler),
	})
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func TestTheAlertsCarryHealthsWorstLevels(t *testing.T) {
	lib := storagetest.Library(t, secret.Schema(), identity.Schema(), nodes.Schema(), role.LibrarySchema(), works.Schema(), targets.Schema(), roots.Schema(), downloadclients.Schema(), grabs.Schema(), indexers.Schema(), files.Schema(), imports.Schema(), health.Schema(), reconciling.Schema(), conversions.Schema(), history.Schema(), notifications.Schema(), requests.Schema(), subtitles.Schema())
	roster, err := nodes.Open(t.Context(), nodes.Config{Library: lib, Name: "home", Link: unlinked{}, Owners: nodestest.Unowned(), Log: slog.New(slog.DiscardHandler)})
	if err != nil {
		t.Fatal(err)
	}
	watch := openHealth(t, lib, roster)
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = watch.Run(ctx)
	}()
	t.Cleanup(func() {
		cancel()
		<-done
	})
	if _, err := watch.Report(t.Context()); err != nil {
		t.Fatal(err)
	}
	s := ownertest.Serve(t, lib, func(r *api.Router) {
		shellapi.Routes(r, shell{grabs.New(grabs.Config{Library: lib}), roster, downloadclients.New(downloadclients.Config{Library: lib}), watch, imports.New(imports.Config{Library: lib, Transfers: transfers.New(transfers.ControllerConfig{Library: lib})}), reconciling.New(reconciling.Config{Library: lib}), conversions.New(conversions.Config{Library: lib, Moves: moves.FilesHooks{}}), requestsOn(t, lib), subtitlesOn(t, lib)})
	})
	s.Expect(t, http.MethodGet, "/api/v1/counts", "", http.StatusOK, `{"activity":0,"downloads":{"done":0,"wanted":0,"allPaused":false},"alerts":{"nodes":null,"health":"warn","tasks":"warn","conversions":null},"pendingImports":0,"reconciling":null,"pendingRequests":0,"delayedRequests":0,"subtitleReports":{"waiting":0,"work":null}}`)
}

func TestPendingImportsCountsTheImportsWithAFileWaitingForTheAdmin(t *testing.T) {
	ctx := t.Context()
	lib := storagetest.Library(t, secret.Schema(), identity.Schema(), nodes.Schema(), role.LibrarySchema(), works.Schema(), targets.Schema(), roots.Schema(), downloadclients.Schema(), grabs.Schema(), indexers.Schema(), files.Schema(), conversions.Schema(), imports.Schema(), health.Schema(), reconciling.Schema(), history.Schema(), notifications.Schema(), requests.Schema(), subtitles.Schema())
	roster, err := nodes.Open(ctx, nodes.Config{Library: lib, Name: "home", Link: unlinked{}, Owners: nodestest.Unowned(), Log: slog.New(slog.DiscardHandler)})
	if err != nil {
		t.Fatal(err)
	}
	root := storage.NewUUID()
	err = lib.Write(ctx, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		if _, err := tx.ExecContext(ctx, `INSERT INTO roots_root (id, content_type, node_id, path, is_default) VALUES (?, 'fixture', ?, '/media', 1)`, root, roster.Self()); err != nil {
			return err
		}
		for _, e := range []struct {
			folder    string
			outcome   string
			ignoredAt *int64
		}{{"Brazil (1985)", "waiting", nil}, {"Halloween", "waiting", nil}, {"Heat (1995)", "waiting", new(int64(1))}, {"Alien (1979)", "pending", nil}} {
			id := storage.NewUUID()
			if _, err := tx.ExecContext(ctx, `INSERT INTO imports_import (id, source, root_id, folder, content_type, hint, created_at, ignored_at) VALUES (?, 'root', ?, ?, 'fixture', '{}', 0, ?)`,
				id, root, e.folder, e.ignoredAt); err != nil {
				return err
			}
			var reason *string
			if e.outcome == "waiting" {
				reason = new(`{"code":"no_match"}`)
			}
			if _, err := tx.ExecContext(ctx, `INSERT INTO imports_file (import_id, position, path, size, cut, release_name, source_name, outcome, reason) VALUES (?, 0, ?, 1, 'standard', ?, ?, ?, ?)`,
				id, e.folder+"/a.mkv", e.folder, "a.mkv", e.outcome, reason); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	s := ownertest.Serve(t, lib, func(r *api.Router) {
		shellapi.Routes(r, shell{grabs.New(grabs.Config{Library: lib}), roster, downloadclients.New(downloadclients.Config{Library: lib}), openHealth(t, lib, roster), imports.New(imports.Config{Library: lib, Transfers: transfers.New(transfers.ControllerConfig{Library: lib})}), reconciling.New(reconciling.Config{Library: lib}), conversions.New(conversions.Config{Library: lib, Moves: moves.FilesHooks{}}), requestsOn(t, lib), subtitlesOn(t, lib)})
	})
	s.Expect(t, http.MethodGet, "/api/v1/counts", "", http.StatusOK, `{"activity":0,"downloads":{"done":0,"wanted":0,"allPaused":false},"alerts":{"nodes":null,"health":null,"tasks":null,"conversions":null},"pendingImports":2,"reconciling":null,"pendingRequests":0,"delayedRequests":0,"subtitleReports":{"waiting":0,"work":null}}`)
}
