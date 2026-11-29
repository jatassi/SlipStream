package sim_test

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"aead.dev/minisign"

	"github.com/jatassi/slipstream/fakes/fake"
	"github.com/jatassi/slipstream/fakes/fault"
	"github.com/jatassi/slipstream/fakes/releasefeed"
	"github.com/jatassi/slipstream/fakes/world/sim"
	"github.com/jatassi/slipstream/fakes/world/sim/simtest"
	"github.com/jatassi/slipstream/fakes/world/worldtest"
	"github.com/jatassi/slipstream/internal/lifecycle"
	"github.com/jatassi/slipstream/internal/node"
	"github.com/jatassi/slipstream/internal/setting"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/tasks"
	"github.com/jatassi/slipstream/internal/updates"
)

// runWorld is home on release 2.5.0 in its own program folder, reading
// fake-releasefeed with the harness's extra key, with a task whose run
// holds until the test releases it.
type runWorld struct {
	t       *testing.T
	w       *sim.World
	shared  *fake.Shared
	key     minisign.PrivateKey
	program *sim.Program
	release chan struct{}
	// armed holds the held task's runs, off while the world sets up.
	armed *atomic.Bool
	// swapped is the record as the swap last wrote it at swapped.
	swapped *atomic.Pointer[lifecycle.Update]
}

const heldTask tasks.TaskID = "held"

func launchRun(t *testing.T) *runWorld {
	t.Helper()
	r := newRunWorld(t)
	r.w = sim.Launch(t, simtest.Home(t), r.options()...)
	r.serveFeed()
	return r
}

func newRunWorld(t *testing.T) *runWorld {
	return &runWorld{
		t: t, shared: fake.NewShared(), program: sim.NewProgram(t, "2.5.0"),
		release: make(chan struct{}), armed: new(atomic.Bool), swapped: new(atomic.Pointer[lifecycle.Update]),
	}
}

// options runs home from the program folder, with the held task and the
// swap's last record kept.
func (r *runWorld) options() []sim.Option {
	held := func(ctx context.Context) {
		if !r.armed.Load() {
			return
		}
		select {
		case <-r.release:
		case <-ctx.Done():
		}
	}
	return []sim.Option{r.program.Option("home"), sim.Edit(func(name string, e *node.Env) {
		if name != "home" {
			return
		}
		e.Test.Tasks = func(node.Half) []tasks.Task { return []tasks.Task{heldTaskOf(held)} }
		e.Test.BeforeUpdateStep = r.keepSwapped(lifecycle.Dir{Path: e.DataDir.Path()})
	})}
}

// keepSwapped keeps the record as the swap left it, read just before the
// swapped stage is written.
func (r *runWorld) keepSwapped(dir lifecycle.Dir) func(updates.UpdateStep) error {
	return func(s updates.UpdateStep) error {
		if s.Stage != lifecycle.UpdateSwapped || s.Move >= 0 {
			return nil
		}
		if op, ok, err := dir.Read(); err == nil && ok {
			if u, isUpdate := op.(*lifecycle.Update); isUpdate && u.Stage == lifecycle.Swapping {
				r.swapped.Store(u)
			}
		}
		return nil
	}
}

// serveFeed serves fake-releasefeed on the world's network and restarts
// home on it, with the harness's extra key, from the program folder. It
// answers the feed's URL and the key.
func (r *runWorld) serveFeed() (feed, key string) {
	t := r.t
	t.Helper()
	pub, sec, err := minisign.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	line, err := pub.MarshalText()
	if err != nil {
		t.Fatal(err)
	}
	r.key = sec
	releasefeed.Publish(r.shared, nil)
	env := fake.NewEnv(simtest.Home(t), releasefeed.Fake, slog.New(slog.DiscardHandler), fault.NewPlan(nil, nil), nil)
	env.Shared = r.shared
	server, err := releasefeed.Fake.New(simtest.Home(t), env)
	if err != nil {
		t.Fatal(err)
	}
	l, err := r.w.Listen(netip.MustParseAddrPort("127.0.0.1:0"))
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
	home := r.w.Node("home")
	home.Stop()
	feed, key = "http://"+l.Addr().String(), string(line)
	editConfig(t, home.DataDir(), feed, key)
	r.program.Use()
	home.Start()
	synctest.Wait()
	return feed, key
}

