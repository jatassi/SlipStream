package updates_test

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"

	"aead.dev/minisign"

	"github.com/jatassi/slipstream/fakes/fake"
	"github.com/jatassi/slipstream/fakes/fake/faketest"
	"github.com/jatassi/slipstream/fakes/fault"
	"github.com/jatassi/slipstream/fakes/releasefeed"
	"github.com/jatassi/slipstream/fakes/scenario"
	"github.com/jatassi/slipstream/internal/node/endpoint"
	"github.com/jatassi/slipstream/internal/semver"
	"github.com/jatassi/slipstream/internal/updates"
	"github.com/jatassi/slipstream/internal/updates/manifest"
)

// signingKey is a minisign key pair: the secret signs, the public line is
// what updates.extra_key holds.
type signingKey struct {
	sec  minisign.PrivateKey
	line string
}

func newKey(t *testing.T) signingKey {
	t.Helper()
	pub, sec, err := minisign.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	text, err := pub.MarshalText()
	if err != nil {
		t.Fatal(err)
	}
	return signingKey{sec: sec, line: string(text)}
}

func signed(t *testing.T, k signingKey, version string, files map[string][]byte) releasefeed.Release {
	t.Helper()
	r, err := releasefeed.Signed(k.sec, version, time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC), "## Fixed\n- a bug", runtime.GOOS, runtime.GOARCH, files)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

type served struct {
	faketest.Served
	shared *fake.Shared
	feed   updates.Feed
}

func serveFeed(t *testing.T, published ...releasefeed.Release) served {
	t.Helper()
	shared := fake.NewShared()
	releasefeed.Publish(shared, published)
	s := faketest.InMemory(t, releasefeed.Fake, scenario.Scenario{}, faketest.WithShared(shared))
	return served{Served: s, shared: shared, feed: updates.NewFeed(s.Client, updates.Endpoints{Feed: endpoint.MustParseURL(s.Address.URL(""))}, "SlipStream/test")}
}

func TestTheFeedListsReleasesWithTheirETag(t *testing.T) {
	k := newKey(t)
	s := serveFeed(t, signed(t, k, "2.5.1", nil), releasefeed.Release{Tag: "nightly"}, signed(t, k, "2.6.0-beta.1", nil))
	listed, err := s.feed.List(t.Context(), "")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, r := range listed.Releases {
		got = append(got, r.Version.String())
	}
	if want := []string{"2.5.1", "2.6.0-beta.1"}; !slices.Equal(got, want) || listed.ETag == "" {
		t.Fatalf("List = %q with ETag %q, want %q and an ETag", got, listed.ETag, want)
	}
	again, err := s.feed.List(t.Context(), listed.ETag)
	if err != nil || again.Releases != nil || again.ETag != listed.ETag {
		t.Fatalf("List with its ETag = %+v, %v, want a 304 that keeps the ETag", again, err)
	}
	releasefeed.Publish(s.shared, []releasefeed.Release{signed(t, k, "2.5.2", nil)})
	changed, err := s.feed.List(t.Context(), listed.ETag)
	if err != nil || len(changed.Releases) != 1 || changed.ETag == listed.ETag {
		t.Fatalf("List after a release = %+v, %v, want the new list and ETag", changed, err)
	}
	for _, row := range []struct {
		version string
		pulled  bool
	}{{"2.5.2", false}, {"2.5.1", true}} {
		if pulled, err := s.feed.Pulled(t.Context(), semver.MustParse(row.version)); err != nil || pulled != row.pulled {
			t.Errorf("Pulled(%s) = %v, %v, want %v", row.version, pulled, err, row.pulled)
		}
	}
}

