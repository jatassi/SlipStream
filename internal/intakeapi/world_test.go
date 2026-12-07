package intakeapi_test

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	gosmtp "github.com/emersion/go-smtp"
	"github.com/jatassi/slipstream/fakes/fault"
	"github.com/jatassi/slipstream/fakes/scenario"
	fakev1 "github.com/jatassi/slipstream/fakes/v1db"
	"github.com/jatassi/slipstream/fakes/world/sim"
	"github.com/jatassi/slipstream/fakes/world/worldtest"
	"github.com/jatassi/slipstream/internal/install"
	"github.com/jatassi/slipstream/internal/intake/noding"
	"github.com/jatassi/slipstream/internal/node"
	"github.com/jatassi/slipstream/internal/requests/requeststest"
	"github.com/jatassi/slipstream/internal/storage"
)

const (
	controller = "home"
	memberPIN  = "1357"
)

var smtpAt = netip.MustParseAddrPort("127.0.0.40:2525")

// world is the home Scenario with first setup open, a SlipStream v1
// install on its Controller whose library folders are the walk's
// shelves, and the Admin signed in.
type world struct {
	sim     *sim.World
	box     *requeststest.Mailbox
	session string
	v1      string
	media   string
	node    string
	run     string

	mu      sync.Mutex
	answers []string
}

// launch starts the world, with hook seeing each batch of a run before
// its Write when it isn't nil.
func launch(t *testing.T, hook func(ctx context.Context, kind string) error) *world {
	t.Helper()
	s, err := scenario.Load("home")
	if err != nil {
		t.Fatal(err)
	}
	s.Library.Roots = nil
	home := filepath.Join(t.TempDir(), "home")
	layout := install.Layout{GOOS: runtime.GOOS, Environ: []string{"HOME=" + home, "LOCALAPPDATA=" + home}}
	w := &world{v1: noding.V1Places(layout)[0]}
	w.sim = sim.Launch(t, s, sim.WithWalk(), sim.FirstSetupOpen(), sim.Edit(func(name string, e *node.Env) {
		if name == controller {
			e.Layout = layout
			e.Test.BeforeIntakeBatch = hook
		}
	}))
	w.box = serveMail(t, w.sim)
	w.media = w.sim.Manifest().MediaDir
	if err := fakev1.Build(t.Context(), home, w.v1, fakev1.Home(w.media, smtpAt), fakev1.Host()); err != nil {
		t.Fatal(err)
	}
	importAnySize(t, w.v1)
	w.session = w.sim.API().SignIn(controller)
	return w
}

// importAnySize sets v1's smallest video to import to 0 MB, so the
// walk's small releases import once grabbed.
func importAnySize(t *testing.T, file string) {
	t.Helper()
	db, err := sql.Open("sqlite", file)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.ExecContext(t.Context(), "UPDATE import_settings SET minimum_file_size_mb = 0")
	if err := errors.Join(err, db.Close()); err != nil {
		t.Fatal(err)
	}
}

func serveMail(t *testing.T, w *sim.World) *requeststest.Mailbox {
	t.Helper()
	l, err := w.Listen(smtpAt)
	if err != nil {
		t.Fatal(err)
	}
	box := &requeststest.Mailbox{}
	s := gosmtp.NewServer(box)
	s.Domain = "mail.test"
	go func() { _ = s.Serve(l) }()
	t.Cleanup(func() { _ = s.Close() })
	return box
}

func (w *world) call(t *testing.T, method, path string, body any) worldtest.Reply {
	t.Helper()
	return w.as(t, w.session, method, path, body)
}

// as calls path in session, or signed out when session is empty.
func (w *world) as(t *testing.T, session, method, path string, body any) worldtest.Reply {
	t.Helper()
	text := ""
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		text = string(b)
	}
	var r worldtest.Reply
	if session == "" {
		r = w.sim.API().Anyone(controller, method, path, text)
	} else {
		r = w.sim.API().Signed(controller, session, method, path, text)
	}
	w.mu.Lock()
	w.answers = append(w.answers, r.Body)
	w.mu.Unlock()
	return r
}

