//go:build !darwin

// fake-releasefeed publishes no app bundle, so no App update on macOS is
// proven here.

package e2e

import (
	"fmt"
	"maps"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jatassi/slipstream/fakes/events"
	"github.com/jatassi/slipstream/fakes/scenario"
	"github.com/jatassi/slipstream/fakes/world"
	"github.com/jatassi/slipstream/fakes/world/worldtest"
	"github.com/jatassi/slipstream/internal/backups"
	"github.com/jatassi/slipstream/internal/install"
	"github.com/jatassi/slipstream/internal/lifecycle"
)

const (
	fromVersion = "9.0.0"
	toVersion   = "9.0.1"
)

// updating is an updates Scenario's world: every Node runs 9.0.0 from a
// program folder of its own, and fake-releasefeed offers 9.0.1. The
// Admin calls home with a session, since a rollback replaces the API key.
type updating struct {
	run     *world.Run
	a       *worldtest.API
	session string
}

// launchUpdating launches the catalog Scenario name, edited by edit, with
// a behind Worker asking the Controller again every second.
func launchUpdating(t *testing.T, name string, edit func(*scenario.Scenario)) *updating {
	t.Helper()
	s, err := scenario.Load(name)
	if err != nil {
		t.Fatal(err)
	}
	s.Timings.Updates.AskAgain = time.Second
	if edit != nil {
		edit(&s)
	}
	run := worldtest.LaunchScenario(t, s)
	u := &updating{run: run, a: api(t, run)}
	u.session = u.a.SignIn("home")
	return u
}

func (u *updating) call(t *testing.T, method, path, body string, want int) worldtest.Reply {
	t.Helper()
	r := u.a.Signed("home", u.session, method, path, body)
	if r.Status != want {
		t.Fatalf("%s %s %s = %d %s, want %d", method, path, body, r.Status, r.Body, want)
	}
	return r
}

type updatesView struct {
	Candidate *struct {
		Version string `json:"version"`
		Skipped bool   `json:"skipped"`
	} `json:"candidate"`
	Lead struct {
		State string `json:"state"`
	} `json:"lead"`
	Actions  []string `json:"actions"`
	Rollback struct {
		State   string `json:"state"`
		Version string `json:"version"`
	} `json:"rollback"`
	Nodes []updatesNode `json:"nodes"`
}

type updatesNode struct {
	Name    string  `json:"name"`
	Version *string `json:"version"`
	Row     struct {
		State string `json:"state"`
	} `json:"row"`
}

func (u *updating) view(t *testing.T) updatesView {
	t.Helper()
	var v updatesView
	return *decode(t, "getUpdates", u.call(t, http.MethodGet, "/api/v1/updates", "", http.StatusOK), &v)
}

// node is the Node name as home lists it.
func (v updatesView) node(t *testing.T, name string) updatesNode {
	t.Helper()
	i := slices.IndexFunc(v.Nodes, func(n updatesNode) bool { return n.Name == name })
	if i < 0 {
		t.Fatalf("getUpdates lists no Node %s", name)
	}
	return v.Nodes[i]
}

// check runs Check now on home and waits until it offers 9.0.1.
func (u *updating) check(t *testing.T) {
	t.Helper()
	u.call(t, http.MethodPost, "/api/v1/updates/check", "", http.StatusAccepted)
	worldtest.Until(t, "home offers "+toVersion, func() (bool, error) {
		c := u.view(t).Candidate
		return c != nil && c.Version == toVersion, nil
	})
}

// install checks, then presses Update now for 9.0.1, and answers the
// event log's mark from just before.
func (u *updating) install(t *testing.T) uint64 {
	t.Helper()
	u.check(t)
	before := u.mark(t)
	u.call(t, http.MethodPost, "/api/v1/updates/install", `{"version":"`+toVersion+`"}`, http.StatusAccepted)
	return before
}

