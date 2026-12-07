package intakeapi_test

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	fakev1 "github.com/jatassi/slipstream/fakes/v1db"
	"github.com/jatassi/slipstream/fakes/v1db/v1parts"
	"github.com/jatassi/slipstream/internal/api"
	"github.com/jatassi/slipstream/internal/api/ownertest"
	"github.com/jatassi/slipstream/internal/contenttype/contenttypetest"
	"github.com/jatassi/slipstream/internal/downloadclients"
	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/firstrun"
	"github.com/jatassi/slipstream/internal/grabs"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/indexers"
	"github.com/jatassi/slipstream/internal/install"
	"github.com/jatassi/slipstream/internal/intake"
	"github.com/jatassi/slipstream/internal/intake/engine"
	"github.com/jatassi/slipstream/internal/intake/noding"
	"github.com/jatassi/slipstream/internal/intakeapi"
	"github.com/jatassi/slipstream/internal/live"
	"github.com/jatassi/slipstream/internal/mail"
	"github.com/jatassi/slipstream/internal/nodes"
	"github.com/jatassi/slipstream/internal/pb/slipstream/intake/v1/intakev1connect"
	storagev1 "github.com/jatassi/slipstream/internal/pb/slipstream/storage/v1"
	"github.com/jatassi/slipstream/internal/pb/slipstream/storage/v1/storagev1connect"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/roots"
	"github.com/jatassi/slipstream/internal/roots/rootstest"
	"github.com/jatassi/slipstream/internal/secret"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/storage/storagetest"
	"github.com/jatassi/slipstream/internal/targets"
	"github.com/jatassi/slipstream/internal/works"
)

var (
	self = role.NodeID{UUID: storage.NewUUID()}
	away = role.NodeID{UUID: storage.NewUUID()}
)

type guide struct{ in *engine.Intake }

func (g guide) Intake() (*engine.Intake, bool) { return g.in, true }

type roster struct{}

func (roster) List(context.Context) ([]nodes.Node, error) {
	return []nodes.Node{{ID: self, Name: "Den"}, {ID: away, Name: "Attic"}}, nil
}

func (roster) InStep(n role.NodeID) bool { return n != away }

type changes chan engine.Changed

func (c changes) Publish(_ context.Context, v engine.Changed) { c <- v }

type discard[T any] struct{}

func (discard[T]) Publish(context.Context, T) {}

type named struct{}

func (named) Describe(t works.TypeID) (works.Description, bool) {
	return works.Description{Name: string(t)}, true
}

// located answers Locate with each folder that is there under its root.
type located struct {
	storagev1connect.UnimplementedStorageServiceHandler
	paths map[storage.UUID]string
}

func (l located) Locate(_ context.Context, req *storagev1.LocateRequest) (*storagev1.LocateResponse, error) {
	root, err := storage.UUIDFromBytes(req.GetRootId())
	if err != nil {
		return nil, err
	}
	res := &storagev1.LocateResponse{}
	for _, rel := range req.GetRels() {
		if _, err := os.Stat(filepath.Join(l.paths[root], filepath.FromSlash(rel))); err == nil {
			res.Spelled = append(res.Spelled, rel)
		} else {
			res.Spelled = append(res.Spelled, "")
		}
	}
	return res, nil
}

type server struct {
	*ownertest.Owner
	lib     *storage.DB[storage.Library]
	in      *engine.Intake
	works   *works.Works
	fx      *contenttypetest.Fixture
	changed changes
	// home is self's home folder, where v1 keeps its database.
	home, v1, movies, shows, dir string
	root                         roots.ID
}