func heldTaskOf(hold func(context.Context)) tasks.Task {
	return tasks.Task{
		ID: heldTask, Name: "Held", About: "Holds until the test releases it.", Group: tasks.ControllerGroup,
		Cadence: tasks.Every{Interval: setting.Duration{
			Key: "tasks.held.cadence", Label: "Hold every", Default: 7 * 24 * time.Hour, Min: time.Hour, Max: 7 * 24 * time.Hour, Step: time.Hour,
		}},
		WhileReconciling: tasks.Runs,
		Noun:             setting.Noun{One: "hold", Many: "holds"},
		Units: func(context.Context, storage.Reader[storage.Library]) ([]tasks.Unit, error) {
			return []tasks.Unit{{Key: "held", Label: "Held", Place: tasks.OnController()}}, nil
		},
		Run: func(ctx context.Context, _ tasks.Unit, _ *tasks.Progress) error {
			hold(ctx)
			return nil
		},
	}
}

// publish lists versions, newest first, each published two days ago with
// a program folder whose slipstream file holds its version, and checks
// now.
func (r *runWorld) publish(versions ...string) {
	r.publishAt(time.Now().Add(-48*time.Hour), versions...)
}

func (r *runWorld) publishAt(published time.Time, versions ...string) {
	r.t.Helper()
	var rs []releasefeed.Release
	for _, v := range versions {
		rel, err := releasefeed.Signed(r.key, v, published, "- fixes", runtime.GOOS, runtime.GOARCH,
			map[string][]byte{"slipstream": []byte(v)})
		if err != nil {
			r.t.Fatal(err)
		}
		rs = append(rs, rel)
	}
	releasefeed.Publish(r.shared, rs)
	r.call(http.MethodPost, "/api/v1/updates/check", "", http.StatusAccepted)
	synctest.Wait()
}

func (r *runWorld) call(method, path, body string, want int) worldtest.Reply {
	r.t.Helper()
	reply := r.w.API().Admin("home", method, path, body)
	if reply.Status != want {
		r.t.Fatalf("%s %s = %d %s, want %d", method, path, reply.Status, reply.Body, want)
	}
	return reply
}

// problem is the code of a 409 problem reply.
func (r *runWorld) problem(method, path, body string) string {
	r.t.Helper()
	var p struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal([]byte(r.call(method, path, body, http.StatusConflict).Body), &p); err != nil {
		r.t.Fatal(err)
	}
	return p.Code
}

// install presses Update now for 2.5.1.
func (r *runWorld) install() {
	r.t.Helper()
	r.call(http.MethodPost, "/api/v1/updates/install", `{"version":"2.5.1"}`, http.StatusAccepted)
	synctest.Wait()
}

// expectLead asserts GET /updates' lead state and its actions.
func (r *runWorld) expectLead(what, state string, actions ...string) {
	r.t.Helper()
	v := simtest.Decode[struct {
		Lead struct {
			State string `json:"state"`
		} `json:"lead"`
		Actions []string `json:"actions"`
	}](r.t, "getUpdates", r.call(http.MethodGet, "/api/v1/updates", "", http.StatusOK))
	if v.Lead.State != state || !slices.Equal(v.Actions, actions) {
		r.t.Errorf("%s: the lead is %s with %v, want %s with %v", what, v.Lead.State, v.Actions, state, actions)
	}
}

// holdJob starts the held task, so Finishing jobs waits on its run.
func (r *runWorld) holdJob() {
	r.t.Helper()
	r.armed.Store(true)
	simtest.RunNow(r.t, r.w.API(), heldTask)
	synctest.Wait()
}

// record is home's lifecycle record, nil when none stands.
func (r *runWorld) record() lifecycle.Op {
	r.t.Helper()
	op, ok, err := lifecycle.Dir{Path: r.w.Node("home").DataDir().Path()}.Read()
	if err != nil {
		r.t.Fatal(err)
	}
	if !ok {
		return nil
	}
	return op
}

func (r *runWorld) stage() lifecycle.UpdateStage {
	r.t.Helper()
	u, ok := r.record().(*lifecycle.Update)
	if !ok {
		return ""
	}
	return u.Stage
}

func (r *runWorld) entries(kind string) int {
	r.t.Helper()
	q := url.Values{"groups": {"updates"}, "kinds": {kind}}
	reply := r.call(http.MethodGet, "/api/v1/history?"+q.Encode(), "", http.StatusOK)
	return len(simtest.Decode[struct {
		Entries []json.RawMessage `json:"entries"`
	}](r.t, "listHistory", reply).Entries)
}

// housekeeping is the newest Housekeeping run's id and result.
func (r *runWorld) housekeeping() (id int64, result string) {
	r.t.Helper()
	d := simtest.GetTask(r.t, r.w.API(), "housekeeping")
	return d.Runs[0].ID, d.Runs[0].Result
}

// expectOn asserts home runs v from files that are v's alone, with
// nothing beside them and no record.
func (r *runWorld) expectOn(what, v string) {
	r.t.Helper()
	if got := r.program.Version(); got != v {
		r.t.Errorf("%s: the program folder holds %s, want %s", what, got, v)
	}
	if beside := r.program.Beside(); len(beside) > 0 {
		r.t.Errorf("%s: %v left beside the program", what, beside)
	}
	if rec := r.record(); rec != nil {
		r.t.Errorf("%s: the lifecycle record is %#v, want none", what, rec)
	}
}