func TestTheFeedNamesARateLimitsEnd(t *testing.T) {
	for _, row := range []struct {
		name  string
		fault fault.Status
		wait  time.Duration
	}{
		{name: "429 with retry-after", fault: fault.Status{Code: 429, RetryAfter: 90 * time.Second}, wait: 90 * time.Second},
		{name: "403 with x-ratelimit-reset", fault: fault.Status{Code: 403, RetryAfter: 30 * time.Minute, ResetHeader: "X-RateLimit-Reset"}, wait: 30 * time.Minute},
		{name: "403 with neither waits an hour", fault: fault.Status{Code: 403}, wait: time.Hour},
	} {
		t.Run(row.name, func(t *testing.T) {
			s := serveFeed(t)
			if _, err := s.Faults.Set(fault.Rule{ID: "limit", Target: "releasefeed", Route: "releases", Fault: row.fault}); err != nil {
				t.Fatal(err)
			}
			before := time.Now()
			_, err := s.feed.List(t.Context(), "")
			limited, ok := errors.AsType[*updates.LimitedError](err)
			if !ok {
				t.Fatalf("List = %v, want a LimitedError", err)
			}
			if wait := limited.Until.Sub(before); wait < row.wait-2*time.Second || wait > row.wait+2*time.Second {
				t.Fatalf("the limit ends after %s, want %s", wait, row.wait)
			}
		})
	}
}

func TestAdmit(t *testing.T) {
	k, other := newKey(t), newKey(t)
	trust, err := updates.NewTrust(k.line)
	if err != nil {
		t.Fatal(err)
	}
	v := semver.MustParse
	here := updates.Platform{OS: runtime.GOOS, Arch: runtime.GOARCH}
	rows := []struct {
		name    string
		release releasefeed.Release
		want    updates.Want
		floor   string
		refused error
	}{
		{name: "above accepted", release: signed(t, k, "2.5.1", nil), want: updates.Want{Tag: "v2.5.1", Accepted: v("2.5.0")}},
		{name: "equal to accepted", release: signed(t, k, "2.5.1", nil), want: updates.Want{Accepted: v("2.5.1"), Platform: here}},
		{name: "below accepted", release: signed(t, k, "2.5.0", nil), want: updates.Want{Accepted: v("2.5.1")}, refused: updates.ErrDowngrade},
		{name: "below accepted for an Admin's rollback", release: signed(t, k, "2.5.0", nil), want: updates.Want{Accepted: v("2.5.1"), Exempt: updates.AdminRollback}},
		{name: "below accepted as the Controller's version", release: signed(t, k, "2.5.0", nil), want: updates.Want{Version: v("2.5.0"), Accepted: v("2.5.1"), Exempt: updates.ControllersVersion}},
		{name: "below the floor even when exempt", release: signed(t, k, "2.4.0", nil), want: updates.Want{Exempt: updates.AdminRollback}, floor: "2.5.0", refused: updates.ErrDowngrade},
		{name: "signed by a key this Node doesn't have", release: signed(t, other, "2.5.1", nil), refused: manifest.ErrUnsigned},
		{name: "not the Controller's version", release: signed(t, k, "2.5.1", nil), want: updates.Want{Version: v("2.5.2")}, refused: manifest.ErrBadVersion},
		{name: "no line for the platform", release: signed(t, k, "2.5.1", nil), want: updates.Want{Platform: updates.Platform{OS: "plan9", Arch: "mips"}}, refused: manifest.ErrNoPlatform},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			if row.floor != "" {
				was := updates.Floor
				updates.Floor = v(row.floor)
				t.Cleanup(func() { updates.Floor = was })
			}
			m, by, err := trust.Admit(setOf(row.release), row.want)
			if row.refused != nil {
				if !errors.Is(err, row.refused) {
					t.Fatalf("Admit = %v, want %v", err, row.refused)
				}
				return
			}
			if err != nil || "v"+m.Version != row.release.Tag || !by.Extra {
				t.Fatalf("Admit = %s, %+v, %v, want %s verified by the extra key", m.Version, by, err, row.release.Tag)
			}
		})
	}
}

func setOf(r releasefeed.Release) manifest.Set {
	s := manifest.Set{Manifest: r.Assets["manifest.json"]}
	for name, b := range r.Assets {
		if filepath.Ext(name) == ".minisig" {
			s.Signatures = append(s.Signatures, b)
		}
	}
	return s
}

