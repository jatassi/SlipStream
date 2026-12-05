package releasefeed_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"maps"
	"runtime"
	"slices"
	"testing"
	"time"

	"aead.dev/minisign"

	"github.com/jatassi/slipstream/fakes/fake"
	"github.com/jatassi/slipstream/fakes/fake/faketest"
	"github.com/jatassi/slipstream/fakes/releasefeed"
	"github.com/jatassi/slipstream/fakes/scenario"
	"github.com/jatassi/slipstream/internal/node/endpoint"
	"github.com/jatassi/slipstream/internal/semver"
	"github.com/jatassi/slipstream/internal/updates"
	"github.com/jatassi/slipstream/internal/updates/manifest"
)

// rig is the fake serving 2.5.0 and 2.5.1, each with a 256 KiB program,
// read by the Node's own updates client with the signing key trusted.
type rig struct {
	faketest.Served
	feed  updates.Feed
	trust updates.Trust
	data  map[string][]byte
}

func newRig(t *testing.T) rig {
	t.Helper()
	pub, sec, err := minisign.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	line, err := pub.MarshalText()
	if err != nil {
		t.Fatal(err)
	}
	trust, err := updates.NewTrust(string(line))
	if err != nil {
		t.Fatal(err)
	}
	r := rig{trust: trust, data: map[string][]byte{}}
	var published []releasefeed.Release
	for _, v := range []string{"2.5.1", "2.5.0"} {
		r.data[v] = bytes.Repeat([]byte(v), 256<<10/len(v))
		rel, err := releasefeed.Signed(sec, v, time.Now().Add(-time.Hour), "- fixes", runtime.GOOS, runtime.GOARCH, map[string][]byte{"slipstream": r.data[v]})
		if err != nil {
			t.Fatal(err)
		}
		published = append(published, rel)
	}
	shared := fake.NewShared()
	releasefeed.Publish(shared, published)
	r.Served = faketest.InMemory(t, releasefeed.Fake, scenario.Scenario{}, faketest.WithShared(shared))
	r.feed = updates.NewFeed(r.Client, updates.Endpoints{Feed: endpoint.MustParseURL(r.Address.URL(""))}, "SlipStream/test")
	return r
}

// admitted is whether 2.5.1's manifest verifies.
func (r rig) admitted(t *testing.T) bool {
	t.Helper()
	rel, err := r.feed.ByTag(t.Context(), semver.MustParse("2.5.1"))
	if err != nil {
		t.Fatal(err)
	}
	set, err := r.feed.Manifest(t.Context(), rel)
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = r.trust.Admit(set, updates.Want{Tag: rel.Tag})
	return err == nil
}

// downloaded is whether 2.5.1's program reaches a fresh cache within a
// second.
func (r rig) downloaded(t *testing.T) error {
	t.Helper()
	rel, err := r.feed.ByTag(t.Context(), semver.MustParse("2.5.1"))
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(r.data["2.5.1"])
	blob := updates.Blob{SHA256: hex.EncodeToString(sum[:]), Size: int64(len(r.data["2.5.1"]))}
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	return updates.NewCache(t.TempDir(), 0).Put(ctx, blob, r.feed.Asset(rel, manifest.AssetName("2.5.1", runtime.GOOS, runtime.GOARCH, "slipstream")))
}

func (r rig) listed(t *testing.T) []string {
	t.Helper()
	listed, err := r.feed.List(t.Context(), "")
	var limited *updates.LimitedError
	if errors.As(err, &limited) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, rel := range listed.Releases {
		out = append(out, rel.Version.String())
	}
	return out
}