// TestUpdateNowSwapsAndPasses presses Update now while a task runs: the
// record waits at quiescing with the gate held, the swap writes every
// move once the run ends, and 2.5.1 starts, passes and records Update
// installed once, with Cancel then too late and the candidate gone.
func TestUpdateNowSwapsAndPasses(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		r := launchRun(t)
		r.expectLead("before a check", "upToDate", "check")
		r.publish("2.5.1")
		r.holdJob()
		r.install()
		if got := r.stage(); got != lifecycle.Quiescing {
			t.Fatalf("with a task running the record is at %q, want quiescing", got)
		}
		r.expectLead("while finishing jobs", "updating", "cancel")
		if code := r.problem(http.MethodPost, "/api/v1/updates/install", `{"version":"2.5.1"}`); code != "update_running" {
			t.Errorf("a second Update now answered %s, want update_running", code)
		}
		if r.swapped.Load() != nil {
			t.Fatal("the swap ran while a task ran")
		}
		close(r.release)
		r.w.Node("home").AwaitRestart()
		synctest.Wait()
		if swapped := r.swapped.Load(); swapped == nil || len(swapped.Moves) != 1 || !swapped.Moves[0].Done || swapped.Moves[0].To != r.program.Exe() {
			t.Errorf("the swap's last record is %#v, want one move of %s, done", swapped, r.program.Exe())
		}
		r.expectOn("after the pass", "2.5.1")
		r.expectLead("after the pass, 2.5.0's files never cached", "updatedToday", "check")
		if n := r.entries("update_installed"); n != 1 {
			t.Errorf("History holds %d Update installed entries, want 1", n)
		}
		if code := r.problem(http.MethodPost, "/api/v1/updates/cancel", ""); code != "no_update" {
			t.Errorf("Cancel after the pass answered %s, want no_update", code)
		}
		if code := r.problem(http.MethodGet, "/api/v1/updates/install/preview", ""); code != "no_update" {
			t.Errorf("the preview after the pass answered %s, want no_update", code)
		}
	})
}

// TestCancelLiftsTheGateAndWakesEveryLoop cancels a run waiting on a
// task: the record ends, the staging folder goes, and the task run the
// gate paused runs again at once.
func TestCancelLiftsTheGateAndWakesEveryLoop(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		r := launchRun(t)
		r.publish("2.5.1")
		r.holdJob()
		r.install()
		paused := simtest.RunNow(t, r.w.API(), "housekeeping")
		synctest.Wait()
		if id, result := r.housekeeping(); id != paused || result != "skipped" {
			t.Fatalf("Housekeeping run now while quiescing is run %d %s, want run %d skipped", id, result, paused)
		}
		r.call(http.MethodPost, "/api/v1/updates/cancel", "", http.StatusNoContent)
		synctest.Wait()
		r.expectOn("after Cancel", "2.5.0")
		if id, result := r.housekeeping(); id == paused || result == "skipped" {
			t.Errorf("after Cancel Housekeeping's newest run is %d %s, want a new run that ran", id, result)
		}
		close(r.release)
		synctest.Wait()
	})
}

// TestTheQuiesceLimitPutsJobsBack waits on a task that never ends: the
// swap waits until timings.updates.quiesce, then goes ahead.
func TestTheQuiesceLimitPutsJobsBack(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		r := launchRun(t)
		r.publish("2.5.1")
		r.holdJob()
		r.install()
		limit := updates.DefaultTimings().Quiesce
		time.Sleep(limit - time.Second)
		synctest.Wait()
		if got := r.stage(); got != lifecycle.Quiescing {
			t.Fatalf("just before the limit the record is at %q, want quiescing", got)
		}
		time.Sleep(2 * time.Second)
		r.w.Node("home").AwaitRestart()
		synctest.Wait()
		r.expectOn("after the limit", "2.5.1")
	})
}

// TestAPulledVersionNeverInstalls removes 2.5.1 from GitHub after the
// check found it: Update now ends before anything is locked, and the
// version is never offered again.
func TestAPulledVersionNeverInstalls(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		r := launchRun(t)
		r.publish("2.5.1")
		releasefeed.Publish(r.shared, nil)
		r.install()
		r.expectOn("after the pulled run", "2.5.0")
		if code := r.problem(http.MethodGet, "/api/v1/updates/install/preview", ""); code != "no_update" {
			t.Errorf("the preview of a pulled version answered %s, want no_update", code)
		}
		home := r.w.Node("home")
		home.Stop()
		home.Start()
		synctest.Wait()
		if code := r.problem(http.MethodPost, "/api/v1/updates/install", `{"version":"2.5.1"}`); code != "no_update" {
			t.Errorf("Update now of a pulled version after a restart answered %s, want no_update", code)
		}
	})
}

