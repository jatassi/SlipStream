// Package trash is fake-trash: TRaSH Guides as GitHub serves it to an
// unauthenticated client. Its api routes answer a ref's commit sha with an
// ETag, a commit's JSON and a recursive tree, and its raw route each file
// at a commit. Master is snapshot A, the pin every release bundles, or
// snapshot B, which make arr-sync derives from A with a scripted edit
// list (cmd/arr-sync/trashnext.go). Both stay readable by sha.
package trash

import (
	"archive/tar"
	"bytes"
	"cmp"
	"compress/gzip"
	"context"
	"crypto/sha1" //nolint:gosec // G505: git names trees by SHA-1
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jatassi/slipstream/fakes/fake"
	"github.com/jatassi/slipstream/fakes/scenario"
	"github.com/jatassi/slipstream/internal/node"
	"github.com/jatassi/slipstream/internal/node/endpoint"
	"github.com/jatassi/slipstream/internal/trash"
)

var (
	// Next makes snapshot B master.
	Next = fake.CueSpec{Name: "trash-next"}
	// Down answers the next {"calls": n} requests, 1 when unnamed, with 503.
	Down = fake.CueSpec{Name: "trash-down"}
	// RateLimit answers the next {"calls": n} API requests, 1 when
	// unnamed, with {"status": 403 or 429}, 403 when unnamed, and
	// x-ratelimit-remaining 0 with a reset an hour on. It answers the reset.
	RateLimit = fake.CueSpec{Name: "trash-rate-limit"}
	// BadBlob serves the next {"calls": n} raw files, 1 when unnamed, with
	// a byte that doesn't match the sha the tree lists.
	BadBlob = fake.CueSpec{Name: "trash-bad-blob"}
	// Truncated serves the next {"calls": n} trees, 1 when unnamed, cut in
	// half and marked truncated.
	Truncated = fake.CueSpec{Name: "trash-truncated"}
)

// API and Raw are the paths fake-trash serves GitHub's REST API for the
// repository and its raw files under, as the real hosts do.
const (
	API = "/repos/TRaSH-Guides/Guides"
	Raw = "/TRaSH-Guides/Guides"
)

// Fake is reached through endpoints.trash.
var Fake = fake.Spec{
	Name:      "trash",
	TLS:       fake.FrontTLS,
	New:       newServer,
	Endpoints: func(e *node.EndpointsBlock, at fake.Address) { e.Trash = Endpoints(at) },
	Online:    fake.OnlineSuite("trash"),
	Cues:      []fake.CueSpec{Next, Down, RateLimit, BadBlob, Truncated},
}

// Endpoints point SlipStream's TRaSH Guides fetch at fake-trash at at.
func Endpoints(at fake.Address) trash.Endpoints {
	e := trash.DefaultEndpoints()
	e.API = endpoint.MustParseURL(at.URL(API))
	e.Raw = endpoint.MustParseURL(at.URL(Raw))
	return e
}

//go:embed snapshot/next.tar.gz
var next []byte

// snapshot is one commit fake-trash serves.
type snapshot struct {
	Commit string
	Date   time.Time
	// Paths are each file's blob sha.
	Paths map[string]string
}

func (s snapshot) tree() string { return fakeSHA("tree " + s.Commit) }

type server struct {
	snapshots map[string]snapshot
	blobs     map[string][]byte
	a, b      string

	mu                            sync.Mutex
	master                        string
	down, limited, bad, truncated int
	limitStatus                   int
}

// load reads snapshot A from the bundle and snapshot B from its embedded
// index and blobs.
func load() (*server, error) {
	bundled, err := trash.BundledFiles()
	if err != nil {
		return nil, fmt.Errorf("read the bundled snapshot: %w", err)
	}
	b, err := untar(next)
	if err != nil {
		return nil, fmt.Errorf("read snapshot B: %w", err)
	}
	srv := &server{snapshots: map[string]snapshot{}, blobs: map[string][]byte{}}
	for _, files := range []map[string][]byte{bundled, b} {
		for name, content := range files {
			if sha, ok := strings.CutPrefix(name, "blobs/"); ok {
				srv.blobs[sha] = content
			}
		}
	}
	if srv.a, err = srv.index(bundled); err != nil {
		return nil, err
	}
	if srv.b, err = srv.index(b); err != nil {
		return nil, err
	}
	return srv, nil
}

// index reads the one commit index in files and answers its commit.
func (s *server) index(files map[string][]byte) (string, error) {
	for name, content := range files {
		if !strings.HasPrefix(name, "commits/") {
			continue
		}
		var snap snapshot
		if err := json.Unmarshal(content, &snap); err != nil {
			return "", fmt.Errorf("read %s: %w", name, err)
		}
		for file, sha := range snap.Paths {
			if _, ok := s.blobs[sha]; !ok {
				return "", fmt.Errorf("%s lists %s at blob %s, which fake-trash lacks", name, file, sha)
			}
		}
		s.snapshots[snap.Commit] = snap
		return snap.Commit, nil
	}
	return "", errors.New("it holds no commit")
}

