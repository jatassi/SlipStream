package sim_test

import (
	"os"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/jatassi/slipstream/fakes/world/sim"
	"github.com/jatassi/slipstream/fakes/world/sim/simtest"
	"github.com/jatassi/slipstream/internal/install"
	"github.com/jatassi/slipstream/internal/node"
)

// workersWorld is runWorld with seedbox on 2.5.0 in its own program
// folder, trusting the harness's extra key. Each Node keeps its link
// address across restarts, so a swap's restart finds its peer again.
type workersWorld struct {
	*runWorld
	seedbox *sim.Program
}

func launchWorkers(t *testing.T, opts ...sim.Option) workersWorld {
	t.Helper()
	r := newRunWorld(t)
	w := workersWorld{runWorld: r, seedbox: sim.NewProgram(t, "2.5.0")}
	var mu sync.Mutex
	links := map[string]string{}
	pinned := sim.Edit(func(name string, e *node.Env) {
		mu.Lock()
		defer mu.Unlock()
		if at, ok := links[name]; ok {
			e.Environ = append(e.Environ, "SLIPSTREAM_LINK_LISTEN="+at)
		}
	})
	r.w = sim.Launch(t, simtest.Home(t), append(append(r.options(), w.seedbox.Option("seedbox"), pinned), opts...)...)
	mu.Lock()
	for _, name := range []string{"home", "seedbox"} {
		links[name] = r.w.Node(name).Ready().Listeners.Link.String()
	}
	mu.Unlock()
	feed, key := r.serveFeed()
	seedbox := r.w.Node("seedbox")
	seedbox.Stop()
	editConfig(t, seedbox.DataDir(), feed, key)
	w.seedbox.Use()
	seedbox.Start()
	synctest.Wait()
	return w
}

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
