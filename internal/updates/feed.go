package updates

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/url"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jatassi/slipstream/internal/httpretry"
	"github.com/jatassi/slipstream/internal/node/endpoint"
	"github.com/jatassi/slipstream/internal/semver"
	"github.com/jatassi/slipstream/internal/updates/manifest"
)

type Endpoints struct {
	// Feed is the GitHub repository whose releases SlipStream installs.
	Feed endpoint.URL `yaml:"feed"`
}

func DefaultEndpoints() Endpoints {
	return Endpoints{Feed: endpoint.MustParseURL("https://api.github.com/repos/jatassi/SlipStream")}
}

// Feed is GitHub's release API, read unauthenticated. Each asset's
// download follows GitHub's redirect to its asset host.
type Feed struct {
	client *http.Client
	at     endpoint.URL
	agent  string
}

func NewFeed(client *http.Client, at Endpoints, userAgent string) Feed {
	return Feed{client: client, at: at.Feed, agent: userAgent}
}

type Listed struct {
	ETag string
	// Releases is nil on a 304.
	Releases []Release
}

type Release struct {
	Tag string
	// Version is from the tag. A tag that isn't a release is dropped.
	Version semver.Version
	// Assets are each asset's download URL by name.
	Assets map[string]string
}

// maxSmall bounds the release list, one release and a manifest or its
// signature.
const maxSmall = 4 << 20

// List is GET /releases?per_page=20 with If-None-Match etag.
func (f Feed) List(ctx context.Context, etag string) (Listed, error) {
	u := f.at.JoinPath("releases")
	u.RawQuery = "per_page=20"
	res, err := f.get(ctx, u.String(), func(h http.Header) {
		if etag != "" {
			h.Set("If-None-Match", etag)
		}
	})
	if err != nil {
		return Listed{}, err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode == http.StatusNotModified {
		return Listed{ETag: etag}, nil
	}
	if err := statusError(res); err != nil {
		return Listed{}, err
	}
	var wire []wireRelease
	if err := decode(res, &wire); err != nil {
		return Listed{}, err
	}
	out := Listed{ETag: res.Header.Get("ETag"), Releases: []Release{}}
	for _, w := range wire {
		if r, ok := w.release(res.Request.URL); ok {
			out.Releases = append(out.Releases, r)
		}
	}
	return out, nil
}

// Manifest is the release's manifest.json and every
// manifest.json.<keyid>.minisig. A release without them answers an empty
// Set, which Admit refuses as unsigned.
func (f Feed) Manifest(ctx context.Context, r Release) (manifest.Set, error) {
	var s manifest.Set
	names := slices.Sorted(maps.Keys(r.Assets))
	for _, name := range names {
		isSig := strings.HasPrefix(name, manifestName+".") && strings.HasSuffix(name, ".minisig")
		if name != manifestName && !isSig {
			continue
		}
		b, err := f.small(ctx, r.Assets[name])
		if err != nil {
			return manifest.Set{}, err
		}
		if isSig {
			s.Signatures = append(s.Signatures, b)
		} else {
			s.Manifest = b
		}
	}
	return s, nil
}

func (f Feed) small(ctx context.Context, at string) ([]byte, error) {
	res, err := f.get(ctx, at, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = res.Body.Close() }()
	if err := statusError(res); err != nil {
		return nil, err
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, maxSmall))
	if err != nil {
		return nil, fmt.Errorf("read %s from GitHub: %w", path.Base(res.Request.URL.Path), err)
	}
	return b, nil
}

var errNoRelease = errors.New("GitHub has no such release")