// TestASpaceShortfallKeepsItsItemAcrossARestart fills the program folder's
// disk: Update now ends before staging, its item stands across a
// restart, and an Update now that fits installs and clears it.
func TestASpaceShortfallKeepsItsItemAcrossARestart(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		r := launchRun(t)
		r.publish("2.5.1")
		lift := r.w.Disk("home", filepath.Dir(r.program.Exe()), fault.Volume{Total: 1 << 30, Free: 1})
		r.install()
		r.expectOn("after the shortfall", "2.5.0")
		space := func() bool { _, ok := simtest.HealthItems(t, r.w.API(), "updates")["space"]; return ok }
		if !space() {
			t.Fatal("the shortfall raised no space item")
		}
		home := r.w.Node("home")
		home.Stop()
		home.Start()
		synctest.Wait()
		if !space() {
			t.Error("the space item didn't stand across a restart")
		}
		lift()
		r.install()
		home.AwaitRestart()
		synctest.Wait()
		r.expectOn("after the run that fit", "2.5.1")
		if space() {
			t.Error("the space item stands after a run that fit")
		}
	})
}

// afterWindow sleeps until half an hour after the next Maintenance window
// ends, in the zone the Controller runs in.
func afterWindow() {
	now := time.Now().In(time.Local)
	end := time.Date(now.Year(), now.Month(), now.Day(), 6, 30, 0, 0, time.Local)
	if !end.After(now) {
		end = end.AddDate(0, 0, 1)
	}
	time.Sleep(end.Sub(now))
	synctest.Wait()
}

// TestAnAutomaticInstallWaitsForTheWindowAndTheWait publishes 2.5.1 just
// now: the first window waits out the 24 hours after it was published,
// the next one changes nothing under Only tell me, and the one after
// installs it once Install updates is automatic again. Reconciling's row
// is TestDue's.
func TestAnAutomaticInstallWaitsForTheWindowAndTheWait(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		r := launchRun(t)
		r.publishAt(time.Now(), "2.5.1")
		afterWindow()
		r.expectOn("the window inside the wait", "2.5.0")
		r.call(http.MethodPatch, "/api/v1/update-settings", `{"values":{"updates.install":"tell"}}`, http.StatusOK)
		time.Sleep(24 * time.Hour)
		synctest.Wait()
		r.expectOn("the window under Only tell me", "2.5.0")
		r.call(http.MethodPatch, "/api/v1/update-settings", `{"values":{"updates.install":null}}`, http.StatusOK)
		afterWindow()
		r.w.Node("home").AwaitRestart()
		synctest.Wait()
		r.expectOn("the window after the wait", "2.5.1")
		if n := r.entries("update_installed"); n != 1 {
			t.Errorf("History holds %d Update installed entries, want 1", n)
		}
	})
}

// TestAConversionHoldsOneWindow runs a Conversion on den through two
// windows: the first installs nothing while it runs, the second puts it
// back at the quiesce limit and installs 2.5.1, and once den restarts on
// 2.5.1 the Conversion runs there again and lands.
func TestAConversionHoldsOneWindow(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		conv := simtest.NewConversions()
		conv.Cue(brickSource, simtest.Hold)
		den := sim.NewProgram(t, "2.5.0")
		r := newRunWorld(t)
		r.w = sim.Launch(t, convScenario(t, []string{"den"}), append(r.options(), sim.WithWalk(), conv.Option(), den.Option("den"))...)
		r.serveFeed()
		c := convOn(t, r.w, conv, []string{"den"})
		restartOn := func(v string) {
			if err := os.WriteFile(den.Exe(), []byte(v), 0o700); err != nil {
				t.Fatal(err)
			}
			den.Use()
			n := r.w.Node("den")
			n.Stop()
			n.Start()
			synctest.Wait()
		}
		restartOn("2.5.0")
		c.derive(720)
		c.running(1)
		r.publish("2.5.1")
		afterWindow()
		r.expectOn("the window with a Conversion running", "2.5.0")
		if row := c.row(); row.Stage != "running" || len(row.Attempts) != 1 {
			t.Errorf("after the held window the Conversion is %s after %d attempts, want running after 1", row.Stage, len(row.Attempts))
		}
		afterWindow()
		r.w.Node("home").AwaitRestart()
		synctest.Wait()
		r.expectOn("the window after the hold", "2.5.1")
		restartOn("2.5.1")
		c.met()
		if n := conv.Ran(brickSource); n != 2 {
			t.Errorf("den ran the Conversion %d times, want twice: held through the first window, then after the update", n)
		}
	})
}
