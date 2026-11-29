package updates

import (
	"context"
	"time"

	"github.com/jatassi/slipstream/internal/calls"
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

// Feed is GitHub's release API. Its line's hosts are the feed host and
// GitHub's asset redirect host.
type Feed struct{ line *calls.Line }

func NewFeed(line *calls.Line) Feed { return Feed{line: line} }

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

func (f Feed) List(context.Context, string) (Listed, error) { return Listed{}, nil }

func (f Feed) Manifest(context.Context, Release) (manifest.Set, error) {
	return manifest.Set{}, errNotBuilt
}

func (f Feed) ByTag(context.Context, semver.Version) (Release, error) { return Release{}, errNotBuilt }

// Pulled is ByTag answering 404.
func (f Feed) Pulled(context.Context, semver.Version) (bool, error) { return false, errNotBuilt }

func (f Feed) Asset(Release, string) Source { return nil }

// LimitedError is a 403 or 429 with its retry time from retry-after or
// x-ratelimit-reset.
type LimitedError struct{ Until time.Time }

func (e *LimitedError) Error() string {
	return "GitHub is limiting requests until " + e.Until.Format(time.RFC3339)
}
