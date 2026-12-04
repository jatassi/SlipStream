package trash_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jatassi/slipstream/fakes/fake/faketest"
	"github.com/jatassi/slipstream/fakes/scenario"
	faketrash "github.com/jatassi/slipstream/fakes/trash"
	"github.com/jatassi/slipstream/internal/node/endpoint"
	"github.com/jatassi/slipstream/internal/trash"
)

// served is fake-trash with a client that counts its raw downloads.
type served struct {
	faketest.Served
	fetcher trash.Fetcher
	raw     *rawCounter
}

type rawCounter struct {
	next http.RoundTripper
	mu   sync.Mutex
	got  []string
}

func (c *rawCounter) RoundTrip(r *http.Request) (*http.Response, error) {
	if p, ok := strings.CutPrefix(r.URL.Path, faketrash.Raw+"/"); ok {
		_, file, _ := strings.Cut(p, "/")
		c.mu.Lock()
		c.got = append(c.got, file)
		c.mu.Unlock()
	}
	return c.next.RoundTrip(r) //nolint:wrapcheck // a RoundTripper hands its transport's error on unchanged
}

func (c *rawCounter) take() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	got := c.got
	c.got = nil
	return got
}

func serveTrash(t *testing.T, s scenario.Scenario) served {
	t.Helper()
	f := faketest.Loopback(t, faketrash.Fake, s)
	raw := &rawCounter{next: f.Client.Transport}
	client := *f.Client
	client.Transport = raw
	return served{Served: f, raw: raw, fetcher: trash.Fetcher{Client: &client, Endpoints: faketrash.Endpoints(f.Address), Timings: trash.DefaultTimings()}}
}

func next(t *testing.T, f served) string {
	t.Helper()
	b, err := json.Marshal(f.Cue(t, faketrash.Next.Name, nil))
	if err != nil {
		t.Fatal(err)
	}
	var m faketrash.Master
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	return m.Commit
}

func fetch(t *testing.T, f served, s *trash.Store, etag string) trash.Fetched {
	t.Helper()
	got, err := f.fetcher.Fetch(t.Context(), s, etag)
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	return got
}

// storedIndex is the paths of commit as the store's index lists them.
func storedIndex(t *testing.T, dir, commit string) map[string]string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, "commits", commit+".json"))
	if err != nil {
		t.Fatal(err)
	}
	var idx struct {
		Paths map[string]string `json:"paths"`
	}
	if err := json.Unmarshal(b, &idx); err != nil {
		t.Fatal(err)
	}
	return idx.Paths
}

func TestTheBundledCommitNeedsNoDownloadAndItsETagAnswers304(t *testing.T) {
	f := serveTrash(t, scenario.Scenario{})
	s := trash.OpenStore(t.TempDir())
	got := fetch(t, f, s, "")
	if got.Unchanged || got.Commit != bundled(t).Commit || got.ETag == "" {
		t.Fatalf("Fetch = %+v, want the bundled commit %s with an ETag", got, bundled(t).Commit)
	}
	if raw := f.raw.take(); len(raw) != 0 {
		t.Errorf("fetching the bundled commit downloaded %v", raw)
	}
	if again := fetch(t, f, s, got.ETag); !again.Unchanged || again.ETag != got.ETag {
		t.Errorf("Fetch with the ETag = %+v, want unchanged", again)
	}
}

func TestOnlyBlobsNotHeldAreFetched(t *testing.T) {
	f := serveTrash(t, scenario.Scenario{})
	dir := t.TempDir()
	s := trash.OpenStore(dir)
	b := next(t, f)
	if got := fetch(t, f, s, ""); got.Commit != b {
		t.Fatalf("Fetch after trash-next = %s, want snapshot B %s", got.Commit, b)
	}
	fresh := trash.OpenStore(t.TempDir())
	want := map[string]bool{}
	for file, sha := range storedIndex(t, dir, b) {
		if !fresh.HasBlob(sha) {
			want[file] = true
		}
	}
	raw := f.raw.take()
	if len(want) == 0 || len(raw) != len(want) {
		t.Fatalf("downloaded %d files, want the %d whose blobs the bundle lacks", len(raw), len(want))
	}
	for _, file := range raw {
		if !want[file] {
			t.Errorf("downloaded %s, whose blob the bundle holds", file)
		}
	}
	snap, err := s.Read(b)
	if err != nil {
		t.Fatalf("read snapshot B from the store: %v", err)
	}
	if _, ok := snap.Guide(trash.Radarr).Formats["5608c71bcebba0a5e666223bae8c9227"]; ok {
		t.Error("snapshot B still holds HD Bluray Tier 03, which its edits remove")
	}
	if got := fetch(t, f, s, ""); got.Commit != b {
		t.Fatalf("refetch = %s, want %s", got.Commit, b)
	}
	if raw := f.raw.take(); len(raw) != 0 {
		t.Errorf("refetching a stored commit downloaded %v", raw)
	}
}

