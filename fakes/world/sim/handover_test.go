package sim_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/jatassi/slipstream/fakes/fault"
	"github.com/jatassi/slipstream/fakes/scenario"
	"github.com/jatassi/slipstream/fakes/world/sim"
	"github.com/jatassi/slipstream/fakes/world/sim/simtest"
	"github.com/jatassi/slipstream/internal/handover"
	"github.com/jatassi/slipstream/internal/lifecycle"
	"github.com/jatassi/slipstream/internal/link"
	"github.com/jatassi/slipstream/internal/node"
	"github.com/jatassi/slipstream/internal/nodes"
	"github.com/jatassi/slipstream/internal/pairing"
	"github.com/jatassi/slipstream/internal/storage"
)

// handoverWorld launches the handover Scenario with every Node on the link
// listener of its first start, as an installed Node's config fixes it, so
// each machine finds the other again across the change's restarts.
func handoverWorld(t *testing.T) *sim.World {
	t.Helper()
	s, err := scenario.Load("handover")
	if err != nil {
		t.Fatal(err)
	}
	links := map[string]string{}
	keep := sim.Edit(func(name string, e *node.Env) {
		if addr, ok := links[name]; ok {
			e.Environ = append(e.Environ, "SLIPSTREAM_LINK_LISTEN="+addr)
		}
	})
	w := sim.Launch(t, s, keep)
	for _, n := range s.Nodes {
		links[n.Name] = w.Node(n.Name).Ready().Listeners.Link.String()
	}
	return w
}

// neverTwoControllers samples every Node's half each second until stop
// runs, and fails the test at a tick two Nodes run a control half.
func neverTwoControllers(t *testing.T, w *sim.World, names ...string) (stop func()) {
	t.Helper()
	done := make(chan struct{})
	var wg sync.WaitGroup
	wg.Go(func() {
		tick := time.NewTicker(time.Second)
		defer tick.Stop()
		for {
			select {
			case <-done:
				return
			case <-tick.C:
			}
			var controlling []string
			for _, name := range names {
				if w.Node(name).Half().Controls != nil {
					controlling = append(controlling, name)
				}
			}
			if len(controlling) > 1 {
				t.Errorf("%v run a control half at once", controlling)
			}
		}
	})
	return func() {
		close(done)
		wg.Wait()
	}
}

// startChange makes target the Controller from home's running half, then
// restarts home, as the start route does once it answers.
func startChange(t *testing.T, w *sim.World, target string) string {
	t.Helper()
	home := w.Node("home")
	svc, id := home.Half().Handover, nodeID(t, w, target)
	p, err := svc.Preview(t.Context(), id)
	if err != nil || p.Case == handover.CaseRefused || len(p.Asks) > 0 || p.Tells.TimeZone {
		t.Fatalf("preview making %s the Controller = %+v, %v", target, p, err)
	}
	change, err := svc.Start(t.Context(), id, handover.StartRequest{By: "Ada Okafor"})
	if err != nil {
		t.Fatalf("start making %s the Controller: %v", target, err)
	}
	home.Stop()
	home.Start()
	return change
}

func TestAHandoverWalksToNas(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		w := handoverWorld(t)
		names := []string{"home", "nas", "seedbox", "edge", "late"}
		stop := neverTwoControllers(t, w, names...)
		nasKey := key(t, w, "nas")
		startChange(t, w, "nas")
		home, nas := w.Node("home"), w.Node("nas")
		nas.AwaitRestartThrough()
		home.AwaitRestart()
		if _, ok, err := lifecycleOf(nas).Read(); ok || err != nil {
			nas.AwaitRestart()
		}
		for _, name := range []string{"seedbox", "edge", "late"} {
			w.Node(name).AwaitRestart()
		}
		synctest.Wait()
		stop()
		assertWalked(t, w, names, nasKey)
	})
}

