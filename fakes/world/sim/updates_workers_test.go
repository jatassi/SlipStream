package sim_test

import (
	"crypto/sha256"
	"math/rand/v2"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/jatassi/slipstream/fakes/fault"
	"github.com/jatassi/slipstream/fakes/releasefeed"
	"github.com/jatassi/slipstream/fakes/scenario"
	"github.com/jatassi/slipstream/fakes/world/sim"
	"github.com/jatassi/slipstream/fakes/world/sim/simtest"
	"github.com/jatassi/slipstream/internal/install"
	"github.com/jatassi/slipstream/internal/node"
	linkv1 "github.com/jatassi/slipstream/internal/pb/slipstream/link/v1"
	"github.com/jatassi/slipstream/internal/pb/slipstream/link/v1/linkv1connect"
)

// workersWorld is runWorld with seedbox on 2.5.0 in its own program
// folder, trusting the harness's extra key.
type workersWorld struct {
	*runWorld
	seedbox *sim.Program
	// extra are files of these sizes each release carries beside
	// slipstream, by name, each version's its own and incompressible, as
	// a link stream compresses.
	extra map[string]int
}

func launchWorkers(t *testing.T, opts ...sim.Option) workersWorld {
	t.Helper()
	return launchWorkersIn(t, simtest.Home(t), opts...)
}

// launchWorkersIn is launchWorkers over s, with each of its Workers in a
// program folder of its own.
func launchWorkersIn(t *testing.T, s scenario.Scenario, opts ...sim.Option) workersWorld {
	t.Helper()
	var workers []string
	for _, n := range s.Nodes[1:] {
		workers = append(workers, n.Name)
	}
	r := launchRunWith(t, workers, func(t *testing.T, run ...sim.Option) *sim.World {
		return sim.Launch(t, s, append(run, opts...)...)
	})
	return workersWorld{runWorld: r, seedbox: r.workers["seedbox"]}
}

// homeWith is home with each of names as a Worker that holds no Role.
func homeWith(t *testing.T, names ...string) scenario.Scenario {
	t.Helper()
	s := simtest.Home(t)
	for _, name := range names {
		s.Nodes = append(s.Nodes, scenario.Node{Name: name, Setup: scenario.SetupJoin})
	}
	return s
}

// updateRow is a Node as GET /updates lists it.
type updateRow struct {
	ID  string `json:"id"`
	Row struct {
		State   string `json:"state"`
		Failure string `json:"failure"`
		Version string `json:"version"`
	} `json:"row"`
}

// rows is each Node's row by name.
func (w workersWorld) rows() map[string]updateRow {
	w.t.Helper()
	v := simtest.Decode[struct {
		Nodes []struct {
			Name string `json:"name"`
			updateRow
		} `json:"nodes"`
	}](w.t, "getUpdates", w.call(http.MethodGet, "/api/v1/updates", "", http.StatusOK))
	out := map[string]updateRow{}
	for _, n := range v.Nodes {
		out[n.Name] = n.updateRow
	}
	return out
}

// expectRow asserts the named Node's row state and, for a failed row, its
// failure.
func (w workersWorld) expectRow(what, name, state, failure string) {
	w.t.Helper()
	if got := w.rows()[name].Row; got.State != state || got.Failure != failure {
		w.t.Errorf("%s: %s's row is %s %s, want %s %s", what, name, got.State, got.Failure, state, failure)
	}
}

// update publishes 2.5.1 and 2.5.0, 2.5.1 with cues in its manifest, and
// updates home to 2.5.1.
func (w workersWorld) update(cues ...string) {
	w.t.Helper()
	var rs []releasefeed.Release
	for _, v := range []string{"2.5.1", "2.5.0"} {
		files := map[string][]byte{"slipstream": []byte(v)}
		for name, size := range w.extra {
			files[name] = make([]byte, size)
			_, _ = rand.NewChaCha8(sha256.Sum256([]byte(name + v))).Read(files[name])
		}
		rel, err := releasefeed.Signed(w.key, v, time.Now().Add(-48*time.Hour), "- fixes", runtime.GOOS, runtime.GOARCH, files)
		if err == nil && v == "2.5.1" && len(cues) > 0 {
			rel, err = rel.Cued(w.key, cues...)
		}
		if err != nil {
			w.t.Fatal(err)
		}
		rs = append(rs, rel)
	}
	releasefeed.Publish(w.shared, rs)
	w.call(http.MethodPost, "/api/v1/updates/check", "", http.StatusAccepted)
	synctest.Wait()
	w.install()
	w.w.Node("home").AwaitRestart()
	synctest.Wait()
}

