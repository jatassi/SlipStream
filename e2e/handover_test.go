package e2e

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jatassi/slipstream/fakes/fault"
	"github.com/jatassi/slipstream/fakes/world"
	"github.com/jatassi/slipstream/fakes/world/worldtest"
)

// handing is the handover Scenario's world: home the Controller, nas the
// Worker that becomes it, and seedbox, edge and late its other Workers.
type handing struct{ restoring }

func launchHandover(t *testing.T) *handing {
	t.Helper()
	return &handing{launchRestoring(t, "handover")}
}

type nodeStatus struct {
	Claim     string    `json:"claim"`
	StartedAt time.Time `json:"startedAt"`
	Handover  *struct {
		Side  string `json:"side"`
		Stage string `json:"stage"`
		Peer  string `json:"peer"`
	} `json:"handover"`
}

// status is getStatus on name, zero while name restarts.
func (w *handing) status(name string) nodeStatus {
	var s nodeStatus
	resp, err := http.Get(w.a.Node(name).URL + "/api/v1/status") //nolint:noctx // Until bounds the wait
	if err == nil {
		_ = json.NewDecoder(resp.Body).Decode(&s)
		_ = resp.Body.Close()
	}
	return s
}

func (w *handing) stage(name string) string {
	if s := w.status(name); s.Handover != nil {
		return s.Handover.Stage
	}
	return ""
}

// start makes nas the Controller from home in a session signed in just
// now, as the dialog's confirm does, and answers the time it asked.
func (w *handing) start(t *testing.T) time.Time {
	t.Helper()
	since := time.Now()
	r := w.a.Signed("home", w.a.SignIn("home"), http.MethodPost, "/api/v1/nodes/"+w.a.Node("nas").NodeID+"/handover", `{"continueWithout":[]}`)
	if r.Status != http.StatusAccepted || !strings.Contains(r.Body, `"id":"`) {
		t.Fatalf("startHandover = %d %s, want 202 with the change's id", r.Status, r.Body)
	}
	return since
}

// holdAtCommitted slows both machines' link fronts until home ships, then
// refuses new connections to both. The session carrying the copy stays,
// so home commits, and nas, restarting to swap, can't reach home again:
// home waits at committed and nas at swapped. release lets them meet.
func (w *handing) holdAtCommitted(t *testing.T) (release func()) {
	t.Helper()
	fronts := []string{"home", "nas"}
	for _, name := range fronts {
		setFault(t, w.run, fault.Rule{ID: "slow-" + name, Target: world.LinkTarget(name)}, "throttle=256KiB/s")
	}
	worldtest.Until(t, "home copies the library to nas", func() (bool, error) { return w.stage("home") == "shipping", nil })
	for _, name := range fronts {
		setFault(t, w.run, fault.Rule{ID: "hold-" + name, Target: world.LinkTarget(name)}, "refuse")
		clearFault(t, w.run, "slow-"+name)
	}
	worldtest.Until(t, "home waits at committed and nas at swapped", func() (bool, error) {
		return w.stage("home") == "committed" && w.stage("nas") == "swapped", nil
	})
	return func() {
		for _, name := range fronts {
			clearFault(t, w.run, "hold-"+name)
		}
	}
}

func clearFault(t *testing.T, run *world.Run, id string) {
	t.Helper()
	if _, err := run.ClearFault(worldtest.Context(t), id); err != nil {
		t.Fatal(err)
	}
}

// controls waits until nas runs as the Controller from a process started
// after since, with no change running.
func (w *handing) controls(t *testing.T, since time.Time) {
	t.Helper()
	worldtest.Until(t, "nas runs as the Controller", func() (bool, error) {
		s := w.status("nas")
		return s.Claim == "controller" && s.Handover == nil && s.StartedAt.After(since), nil
	})
}

// connected waits until nas lists each of names as linked to it.
func (w *handing) connected(t *testing.T, names ...string) {
	t.Helper()
	worldtest.Until(t, "nas lists "+strings.Join(names, ", ")+" linked", func() (bool, error) {
		up := 0
		for _, r := range w.a.Nodes("nas") {
			if slices.Contains(names, r.Name) && r.Link.State == "up" {
				up++
			}
		}
		return up == len(names), nil
	})
}

// changed checks the end of a change to nas that every Worker followed:
// nas the Controller once, home a Worker of it holding no library
// material.
func (w *handing) changed(t *testing.T, since time.Time, workers ...string) {
	t.Helper()
	w.controls(t, since)
	w.connected(t, workers...)
	kinds := w.history(t, "nas")
	if n := len(slices.DeleteFunc(kinds, func(k string) bool { return k != "controller_changed" })); n != 1 {
		t.Fatalf("nas's History records the change %d times, want once", n)
	}
	for _, f := range []string{"library.db", "library.key", "backup.key", "backups.json"} {
		if _, err := os.Stat(filepath.Join(w.dataDir("home"), f)); !os.IsNotExist(err) {
			t.Fatalf("home's data dir still holds %s as a Worker: %v", f, err)
		}
	}
}

