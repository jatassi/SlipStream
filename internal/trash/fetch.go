package trash

import (
	"context"
	"crypto/sha1" //nolint:gosec // G505: git names a blob by its SHA-1, checked for integrity and not for secrecy
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jatassi/slipstream/internal/httpretry"
	"github.com/jatassi/slipstream/internal/node/endpoint"
)

// Endpoints are where TRaSH Guides is read: GitHub's REST API for the
// repository, its raw file host, and the branch or tag followed.
type Endpoints struct {
	API endpoint.URL `yaml:"api"`
	Raw endpoint.URL `yaml:"raw"`
	Ref string       `yaml:"ref"`
}

func DefaultEndpoints() Endpoints {
	return Endpoints{
		API: endpoint.MustParseURL("https://api.github.com/repos/TRaSH-Guides/Guides"),
		Raw: endpoint.MustParseURL("https://raw.githubusercontent.com/TRaSH-Guides/Guides"),
		Ref: "master",
	}
}

type Timings struct {
	// Request is how long one request to GitHub may take.
	Request time.Duration `yaml:"request"`
}

func DefaultTimings() Timings { return Timings{Request: 30 * time.Second} }

// license is the file beside metadata.json that every snapshot holds.
const license = "LICENSE"

// maxBody bounds one answer from GitHub. A commit with its file list and
// a recursive tree are each well under a megabyte today.
const maxBody = 64 << 20

// NotRespondingError is a request GitHub didn't answer, or answered with
// a server error.
type NotRespondingError struct{ Err error }

func (e *NotRespondingError) Error() string { return "GitHub isn't responding: " + e.Err.Error() }
func (e *NotRespondingError) Unwrap() error { return e.Err }

// RateLimitedError is GitHub refusing requests from this server until a
// time.
type RateLimitedError struct{ Until time.Time }

func (e *RateLimitedError) Error() string {
	return "GitHub is limiting requests from this server until " + e.Until.UTC().Format(time.RFC3339)
}

// ChecksumError is a file whose body doesn't hash to the git blob sha the
// tree lists. The whole snapshot is refused.
type ChecksumError struct{ Path, Want, Got string }

func (e *ChecksumError) Error() string {
	return fmt.Sprintf("TRaSH Guides %s hashes to %s, and the tree lists %s", e.Path, e.Got, e.Want)
}

// TruncatedError is a recursive tree GitHub cut short, which lists only
// some of the snapshot's files.
type TruncatedError struct{ Tree string }

func (e *TruncatedError) Error() string {
	return "GitHub listed TRaSH Guides tree " + e.Tree + " only in part"
}

// Fetcher reads TRaSH Guides from GitHub, unauthenticated.
type Fetcher struct {
	Client    *http.Client
	Endpoints Endpoints
	Timings   Timings
}

// Fetched is what one fetch found.
type Fetched struct {
	// Unchanged is a 304 to the ETag sent: the ref names the commit it
	// named then, and Commit is empty.
	Unchanged bool
	// Commit is the commit the ref names, held in the store once Fetch
	// returns.
	Commit string
	// ETag is the ref's ETag, to send with the next fetch.
	ETag string
}

// Fetch asks GitHub which commit the ref names, sending etag as
// If-None-Match unless it is empty. For a commit the store lacks it reads
// the commit's date and tree, then downloads each file metadata.json
// lists whose blob isn't held, checks each against its sha and stores the
// snapshot. Any failure stores nothing.
func (f Fetcher) Fetch(ctx context.Context, s *Store, etag string) (Fetched, error) {
	r, err := f.get(ctx, f.Endpoints.API.JoinPath("commits", f.Endpoints.Ref).String(), "application/vnd.github.sha", etag)
	if err != nil {
		return Fetched{}, err
	}
	if r.notModified {
		return Fetched{Unchanged: true, ETag: etag}, nil
	}
	sha := strings.TrimSpace(string(r.body))
	if !isSHA(sha) {
		return Fetched{}, fmt.Errorf("GitHub named TRaSH Guides %s as %q, which isn't a commit sha", f.Endpoints.Ref, sha)
	}
	out := Fetched{Commit: sha, ETag: r.etag}
	if s.Has(sha) {
		return out, nil
	}
	fetched := map[string][]byte{}
	idx, err := f.index(ctx, s, sha, fetched)
	if err != nil {
		return Fetched{}, err
	}
	for _, file := range slices.Sorted(maps.Keys(idx.Paths)) {
		if _, err := f.blob(ctx, s, sha, file, idx.Paths[file], fetched); err != nil {
			return Fetched{}, err
		}
	}
	return out, s.put(idx, fetched)
}