// askAgain is updates.ask_again's default: how often a behind Worker asks
// the Controller again.
const askAgain = 5 * time.Minute

// TestWorkersFollowTheControllerDown updates the Controller to 2.5.1 and
// seedbox follows it, then the Controller goes back to 2.5.0 by hand and
// seedbox follows it down, fetching through a Controller whose cache had
// no 2.5.0 set. A Worker's update never changes the Controller's files.
func TestWorkersFollowTheControllerDown(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		w := launchWorkers(t)
		w.publish("2.5.1", "2.5.0")
		w.install()
		w.w.Node("home").AwaitRestart()
		synctest.Wait()
		w.w.Node("seedbox").AwaitRestart()
		synctest.Wait()
		w.expectOn("after the update", "2.5.1")
		if got := w.seedbox.Version(); got != "2.5.1" {
			t.Fatalf("seedbox holds %s after the Controller's update, want 2.5.1", got)
		}

		home := w.w.Node("home")
		home.Stop()
		if err := os.WriteFile(w.program.Exe(), []byte("2.5.0"), 0o700); err != nil {
			t.Fatal(err)
		}
		home.Start()
		w.w.Node("seedbox").AwaitRestart()
		synctest.Wait()
		if got := w.seedbox.Version(); got != "2.5.0" {
			t.Errorf("seedbox holds %s after the Controller went back, want 2.5.0", got)
		}
		if beside := w.seedbox.Beside(); len(beside) > 0 {
			t.Errorf("%v left beside seedbox's program", beside)
		}
		if got := w.program.Version(); got != "2.5.0" {
			t.Errorf("the Controller holds %s, want the 2.5.0 it was given", got)
		}
	})
}

// TestADockerWorkerIsShownAsManual updates the Controller beside a Docker
// seedbox: seedbox keeps its files, and its Nodes item names the image to
// pull.
func TestADockerWorkerIsShownAsManual(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		w := launchWorkers(t, simtest.OnSeedbox(func(e *node.Env) { e.Install = install.Docker }))
		w.publish("2.5.1")
		w.install()
		w.w.Node("home").AwaitRestart()
		time.Sleep(time.Hour)
		synctest.Wait()
		if got := w.seedbox.Version(); got != "2.5.0" {
			t.Errorf("the Docker seedbox holds %s, want its own 2.5.0", got)
		}
		var item *simtest.HealthItem
		for _, it := range simtest.HealthItems(t, w.w.API(), "nodes") {
			if it.Subject == "seedbox" {
				item = &it
			}
		}
		if item == nil || item.Unsure || !strings.Contains(item.Text, "ghcr.io/jatassi/slipstream:2.5.1") {
			t.Errorf("seedbox's Nodes item is %+v, want one that names ghcr.io/jatassi/slipstream:2.5.1", item)
		}
	})
}

// TestWorkersConvergeInParallelWithinTheStreamLimit updates home beside
// three Workers while the Controller sends to one at a time, each fetch
// lasting a minute over a slow link: the Controller refuses the
// two Workers that ask while another fetches, and each asks again until
// every Worker reaches 2.5.1, within a few asks rather than waiting for a
// Maintenance window.
func TestWorkersConvergeInParallelWithinTheStreamLimit(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		workers := []string{"seedbox", "den", "attic"}
		s := homeWith(t, workers[1:]...)
		s.Timings.Updates.FetchStreams = 1
		w := launchWorkersIn(t, s)
		w.extra = map[string]int{"slipstream-data": 4 << 20}
		for _, name := range workers {
			if _, err := w.w.Path("home", name).Set(fault.Rule{Fault: fault.Throttle(64 << 10)}); err != nil {
				t.Fatal(err)
			}
		}
		w.update()
		start := time.Now()
		for _, name := range workers {
			w.w.Node(name).AwaitRestart()
		}
		synctest.Wait()
		if took := time.Since(start); took < 2*askAgain || took > 3*askAgain {
			t.Errorf("the Workers reached 2.5.1 after %s, want two Workers refused, the last asking again twice, within three asks of %s", took, askAgain)
		}
		time.Sleep(time.Minute)
		synctest.Wait()
		for name, p := range w.workers {
			if got := p.Version(); got != "2.5.1" {
				t.Errorf("%s holds %s, want 2.5.1", name, got)
			}
			w.expectRow("after the update", name, "upToDate", "")
		}
	})
}