// ByTag is GET /releases/tags/v<v>.
func (f Feed) ByTag(ctx context.Context, v semver.Version) (Release, error) {
	res, err := f.get(ctx, f.at.JoinPath("releases", "tags", v.Tag()).String(), nil)
	if err != nil {
		return Release{}, err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode == http.StatusNotFound {
		return Release{}, fmt.Errorf("%s: %w", v.Tag(), errNoRelease)
	}
	if err := statusError(res); err != nil {
		return Release{}, err
	}
	var w wireRelease
	if err := decode(res, &w); err != nil {
		return Release{}, err
	}
	r, ok := w.release(res.Request.URL)
	if !ok || r.Version.Compare(v) != 0 {
		return Release{}, fmt.Errorf("GitHub listed %q for %s", w.Tag, v.Tag())
	}
	return r, nil
}

// Pulled is ByTag answering 404.
func (f Feed) Pulled(ctx context.Context, v semver.Version) (bool, error) {
	_, err := f.ByTag(ctx, v)
	if errors.Is(err, errNoRelease) {
		return true, nil
	}
	return false, err
}

// Asset is the named asset's bytes. An asset the release doesn't list
// fails when it opens.
func (f Feed) Asset(r Release, name string) Source {
	return asset{feed: f, url: r.Assets[name], name: name}
}

type asset struct {
	feed Feed
	url  string
	name string
}

// Open asks for the bytes from offset on. A server that ignores the range
// sends them all, and the bytes before offset are read past.
func (a asset) Open(ctx context.Context, offset int64) (io.ReadCloser, error) {
	if a.url == "" {
		return nil, fmt.Errorf("the release has no asset %s", a.name)
	}
	res, err := a.feed.get(ctx, a.url, func(h http.Header) {
		if offset > 0 {
			h.Set("Range", "bytes="+strconv.FormatInt(offset, 10)+"-")
		}
	})
	if err != nil {
		return nil, err
	}
	if res.StatusCode == http.StatusPartialContent && offset > 0 {
		return res.Body, nil
	}
	if err := statusError(res); err != nil {
		return nil, errors.Join(err, res.Body.Close())
	}
	if _, err := io.CopyN(io.Discard, res.Body, offset); err != nil {
		return nil, errors.Join(fmt.Errorf("download %s: %w", a.name, err), res.Body.Close())
	}
	return res.Body, nil
}

func (f Feed) get(ctx context.Context, at string, header func(http.Header)) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, at, http.NoBody)
	if err != nil {
		return nil, fmt.Errorf("ask GitHub: %w", err)
	}
	req.Header.Set("User-Agent", f.agent)
	req.Header.Set("Accept", "application/vnd.github+json")
	if header != nil {
		header(req.Header)
	}
	res, err := f.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("GitHub didn't respond: %w", httpretry.WithoutURL(err))
	}
	return res, nil
}

// limitedFor is the wait after a 403 or 429 that names no retry time:
// GitHub's unauthenticated limit resets each hour.
const limitedFor = time.Hour

// statusError is nil for a 200, a *LimitedError for a 403 or 429, and an
// error naming the status otherwise.
func statusError(res *http.Response) error {
	switch res.StatusCode {
	case http.StatusOK:
		return nil
	case http.StatusForbidden, http.StatusTooManyRequests:
		now := time.Now()
		until := now.Add(limitedFor)
		if d := httpretry.After(res.Header.Get("Retry-After"), now); d > 0 {
			until = now.Add(d)
		} else if reset, err := strconv.ParseInt(res.Header.Get("X-RateLimit-Reset"), 10, 64); err == nil {
			until = time.Unix(reset, 0)
		}
		return &LimitedError{Until: until}
	}
	return fmt.Errorf("GitHub responded with %s", res.Status)
}

func decode(res *http.Response, v any) error {
	if err := json.NewDecoder(io.LimitReader(res.Body, maxSmall)).Decode(v); err != nil {
		return fmt.Errorf("read GitHub's release list: %w", err)
	}
	return nil
}

type wireRelease struct {
	Tag    string `json:"tag_name"`
	Draft  bool   `json:"draft"`
	Assets []struct {
		Name string `json:"name"`
		URL  string `json:"browser_download_url"`
	} `json:"assets"`
}

// release is w with each asset URL resolved against the URL that listed
// it.
func (w wireRelease) release(at *url.URL) (Release, bool) {
	v, ok := semver.Release(w.Tag)
	if !ok || w.Draft {
		return Release{}, false
	}
	r := Release{Tag: w.Tag, Version: v, Assets: map[string]string{}}
	for _, a := range w.Assets {
		if u, err := at.Parse(a.URL); err == nil {
			r.Assets[a.Name] = u.String()
		}
	}
	return r, true
}

// LimitedError is a 403 or 429 with its retry time from retry-after or
// x-ratelimit-reset.
type LimitedError struct{ Until time.Time }

func (e *LimitedError) Error() string {
	return "GitHub is limiting requests until " + e.Until.Format(time.RFC3339)
}
