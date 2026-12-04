// Package trash is the conformance suite for TRaSH Guides on GitHub: it
// makes the requests SlipStream's fetch makes, against fake-trash on
// every PR and against api.github.com and raw.githubusercontent.com in
// the online job, unauthenticated, so a fake that drifts from GitHub
// fails. shape.json was first written from the examples in GitHub's REST
// description (github/rest-api-description) for "Get a commit" and "Get a
// tree" recursively; the online job's -update rewrites it from GitHub.
package trash

import (
	_ "embed"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/jatassi/slipstream/conformance/internal/shape"
	"github.com/jatassi/slipstream/internal/trash"
)

//go:embed shape.json
var shapeJSON []byte

type Target struct {
	// Endpoints is the fake's front, or the real default.
	Endpoints trash.Endpoints
	// Client trusts the run CA for the fake and the system roots online.
	Client *http.Client
	// Record, when set, takes every JSON body in place of the check
	// against shape.json; the online suite's -update sets it.
	Record func(key string, body []byte)
}

// Run asserts what SlipStream's fetch reads holds on both sides: the ref
// answers a commit sha with an ETag that a second request turns into a
// 304, the commit names its committer date and tree, the recursive tree
// isn't truncated and lists metadata.json as a blob, and metadata.json's
// raw bytes hash to that blob's sha and list both apps' paths.
func Run(t *testing.T, tgt Target) {
	t.Helper()
	var bodies []shape.Body
	e := tgt.Endpoints
	a := get(t, tgt.Client, e.API.JoinPath("commits", e.Ref).String(), "application/vnd.github.sha", "")
	commit, etag := strings.TrimSpace(string(a.body)), a.etag
	if a.status != http.StatusOK || len(commit) != 40 || etag == "" {
		t.Fatalf("commits/%s = %d %q with ETag %q, want 200, a sha and an ETag", e.Ref, a.status, commit, etag)
	}
	if again := get(t, tgt.Client, e.API.JoinPath("commits", e.Ref).String(), "application/vnd.github.sha", etag); again.status != http.StatusNotModified {
		t.Errorf("commits/%s with If-None-Match %s = %d, want 304", e.Ref, etag, again.status)
	}

	a = get(t, tgt.Client, e.API.JoinPath("commits", commit).String(), "application/vnd.github+json", "")
	if a.status != http.StatusOK {
		t.Fatalf("commits/%s = %d", commit, a.status)
	}
	bodies = append(bodies, shape.Body{Key: "commit 200", JSON: a.body})
	var c struct {
		Commit struct {
			Committer struct {
				Date time.Time `json:"date"`
			} `json:"committer"`
			Tree struct {
				SHA string `json:"sha"`
			} `json:"tree"`
		} `json:"commit"`
	}
	if err := json.Unmarshal(a.body, &c); err != nil || c.Commit.Committer.Date.IsZero() || len(c.Commit.Tree.SHA) != 40 {
		t.Fatalf("commits/%s names no committer date or tree (%v): %s", commit, err, a.body)
	}

	a = get(t, tgt.Client, e.API.JoinPath("git", "trees", c.Commit.Tree.SHA).String()+"?recursive=1", "application/vnd.github+json", "")
	if a.status != http.StatusOK {
		t.Fatalf("git/trees/%s = %d", c.Commit.Tree.SHA, a.status)
	}
	bodies = append(bodies, shape.Body{Key: "tree 200", JSON: a.body})
	var tree struct {
		Tree []struct {
			Path, Type, SHA string
		} `json:"tree"`
		Truncated bool `json:"truncated"`
	}
	if err := json.Unmarshal(a.body, &tree); err != nil || tree.Truncated {
		t.Fatalf("git/trees/%s is truncated or unreadable (%v)", c.Commit.Tree.SHA, err)
	}
	var metaSHA string
	for _, entry := range tree.Tree {
		if entry.Path == "metadata.json" && entry.Type == "blob" {
			metaSHA = entry.SHA
		}
	}
	if metaSHA == "" {
		t.Fatalf("git/trees/%s lists no metadata.json blob among %d entries", c.Commit.Tree.SHA, len(tree.Tree))
	}

	a = get(t, tgt.Client, e.Raw.JoinPath(commit, "metadata.json").String(), "", "")
	if a.status != http.StatusOK || trash.BlobSHA(a.body) != metaSHA {
		t.Fatalf("raw metadata.json = %d hashing to %s, want 200 and %s", a.status, trash.BlobSHA(a.body), metaSHA)
	}
	var meta struct {
		Paths map[string]map[string][]string `json:"json_paths"`
	}
	if err := json.Unmarshal(a.body, &meta); err != nil || len(meta.Paths["radarr"]["custom_formats"]) == 0 || len(meta.Paths["sonarr"]["custom_formats"]) == 0 {
		t.Errorf("metadata.json lists no Radarr or Sonarr Custom Formats (%v)", err)
	}
	shape.Verify(t, bodies, shapeJSON, tgt.Record)
}

// answer is what get read: the status, the ETag and the body.
type answer struct {
	status int
	etag   string
	body   []byte
}

func get(t *testing.T, c *http.Client, u, accept, etag string) answer {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, u, http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	if accept != "" {
		req.Header.Set("Accept", accept)
	}
	if etag != "" {
		req.Header.Set("If-None-Match", etag)
	}
	res, err := c.Do(req)
	if err != nil {
		t.Fatalf("GET %s: %v", u, err)
	}
	defer func() { _ = res.Body.Close() }()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("read %s: %v", u, err)
	}
	return answer{status: res.StatusCode, etag: res.Header.Get("ETag"), body: body}
}