// TestEachCuePlaysUntilItsOff plays each cue, sees the Node's updates
// client meet its fault, then turns it off and sees the release whole
// again.
func TestEachCuePlaysUntilItsOff(t *testing.T) {
	both := []string{"2.5.1", "2.5.0"}
	for _, row := range []struct {
		cue  string
		args map[string]any
		// faulted is whether the client meets the fault now.
		faulted func(t *testing.T, r rig) bool
	}{
		{cue: "bad-signature", faulted: func(t *testing.T, r rig) bool { return !r.admitted(t) }},
		{cue: "unknown-key", faulted: func(t *testing.T, r rig) bool { return !r.admitted(t) }},
		{cue: "downgrade-offer", faulted: func(t *testing.T, r rig) bool { return !r.admitted(t) }},
		{cue: "hash-mismatch", faulted: func(t *testing.T, r rig) bool { return errors.Is(r.downloaded(t), updates.ErrHashMismatch) }},
		{cue: "cut-download", faulted: func(t *testing.T, r rig) bool { return r.downloaded(t) != nil }},
		{cue: "slow-download", faulted: func(t *testing.T, r rig) bool { return errors.Is(r.downloaded(t), context.DeadlineExceeded) }},
		{cue: "rate-limit", faulted: func(t *testing.T, r rig) bool { return r.listed(t) == nil }},
		{cue: "pulled", args: map[string]any{"version": "2.5.1"}, faulted: func(t *testing.T, r rig) bool {
			pulled, err := r.feed.Pulled(t.Context(), semver.MustParse("2.5.1"))
			return err == nil && pulled && slices.Equal(r.listed(t), []string{"2.5.0"})
		}},
	} {
		t.Run(row.cue, func(t *testing.T) {
			r := newRig(t)
			if row.faulted(t, r) || !slices.Equal(r.listed(t), both) {
				t.Fatal("the client meets the fault before the cue")
			}
			args := maps.Clone(row.args)
			if args == nil {
				args = map[string]any{}
			}
			r.Cue(t, row.cue, args)
			if !row.faulted(t, r) {
				t.Fatalf("the client doesn't meet %s while it plays", row.cue)
			}
			args["off"] = true
			r.Cue(t, row.cue, args)
			if row.faulted(t, r) || !slices.Equal(r.listed(t), both) {
				t.Errorf("the client still meets %s after it's off", row.cue)
			}
		})
	}
}

// TestAWholeIsListedSignedAndServed adds a macOS bundle to a release: its
// manifest still verifies, names the bundle's asset and hash, and the
// feed serves that asset.
func TestAWholeIsListedSignedAndServed(t *testing.T) {
	pub, sec, err := minisign.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	line, err := pub.MarshalText()
	if err != nil {
		t.Fatal(err)
	}
	trust, err := updates.NewTrust(string(line))
	if err != nil {
		t.Fatal(err)
	}
	rel, err := releasefeed.Signed(sec, "2.5.1", time.Now(), "- fixes", "darwin", "arm64", map[string][]byte{"slipstream": []byte("2.5.1")})
	if err == nil {
		rel, err = rel.WithWhole(sec, manifest.App, "slipstream.app.zip", []byte("bundle"))
	}
	if err != nil {
		t.Fatal(err)
	}
	shared := fake.NewShared()
	releasefeed.Publish(shared, []releasefeed.Release{rel})
	served := faketest.InMemory(t, releasefeed.Fake, scenario.Scenario{}, faketest.WithShared(shared))
	feed := updates.NewFeed(served.Client, updates.Endpoints{Feed: endpoint.MustParseURL(served.Address.URL(""))}, "SlipStream/test")
	got, err := feed.ByTag(t.Context(), semver.MustParse("2.5.1"))
	if err != nil {
		t.Fatal(err)
	}
	set, err := feed.Manifest(t.Context(), got)
	if err != nil {
		t.Fatal(err)
	}
	m, _, err := trust.Admit(set, updates.Want{Tag: got.Tag})
	if err != nil {
		t.Fatal(err)
	}
	platform, _ := m.Platform("darwin", "arm64")
	sum := sha256.Sum256([]byte("bundle"))
	want := manifest.Whole{Kind: manifest.App, Asset: "slipstream-2.5.1-darwin-arm64-slipstream.app.zip", Size: 6, SHA256: hex.EncodeToString(sum[:])}
	if !slices.Equal(platform.Wholes, []manifest.Whole{want}) {
		t.Fatalf("2.5.1 lists Wholes %+v, want %+v", platform.Wholes, want)
	}
	blob := updates.Blob{SHA256: want.SHA256, Size: want.Size}
	if err := updates.NewCache(t.TempDir(), 0).Put(t.Context(), blob, feed.Asset(got, want.Asset)); err != nil {
		t.Errorf("download the bundle: %v", err)
	}
}
