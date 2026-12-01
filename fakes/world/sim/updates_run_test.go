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
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"aead.dev/minisign"

	"github.com/jatassi/slipstream/fakes/fake"
	"github.com/jatassi/slipstream/fakes/fault"
	"github.com/jatassi/slipstream/fakes/releasefeed"
	"github.com/jatassi/slipstream/fakes/world/sim"
	"github.com/jatassi/slipstream/fakes/world/sim/movestest"
	"github.com/jatassi/slipstream/fakes/world/sim/simtest"
	"github.com/jatassi/slipstream/fakes/world/worldtest"
	"github.com/jatassi/slipstream/internal/imports"
	"github.com/jatassi/slipstream/internal/lifecycle"
	"github.com/jatassi/slipstream/internal/moves"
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
	// workers is each Worker's program folder, by name.
	workers map[string]*sim.Program
}

const heldTask tasks.TaskID = "held"

func launchRun(t *testing.T) *runWorld {
	t.Helper()
	return launchRunWith(t, nil, func(t *testing.T, opts ...sim.Option) *sim.World { return sim.Launch(t, simtest.Home(t), opts...) })
}

// launchRunWith is launchRun over the world launch builds, with each of
// workers on release 2.5.0 in a program folder of its own.
func launchRunWith(t *testing.T, workers []string, launch func(t *testing.T, opts ...sim.Option) *sim.World) *runWorld {
	t.Helper()
	r := newRunWorld(t)
	opts := r.options()
	for _, name := range workers {
		r.workers[name] = sim.NewProgram(t, "2.5.0")
		opts = append(opts, r.workers[name].Option(name))
	}
	r.w = launch(t, opts...)
	feed, key := r.serveFeed()
	for _, name := range workers {
		n := r.w.Node(name)
		n.Stop()
		editConfig(t, n.DataDir(), feed, key)
		r.workers[name].Use()
		n.Start()
	}
	synctest.Wait()
	return r
}

func newRunWorld(t *testing.T) *runWorld {
	return &runWorld{
		t: t, shared: fake.NewShared(), program: sim.NewProgram(t, "2.5.0"),
		release: make(chan struct{}), armed: new(atomic.Bool), swapped: new(atomic.Pointer[lifecycle.Update]),
		workers: map[string]*sim.Program{},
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
		if code := r.problem(http.MethodPost, "/api/v1/updates/cancel", ""); code != "not_updating" {
			t.Errorf("Cancel after the pass answered %s, want not_updating", code)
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

// quiescedJob is one kind of job Finishing jobs waits on. launch builds
// its world with opts, with workers its Workers. start starts the job
// and holds it, and end, when set, ends it, once or more. A job with no
// end still runs at timings.updates.quiesce, when putBack, when set,
// says whether it was put back.
type quiescedJob struct {
	kind    string
	workers []string
	launch  func(t *testing.T, opts ...sim.Option) *sim.World
	start   func(t *testing.T, r *runWorld)
	end     func()
	putBack func(t *testing.T, r *runWorld) bool
}

// TestTheQuiesceLimitPutsJobsBack presses Update now with a job of each
// kind running: the record waits at quiescing and the preview names the
// job. A job that ends lets the swap go ahead before the limit. One that
// runs past it is put back if a stop doesn't checkpoint it, and the swap
// goes ahead at the limit.
func TestTheQuiesceLimitPutsJobsBack(t *testing.T) {
	t.Parallel()
	for i, job := range quiescedJobs() {
		t.Run(job.kind, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) { quiescedJobs()[i].check(t) })
		})
	}
}