// blob is file's bytes at commit, as held or else downloaded into fetched.
func (f Fetcher) blob(ctx context.Context, s *Store, commit, file, sha string, fetched map[string][]byte) ([]byte, error) {
	if b, ok := fetched[sha]; ok {
		return b, nil
	}
	if s.HasBlob(sha) {
		return s.blob(sha)
	}
	b, err := f.raw(ctx, commit, file, sha)
	if err != nil {
		return nil, err
	}
	fetched[sha] = b
	return b, nil
}

// index is commit's index: its committer date and the blob of each path
// the snapshot holds. A metadata.json it downloads lands in fetched.
func (f Fetcher) index(ctx context.Context, s *Store, commit string, fetched map[string][]byte) (index, error) {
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
	if err := f.getJSON(ctx, f.Endpoints.API.JoinPath("commits", commit).String(), &c); err != nil {
		return index{}, err
	}
	if !isSHA(c.Commit.Tree.SHA) || c.Commit.Committer.Date.IsZero() {
		return index{}, fmt.Errorf("GitHub's TRaSH Guides commit %s has no tree or committer date", commit)
	}
	var t struct {
		Tree []struct {
			Path string `json:"path"`
			Type string `json:"type"`
			SHA  string `json:"sha"`
		} `json:"tree"`
		Truncated bool `json:"truncated"`
	}
	if err := f.getJSON(ctx, f.Endpoints.API.JoinPath("git", "trees", c.Commit.Tree.SHA).String()+"?recursive=1", &t); err != nil {
		return index{}, err
	}
	if t.Truncated {
		return index{}, &TruncatedError{Tree: c.Commit.Tree.SHA}
	}
	all := map[string]string{}
	for _, e := range t.Tree {
		if e.Type == "blob" {
			all[e.Path] = e.SHA
		}
	}
	metaSHA, ok := all["metadata.json"]
	if !ok {
		return index{}, fmt.Errorf("TRaSH Guides %s has no metadata.json", commit)
	}
	meta, err := f.blob(ctx, s, commit, "metadata.json", metaSHA, fetched)
	if err != nil {
		return index{}, err
	}
	listed, err := listedBy(meta)
	if err != nil {
		return index{}, fmt.Errorf("TRaSH Guides %s's metadata.json: %w", commit, err)
	}
	idx := index{Commit: commit, Date: c.Commit.Committer.Date.UTC(), Paths: map[string]string{}}
	for file, sha := range all {
		if listed(file) {
			idx.Paths[file] = sha
		}
	}
	return idx, nil
}

// listedBy answers whether a path is in the snapshot: metadata.json,
// LICENSE, or under a path metadata.json lists.
func listedBy(metadataJSON []byte) (func(string) bool, error) {
	var meta struct {
		Paths map[string]map[string][]string `json:"json_paths"`
	}
	if err := json.Unmarshal(metadataJSON, &meta); err != nil {
		return nil, fmt.Errorf("read it: %w", err)
	}
	roots := []string{"metadata.json", license}
	for _, kinds := range meta.Paths {
		for _, paths := range kinds {
			roots = append(roots, paths...)
		}
	}
	return func(file string) bool {
		return slices.ContainsFunc(roots, func(r string) bool { return file == r || strings.HasPrefix(file, r+"/") })
	}, nil
}