func TestASnapshotWithOneBadBlobIsRefusedWhole(t *testing.T) {
	f := serveTrash(t, scenario.Scenario{})
	dir := t.TempDir()
	s := trash.OpenStore(dir)
	b := next(t, f)
	f.Cue(t, faketrash.BadBlob.Name, nil)
	_, err := f.fetcher.Fetch(t.Context(), s, "")
	if _, ok := errors.AsType[*trash.ChecksumError](err); !ok {
		t.Fatalf("Fetch with a bad blob = %v, want a ChecksumError", err)
	}
	if s.Has(b) {
		t.Error("the store holds snapshot B after a blob failed its checksum")
	}
	if entries, _ := os.ReadDir(filepath.Join(dir, "blobs")); len(entries) != 0 {
		t.Errorf("the store kept %d blobs of the refused snapshot", len(entries))
	}
	if got := fetch(t, f, s, ""); got.Commit != b {
		t.Errorf("the next fetch = %s, want snapshot B", got.Commit)
	}
}

func TestFetchFailuresAreTyped(t *testing.T) {
	f := serveTrash(t, scenario.Scenario{})
	s := trash.OpenStore(t.TempDir())
	f.Cue(t, faketrash.Down.Name, nil)
	if _, err := f.fetcher.Fetch(t.Context(), s, ""); !isType[*trash.NotRespondingError](err) {
		t.Errorf("Fetch while down = %v, want a NotRespondingError", err)
	}
	for _, status := range []int{http.StatusForbidden, http.StatusTooManyRequests} {
		b, err := json.Marshal(f.Cue(t, faketrash.RateLimit.Name, faketrash.Limit{Status: status}))
		if err != nil {
			t.Fatal(err)
		}
		var limited faketrash.Limited
		if err := json.Unmarshal(b, &limited); err != nil {
			t.Fatal(err)
		}
		_, err = f.fetcher.Fetch(t.Context(), s, "")
		if rl, ok := errors.AsType[*trash.RateLimitedError](err); !ok || !rl.Until.Equal(limited.Reset) {
			t.Errorf("Fetch while limited with %d = %v, want limited until %s", status, err, limited.Reset)
		}
	}
	next(t, f)
	f.Cue(t, faketrash.Truncated.Name, nil)
	if _, err := f.fetcher.Fetch(t.Context(), s, ""); !isType[*trash.TruncatedError](err) {
		t.Errorf("Fetch of a truncated tree = %v, want a TruncatedError", err)
	}
}

func isType[E error](err error) bool {
	_, ok := errors.AsType[E](err)
	return ok
}

func TestRetryAfterSetsTheLimit(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Retry-After", "120")
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	t.Cleanup(srv.Close)
	e := trash.DefaultEndpoints()
	e.API, e.Raw = endpoint.MustParseURL(srv.URL), endpoint.MustParseURL(srv.URL)
	before := time.Now()
	_, err := trash.Fetcher{Client: srv.Client(), Endpoints: e, Timings: trash.DefaultTimings()}.Fetch(t.Context(), trash.OpenStore(t.TempDir()), "")
	rl, ok := errors.AsType[*trash.RateLimitedError](err)
	if !ok || rl.Until.Before(before.Add(120*time.Second)) || rl.Until.After(time.Now().Add(120*time.Second)) {
		t.Fatalf("Fetch on a 429 with Retry-After 120 = %v, want limited for two minutes", err)
	}
}

func TestASnapshotOlderThanTheLibrarysCommitIsNeverChosen(t *testing.T) {
	f := serveTrash(t, scenario.Scenario{})
	a := bundled(t)
	empty := trash.OpenStore(t.TempDir())
	s := trash.OpenStore(t.TempDir())
	b := next(t, f)
	fetch(t, f, s, "")
	bDate := a.Date.Add(24 * time.Hour)
	for _, c := range []struct {
		name    string
		store   *trash.Store
		library trash.Compared
		want    string
	}{
		{"a library that tracks nothing takes the newest", s, trash.Compared{}, b},
		{"a library at the bundle's commit takes the bundle", empty, trash.Compared{Commit: a.Commit, Date: a.Date}, a.Commit},
		{"a library at the bundle's commit takes a newer stored one", s, trash.Compared{Commit: a.Commit, Date: a.Date}, b},
		{"a library at B takes B", s, trash.Compared{Commit: b, Date: bDate}, b},
		{"a library at B never takes the older bundle", empty, trash.Compared{Commit: b, Date: bDate}, ""},
		{"a library newer than everything held takes nothing", s, trash.Compared{Commit: strings.Repeat("c", 40), Date: bDate.Add(time.Hour)}, ""},
		{"a library at a commit not held takes only newer ones", s, trash.Compared{Commit: strings.Repeat("c", 40), Date: a.Date}, b},
	} {
		t.Run(c.name, func(t *testing.T) {
			snap, err := c.store.Current(c.library)
			if c.want == "" {
				if !errors.Is(err, trash.ErrBehindLibrary) {
					t.Fatalf("Current = %v, %v; want ErrBehindLibrary", snap, err)
				}
				return
			}
			if err != nil || snap.Commit != c.want {
				t.Fatalf("Current = %v, %v; want %s", snap, err, c.want)
			}
		})
	}
}

func TestScenarioSnapshotBServesBAsMaster(t *testing.T) {
	f := serveTrash(t, scenario.Scenario{Trash: &scenario.Trash{Snapshot: "b"}})
	got := fetch(t, f, trash.OpenStore(t.TempDir()), "")
	if got.Commit == bundled(t).Commit {
		t.Fatalf("master is snapshot A under trash: {snapshot: b}")
	}
	if b := next(t, f); b != got.Commit {
		t.Errorf("master is %s, and trash-next names B %s", got.Commit, b)
	}
}