// TestAHostileWorkersReportChangesOnlyItsRow has seedbox report a failed
// 2.5.1 for another platform before home updates: home's version and its
// candidate stand, and once home updates, den follows while only
// seedbox's row holds the failure it reported.
func TestAHostileWorkersReportChangesOnlyItsRow(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		w := launchWorkersIn(t, homeWith(t, "den"))
		w.publish("2.5.1", "2.5.0")
		seedbox := linkv1connect.NewUpdateServiceClient(w.w.Node("seedbox").Half().Link.Client(key(t, w.w, "home")))
		_, _ = seedbox.GetManifest(t.Context(), &linkv1.GetManifestRequest{
			Os: "windows", Arch: "arm64", InstallKind: linkv1.InstallKind_INSTALL_KIND_DOCKER,
			FailedVersion: "2.5.1", Failure: linkv1.UpdateFailure_UPDATE_FAILURE_TRIAL_FAILED,
		})
		synctest.Wait()
		w.expectOn("after the report", "2.5.0")
		w.expectLead("after the report", "dueTonight", "install", "check")
		w.install()
		w.w.Node("home").AwaitRestart()
		synctest.Wait()
		w.w.Node("den").AwaitRestart()
		time.Sleep(askAgain)
		synctest.Wait()
		if got := w.workers["den"].Version(); got != "2.5.1" {
			t.Errorf("den holds %s, want 2.5.1", got)
		}
		if got := w.seedbox.Version(); got != "2.5.0" {
			t.Errorf("seedbox holds %s, want the 2.5.0 its report holds it on", got)
		}
		w.expectRow("after the update", "den", "upToDate", "")
		w.expectRow("after the update", "seedbox", "failed", "trialFailed")
		w.expectOn("after the update", "2.5.1")
	})
}

// TestAFailedWorkerRetriesInTheNextWindow fills seedbox's program folder
// while home updates: seedbox reports no space and waits, past the
// lifted shortfall, until the next Maintenance window, then updates.
func TestAFailedWorkerRetriesInTheNextWindow(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		w := launchWorkers(t)
		lift := w.w.Disk("seedbox", filepath.Dir(w.seedbox.Exe()), fault.Volume{Total: 1 << 30, Free: 1})
		w.update()
		time.Sleep(2 * askAgain)
		synctest.Wait()
		w.expectRow("after the shortfall", "seedbox", "failed", "noSpace")
		lift()
		time.Sleep(time.Hour)
		synctest.Wait()
		if got := w.seedbox.Version(); got != "2.5.0" {
			t.Fatalf("seedbox holds %s before the window, want 2.5.0", got)
		}
		w.expectRow("before the window", "seedbox", "failed", "noSpace")
		afterWindow(6)
		if got := w.seedbox.Version(); got != "2.5.1" {
			t.Fatalf("seedbox holds %s after the window, want 2.5.1", got)
		}
		w.w.Node("seedbox").AwaitRestart()
		synctest.Wait()
		w.expectRow("after the window", "seedbox", "upToDate", "")
	})
}

// TestAWorkerThatFailedItsCheckWaitsForRetry has seedbox's 2.5.1 fail
// its start-up check: it goes back to 2.5.0 and stays there through a
// Maintenance window, and Retry has it try 2.5.1 again.
func TestAWorkerThatFailedItsCheckWaitsForRetry(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		w := launchWorkers(t)
		w.update("trial-exits:seedbox")
		w.expectOn("after home's update", "2.5.1")
		time.Sleep(askAgain)
		synctest.Wait()
		if got := w.seedbox.Version(); got != "2.5.1" {
			t.Fatalf("seedbox holds %s after home's update, want 2.5.1 swapped in", got)
		}
		w.w.Node("seedbox").AwaitRestartThrough()
		time.Sleep(askAgain)
		synctest.Wait()
		if got := w.seedbox.Version(); got != "2.5.0" {
			t.Fatalf("seedbox holds %s after its check failed, want 2.5.0", got)
		}
		w.expectRow("after the failed check", "seedbox", "failed", "trialFailed")
		afterWindow(6)
		if got := w.seedbox.Version(); got != "2.5.0" {
			t.Fatalf("seedbox holds %s after the window, want 2.5.0 until Retry", got)
		}
		w.expectRow("after the window", "seedbox", "failed", "trialFailed")
		w.call(http.MethodPost, "/api/v1/updates/nodes/"+w.rows()["seedbox"].ID+"/retry", "", http.StatusNoContent)
		time.Sleep(askAgain)
		synctest.Wait()
		if got := w.seedbox.Version(); got != "2.5.1" {
			t.Errorf("seedbox holds %s after Retry, want 2.5.1 swapped in again", got)
		}
		w.w.Node("seedbox").AwaitRestartThrough()
		synctest.Wait()
	})
}