// raw downloads file at commit and checks it hashes to want.
func (f Fetcher) raw(ctx context.Context, commit, file, want string) ([]byte, error) {
	r, err := f.get(ctx, f.Endpoints.Raw.JoinPath(append([]string{commit}, strings.Split(file, "/")...)...).String(), "", "")
	if err != nil {
		return nil, err
	}
	if got := BlobSHA(r.body); got != want {
		return nil, &ChecksumError{Path: file, Want: want, Got: got}
	}
	return r.body, nil
}

func (f Fetcher) getJSON(ctx context.Context, u string, into any) error {
	r, err := f.get(ctx, u, "application/vnd.github+json", "")
	if err != nil {
		return err
	}
	if err := json.Unmarshal(r.body, into); err != nil {
		return fmt.Errorf("read GitHub's answer to %s: %w", u, err)
	}
	return nil
}

type reply struct {
	notModified bool
	etag        string
	body        []byte
}

// get requests u, sending etag as If-None-Match unless it is empty. A 304
// to an etag, and a 200, are answers. Every other status is an error.
func (f Fetcher) get(ctx context.Context, u, accept, etag string) (reply, error) {
	ctx, cancel := context.WithTimeout(ctx, f.Timings.Request)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, http.NoBody)
	if err != nil {
		return reply{}, fmt.Errorf("build the request for %s: %w", u, err)
	}
	if accept != "" {
		req.Header.Set("Accept", accept)
	}
	if etag != "" {
		req.Header.Set("If-None-Match", etag)
	}
	res, err := f.Client.Do(req)
	if err != nil {
		return reply{}, &NotRespondingError{Err: httpretry.WithoutURL(err)}
	}
	defer func() { _ = res.Body.Close() }()
	switch {
	case res.StatusCode == http.StatusNotModified && etag != "":
		return reply{notModified: true}, nil
	case res.StatusCode == http.StatusForbidden || res.StatusCode == http.StatusTooManyRequests:
		if until, ok := limitedUntil(res.StatusCode, res.Header, time.Now()); ok {
			return reply{}, &RateLimitedError{Until: until}
		}
		return reply{}, fmt.Errorf("GitHub answered %s to %s", res.Status, u)
	case res.StatusCode >= http.StatusInternalServerError:
		return reply{}, &NotRespondingError{Err: fmt.Errorf("%s answered %s", u, res.Status)}
	case res.StatusCode != http.StatusOK:
		return reply{}, fmt.Errorf("GitHub answered %s to %s", res.Status, u)
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, maxBody))
	if err != nil {
		return reply{}, &NotRespondingError{Err: fmt.Errorf("read %s: %w", u, httpretry.WithoutURL(err))}
	}
	return reply{etag: res.Header.Get("ETag"), body: body}, nil
}

// limitedUntil reads a 403 or 429 as GitHub's rate limit docs say to:
// wait out Retry-After when it is set, else until x-ratelimit-reset when
// x-ratelimit-remaining is 0, else, for a 429, a minute. A 403 with
// neither isn't a rate limit.
func limitedUntil(status int, h http.Header, now time.Time) (time.Time, bool) {
	if v := h.Get("Retry-After"); v != "" {
		return now.Add(httpretry.After(v, now)), true
	}
	if h.Get("X-Ratelimit-Remaining") == "0" {
		if reset, err := strconv.ParseInt(h.Get("X-Ratelimit-Reset"), 10, 64); err == nil {
			return time.Unix(reset, 0), true
		}
	}
	if status == http.StatusTooManyRequests {
		return now.Add(time.Minute), true
	}
	return time.Time{}, false
}

// BlobSHA is git's name for a file's bytes, as a tree lists it.
func BlobSHA(b []byte) string {
	h := sha1.New() //nolint:gosec // G401: see the import
	_, _ = fmt.Fprintf(h, "blob %d\x00", len(b))
	_, _ = h.Write(b)
	return hex.EncodeToString(h.Sum(nil))
}

func isSHA(s string) bool {
	if len(s) != 40 {
		return false
	}
	_, err := hex.DecodeString(s)
	return err == nil
}