func decode[T any](t *testing.T, r worldtest.Reply, status int) T {
	t.Helper()
	var v T
	if r.Status != status {
		t.Fatalf("answered %d %s, want %d", r.Status, r.Body, status)
	}
	if err := json.Unmarshal([]byte(r.Body), &v); err != nil {
		t.Fatalf("answered %s: %v", r.Body, err)
	}
	return v
}

func advance(d time.Duration) {
	time.Sleep(d)
	synctest.Wait()
}

type created struct {
	ID string `json:"id"`
}

// prepare reads the v1 database the Node found, makes a root of each v1
// library folder and maps it there, and gives theo an email, leaving the
// run ready.
func (w *world) prepare(t *testing.T) {
	t.Helper()
	w.open(t)
	w.mapAll(t)
}

// open starts a run on the v1 database the Node found.
func (w *world) open(t *testing.T) {
	t.Helper()
	type foundNode struct {
		Node  string   `json:"node"`
		Paths []string `json:"paths"`
	}
	f := decode[struct {
		Nodes []foundNode `json:"nodes"`
	}](t, w.call(t, http.MethodGet, "/api/v1/intake/found?source=slipstream-v1", nil), http.StatusOK)
	i := slices.IndexFunc(f.Nodes, func(n foundNode) bool { return slices.Equal(n.Paths, []string{w.v1}) })
	if i < 0 {
		t.Fatalf("found %+v, want %s on the Controller", f.Nodes, w.v1)
	}
	w.node = f.Nodes[i].Node
	w.run = decode[created](t, w.call(t, http.MethodPost, "/api/v1/intake/runs", map[string]string{"source": "slipstream-v1", "node": w.node, "path": w.v1}), http.StatusCreated).ID
}

// openWhileTMDBIsDown opens the run while TMDB answers 503, checks the
// run waits on TMDB while fetching, and brings TMDB back.
func (w *world) openWhileTMDBIsDown(t *testing.T) {
	t.Helper()
	down := fault.Rule{ID: "tmdb-down", Target: "tmdb", Fault: fault.Status{Code: http.StatusServiceUnavailable}}
	if _, err := w.sim.Faults().Set(down); err != nil {
		t.Fatal(err)
	}
	w.open(t)
	advance(time.Minute)
	if cur := w.current(t); cur.State != "fetching" || cur.NotResponding != "TMDB" {
		t.Fatalf("the run is %s with %q not responding while TMDB is down, want fetching with TMDB", cur.State, cur.NotResponding)
	}
	w.sim.Faults().Clear(down.ID)
}

// mapAll waits for the run to be ready, makes a root of each v1 library
// folder and maps it there, and gives theo an email.
func (w *world) mapAll(t *testing.T) {
	t.Helper()
	advance(time.Minute)
	cur := w.current(t)
	if cur.State != "ready" || cur.NotResponding != "" {
		t.Fatalf("the run is %s with %q not responding after reading, want ready", cur.State, cur.NotResponding)
	}
	var folders []map[string]any
	for _, f := range cur.Folders {
		root := decode[created](t, w.call(t, http.MethodPost, "/api/v1/roots", map[string]string{"contentType": f.ContentType, "nodeId": w.node, "path": f.Path}), http.StatusCreated)
		folders = append(folders, map[string]any{"id": f.ID, "root": root.ID})
	}
	decode[current](t, w.call(t, http.MethodPatch, "/api/v1/intake/runs/"+w.run, map[string]any{
		"folders": folders,
		"people":  []map[string]any{{"id": 3, "email": "theo@example.test"}},
	}), http.StatusOK)
}

func (w *world) start(t *testing.T) {
	t.Helper()
	decode[current](t, w.call(t, http.MethodPost, "/api/v1/intake/runs/"+w.run+"/start", nil), http.StatusOK)
}

type current struct {
	State         string `json:"state"`
	NotResponding string `json:"notResponding"`
	Folders       []struct {
		ID          int64  `json:"id"`
		Path        string `json:"path"`
		ContentType string `json:"contentType"`
	} `json:"folders"`
	Kinds []struct {
		Kind  string `json:"kind"`
		Done  int    `json:"done"`
		Total int    `json:"total"`
	} `json:"kinds"`
	Roots []struct {
		Root     string `json:"root"`
		Path     string `json:"path"`
		Works    int    `json:"works"`
		Matched  int    `json:"matched"`
		Compared bool   `json:"compared"`
	} `json:"roots"`
	Unsent int `json:"unsent"`
}