// assertWalked checks the end of a change to nas: nas the only Controller,
// every other Node a Worker pinning it, home with no library and no record
// standing, and home redirecting no one once every Worker followed.
func assertWalked(t *testing.T, w *sim.World, names []string, nasKey link.Key) {
	t.Helper()
	home, nas := w.Node("home"), w.Node("nas")
	if got := nas.Ready().Claim.String(); got != "controller" {
		t.Errorf("nas claims %s, want controller", got)
	}
	for _, name := range names {
		if name == "nas" {
			continue
		}
		if got := w.Node(name).Ready().Claim.String(); got != "worker" {
			t.Errorf("%s claims %s, want worker", name, got)
		}
		if got := pairingOf(t, w.Node(name)).Controller.Key; got != nasKey {
			t.Errorf("%s pins %s, want nas", name, got.Fingerprint())
		}
	}
	for _, file := range []string{"library.db", "library.key", "backup.key"} {
		if _, err := os.Stat(filepath.Join(home.DataDir().Path(), file)); err == nil {
			t.Errorf("home keeps %s as a Worker", file)
		}
	}
	for _, n := range []*sim.Node{home, nas} {
		if _, ok, err := lifecycleOf(n).Read(); ok || err != nil {
			t.Errorf("a record stands on %s: %t, %v", n.DataDir().Path(), ok, err)
		}
	}
	simtest.Eventually(t, "home stops redirecting once every Worker followed", func() bool {
		return pairingOf(t, home).Redirecting == nil
	})
}

func TestCancelAndStallPutHomeBack(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name string
		end  func(t *testing.T, w *sim.World)
	}{
		{"cancel", func(t *testing.T, w *sim.World) {
			simtest.Eventually(t, "home's copy starts", func() bool {
				p, ok := w.Node("home").Half().Handover.Progress()
				return ok && p.Stage != string(lifecycle.SendPausing)
			})
			if err := w.Node("home").Half().Handover.Cancel(t.Context(), "Ada Okafor"); err != nil {
				t.Fatalf("cancel = %v", err)
			}
		}},
		{"stall", func(t *testing.T, w *sim.World) {
			simtest.Flip(t, w.Path("home", "nas"), fault.Stall{})
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				w := handoverWorld(t)
				stop := neverTwoControllers(t, w, "home", "nas", "seedbox", "edge", "late")
				startChange(t, w, "nas")
				c.end(t, w)
				w.Node("home").AwaitRestart()
				synctest.Wait()
				stop()
				assertHomeBack(t, w)
			})
		})
	}
}

// assertHomeBack checks the end of a change that didn't finish: home the
// Controller again with the change stamped failed and no record, and nas a
// Worker with no staged file and no record.
func assertHomeBack(t *testing.T, w *sim.World) {
	t.Helper()
	home, nas := w.Node("home"), w.Node("nas")
	if got := home.Ready().Claim.String(); got != "controller" || home.Half().Controls == nil {
		t.Fatalf("home claims %s with control half %t, want a running Controller", got, home.Half().Controls != nil)
	}
	simtest.Eventually(t, "home records the change didn't finish and the record goes", func() bool {
		_, ok, err := lifecycleOf(home).Read()
		return !ok && err == nil
	})
	if stamp := handoverStamp(t, home); stamp.Outcome != string(handover.OutcomeFailed) {
		t.Errorf("home's stamp is %+v, want failed", stamp)
	}
	simtest.Eventually(t, "nas holds no staged file and no record", func() bool {
		_, ok, _ := lifecycleOf(nas).Read()
		matches, _ := filepath.Glob(filepath.Join(nas.DataDir().Path(), "*.restore"))
		return !ok && len(matches) == 0
	})
	if worker, err := pairing.IsWorker(nas.DataDir().Path()); !worker || err != nil {
		t.Errorf("nas is a Worker: %t, %v", worker, err)
	}
}

// pinned is the part of a Worker's pairing.json these tests read.
type pinned struct {
	Controller struct {
		Key link.Key `json:"key"`
	} `json:"controller"`
	Redirecting *struct{} `json:"redirecting"`
}

func pairingOf(t *testing.T, n *sim.Node) pinned {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(n.DataDir().Path(), pairing.RecordFile))
	if err != nil {
		t.Fatal(err)
	}
	var p pinned
	if err := json.Unmarshal(data, &p); err != nil {
		t.Fatal(err)
	}
	return p
}

func handoverStamp(t *testing.T, n *sim.Node) nodes.Stamp {
	t.Helper()
	var s nodes.Stamp
	err := n.Half().Library.Read(t.Context(), func(ctx context.Context, r storage.Reader[storage.Library]) error {
		var err error
		_, s, err = nodes.ReadStamp(ctx, r)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func lifecycleOf(n *sim.Node) lifecycle.Dir { return lifecycle.Dir{Path: n.DataDir().Path()} }