func blobOf(b []byte) updates.Blob {
	sum := sha256.Sum256(b)
	return updates.Blob{SHA256: hex.EncodeToString(sum[:]), Size: int64(len(b))}
}

func program(t *testing.T, k signingKey, size int) (r releasefeed.Release, data []byte, b updates.Blob, asset string) {
	t.Helper()
	data = bytes.Repeat([]byte("slipstream"), size/10)
	r = signed(t, k, "2.5.1", map[string][]byte{"slipstream": data})
	return r, data, blobOf(data), manifest.AssetName("2.5.1", runtime.GOOS, runtime.GOARCH, "slipstream")
}

func listedRelease(t *testing.T, s served) updates.Release {
	t.Helper()
	listed, err := s.feed.List(t.Context(), "")
	if err != nil || len(listed.Releases) != 1 {
		t.Fatalf("List = %+v, %v, want one release", listed, err)
	}
	return listed.Releases[0]
}

func cached(t *testing.T, c updates.Cache, b updates.Blob, want []byte) {
	t.Helper()
	got, err := os.ReadFile(c.Path(b))
	if err != nil || !bytes.Equal(got, want) || c.PartSize(b) != 0 {
		t.Fatalf("the cache holds %d bytes (%v) and a part of %d, want the %d bytes and no part", len(got), err, c.PartSize(b), len(want))
	}
}

func TestACutDownloadIsRefusedAndFetchedAgain(t *testing.T) {
	k := newKey(t)
	r, data, blob, name := program(t, k, 1<<20)
	s := serveFeed(t, r)
	rel := listedRelease(t, s)
	if _, err := s.Faults.Set(fault.Rule{ID: "cut", Target: "releasefeed", Route: "asset", Fault: fault.Truncate{}, Times: 1}); err != nil {
		t.Fatal(err)
	}
	c := updates.NewCache(t.TempDir(), 0)
	if err := c.Put(t.Context(), blob, s.feed.Asset(rel, name)); err == nil || c.Has(blob) {
		t.Fatalf("a cut download: Put = %v, Has = %v, want an error and nothing placed", err, c.Has(blob))
	}
	if err := c.Put(t.Context(), blob, s.feed.Asset(rel, name)); err != nil {
		t.Fatal(err)
	}
	cached(t, c, blob, data)
}

// TestADownloadResumesFromItsPart starts Put over a part left by an
// earlier try. A part of the right bytes is completed, which a part of
// other bytes proves: its blob fails the hash, is deleted, and the next
// try fetches it whole.
func TestADownloadResumesFromItsPart(t *testing.T) {
	k := newKey(t)
	r, data, blob, name := program(t, k, 64<<10)
	s := serveFeed(t, r)
	rel := listedRelease(t, s)
	for _, row := range []struct {
		name     string
		part     []byte
		mismatch bool
	}{
		{name: "the first half of the file", part: data[:len(data)/2]},
		{name: "other bytes", part: bytes.Repeat([]byte{'x'}, len(data)/2), mismatch: true},
		{name: "longer than the file", part: append(slices.Clone(data), 'x')},
	} {
		t.Run(row.name, func(t *testing.T) {
			c := updates.NewCache(t.TempDir(), 0)
			if err := os.MkdirAll(filepath.Dir(c.Path(blob)), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(c.Path(blob)+".part", row.part, 0o644); err != nil {
				t.Fatal(err)
			}
			err := c.Put(t.Context(), blob, s.feed.Asset(rel, name))
			if row.mismatch {
				if !errors.Is(err, updates.ErrHashMismatch) || c.Has(blob) || c.PartSize(blob) != 0 {
					t.Fatalf("Put = %v with a part of %d, want ErrHashMismatch and no part", err, c.PartSize(blob))
				}
				err = c.Put(t.Context(), blob, s.feed.Asset(rel, name))
			}
			if err != nil {
				t.Fatal(err)
			}
			cached(t, c, blob, data)
		})
	}
}