// TestHandoverWalk makes nas the Controller with edge and late off, edge
// dialed by home. It holds the change at committed to read both paused
// machines, then lets it finish: seedbox follows by dialing home, edge
// when home dials it, and late when it starts. nas lists home's two
// torrents still on home and pulls the Backup taken before the change.
func TestHandoverWalk(t *testing.T) {
	t.Parallel()
	w := launchHandover(t)
	home, edge, late := w.a.Node("home").NodeID, w.a.Node("edge").NodeID, w.a.Node("late").NodeID
	w.seed(t, "9000001", "9000002")
	address := w.must(t, "node-address", "--data-dir", w.dataDir("edge"))
	if r := w.a.Admin("home", http.MethodPut, "/api/v1/nodes/"+edge+"/dial", `{"nodeAddress":`+quote(address[strings.LastIndex(address, "\n")+1:])+`}`); r.Status != http.StatusOK {
		t.Fatalf("setDial for edge = %d %s, want 200", r.Status, r.Body)
	}
	act(t, w.run, "edge", world.StopNode)
	act(t, w.run, "late", world.StopNode)

	var preview struct {
		Case  string `json:"case"`
		Tells struct {
			Offline []string `json:"offline"`
		} `json:"tells"`
	}
	worldtest.Until(t, "the preview tells edge and late are off", func() (bool, error) {
		decode(t, "getHandoverPreview", w.a.Admin("home", http.MethodGet, "/api/v1/nodes/"+w.a.Node("nas").NodeID+"/handover/preview", ""), &preview)
		return slices.Equal(preview.Tells.Offline, []string{"edge", "late"}), nil
	})
	if preview.Case != "ready" {
		t.Fatalf("the preview's case is %s, want ready", preview.Case)
	}
	since := w.start(t)
	release := w.holdAtCommitted(t)
	for name, want := range map[string]string{"home": "sender committed nas", "nas": "receiver swapped home"} {
		if s := w.status(name); s.Claim != "controller" || s.Handover == nil || s.Handover.Side+" "+s.Handover.Stage+" "+s.Handover.Peer != want {
			t.Fatalf("getStatus on the paused %s = %+v, want the controller claim with %s", name, s, want)
		}
	}
	release()
	w.changed(t, since, "home", "seedbox")

	setFault(t, w.run, fault.Rule{ID: "edge-turn", Target: world.LinkTarget("home")}, "refuse")
	act(t, w.run, "edge", world.StartNode)
	w.connected(t, "edge")
	clearFault(t, w.run, "edge-turn")

	worldtest.Until(t, "nas warns late hasn't followed", func() (bool, error) {
		var report healthReport
		decode(t, "getSystemHealth", w.a.Admin("nas", http.MethodGet, "/api/v1/system/health", ""), &report)
		item, ok := report.items(t, "nodes")[late]
		return ok && item.Level == "warn", nil
	})
	act(t, w.run, "late", world.StartNode)
	w.connected(t, "late")

	var torrents struct {
		Rows []torrentRow `json:"rows"`
	}
	decode(t, "listTorrents", w.a.Admin("nas", http.MethodGet, "/api/v1/torrents", ""), &torrents)
	if len(torrents.Rows) != 2 || slices.ContainsFunc(torrents.Rows, func(r torrentRow) bool { return r.NodeID != home }) {
		t.Fatalf("listTorrents on nas = %+v, want home's two torrents on home", torrents.Rows)
	}
	worldtest.Until(t, "nas lists the Backup home took before the change", func() (bool, error) {
		var out struct {
			Backups []backupRow `json:"backups"`
		}
		decode(t, "listBackups", w.a.Admin("nas", http.MethodGet, "/api/v1/backups", ""), &out)
		return slices.ContainsFunc(out.Backups, func(b backupRow) bool { return b.Trigger == "before-handover" }), nil
	})
}

// TestHandoverKillsAtCommitted kills one machine while home waits at
// committed and nas at swapped, starts it again, and checks the change
// finishes once with every Worker on nas.
func TestHandoverKillsAtCommitted(t *testing.T) {
	t.Parallel()
	for _, killed := range []string{"home", "nas"} {
		t.Run(killed, func(t *testing.T) {
			t.Parallel()
			w := launchHandover(t)
			since := w.start(t)
			release := w.holdAtCommitted(t)
			act(t, w.run, killed, world.KillNode)
			release()
			act(t, w.run, killed, world.StartNode)
			w.a = api(t, w.run)
			w.changed(t, since, "home", "seedbox", "edge", "late")
		})
	}
}