func newServer(sc scenario.Scenario, env fake.Env) (fake.Server, error) {
	srv, err := load()
	if err != nil {
		return nil, err
	}
	srv.master = srv.a
	if sc.Trash != nil && sc.Trash.Snapshot == "b" {
		srv.master = srv.b
	}
	if err := fake.OnCue(env, Next.Name, srv.serveNext); err != nil {
		return nil, err
	}
	if err := fake.OnCue(env, RateLimit.Name, srv.limit); err != nil {
		return nil, err
	}
	for spec, n := range map[fake.CueSpec]*int{Down: &srv.down, BadBlob: &srv.bad, Truncated: &srv.truncated} {
		if err := fake.OnCue(env, spec.Name, func(_ context.Context, c Calls) (any, error) { return srv.answerNext(n, c), nil }); err != nil {
			return nil, err
		}
	}
	return fake.HTTP(env, fake.Routes{
		"commit": {Pattern: "GET " + API + "/commits/{ref}", Handler: srv.commit},
		"tree":   {Pattern: "GET " + API + "/git/trees/{sha}", Handler: srv.tree},
		"raw":    {Pattern: "GET " + Raw + "/{sha}/{path...}", Handler: srv.raw},
	}), nil
}

// Calls is how many requests a cue answers.
type Calls struct {
	Calls int `json:"calls"`
}

type answered struct {
	Calls int `json:"calls"`
}

func (s *server) answerNext(n *int, c Calls) answered {
	s.mu.Lock()
	defer s.mu.Unlock()
	*n += max(c.Calls, 1)
	return answered{*n}
}

// Master is the commit master names after a cue.
type Master struct {
	Commit string `json:"commit"`
}

func (s *server) serveNext(context.Context, struct{}) (any, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.master = s.b
	return Master{Commit: s.master}, nil
}

// Limit is how RateLimit plays.
type Limit struct {
	Calls  int `json:"calls"`
	Status int `json:"status"`
}

// Limited is when a rate limit the fake plays resets.
type Limited struct {
	Reset time.Time `json:"reset"`
}

const limitFor = time.Hour

func (s *server) limit(_ context.Context, l Limit) (any, error) {
	status := cmp.Or(l.Status, http.StatusForbidden)
	if status != http.StatusForbidden && status != http.StatusTooManyRequests {
		return nil, fmt.Errorf("status %d isn't 403 or 429", status)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.limited += max(l.Calls, 1)
	s.limitStatus = status
	return Limited{Reset: reset()}, nil
}

func reset() time.Time { return time.Now().Add(limitFor).Truncate(time.Second) }

// refused answers true, having written the answer, when a cue plays on
// this request. api is whether it is an API request. s.mu is held.
func (s *server) refused(w http.ResponseWriter, api bool) bool {
	switch {
	case s.down > 0:
		s.down--
		http.Error(w, "Service Unavailable", http.StatusServiceUnavailable)
		return true
	case api && s.limited > 0:
		s.limited--
		h := w.Header()
		h.Set("X-Ratelimit-Limit", "60")
		h.Set("X-Ratelimit-Remaining", "0")
		h.Set("X-Ratelimit-Used", "60")
		h.Set("X-Ratelimit-Reset", strconv.FormatInt(reset().Unix(), 10))
		h.Set("X-Ratelimit-Resource", "core")
		writeJSON(w, s.limitStatus, map[string]string{
			"message":           "API rate limit exceeded for 127.0.0.1. (But here's the good news: Authenticated requests get a higher rate limit. Check out the documentation for more details.)",
			"documentation_url": "https://docs.github.com/rest/overview/resources-in-the-rest-api#rate-limiting",
		})
		return true
	}
	return false
}

func notFound(w http.ResponseWriter) {
	writeJSON(w, http.StatusNotFound, map[string]string{"message": "Not Found", "documentation_url": "https://docs.github.com/rest", "status": "404"})
}

// commit answers GET commits/{ref}: the sha alone with an ETag for
// application/vnd.github.sha, else the commit's JSON.
func (s *server) commit(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.refused(w, true) {
		return
	}
	ref := r.PathValue("ref")
	if ref == "master" {
		ref = s.master
	}
	snap, ok := s.snapshots[ref]
	if !ok {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"message": "No commit found for SHA: " + ref, "documentation_url": "https://docs.github.com/rest/commits/commits#get-a-commit", "status": "422"})
		return
	}
	if !strings.Contains(r.Header.Get("Accept"), "application/vnd.github.sha") {
		writeJSON(w, http.StatusOK, commitJSON(snap, r))
		return
	}
	etag := `"` + snap.Commit + `"`
	w.Header().Set("ETag", etag)
	if strings.TrimPrefix(r.Header.Get("If-None-Match"), "W/") == etag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	w.Header().Set("Content-Type", "application/vnd.github.sha; charset=utf-8")
	_, _ = io.WriteString(w, snap.Commit)
}