func (w *world) current(t *testing.T) current {
	t.Helper()
	return decode[current](t, w.call(t, http.MethodGet, "/api/v1/intake/runs/current?source=slipstream-v1", nil), http.StatusOK)
}

type row struct {
	Kind     string `json:"kind"`
	SourceID string `json:"sourceId"`
	Outcome  string `json:"outcome"`
	Reason   *struct {
		Code string `json:"code"`
		Text string `json:"text"`
	} `json:"reason"`
}

func (w *world) rows(t *testing.T) []row {
	t.Helper()
	return decode[struct {
		Rows []row `json:"rows"`
	}](t, w.call(t, http.MethodGet, "/api/v1/intake/runs/"+w.run+"/rows?limit=500", nil), http.StatusOK).Rows
}

type work struct {
	ID          string `json:"id"`
	ContentType string `json:"contentType"`
	Key         string `json:"key"`
	Monitored   string `json:"monitored"`
	Files       int    `json:"files"`
}

// library is every Work by its key.
func (w *world) library(t *testing.T) map[string]work {
	t.Helper()
	rows := decode[struct {
		Rows []work `json:"rows"`
	}](t, w.call(t, http.MethodGet, "/api/v1/library", nil), http.StatusOK).Rows
	out := map[string]work{}
	for _, r := range rows {
		out[r.Key] = r
	}
	return out
}

// monitoring is whether each Item of the Work is monitored, by its code.
func (w *world) monitoring(t *testing.T, id string) map[string]bool {
	t.Helper()
	items := decode[struct {
		Items []struct {
			Monitored bool `json:"monitored"`
			Fields    []struct {
				Key  string `json:"key"`
				Text string `json:"text"`
			} `json:"fields"`
		} `json:"items"`
	}](t, w.call(t, http.MethodGet, "/api/v1/works/"+id, nil), http.StatusOK).Items
	out := map[string]bool{}
	for _, it := range items {
		for _, f := range it.Fields {
			if f.Key == "code" {
				out[f.Text] = it.Monitored
			}
		}
	}
	return out
}

// requests is each Request as "label by requester: decision approval
// decider reason [picks]", sorted.
func (w *world) requests(t *testing.T) []string {
	t.Helper()
	type pick struct {
		Label string `json:"label"`
	}
	var out []string
	for view, decision := range map[string]string{"pending": "pending", "in-progress": "approved", "available": "approved", "denied": "denied"} {
		rows := decode[struct {
			Rows []struct {
				Label string `json:"label"`
				Picks struct {
					Levels []pick `json:"levels"`
					Items  []pick `json:"items"`
				} `json:"picks"`
				Reason    string  `json:"reason"`
				Approval  *string `json:"approval"`
				DecidedBy *string `json:"decidedBy"`
				Requester struct {
					Name string `json:"name"`
				} `json:"requester"`
			} `json:"rows"`
		}](t, w.call(t, http.MethodGet, "/api/v1/requests?view="+view, nil), http.StatusOK).Rows
		for _, r := range rows {
			var picks []string
			for _, p := range slices.Concat(r.Picks.Levels, r.Picks.Items) {
				picks = append(picks, p.Label)
			}
			out = append(out, fmt.Sprintf("%s by %s: %s %s %s %q %v", r.Label, r.Requester.Name, decision, orDash(r.Approval), orDash(r.DecidedBy), r.Reason, picks))
		}
	}
	slices.Sort(out)
	return out
}

func orDash(s *string) string {
	if s == nil {
		return "-"
	}
	return *s
}

// history is each History entry as "kind: words", newest first.
func (w *world) history(t *testing.T) []string {
	t.Helper()
	entries := decode[struct {
		Entries []struct {
			Kind  string `json:"kind"`
			Words string `json:"words"`
		} `json:"entries"`
	}](t, w.call(t, http.MethodGet, "/api/v1/history", nil), http.StatusOK).Entries
	out := make([]string, len(entries))
	for i, e := range entries {
		out[i] = e.Kind + ": " + e.Words
	}
	return out
}