func (job quiescedJob) check(t *testing.T) {
	r := launchRunWith(t, job.workers, job.launch)
	if job.end != nil {
		t.Cleanup(job.end)
	}
	r.publish("2.5.1")
	job.start(t, r)
	simtest.Eventually(t, "the preview names a running "+job.kind, func() bool { return slices.Contains(r.stops(), job.kind) })
	began := time.Now()
	r.install()
	if got := r.stage(); got != lifecycle.Quiescing {
		t.Fatalf("with a %s running the record is at %q, want quiescing", job.kind, got)
	}
	limit := updates.DefaultTimings().Quiesce
	if job.end == nil {
		time.Sleep(limit - time.Second)
		synctest.Wait()
		if got := r.stage(); got != lifecycle.Quiescing {
			t.Fatalf("just before the limit the record is at %q, want quiescing", got)
		}
	} else {
		job.end()
	}
	r.w.Node("home").AwaitRestart()
	synctest.Wait()
	switch waited := time.Since(began); {
	case job.end != nil && waited >= limit:
		t.Errorf("the swap came %s after Update now, want it once the %s ended, before the %s limit", waited, job.kind, limit)
	case job.end == nil && waited < limit:
		t.Errorf("the swap came %s after Update now, want it at the %s limit", waited, limit)
	}
	r.expectOn("after the swap", "2.5.1")
	if job.putBack != nil && !job.putBack(t, r) {
		t.Errorf("the %s still runs after the limit, want it queued again", job.kind)
	}
}

// heldStep is a hook that holds the first step it is armed for until
// release closes.
type heldStep struct {
	once    sync.Once
	release chan struct{}
}

func newHeldStep() *heldStep { return &heldStep{release: make(chan struct{})} }

func (h *heldStep) hold(ctx context.Context) {
	select {
	case <-h.release:
	case <-ctx.Done():
	}
}

func (h *heldStep) end() { h.once.Do(func() { close(h.release) }) }

// slowAnswers delays every answer of the fake named target by a minute,
// well inside each caller's own wait.
func slowAnswers(t *testing.T, w *sim.World, targets ...fault.Target) {
	t.Helper()
	for _, target := range targets {
		if _, err := w.Faults().Set(fault.Rule{ID: "slow-" + string(target), Target: target, Fault: fault.Delay(time.Minute)}); err != nil {
			t.Fatal(err)
		}
	}
}

// quiescedJobs is built inside each row's bubble, so its holds block
// durably.
func quiescedJobs() []quiescedJob {
	walk := func(t *testing.T, opts ...sim.Option) *sim.World {
		return sim.Launch(t, simtest.Home(t), append([]sim.Option{sim.WithWalk()}, opts...)...)
	}
	placing, stepping, sending := newHeldStep(), newHeldStep(), parkedAt(1)
	var mw movestest.World
	var conv convWorld
	return []quiescedJob{
		{
			kind:    "search",
			workers: []string{"seedbox"},
			launch:  walk,
			start: func(t *testing.T, r *runWorld) {
				slowAnswers(t, r.w, "fixture-site")
				simtest.Search(t, r.w, simtest.AddOrchard(t, r.w))
			},
			end: func() {},
		},
		{
			kind:    "import",
			workers: []string{"seedbox"},
			launch: func(t *testing.T, opts ...sim.Option) *sim.World {
				return walk(t, append(opts, sim.Edit(func(name string, e *node.Env) {
					if name == "home" {
						e.Test.BeforeImport = func(ctx context.Context, s imports.Step) {
							if s.At == imports.AtPlace {
								placing.hold(ctx)
							}
						}
					}
				}))...)
			},
			start: func(t *testing.T, r *runWorld) { simtest.Search(t, r.w, simtest.AddOrchard(t, r.w)) },
			end:   placing.end,
		},
		{
			kind:    "move",
			workers: []string{"seedbox", "den"},
			launch: func(t *testing.T, opts ...sim.Option) *sim.World {
				mw = movestest.Launch(t, append(opts, sim.Edit(func(name string, e *node.Env) {
					if name == "home" {
						e.Test.BeforeMoveStep = func(ctx context.Context, s moves.Step) {
							if s.Action == "place_file" {
								stepping.hold(ctx)
							}
						}
					}
				}))...)
				return mw.World
			},
			start: func(t *testing.T, _ *runWorld) {
				if reply := startOver(mw, previewOver(t, mw).Token, 1); reply.Status != http.StatusAccepted {
					t.Fatalf("startMoves = %d %s, want 202", reply.Status, reply.Body)
				}
			},
			end: stepping.end,
		},
		{
			kind:    "transfer",
			workers: []string{"seedbox", "nas"},
			launch: func(t *testing.T, opts ...sim.Option) *sim.World {
				return sim.Launch(t, seedboxNAS(t), append(opts, sim.WithWalk(), simtest.OnSeedbox(func(e *node.Env) { e.Test.Transfers.Sent = sending.sent }))...)
			},
			start: func(t *testing.T, r *runWorld) { simtest.Search(t, r.w, simtest.AddOrchard(t, r.w)) },
			end:   sync.OnceFunc(func() { close(sending.release) }),
		},
		{
			kind:   "subtitle-search",
			launch: func(t *testing.T, opts ...sim.Option) *sim.World { return launchSubtitles(t, nil, opts...).w },
			start: func(t *testing.T, r *runWorld) {
				s := subWorld{t: t, w: r.w, at: "home"}
				s.want("Movies", english("allow"))
				s.scanned(brick)
				slowAnswers(t, r.w, "subdl", "subsource")
				s.searchNow(brick)
			},
			end: func() {},
		},
		{
			kind:    "task",
			workers: []string{"seedbox"},
			launch:  func(t *testing.T, opts ...sim.Option) *sim.World { return sim.Launch(t, simtest.Home(t), opts...) },
			start:   func(_ *testing.T, r *runWorld) { r.holdJob() },
		},
		{
			kind:    "conversion",
			workers: []string{"den"},
			launch: func(t *testing.T, opts ...sim.Option) *sim.World {
				c := simtest.NewConversions()
				c.Cue(brickSource, simtest.Hold)
				conv = launchConverting(t, c, []string{"den"}, opts...)
				return conv.w
			},
			start: func(*testing.T, *runWorld) {
				conv.derive(720)
				conv.awaitRow("it runs on den", func(row convRow) bool { return row.on() == "den" })
			},
			putBack: func(*testing.T, *runWorld) bool { return conv.row().on() == "" },
		},
	}
}