// serve serves the Intake over a library with a movie and a series
// Content Type and a library root for the movies, on a Node whose v1
// database is v1's default install on this machine. One of the two
// movies' folders is in the root.
func serve(t *testing.T) *server {
	t.Helper()
	lib := storagetest.Library(t, secret.Schema(), identity.Schema(), nodes.Schema(), works.Schema(), targets.Schema(), roots.Schema(),
		downloadclients.Schema(), grabs.Schema(), indexers.Schema(), files.Schema(), mail.Schema(), firstrun.Schema(), engine.Schema())
	fx := contenttypetest.New()
	fx.Put("900001", contenttypetest.Record{Tree: works.Fetched{Label: "The Quiet Orchard"}})
	fx.Put("800001", contenttypetest.Record{Tree: works.Fetched{Label: "Harbor Lights"}})
	fx.Put("800002", contenttypetest.Record{Tree: works.Fetched{Label: "Saltmarsh"}})
	fx.Put("900003", contenttypetest.Record{Tree: works.Fetched{Label: "North of Nowhere"}})
	w, err := works.Open(t.Context(), works.Config{
		Library:      lib,
		Catalogs:     map[works.TypeID]works.Catalog{contenttypetest.ID: fx, "other": fx.Undated()},
		Source:       fx.SourceAs(contenttypetest.ID, "other"),
		Artwork:      fx,
		Timings:      works.Timings{Fetch: 5 * time.Second},
		Changed:      discard[works.Changed]{},
		TypesChanged: discard[works.ContentTypesChanged]{},
		Log:          slog.New(slog.DiscardHandler),
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := targets.Open(t.Context(), targets.Config{
		Library: lib, Works: named{}, Types: map[works.TypeID]targets.Facet{contenttypetest.ID: fx, "other": fx}, Changed: discard[targets.Changed]{},
	}); err != nil {
		t.Fatal(err)
	}

	s := &server{lib: lib, works: w, fx: fx, changed: make(changes, 1024), home: t.TempDir(), movies: t.TempDir(), shows: t.TempDir(), dir: t.TempDir()}
	layout := install.Layout{GOOS: runtime.GOOS, Environ: []string{"HOME=" + s.home, "LOCALAPPDATA=" + s.home}}
	s.v1 = noding.V1Places(layout)[0]
	if err := os.MkdirAll(filepath.Dir(s.v1), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := fakev1.Build(t.Context(), s.home, s.v1, fakev1.Default(s.movies, s.shows), fakev1.Host()); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(s.movies, "The Quiet Orchard (2019)"), 0o700); err != nil {
		t.Fatal(err)
	}

	store := rootstest.Store(t, t.TempDir(), t.TempDir())
	cfg := rootstest.Config(t, lib, contenttypetest.ID, "other")
	rootstest.Everywhere(&cfg, store)
	rs, err := roots.Open(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	made, err := rs.Create(t.Context(), identity.Admin{}, roots.NewRoot{ContentType: contenttypetest.ID, Node: self, Path: s.movies})
	if err != nil {
		t.Fatal(err)
	}
	s.root = made.ID

	taking, err := noding.New(t.TempDir(), layout, "jo", storage.DefaultTimings())
	if err != nil {
		t.Fatal(err)
	}
	in := engine.New(engine.Config{
		Library: lib,
		Dir:     s.dir,
		Parts:   map[works.TypeID]intake.V1Part{contenttypetest.ID: v1parts.Movies, "other": v1parts.TV},
		Catalog: w,
		Nodes: func(role.NodeID) intakev1connect.IntakeServiceHandler {
			return taking
		},
		Folders: func(role.NodeID) storagev1connect.FolderServiceHandler { return store },
		Remote: func(role.NodeID) storagev1connect.StorageServiceHandler {
			return located{paths: map[storage.UUID]string{s.root.UUID: s.movies}}
		},
		Roster:   roster{},
		Changed:  s.changed,
		Parallel: 2,
		Retry:    time.Hour,
		Log:      slog.New(slog.DiscardHandler),
	})
	s.in = in
	ctx, stop := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- in.Run(ctx) }()
	t.Cleanup(func() {
		stop()
		if err := <-done; err != nil {
			t.Error(err)
		}
	})
	s.Owner = ownertest.Serve(t, lib, func(r *api.Router) { intakeapi.Routes(r, guide{in}) })
	return s
}

// start creates a run of path on self, signed in as Ada, and waits for its
// preview to settle.
func (s *server) start(t *testing.T, path string) string {
	t.Helper()
	code, reply := s.CallSignedIn(t, http.MethodPost, "/api/v1/intake/runs", `{"source":"slipstream-v1","node":"`+self.String()+`","path":`+strconv.Quote(path)+`}`)
	if code != http.StatusCreated {
		t.Fatalf("createIntakeRun = %d %s", code, reply)
	}
	id := ownertest.FirstID(reply)
	for {
		select {
		case c := <-s.changed:
			if c.Run.String() == id && (c.State == engine.Ready || c.State == engine.Refused) {
				return id
			}
		case <-time.After(30 * time.Second):
			t.Fatalf("run %s never settled", id)
		}
	}
}

func (s *server) current(t *testing.T) string {
	t.Helper()
	code, reply := s.Call(t, http.MethodGet, "/api/v1/intake/runs/current", "")
	if code != http.StatusOK {
		t.Fatalf("getCurrentIntakeRun = %d %s", code, reply)
	}
	return ownertest.Masked(reply)
}

func quoted(s string) string {
	b, err := json.Marshal(s)
	if err != nil {
		panic(err)
	}
	return string(b)
}

func TestV1AtItsDefaultPlaceIsFoundOnEachReadyNode(t *testing.T) {
	s := serve(t)
	s.Expect(t, http.MethodGet, "/api/v1/intake/found?source=slipstream-v1", "", http.StatusOK,
		`{"nodes":[{"node":"id1","name":"Den","account":"jo","paths":[`+quoted(s.v1)+`]}]}`)
}

const counts = `{"kind":"account","outcome":"bring","n":4},{"kind":"account","outcome":"have","n":1},` +
	`{"kind":"client","outcome":"bring","n":1},{"kind":"connection","outcome":"bring","n":1},{"kind":"connection","outcome":"stay","n":1},` +
	`{"kind":"email","outcome":"bring","n":4},{"kind":"indexer","outcome":"stay","n":1},{"kind":"mail","outcome":"bring","n":1},` +
	`{"kind":"member","outcome":"bring","n":3},{"kind":"member-connection","outcome":"bring","n":2},` +
	`{"kind":"request","outcome":"bring","n":3},{"kind":"request","outcome":"stay","n":4},` +
	`{"kind":"setting","outcome":"bring","n":6},{"kind":"setting","outcome":"stay","n":21},` +
	`{"kind":"work:fixture","outcome":"bring","n":1},{"kind":"work:fixture","outcome":"stay","n":1},{"kind":"work:other","outcome":"stay","n":1}`

const people = `"people":[{"id":1,"username":"admin","admin":true,"disabled":false,"email":"","you":true},` +
	`{"id":2,"username":"maya@example.com","admin":false,"disabled":false,"email":"maya@example.com","you":false},` +
	`{"id":3,"username":"theo","admin":false,"disabled":true,"email":"","you":false},` +
	`{"id":4,"username":"june","admin":false,"disabled":false,"email":"","you":false},` +
	`{"id":5,"username":"deputy","admin":true,"disabled":false,"email":"","you":false}]`

func TestAV1DatabaseIsPreviewedRowByRow(t *testing.T) {
	s := serve(t)
	id := s.start(t, s.v1)
	want := `{"id":"id1","source":"slipstream-v1","node":"id2","path":` + quoted(s.v1) + `,"state":"ready","snapshotAt":"T","counts":[` + counts + `],` +
		`"folders":[{"id":1,"path":` + quoted(s.movies) + `,"contentType":"fixture","works":2,"root":"id3","found":1},` +
		`{"id":2,"path":` + quoted(s.shows) + `,"contentType":"other","works":1,"root":null,"found":0}],` +
		`"profiles":[{"id":1,"name":"HD","contentType":"fixture","works":1,"profile":"id4"},{"id":2,"name":"Any","contentType":"fixture","works":1,"profile":"id4"},` +
		`{"id":3,"name":"HD","contentType":"other","works":1,"profile":"id5"}],` + people + `,"plex":{"id":"plex-server-1","name":"Plex"},"kinds":[],"roots":[],"unsent":0,"sent":0}` + "\n"
	if got := s.current(t); got != want {
		t.Fatalf("getCurrentIntakeRun =\n%s\nwant\n%s", got, want)
	}

	rows := "/api/v1/intake/runs/" + id + "/rows"
	s.Expect(t, http.MethodGet, rows+"?kind=work:fixture&limit=1", "", http.StatusOK,
		`{"rows":[{"kind":"work:fixture","sourceId":"1","label":"The Quiet Orchard (2019)","outcome":"bring","folder":"The Quiet Orchard (2019)"}],"next":"work:fixture\n1"}`)
	s.Expect(t, http.MethodGet, rows+"?kind=work:fixture&limit=1&after=work:fixture%0A1", "", http.StatusOK,
		`{"rows":[{"kind":"work:fixture","sourceId":"2","label":"Paper Lanterns (2021)","outcome":"stay","reason":{"code":"no_record","text":"Fixture source has no Shelf 900002."}}]}`)
	s.Expect(t, http.MethodGet, rows+"?kind=work:other", "", http.StatusOK,
		`{"rows":[{"kind":"work:other","sourceId":"1","label":"Harbor Lights (2024)","outcome":"stay","reason":{"code":"no_root","text":"No library root is chosen for `+strings.Trim(quoted(s.shows), `"`)+`."}}]}`)
	s.Expect(t, http.MethodGet, rows+"?outcome=stay&kind=request", "", http.StatusOK, `{"rows":[`+
		`{"kind":"request","sourceId":"2","label":"Harbor Lights (2024)","outcome":"stay","reason":{"code":"work_stays","text":"Harbor Lights (2024) stays behind, so its Request does too."}},`+
		`{"kind":"request","sourceId":"4","label":"Harbor Lights (2024)","outcome":"stay","reason":{"code":"work_stays","text":"Harbor Lights (2024) stays behind, so its Request does too."}},`+
		`{"kind":"request","sourceId":"5","label":"Paper Lanterns (2021)","outcome":"stay","reason":{"code":"no_record","text":"Fixture source has no Shelf 900002."}},`+
		`{"kind":"request","sourceId":"6","label":"Harbor Lights (2024)","outcome":"stay","reason":{"code":"work_stays","text":"Harbor Lights (2024) stays behind, so its Request does too."}}]}`)
	s.Expect(t, http.MethodGet, rows+"?kind=setting&outcome=bring", "", http.StatusOK, `{"rows":[`+
		`{"kind":"setting","sourceId":"autosearch_settings.enabled","label":"Backlog search, Off","outcome":"bring"},`+
		`{"kind":"setting","sourceId":"import_settings.minimum_file_size_mb","label":"Smallest video file, 100 MB","outcome":"bring"},`+
		`{"kind":"setting","sourceId":"import_settings.video_extensions","label":"Video file extensions, .mkv, .mp4, .avi, .m4v, .mov, .wmv, .ts, .m2ts, .webm","outcome":"bring"},`+
		`{"kind":"setting","sourceId":"requests_portal_enabled","label":"Take Requests, On","outcome":"bring"},`+
		`{"kind":"setting","sourceId":"requests_search_rate_limit","label":"Member searches a minute, 30","outcome":"bring"},`+
		`{"kind":"setting","sourceId":"rsssync_settings.enabled","label":"RSS sync, Off","outcome":"bring"}]}`)
	s.Expect(t, http.MethodGet, rows+"?kind=member&outcome=bring&after=member%0A3", "", http.StatusOK,
		`{"rows":[{"kind":"member","sourceId":"4","label":"june","outcome":"bring","reason":{"code":"limit_capped","text":"june's limit of 150 became 100, the most SlipStream allows."}}]}`)
	s.Expect(t, http.MethodGet, "/api/v1/intake/runs/"+storage.NewUUID().String()+"/rows", "", http.StatusNotFound,
		`{"status":404,"code":"intake_run_not_found","title":"No Intake run has that id"}`)

	snap := filepath.Join(s.dir, id+".db")
	info, err := os.Stat(snap)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Errorf("the snapshot's mode is %v, want 0600", info.Mode().Perm())
	}
}

func TestAPatchRemapsTheRunAndReplans(t *testing.T) {
	s := serve(t)
	id := s.start(t, s.v1)
	run := "/api/v1/intake/runs/" + id
	problem := func(status int, code, title, detail, person, username, email string) string {
		return `{"status":` + strconv.Itoa(status) + `,"code":"` + code + `","title":"` + title + `","detail":"` + detail +
			`","person":` + person + `,"username":"` + username + `","email":"` + email + `"}`
	}
	tests := []struct {
		name, body string
		status     int
		want       string
	}{
		{"an email an Account has", `{"people":[{"id":3,"email":"ada@example.test"}]}`, http.StatusConflict,
			problem(409, "email_taken", "An Account already has this email", "You use ada@example.test. Choose This is you, or enter another email.", "3", "theo", "ada@example.test")},
		{"one email for two people", `{"people":[{"id":3,"email":"maya@example.com"}]}`, http.StatusConflict,
			problem(409, "email_repeated", "Two people have this email", "Two people have maya@example.com.", "3", "theo", "maya@example.com")},
		{"no email", `{"people":[{"id":4,"email":"june"}]}`, http.StatusUnprocessableEntity,
			problem(422, "email_invalid", "Enter an email like name@example.com", "Enter an email like name@example.com.", "4", "june", "june")},
		{"a second you", `{"people":[{"id":5,"you":true}]}`, http.StatusUnprocessableEntity,
			`{"status":422,"code":"mapping_invalid","title":"A mapping names something the run or SlipStream doesn't have","detail":"deputy can't be you too"}`},
		{"a folder v1 lacks", `{"folders":[{"id":9,"root":null}]}`, http.StatusUnprocessableEntity,
			`{"status":422,"code":"mapping_invalid","title":"A mapping names something the run or SlipStream doesn't have","detail":"SlipStream v1 has no library folder 9"}`},
		{"a root of another kind", `{"folders":[{"id":2,"root":"` + s.root.String() + `"}]}`, http.StatusUnprocessableEntity,
			`{"status":422,"code":"mapping_invalid","title":"A mapping names something the run or SlipStream doesn't have","detail":"` + strings.Trim(quoted(s.shows), `"`) + ` can't go to a library root that isn't one of its kind"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s.Expect(t, http.MethodPatch, run, tt.body, tt.status, tt.want)
		})
	}

	code, reply := s.Call(t, http.MethodPatch, run, `{"folders":[{"id":1,"root":null}],"people":[{"id":3,"email":"theo@example.com"}],"leave":[{"kind":"client","sourceId":"1","leave":true}]}`)
	if code != http.StatusOK {
		t.Fatalf("patchIntakeRun = %d %s", code, reply)
	}
	if got := ownertest.Masked(reply); got != s.current(t) {
		t.Fatalf("patchIntakeRun answered %s, not the run as it now is", got)
	}
	for _, want := range []string{
		`{"id":1,"path":` + quoted(s.movies) + `,"contentType":"fixture","works":2,"root":null,"found":0}`,
		`{"id":3,"username":"theo","admin":false,"disabled":true,"email":"theo@example.com","you":false}`,
		`{"kind":"client","outcome":"stay","n":1}`,
		`{"kind":"work:fixture","outcome":"stay","n":2}`,
		`{"kind":"request","outcome":"stay","n":5}`,
	} {
		if !strings.Contains(reply, want) {
			t.Errorf("patchIntakeRun = %s, want it to hold %s", reply, want)
		}
	}
	s.Expect(t, http.MethodGet, run+"/rows?kind=work:fixture", "", http.StatusOK, `{"rows":[`+
		`{"kind":"work:fixture","sourceId":"1","label":"The Quiet Orchard (2019)","outcome":"stay","reason":{"code":"no_root","text":"No library root is chosen for `+strings.Trim(quoted(s.movies), `"`)+`."}},`+
		`{"kind":"work:fixture","sourceId":"2","label":"Paper Lanterns (2021)","outcome":"stay","reason":{"code":"no_record","text":"Fixture source has no Shelf 900002."}}]}`)
	s.Expect(t, http.MethodGet, run+"/rows?kind=client", "", http.StatusOK,
		`{"rows":[{"kind":"client","sourceId":"1","label":"Transmission","outcome":"stay","reason":{"code":"left","text":"You left this behind."}}]}`)

	if code, reply := s.Call(t, http.MethodPatch, run, `{"folders":[{"id":1,"root":"`+s.root.String()+`"}],"leave":[{"kind":"client","sourceId":"1","leave":false}]}`); code != http.StatusOK {
		t.Fatalf("patchIntakeRun = %d %s", code, reply)
	}
	if got := s.current(t); !strings.Contains(got, `"counts":[`+counts+`]`) {
		t.Fatalf("after the folder came back, getCurrentIntakeRun = %s, want the first counts", got)
	}
}

func TestADiscardedRunAndItsSnapshotAreGone(t *testing.T) {
	s := serve(t)
	first := s.start(t, s.v1)
	second := s.start(t, s.v1)
	if _, err := os.Stat(filepath.Join(s.dir, first+".db")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the replaced run's snapshot: %v, want it gone", err)
	}
	if _, reply := s.Call(t, http.MethodGet, "/api/v1/intake/runs/current", ""); ownertest.FirstID(reply) != second {
		t.Fatalf("getCurrentIntakeRun = %s, want run %s", reply, second)
	}
	s.Expect(t, http.MethodDelete, "/api/v1/intake/runs/"+first, "", http.StatusNotFound,
		`{"status":404,"code":"intake_run_not_found","title":"No Intake run has that id"}`)
	if code, reply := s.Call(t, http.MethodDelete, "/api/v1/intake/runs/"+second, ""); code != http.StatusNoContent {
		t.Fatalf("discardIntakeRun = %d %s", code, reply)
	}
	s.Expect(t, http.MethodGet, "/api/v1/intake/runs/current", "", http.StatusNotFound,
		`{"status":404,"code":"intake_run_not_found","title":"No Intake run has that id"}`)
	s.Expect(t, http.MethodPatch, "/api/v1/intake/runs/"+second, `{}`, http.StatusNotFound,
		`{"status":404,"code":"intake_run_not_found","title":"No Intake run has that id"}`)
	s.start(t, s.v1)
	entries, err := os.ReadDir(s.dir)
	if err != nil || len(entries) != 1 {
		t.Fatalf("the intake folder holds %v (%v), want only the new run's snapshot", entries, err)
	}
}

func TestTheV1StepShowsOverAnEmptyLibraryAndASkipDiscardsItsRun(t *testing.T) {
	s := serve(t)
	all := make([]firstrun.Step, 0, len(firstrun.IDs()))
	for _, id := range firstrun.IDs()[:len(firstrun.IDs())-1] {
		all = append(all, firstrun.Step{ID: id})
	}
	hub := live.NewHub([]live.Event{firstrun.ChangedEvent})
	t.Cleanup(hub.Close)
	fr := firstrun.New(firstrun.Config{Library: s.lib, Steps: append(all, s.in.Step()), Hub: hub, Changed: discard[firstrun.Changed]{}, Log: slog.New(slog.DiscardHandler)})
	view, err := fr.View(t.Context())
	if last := view.Steps[len(view.Steps)-1]; err != nil || last != (firstrun.StepView{ID: firstrun.SlipStreamV1ID, State: firstrun.StateTodo}) {
		t.Fatalf("the last step = %+v, %v; want slipstream-v1 todo", last, err)
	}
	s.start(t, s.v1)
	if _, err := fr.Set(t.Context(), firstrun.SlipStreamV1ID, firstrun.OutcomeSkipped); err != nil {
		t.Fatal(err)
	}
	s.Expect(t, http.MethodGet, "/api/v1/intake/runs/current", "", http.StatusNotFound,
		`{"status":404,"code":"intake_run_not_found","title":"No Intake run has that id"}`)
}

func TestAFileThatIsntV1IsRefusedWithWhatToDo(t *testing.T) {
	s := serve(t)
	other := filepath.Join(s.home, "notes.db")
	if err := os.WriteFile(other, []byte("not a database"), 0o600); err != nil {
		t.Fatal(err)
	}
	dev := filepath.Join(filepath.Dir(s.v1), "slipstream_dev.db")
	b, err := os.ReadFile(s.v1)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dev, b, 0o600); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name, path string
		code, text string
	}{
		{"no file", filepath.Join(s.home, "gone.db"), "unreadable",
			"SlipStream can't read this file on that Node. Check the path, and that the account SlipStream runs as can read it."},
		{"not a database", other, "not_v1",
			"This file isn't a SlipStream v1 database. Choose slipstream.db from SlipStream v1's data folder."},
		{"v1's developer database", dev, "v1_developer",
			"This is SlipStream v1's developer mode database. Choose slipstream.db."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s.start(t, tt.path)
			want := `{"id":"id1","source":"slipstream-v1","node":"id2","path":` + quoted(tt.path) + `,"state":"refused",` +
				`"refusal":{"code":"` + tt.code + `","text":"` + tt.text + `"},"counts":[],"folders":[],"profiles":[],"people":[],"kinds":[],"roots":[],"unsent":0,"sent":0}` + "\n"
			if got := s.current(t); got != want {
				t.Fatalf("getCurrentIntakeRun =\n%s\nwant\n%s", got, want)
			}
			if entries, err := os.ReadDir(s.dir); err != nil || len(entries) != 0 {
				t.Fatalf("the intake folder holds %v (%v), want no snapshot of a refused run", entries, err)
			}
		})
	}
}

func TestV1ComesInOnlyAtFirstSetupIntoAnEmptyLibraryFromAReadyNode(t *testing.T) {
	create := func(node role.NodeID, path string) string {
		return `{"source":"slipstream-v1","node":"` + node.String() + `","path":` + quoted(path) + `}`
	}
	t.Run("a Node that isn't Ready", func(t *testing.T) {
		s := serve(t)
		s.Expect(t, http.MethodPost, "/api/v1/intake/runs", create(away, s.v1), http.StatusConflict,
			`{"status":409,"code":"node_not_ready","title":"The Node isn't Ready"}`)
	})
	t.Run("after first setup", func(t *testing.T) {
		s := serve(t)
		if err := s.lib.Write(t.Context(), func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
			_, err := tx.ExecContext(ctx, `UPDATE firstrun_state SET finished_at = 1 WHERE id = 1`)
			return err
		}); err != nil {
			t.Fatal(err)
		}
		const want = `{"status":409,"code":"not_first_setup","title":"SlipStream v1 can be brought in only during first setup"}`
		s.Expect(t, http.MethodGet, "/api/v1/intake/found?source=slipstream-v1", "", http.StatusConflict, want)
		s.Expect(t, http.MethodPost, "/api/v1/intake/runs", create(self, s.v1), http.StatusConflict, want)
	})
	t.Run("a library with a Work", func(t *testing.T) {
		s := serve(t)
		if _, _, err := s.works.Add(t.Context(), identity.Admin{}, contenttypetest.ID, "900001", works.Adding{}); err != nil {
			t.Fatal(err)
		}
		const want = `{"status":409,"code":"library_not_empty","title":"SlipStream v1 can be brought in only while the library has no movie or series"}`
		s.Expect(t, http.MethodGet, "/api/v1/intake/found?source=slipstream-v1", "", http.StatusConflict, want)
		s.Expect(t, http.MethodPost, "/api/v1/intake/runs", create(self, s.v1), http.StatusConflict, want)
	})
}