func (s *server) tree(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.refused(w, true) {
		return
	}
	var snap snapshot
	for _, c := range s.snapshots {
		if c.tree() == r.PathValue("sha") {
			snap = c
		}
	}
	if snap.Commit == "" {
		notFound(w)
		return
	}
	entries := treeEntries(snap, s.blobs, r)
	truncated := false
	if s.truncated > 0 {
		s.truncated--
		entries, truncated = entries[:len(entries)/2], true
	}
	writeJSON(w, http.StatusOK, map[string]any{"sha": snap.tree(), "url": apiURL(r, "/git/trees/"+snap.tree()), "tree": entries, "truncated": truncated})
}

func (s *server) raw(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.refused(w, false) {
		return
	}
	snap, ok := s.snapshots[r.PathValue("sha")]
	sha, listed := snap.Paths[r.PathValue("path")]
	if !ok || !listed {
		http.Error(w, "404: Not Found", http.StatusNotFound)
		return
	}
	body := s.blobs[sha]
	if s.bad > 0 {
		s.bad--
		body = append(slices.Clone(body), '\n')
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("ETag", `"`+sha+`"`)
	_, _ = w.Write(body)
}

// treeEntry is one entry of a tree. A folder has no size.
type treeEntry struct {
	Path string `json:"path"`
	Mode string `json:"mode"`
	Type string `json:"type"`
	SHA  string `json:"sha"`
	Size *int   `json:"size,omitempty"`
	URL  string `json:"url"`
}

// treeEntries are a recursive tree's entries: each folder above a file
// and each file, sorted by path as git sorts them.
func treeEntries(snap snapshot, blobs map[string][]byte, r *http.Request) []treeEntry {
	dirs := map[string]bool{}
	for file := range snap.Paths {
		for d := path.Dir(file); d != "."; d = path.Dir(d) {
			dirs[d] = true
		}
	}
	var out []treeEntry
	for d := range dirs {
		sha := fakeSHA("tree " + snap.Commit + " " + d)
		out = append(out, treeEntry{Path: d, Mode: "040000", Type: "tree", SHA: sha, URL: apiURL(r, "/git/trees/"+sha)})
	}
	for p, sha := range snap.Paths {
		size := len(blobs[sha])
		out = append(out, treeEntry{Path: p, Mode: "100644", Type: "blob", SHA: sha, Size: &size, URL: apiURL(r, "/git/blobs/"+sha)})
	}
	slices.SortFunc(out, func(a, b treeEntry) int { return strings.Compare(a.Path, b.Path) })
	return out
}

func commitJSON(snap snapshot, r *http.Request) map[string]any {
	person := map[string]any{"name": "TRaSH", "email": "trash@fake.invalid", "date": snap.Date.UTC().Format(time.RFC3339)}
	return map[string]any{
		"sha":          snap.Commit,
		"node_id":      "C_" + snap.Commit[:20],
		"url":          apiURL(r, "/commits/"+snap.Commit),
		"html_url":     "https://github.com/TRaSH-Guides/Guides/commit/" + snap.Commit,
		"comments_url": apiURL(r, "/commits/"+snap.Commit+"/comments"),
		"commit": map[string]any{
			"url":           apiURL(r, "/git/commits/"+snap.Commit),
			"author":        person,
			"committer":     person,
			"message":       "fake-trash snapshot",
			"tree":          map[string]any{"url": apiURL(r, "/git/trees/"+snap.tree()), "sha": snap.tree()},
			"comment_count": 0,
			"verification":  map[string]any{"verified": false, "reason": "unsigned", "signature": nil, "payload": nil, "verified_at": nil},
		},
		"parents": []any{},
		"stats":   map[string]any{"total": 0, "additions": 0, "deletions": 0},
		"files":   []any{},
	}
}

func apiURL(r *http.Request, p string) string { return "https://" + r.Host + API + p }

func writeJSON(w http.ResponseWriter, status int, v any) {
	body, err := json.Marshal(v)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(body)
}

func fakeSHA(s string) string {
	sum := sha1.Sum([]byte(s)) //nolint:gosec // G401: see the import
	return hex.EncodeToString(sum[:])
}

func untar(gz []byte) (map[string][]byte, error) {
	zr, err := gzip.NewReader(bytes.NewReader(gz))
	if err != nil {
		return nil, fmt.Errorf("unzip: %w", err)
	}
	files := map[string][]byte{}
	tr := tar.NewReader(zr)
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return files, nil
		}
		if err != nil {
			return nil, fmt.Errorf("read: %w", err)
		}
		if files[h.Name], err = io.ReadAll(tr); err != nil {
			return nil, fmt.Errorf("read %s: %w", h.Name, err)
		}
	}
}