// fingerprint is each file under dir with a hash of its bytes.
func fingerprint(t *testing.T, dir string) map[string][32]byte {
	t.Helper()
	out := map[string][32]byte{}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("read %s: %w", path, err)
		}
		out[path] = sha256.Sum256(data)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// filesUnder is every file under dir, none when dir doesn't exist.
func filesUnder(t *testing.T, dir string) []string {
	t.Helper()
	var out []string
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			out = append(out, path)
		}
		return nil
	})
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}
	return out
}

// TestBringInV1 drives a SlipStream v1 run through the Intake API with
// the Admin's session, from the held scans to the Reset links.
func TestBringInV1(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := launch(t, nil)
		v1 := fingerprint(t, filepath.Dir(w.v1))
		w.openWhileTMDBIsDown(t)
		w.mapAll(t)
		advance(time.Hour)
		if lib, pending := w.library(t), w.imports(t); len(lib) != 0 || len(pending) != 0 {
			t.Fatalf("held scans added %v and left %v, want nothing", lib, pending)
		}

		lift := w.sim.Disk(controller, filepath.Join(w.media, "shelf-movies", "Saltmarsh Radio (2018)"), fault.Hung{})
		w.start(t)
		advance(time.Minute)
		w.broughtIn(t)
		cur := w.current(t)
		compared := map[string]bool{}
		for _, r := range cur.Roots {
			compared[filepath.Base(r.Path)] = r.Compared
		}
		if want := map[string]bool{"shelf-movies": false, "shelf-series": true}; !maps.Equal(compared, want) {
			t.Fatalf("roots compared %v while a shelf-movies folder hangs, want %v", compared, want)
		}

		advance(time.Hour)
		if grabbed := w.grabbed(t); len(grabbed) != 0 {
			t.Fatalf("automatic searches grabbed %v before the first comparison, want none", grabbed)
		}
		orchard := w.library(t)["9000001"].ID
		if r := w.call(t, http.MethodPost, "/api/v1/works/"+orchard+"/search", nil); r.Status != http.StatusAccepted {
			t.Fatalf("Search = %d %s, want 202", r.Status, r.Body)
		}
		advance(30 * time.Minute)
		if grabbed := w.grabbed(t); !slices.Equal(grabbed, []string{"Grabbed The Quiet Orchard"}) {
			t.Fatalf("grabbed %v after Search, want The Quiet Orchard", grabbed)
		}
		lift()
		advance(2 * time.Hour)

		w.matched(t)
		w.quiet(t)
		w.resetLinks(t)

		if got := fingerprint(t, filepath.Dir(w.v1)); !maps.Equal(got, v1) {
			t.Errorf("v1's folder changed: %v, want %v", got, v1)
		}
		dir := w.sim.Node(controller).DataDir()
		if left := slices.Concat(filesUnder(t, dir.IntakeDir()), filesUnder(t, dir.TakenDir())); len(left) != 0 {
			t.Errorf("snapshots %v outlived their run", left)
		}
		w.sealed(t)
	})
}

// broughtIn checks a run that ran to its end: every v1 row comes over,
// is already held or stays behind with a reason, once, and the row
// whose Write fails stays behind.
func (w *world) broughtIn(t *testing.T) {
	t.Helper()
	cur := w.current(t)
	if cur.State != "brought-in" {
		t.Fatalf("the run is %s, want brought-in", cur.State)
	}
	for _, k := range cur.Kinds {
		if k.Done != k.Total {
			t.Errorf("%s brought in %d of %d", k.Kind, k.Done, k.Total)
		}
	}
	rows := w.rows(t)
	seen := map[string]bool{}
	counts := map[string]int{}
	for _, r := range rows {
		id := r.Kind + "/" + r.SourceID
		if seen[id] {
			t.Errorf("row %s is listed twice", id)
		}
		seen[id] = true
		if (r.Outcome == "stay") != (r.Reason != nil && r.Reason.Text != "") {
			t.Errorf("row %s is %s with reason %+v", id, r.Outcome, r.Reason)
		}
		if r.Kind != "setting" {
			counts[r.Kind+" "+r.Outcome]++
		}
	}
	want := map[string]int{
		"account bring": 4, "account have": 1, "client bring": 1, "connection bring": 1, "email bring": 4, "mail bring": 1,
		"member bring": 3, "member-connection bring": 1, "member-connection stay": 1, "request bring": 8,
		"work:movie bring": 4, "work:movie stay": 1, "work:series bring": 2,
	}
	if !maps.Equal(counts, want) {
		t.Errorf("rows by kind and outcome %v, want %v", counts, want)
	}
	i := slices.IndexFunc(rows, func(r row) bool { return r.Kind == "member-connection" && r.Outcome == "stay" })
	if r := rows[i]; r.Reason.Code != "write_failed" || !strings.HasSuffix(r.Reason.Text, ". Everything else came over.") {
		t.Errorf("the failing connection stays with %+v, want write_failed ending Everything else came over.", r.Reason)
	}
	w.searchesOff(t)
}

