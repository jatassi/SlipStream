package sim_test

import (
	"crypto/rand"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"aead.dev/minisign"
	"go.yaml.in/yaml/v3"

	"github.com/jatassi/slipstream/fakes/fake"
	"github.com/jatassi/slipstream/fakes/fault"
	"github.com/jatassi/slipstream/fakes/releasefeed"
	"github.com/jatassi/slipstream/fakes/world/sim"
	"github.com/jatassi/slipstream/fakes/world/sim/simtest"
	"github.com/jatassi/slipstream/fakes/world/worldtest"
	"github.com/jatassi/slipstream/internal/buildinfo"
	"github.com/jatassi/slipstream/internal/health"
	"github.com/jatassi/slipstream/internal/node"
	"github.com/jatassi/slipstream/internal/updates"
)

// checkWorld is home on release 2.5.0, reading fake-releasefeed on the
// world's network with the harness's extra key.
type checkWorld struct {
	t      *testing.T
	w      *sim.World
	shared *fake.Shared
	key    minisign.PrivateKey
}

func launchCheck(t *testing.T) checkWorld {
	t.Helper()
	pub, sec, err := minisign.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	line, err := pub.MarshalText()
	if err != nil {
		t.Fatal(err)
	}
	var release atomic.Bool
	w := sim.Launch(t, simtest.Home(t), sim.Edit(func(name string, e *node.Env) {
		if name == "home" && release.Load() {
			e.Build = buildinfo.Stamp{Version: "v2.5.0", Fingerprint: buildinfo.CleanFingerprint}
		}
	}))
	c := checkWorld{t: t, w: w, shared: fake.NewShared(), key: sec}
	releasefeed.Publish(c.shared, nil)
	env := fake.NewEnv(simtest.Home(t), releasefeed.Fake, slog.New(slog.DiscardHandler), fault.NewPlan(nil, nil), nil)
	env.Shared = c.shared
	server, err := releasefeed.Fake.New(simtest.Home(t), env)
	if err != nil {
		t.Fatal(err)
	}
	l, err := w.Listen(netip.MustParseAddrPort("127.0.0.1:0"))
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- server.Serve(t.Context(), l) }()
	t.Cleanup(func() {
		if err := <-done; err != nil {
			t.Errorf("fake-releasefeed: %v", err)
		}
	})
	home := w.Node("home")
	home.Stop()
	editConfig(t, home.DataDir(), "http://"+l.Addr().String(), string(line))
	release.Store(true)
	home.Start()
	synctest.Wait()
	return c
}

// editConfig points endpoints.updates.feed at feed and sets
// updates.extra_key, as the world's setup does for an update Scenario.
func editConfig(t *testing.T, dir node.DataDir, feed, key string) {
	t.Helper()
	path := filepath.Join(dir.Path(), "config.yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	cfg := map[string]any{}
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		t.Fatal(err)
	}
	endpoints, _ := cfg["endpoints"].(map[string]any)
	if endpoints == nil {
		endpoints = map[string]any{}
	}
	endpoints["updates"] = map[string]any{"feed": feed}
	cfg["endpoints"] = endpoints
	cfg["updates"] = map[string]any{"extra_key": key}
	if data, err = yaml.Marshal(cfg); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
}

// publish lists versions signed by the harness key, and unsigned, when
// set, signed by a key home doesn't have.
func (c checkWorld) publish(unsigned string, versions ...string) {
	c.t.Helper()
	var rs []releasefeed.Release
	add := func(key minisign.PrivateKey, v string) {
		r, err := releasefeed.Signed(key, v, time.Now().Add(-time.Hour), "- fixes", runtime.GOOS, runtime.GOARCH, nil)
		if err != nil {
			c.t.Fatal(err)
		}
		rs = append(rs, r)
	}
	for _, v := range versions {
		add(c.key, v)
	}
	if unsigned != "" {
		_, other, err := minisign.GenerateKey(rand.Reader)
		if err != nil {
			c.t.Fatal(err)
		}
		add(other, unsigned)
	}
	releasefeed.Publish(c.shared, rs)
}

func (c checkWorld) check(a *worldtest.API) {
	c.t.Helper()
	simtest.RunNow(c.t, a, updates.CheckTaskID)
	synctest.Wait()
}

// available is how many Update available entries History holds.
func available(t *testing.T, a *worldtest.API) int {
	t.Helper()
	q := url.Values{"groups": {"updates"}, "kinds": {"update_available"}}
	r := a.Admin("home", http.MethodGet, "/api/v1/history?"+q.Encode(), "")
	return len(simtest.Decode[struct {
		Entries []json.RawMessage `json:"entries"`
	}](t, "listHistory", r).Entries)
}

// items is the keys of the Updates category's items.
func items(t *testing.T, a *worldtest.API) map[string]bool {
	t.Helper()
	out := map[string]bool{}
	for key := range simtest.HealthItems(t, a, "updates") {
		out[key] = true
	}
	return out
}

func (c checkWorld) expect(what string, wantAvailable int, wantItems ...string) {
	c.t.Helper()
	a := c.w.API()
	if got := available(c.t, a); got != wantAvailable {
		c.t.Errorf("%s: History holds %d Update available entries, want %d", what, got, wantAvailable)
	}
	got := items(c.t, a)
	if len(got) != len(wantItems) {
		c.t.Errorf("%s: the Updates items are %v, want %v", what, got, wantItems)
	}
	for _, key := range wantItems {
		if !got[key] {
			c.t.Errorf("%s: the Updates items are %v, want %v", what, got, wantItems)
		}
	}
}

// TestTheCheckRecordsEachVersionOnce walks the Update check on home at
// 2.5.0: an empty feed records nothing and raises nothing; a feed with
// two stable versions above it, one below and a beta records Update
// available once for each stable version above, across a check answered
// 304 and a restart, and leaves the beta untold under Stable versions
// only; a release signed with a key home doesn't have raises its item,
// which stands across the 304 and the restart and clears once the
// release leaves the feed. Switching to Stable and beta versions then
// records the beta once.
func TestTheCheckRecordsEachVersionOnce(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		c := launchCheck(t)
		c.expect("an empty feed", 0)

		signature := "signature." + health.Opaque("2.5.3")
		c.publish("2.5.3", "2.4.0", "2.5.1", "2.5.2", "2.6.0-beta.1")
		c.check(c.w.API())
		c.expect("the first check of the releases", 2, signature)

		c.check(c.w.API())
		c.expect("a check answered 304", 2, signature)

		home := c.w.Node("home")
		home.Stop()
		home.Start()
		synctest.Wait()
		c.expect("the check at the next start", 2, signature)

		c.publish("", "2.4.0", "2.5.1", "2.5.2", "2.6.0-beta.1")
		c.check(c.w.API())
		c.expect("a check after the unsigned release left the feed", 2)

		if r := c.w.API().Admin("home", http.MethodPatch, "/api/v1/update-settings", `{"values":{"updates.versions":"beta"}}`); r.Status != http.StatusOK {
			t.Fatalf("updateUpdateSettings = %d %s, want 200", r.Status, r.Body)
		}
		c.expect("switching to Stable and beta versions", 3)
		c.check(c.w.API())
		c.expect("a check after switching", 3)
	})
}