// rollBack presses Roll back on the dashboard, typing 9.0.0, and answers
// the event log's mark from just before.
func (u *updating) rollBack(t *testing.T) uint64 {
	t.Helper()
	u.call(t, http.MethodGet, "/api/v1/updates/rollback/preview", "", http.StatusOK)
	before := u.mark(t)
	u.call(t, http.MethodPost, "/api/v1/updates/rollback", `{"version":"`+fromVersion+`","typed":"`+fromVersion+`"}`, http.StatusAccepted)
	return before
}

// executable is the program the Node name runs, in its program folder.
func (u *updating) executable(name string) string {
	return filepath.Join(u.run.Manifest().RunDir, "nodes", name, "program", install.Program(runtime.GOOS, install.Executable))
}

// at is the version of the binary at the Node name's path, as its version
// command prints it.
func (u *updating) at(t *testing.T, name string) string {
	t.Helper()
	out, err := exec.CommandContext(worldtest.Context(t), u.executable(name), "version").Output()
	if err != nil {
		t.Fatalf("%s version: %v", u.executable(name), err)
	}
	fields := strings.Fields(string(out))
	if len(fields) < 2 {
		t.Fatalf("%s version printed %q", u.executable(name), out)
	}
	return strings.TrimPrefix(fields[1], "v")
}

// beside is every file in the Node name's program folder but its program,
// its tools and its install marker.
func (u *updating) beside(t *testing.T, name string) []string {
	t.Helper()
	exe := u.executable(name)
	entries, err := os.ReadDir(filepath.Dir(exe))
	if err != nil {
		t.Fatal(err)
	}
	marker := filepath.Base(install.MarkerPath(install.Layout{GOOS: runtime.GOOS, Executable: exe}))
	var out []string
	for _, e := range entries {
		base := strings.TrimSuffix(e.Name(), filepath.Ext(exe))
		if e.Name() != marker && !slices.Contains([]string{install.Executable, "ffmpeg", "ffprobe", "dovi_tool"}, base) {
			out = append(out, e.Name())
		}
	}
	return out
}

// record is the Node name's lifecycle record, nil when none stands.
func (u *updating) record(t *testing.T, name string) lifecycle.Op {
	t.Helper()
	op, ok, err := lifecycle.Dir{Path: u.a.Node(name).DataDir, Retry: backups.DefaultTimings().WindowsRetry}.Read()
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		return nil
	}
	return op
}

// mark is the newest record of the run's event log.
func (u *updating) mark(t *testing.T) uint64 {
	t.Helper()
	recs, err := events.Read(u.run.Manifest().RunDir)
	if err != nil {
		t.Fatal(err)
	}
	return recs[len(recs)-1].Seq
}

// settled waits until the Node name is ready again after the event log's
// record after, runs with no record and nothing beside a program of
// version at its path, then signs in to home again, whose rollback
// replaces its sessions, and waits until home lists it on version.
func (u *updating) settled(t *testing.T, name, version string, after uint64) {
	t.Helper()
	if _, err := events.Wait(worldtest.Context(t), u.run.Manifest().RunDir, events.Query{Kind: events.NodeReady, Node: name, After: after}); err != nil {
		t.Fatalf("%s isn't ready again: %v", name, err)
	}
	worldtest.Until(t, name+" settles on "+version, func() (bool, error) {
		u.a = api(t, u.run)
		return u.a.Node(name).State == world.NodeRunning && u.record(t, name) == nil && len(u.beside(t, name)) == 0 && u.at(t, name) == version, nil
	})
	u.session = u.a.SignIn("home")
	worldtest.Until(t, "home lists "+name+" on "+version, func() (bool, error) {
		v := u.view(t).node(t, name).Version
		return v != nil && *v == version, nil
	})
}