// searchesOff checks RSS sync and Backlog search read Off, though v1
// never saved either.
func (w *world) searchesOff(t *testing.T) {
	t.Helper()
	fields := decode[struct {
		Settings []struct {
			Key   string          `json:"key"`
			Value json.RawMessage `json:"value"`
		} `json:"settings"`
	}](t, w.call(t, http.MethodGet, "/api/v1/search-settings", nil), http.StatusOK).Settings
	got := map[string]string{}
	for _, f := range fields {
		if f.Key == "search.rssOn" || f.Key == "search.backlogOn" {
			got[f.Key] = string(f.Value)
		}
	}
	if want := map[string]string{"search.rssOn": "false", "search.backlogOn": "false"}; !maps.Equal(got, want) {
		t.Errorf("after the bring-in automatic search reads %v, want %v", got, want)
	}
}

func (w *world) grabbed(t *testing.T) []string {
	t.Helper()
	var out []string
	for _, e := range w.history(t) {
		if words, ok := strings.CutPrefix(e, "grabbed: "); ok {
			out = append(out, words)
		}
	}
	return out
}

type pending struct {
	Folder string `json:"folder"`
	Files  []struct {
		Reason struct {
			Code string `json:"code"`
		} `json:"reason"`
	} `json:"files"`
	Suggestion *struct {
		Key string `json:"key"`
	} `json:"suggestion"`
}

func (w *world) imports(t *testing.T) []pending {
	t.Helper()
	return decode[struct {
		Imports []pending `json:"imports"`
	}](t, w.call(t, http.MethodGet, "/api/v1/imports", nil), http.StatusOK).Imports
}