// stops is the kind of each job the install preview says would stop.
func (r *runWorld) stops() []string {
	r.t.Helper()
	p := simtest.Decode[struct {
		Stops []struct {
			Kind string `json:"kind"`
		} `json:"stops"`
	}](r.t, "previewUpdateInstall", r.call(http.MethodGet, "/api/v1/updates/install/preview", "", http.StatusOK))
	kinds := make([]string, len(p.Stops))
	for i, s := range p.Stops {
		kinds[i] = s.Kind
	}
	return kinds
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
// that ends at hour:00, in the zone the Controller runs in.
func afterWindow(hour int) {
	now := time.Now().In(time.Local)
	end := time.Date(now.Year(), now.Month(), now.Day(), hour, 30, 0, 0, time.Local)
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
		afterWindow(6)
		r.expectOn("the window inside the wait", "2.5.0")
		r.call(http.MethodPatch, "/api/v1/update-settings", `{"values":{"updates.install":"tell"}}`, http.StatusOK)
		time.Sleep(24 * time.Hour)
		synctest.Wait()
		r.expectOn("the window under Only tell me", "2.5.0")
		r.call(http.MethodPatch, "/api/v1/update-settings", `{"values":{"updates.install":null}}`, http.StatusOK)
		afterWindow(6)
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
// 2.5.1 the Conversion runs there again and lands. The world runs a day
// between the windows, so its window opens at 01:00 instead of 04:00 and
// its keeper polls at the product's pace, not the subtitles Scenario's.
func TestAConversionHoldsOneWindow(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		conv := simtest.NewConversions()
		conv.Cue(brickSource, simtest.Hold)
		den := sim.NewProgram(t, "2.5.0")
		r := newRunWorld(t)
		s := convScenario(t, []string{"den"})
		s.Timings.Subtitles.KeeperPoll = 0
		r.w = sim.Launch(t, s, append(r.options(), sim.WithWalk(), conv.Option(), den.Option("den"))...)
		r.call(http.MethodPatch, "/api/v1/tasks/settings", `{"window":{"start":"01:00","end":"02:00"}}`, http.StatusOK)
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
		afterWindow(2)
		r.expectOn("the window with a Conversion running", "2.5.0")
		if row := c.row(); row.Stage != "running" || len(row.Attempts) != 1 {
			t.Errorf("after the held window the Conversion is %s after %d attempts, want running after 1", row.Stage, len(row.Attempts))
		}
		afterWindow(2)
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