// entries counts home's History entries of each kind in the Updates and
// Backups groups.
func (u *updating) entries(t *testing.T) map[string]int {
	t.Helper()
	var page struct {
		Entries []struct {
			Kind string `json:"kind"`
		} `json:"entries"`
	}
	decode(t, "listHistory", u.call(t, http.MethodGet, "/api/v1/history?groups=updates,backups&limit=50", "", http.StatusOK), &page)
	out := map[string]int{}
	for _, e := range page.Entries {
		out[e.Kind]++
	}
	return out
}

// recorded waits until home's History holds want's entries of each kind
// in the Updates and Backups groups.
func (u *updating) recorded(t *testing.T, want map[string]int) {
	t.Helper()
	worldtest.Until(t, fmt.Sprintf("home's History holds %v", want), func() (bool, error) {
		return maps.Equal(u.entries(t), want), nil
	})
}

// TestAnUpdateReachesEveryNodeThenRollsBack presses Update now on home:
// home swaps its program for 9.0.1 and restarts on it, seedbox fetches
// 9.0.1 through home and does the same, and nas-docker, a Docker image,
// keeps 9.0.0 and is listed for a manual update. Roll back on the
// dashboard then restores home's update Backup and starts Reconciling,
// and seedbox follows home back down. Docker runs only on Linux, so
// elsewhere the world has no nas-docker.
func TestAnUpdateReachesEveryNodeThenRollsBack(t *testing.T) {
	t.Parallel()
	u := launchUpdating(t, "update-everywhere", func(s *scenario.Scenario) {
		if runtime.GOOS != "linux" {
			s.Nodes = slices.DeleteFunc(s.Nodes, func(n scenario.Node) bool { return n.Install == "docker" })
		}
	})
	installed := u.install(t)
	u.settled(t, "home", toVersion, installed)
	u.settled(t, "seedbox", toVersion, installed)
	if runtime.GOOS == "linux" {
		row, at := u.view(t).node(t, "nas-docker"), u.at(t, "nas-docker")
		if row.Row.State != "manual" || row.Version == nil || *row.Version != fromVersion || at != fromVersion {
			t.Errorf("nas-docker is %s on %v with %s at its path, want manual on %s", row.Row.State, row.Version, at, fromVersion)
		}
	}
	if v := u.view(t); v.Rollback.State != "offered" || v.Rollback.Version != fromVersion {
		t.Fatalf("after the update Roll back is %s to %s, want offered to %s", v.Rollback.State, v.Rollback.Version, fromVersion)
	}

	rolled := u.rollBack(t)
	u.settled(t, "home", fromVersion, rolled)
	u.settled(t, "seedbox", fromVersion, rolled)
	u.recorded(t, map[string]int{"update_available": 1, "backup_restored": 1, "reconciling_finished": 1})
	if c := u.view(t).Candidate; c == nil || c.Version != toVersion || !c.Skipped {
		t.Errorf("after the rollback the candidate is %+v, want %s skipped", c, toVersion)
	}
}

// TestAStartupCheckThatFailsRollsBackThroughTheBackup presses Update now
// for a 9.0.1 whose every start exits during its start-up check: the
// supervising parent starts it again, the second failure rolls home back
// through its update Backup to 9.0.0, and 9.0.1 is skipped with one
// Update failed.
func TestAStartupCheckThatFailsRollsBackThroughTheBackup(t *testing.T) {
	t.Parallel()
	u := launchUpdating(t, "update-trial-fails", nil)
	u.settled(t, "home", fromVersion, u.install(t))
	u.recorded(t, map[string]int{"update_available": 1, "update_failed": 1})
	v := u.view(t)
	if c := v.Candidate; c == nil || c.Version != toVersion || !c.Skipped {
		t.Errorf("after the rollback the candidate is %+v, want %s skipped", c, toVersion)
	}
	if v.Lead.State != "rolledBackAuto" {
		t.Errorf("after the rollback the lead is %s, want rolledBackAuto", v.Lead.State)
	}
}