// matched checks what the first comparisons made of the shelves: each
// recorded folder joined its Work whatever its title, no Work was
// adopted, and the stray folder waits for one click.
func (w *world) matched(t *testing.T) {
	t.Helper()
	got := map[string]int{}
	lib := w.library(t)
	for key, wk := range lib {
		got[key] = wk.Files
	}
	want := map[string]int{"9000101": 1, "9000102": 1, "9000104": 1, "9000001": 1, "9100201": 3, "9100202": 1}
	if !maps.Equal(got, want) {
		t.Errorf("library files by key %v, want %v", got, want)
	}
	for _, r := range w.current(t).Roots {
		if !r.Compared {
			t.Errorf("root %s isn't compared once its scan finished", r.Root)
		}
	}
	i := slices.IndexFunc(w.imports(t), func(p pending) bool { return p.Folder == "Copper Kettle (2012).mkv" })
	if i < 0 {
		t.Fatal("the stray Copper Kettle file isn't in Pending imports")
	}
	if p := w.imports(t)[i]; p.Files[0].Reason.Code != "not_brought_in" || p.Suggestion == nil || p.Suggestion.Key != "9000105" {
		t.Errorf("Copper Kettle waits with %+v, want not_brought_in suggesting 9000105", p)
	}
	for _, tc := range []struct {
		key  string
		want map[string]bool
	}{
		{"9100201", map[string]bool{"S01E01": true, "S01E02": false, "S02E05": false, "S02E06": true}},
		{"9100202", map[string]bool{"S01E01": true, "S02E05": false}},
	} {
		if got := w.monitoring(t, lib[tc.key].ID); !maps.Equal(got, tc.want) {
			t.Errorf("%s monitors %v, want %v", tc.key, got, tc.want)
		}
	}
	wantRequests := []string{
		`Brass Meridian by maya: approved admin deputy "" [Season 2]`,
		`Copper Kettle by maya: pending - - "" []`,
		`Lanterns at Low Tide by deputy: approved own - "" []`,
		`Nightfall by theo: denied - - "Denied in SlipStream v1." []`,
		`Saltmarsh Radio by maya: approved admin - "" []`,
		`The Quiet Orchard by june: approved auto - "" []`,
		`The Tin Signal by maya: approved admin Ada Okafor "" [Dead Air]`,
		`The Tin Signal by maya: approved admin Ada Okafor "" [Season 1 Season 2]`,
	}
	if got := w.requests(t); !slices.Equal(got, wantRequests) {
		t.Errorf("requests\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(wantRequests, "\n"))
	}
}

// quiet checks execute's Delayed Requests stamp nothing, and that nothing
// reached a mailbox for Accounts that never signed in.
func (w *world) quiet(t *testing.T) {
	t.Helper()
	for _, e := range w.history(t) {
		if strings.HasPrefix(e, "request_delayed: ") {
			t.Errorf("History has %q, want every Delayed stamp quiet", e)
		}
	}
	if letters := w.box.Letters(); len(letters) != 0 {
		t.Errorf("mailed %v before any Reset link, want nothing", letters)
	}
}

// resetLinks sends the run's Reset links and signs maya in with hers,
// checking her list holds only the grabbed Ready.
func (w *world) resetLinks(t *testing.T) {
	t.Helper()
	w.session = w.sim.API().SignIn(controller)
	signIn := map[string]string{"email": "maya@example.test", "pin": memberPIN}
	if r := w.as(t, "", http.MethodPost, "/api/v1/session", signIn); r.Status == http.StatusOK {
		t.Fatalf("maya signed in before a Reset link: %s", r.Body)
	}
	if r := w.call(t, http.MethodPut, "/api/v1/identity/address", map[string]string{"address": "https://home.example.test"}); r.Status != http.StatusOK {
		t.Fatalf("setting the address = %d %s", r.Status, r.Body)
	}
	sent := decode[struct {
		Mail  bool `json:"mail"`
		Links []struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"links"`
	}](t, w.call(t, http.MethodPost, "/api/v1/intake/runs/"+w.run+"/reset-links", nil), http.StatusOK)
	if !sent.Mail || len(sent.Links) != 1 || sent.Links[0].Name != "maya" {
		t.Fatalf("Reset links %+v, want one mailed to maya", sent)
	}
	advance(time.Minute)
	letters := w.box.Letters()
	if len(letters) != 1 || letters[0].To != "maya@example.test" || !strings.HasPrefix(letters[0].Subject, "Set your PIN") {
		t.Errorf("mailed %v, want maya's Set your PIN", letters)
	}
	if u := w.current(t).Unsent; u != 0 {
		t.Errorf("%d people not sent, want 0", u)
	}
	_, token, _ := strings.Cut(sent.Links[0].URL, "#token=")
	decode[json.RawMessage](t, w.as(t, "", http.MethodPost, "/api/v1/reset-links/by-token/"+token+"/pin", map[string]string{"pin": memberPIN}), http.StatusOK)
	maya := w.sim.API().SignInAs(controller, signIn["email"], memberPIN)
	notices := decode[struct {
		Rows []struct {
			Event string `json:"event"`
			Title string `json:"title"`
		} `json:"rows"`
	}](t, w.as(t, maya, http.MethodGet, "/api/v1/account/notifications?limit=100", nil), http.StatusOK).Rows
	var got []string
	for _, n := range notices {
		got = append(got, n.Event+": "+n.Title)
	}
	if !slices.Equal(got, []string{"request_ready: The Quiet Orchard is ready to watch"}) {
		t.Errorf("maya's notices %v, want only the grabbed Ready", got)
	}
}

// sealed checks no secret v1 kept is in an answer, a log line or the
// library in the clear.
func (w *world) sealed(t *testing.T) {
	t.Helper()
	w.mu.Lock()
	places := map[string][]string{"answers": slices.Clone(w.answers), "log": w.sim.Node(controller).Log()}
	w.mu.Unlock()
	lib := w.sim.Node(controller).Half().Library
	tables, err := lib.QueryContext(t.Context(), "SELECT name FROM sqlite_master WHERE type = 'table'")
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for tables.Next() {
		var name string
		if err := tables.Scan(&name); err != nil {
			t.Fatal(err)
		}
		names = append(names, name)
	}
	if err := errors.Join(tables.Err(), tables.Close()); err != nil {
		t.Fatal(err)
	}
	for _, name := range names {
		places["table "+name] = cells(t, lib, name)
	}
	for place, texts := range places {
		for _, text := range texts {
			for _, s := range fakev1.HomeSecrets {
				if strings.Contains(text, s) {
					t.Errorf("%s carries the secret %s: %s", place, s, text)
				}
			}
		}
	}
}

func cells(t *testing.T, lib *storage.DB[storage.Library], table string) []string {
	t.Helper()
	rows, err := lib.QueryContext(t.Context(), `SELECT * FROM "`+table+`"`)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	cols, err := rows.Columns()
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for rows.Next() {
		values := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range values {
			ptrs[i] = &values[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			t.Fatal(err)
		}
		for _, v := range values {
			out = append(out, fmt.Sprintf("%s", v))
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// TestBringInV1Resumes stops the Controller at each batch of a run and
// starts it again, and wants the library an unstopped run makes.
func TestBringInV1Resumes(t *testing.T) {
	var whole, stopped []string
	synctest.Test(t, func(t *testing.T) {
		w := launch(t, nil)
		w.prepare(t)
		w.start(t)
		advance(time.Minute)
		whole = w.summary(t)
	})
	synctest.Test(t, func(t *testing.T) {
		var mu sync.Mutex
		seen, at := 0, 1
		hit := make(chan struct{}, 1)
		w := launch(t, func(ctx context.Context, _ string) error {
			mu.Lock()
			seen++
			stop := seen == at
			mu.Unlock()
			if !stop {
				return nil
			}
			hit <- struct{}{}
			<-ctx.Done()
			return ctx.Err()
		})
		w.prepare(t)
		w.start(t)
		stops := 0
		for {
			advance(time.Minute)
			select {
			case <-hit:
			default:
				if want := len(w.current(t).Kinds); stops != want {
					t.Errorf("stopped at %d batches, want one stop at each of %d", stops, want)
				}
				w.broughtIn(t)
				stopped = w.summary(t)
				return
			}
			if r := w.call(t, http.MethodPost, "/api/v1/first-run/finish", nil); r.Status != http.StatusConflict {
				t.Fatalf("finishing first setup while bringing in = %d %s, want 409", r.Status, r.Body)
			}
			stops++
			n := w.sim.Node(controller)
			n.Stop()
			mu.Lock()
			at = seen + 2
			mu.Unlock()
			n.Start()
		}
	})
	if !slices.Equal(stopped, whole) {
		t.Errorf("a stopped run made\n%s\nwant\n%s", strings.Join(stopped, "\n"), strings.Join(whole, "\n"))
	}
}

// summary is what a run made, without ids or times.
func (w *world) summary(t *testing.T) []string {
	t.Helper()
	var out []string
	for _, wk := range w.library(t) {
		out = append(out, fmt.Sprintf("work %s %s %s", wk.ContentType, wk.Key, wk.Monitored))
	}
	accounts := decode[struct {
		Accounts []struct {
			Email       string `json:"email"`
			DisplayName string `json:"displayName"`
			Admin       bool   `json:"admin"`
			Disabled    bool   `json:"disabled"`
			PIN         struct {
				State string `json:"state"`
			} `json:"pin"`
		} `json:"accounts"`
	}](t, w.call(t, http.MethodGet, "/api/v1/accounts", nil), http.StatusOK).Accounts
	for _, a := range accounts {
		out = append(out, fmt.Sprintf("account %s %s admin=%t disabled=%t pin=%s", a.DisplayName, a.Email, a.Admin, a.Disabled, a.PIN.State))
	}
	for _, r := range w.requests(t) {
		out = append(out, "request "+r)
	}
	for _, r := range w.rows(t) {
		out = append(out, fmt.Sprintf("row %s %s %s", r.Kind, r.SourceID, r.Outcome))
	}
	for _, name := range []string{"notifications_connection", "downloadclients_client"} {
		out = append(out, fmt.Sprintf("%s cells %d", name, len(cells(t, w.sim.Node(controller).Half().Library, name))))
	}
	slices.Sort(out)
	return out
}