// TestAnOfflineRollbackFinishesAtTheNextStart updates home, stops it and
// runs slipstream update rollback against its data dir: the command puts
// 9.0.0's files back, and home's next start restores its update Backup
// and starts Reconciling. seedbox following home down is proven by
// TestAnUpdateReachesEveryNodeThenRollsBack, so this world has none.
func TestAnOfflineRollbackFinishesAtTheNextStart(t *testing.T) {
	t.Parallel()
	u := launchUpdating(t, "update-rollback", func(s *scenario.Scenario) {
		s.Nodes = slices.DeleteFunc(s.Nodes, func(n scenario.Node) bool { return n.Name != "home" })
	})
	u.settled(t, "home", toVersion, u.install(t))
	act(t, u.run, "home", world.StopNode)
	cmd := exec.CommandContext(worldtest.Context(t), u.executable("home"), "update", "rollback", "--data-dir", u.a.Node("home").DataDir, "--version", fromVersion)
	cmd.Env = []string{"SystemRoot=" + os.Getenv("SystemRoot")}
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("slipstream update rollback: %v\n%s", err, out)
	}
	if got := u.at(t, "home"); got != fromVersion {
		t.Fatalf("after slipstream update rollback home's program is %s, want %s", got, fromVersion)
	}
	stopped := u.mark(t)
	act(t, u.run, "home", world.StartNode)
	u.settled(t, "home", fromVersion, stopped)
	u.recorded(t, map[string]int{"update_available": 1, "backup_restored": 1, "reconciling_finished": 1})
}

// TestTheFeedsFaultsNeverInstall presses Update now for the 9.0.1 home's
// start-up check verified while fake-releasefeed spoils each download in
// turn: each run ends with 9.0.0 alone at home's path, no record and no
// restart. Update now with the feed whole then installs 9.0.1, so the
// cache kept nothing the faults sent.
func TestTheFeedsFaultsNeverInstall(t *testing.T) {
	t.Parallel()
	u := launchUpdating(t, "update-pulled", nil)
	u.check(t)
	for _, fault := range []string{"hash-mismatch", "cut-download"} {
		cue(t, u.run, fault, `{}`)
		before := u.mark(t)
		u.call(t, http.MethodPost, "/api/v1/updates/install", `{"version":"`+toVersion+`"}`, http.StatusAccepted)
		worldtest.Until(t, "the run under "+fault+" ends", func() (bool, error) {
			return slices.Contains(u.view(t).Actions, "install"), nil
		})
		restarts, err := events.Select(u.run.Manifest().RunDir, events.Query{Kind: events.NodeReady, Node: "home", After: before})
		if err != nil {
			t.Fatal(err)
		}
		if at, left, rec := u.at(t, "home"), u.beside(t, "home"), u.record(t, "home"); at != fromVersion || len(left) > 0 || rec != nil || len(restarts) > 0 {
			t.Errorf("under %s home has %s at its path with %v beside it, record %#v and %d restarts, want %s alone, no record and no restart", fault, at, left, rec, len(restarts), fromVersion)
		}
		cue(t, u.run, fault, `{"off":true}`)
	}
	u.settled(t, "home", toVersion, u.install(t))
}

// TestAWorldEndsWhileANodeRestartsForAnUpdate ends the world once home's
// 9.0.1 has taken its update Backup in its start-up check: the stop ends
// that attempt, the supervising parent starts 9.0.1 again, and the world
// stops that start too.
func TestAWorldEndsWhileANodeRestartsForAnUpdate(t *testing.T) {
	t.Parallel()
	u := launchUpdating(t, "update-rollback", func(s *scenario.Scenario) {
		s.Nodes = slices.DeleteFunc(s.Nodes, func(n scenario.Node) bool { return n.Name != "home" })
	})
	u.install(t)
	worldtest.Until(t, "home takes its update Backup", func() (bool, error) {
		run, ok := u.record(t, "home").(*lifecycle.Update)
		return ok && run.Stage == lifecycle.Trial && run.Backup != "", nil
	})
}
