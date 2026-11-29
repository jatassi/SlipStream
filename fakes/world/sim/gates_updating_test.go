package sim_test

import (
	"cmp"
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/jatassi/slipstream/fakes/world/sim"
	"github.com/jatassi/slipstream/fakes/world/sim/movestest"
	"github.com/jatassi/slipstream/fakes/world/sim/simtest"
	"github.com/jatassi/slipstream/fakes/world/worldtest"
	"github.com/jatassi/slipstream/internal/grabs"
	"github.com/jatassi/slipstream/internal/jobs"
	"github.com/jatassi/slipstream/internal/node"
)

// updatingStart is one start the update gate guards. launch builds its
// world, and start brings the start to the gate and holds the update of
// node, home when empty, with hold. waiting answers what moved while the
// hold stands, "" when nothing did, and ran whether the start ran once
// the hold lifted.
type updatingStart struct {
	site    string
	node    string
	launch  func(t *testing.T, hold func()) *sim.World
	start   func(t *testing.T, w *sim.World, hold func())
	waiting func(t *testing.T, w *sim.World) string
	ran     func(t *testing.T, w *sim.World) bool
}

// woken is how soon a start runs once the hold lifts: the lift wakes its
// loop, well before the loop's own timers would.
const woken = time.Minute

// TestEachStartWaitsWhileUpdating holds home's update for each start the
// gate guards: the start waits, the presses that only queue still act,
// each start press answers 409 updating, and once the hold lifts the
// start runs within woken.
func TestEachStartWaitsWhileUpdating(t *testing.T) {
	t.Parallel()
	for _, row := range updatingStarts() {
		t.Run(row.site, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, row.check)
		})
	}
}

func updatingStarts() []updatingStart {
	return []updatingStart{
		{
			site:   "grabs: dispatch, a Manual search and Grab now",
			launch: func(t *testing.T, _ func()) *sim.World { return sim.Launch(t, simtest.Home(t), sim.WithWalk()) },
			start:  pressGrabStarts,
			waiting: func(t *testing.T, w *sim.World) string {
				if gs := simtest.GrabsListed(t, w); len(gs) > 0 {
					return "a Grab started at " + gs[0].Stage
				}
				return ""
			},
			ran: imported,
		},
		{
			site:   "imports: the pass",
			launch: holdAtDownloading,
			start:  func(t *testing.T, w *sim.World, _ func()) { simtest.Search(t, w, simtest.AddOrchard(t, w)) },
			waiting: func(t *testing.T, w *sim.World) string {
				if gs := simtest.GrabsListed(t, w); len(gs) != 1 || gs[0].Stage != "importing" {
					return "the Grabs read " + stagesOf(gs)
				}
				return ""
			},
			ran: imported,
		},
		{
			site: "subtitles: the search drain",
			launch: func(t *testing.T, _ func()) *sim.World {
				return launchSubtitles(t, nil).w
			},
			start: func(t *testing.T, w *sim.World, hold func()) {
				s := subWorld{t: t, w: w, at: "home"}
				s.want("Movies", english("allow"))
				s.scanned(brick)
				hold()
				s.searchNow(brick)
			},
			waiting: func(t *testing.T, w *sim.World) string {
				s := subWorld{t: t, w: w, at: "home"}
				if got := s.englishOf(brick); slices.ContainsFunc(got, func(g string) bool { return strings.HasPrefix(g, "met") }) {
					return brick + " reads " + strings.Join(got, ", ")
				}
				return ""
			},
			ran: func(t *testing.T, w *sim.World) bool {
				got := subWorld{t: t, w: w, at: "home"}.englishOf(brick)
				return len(got) > 0 && !slices.ContainsFunc(got, func(g string) bool { return !strings.HasPrefix(g, "met") })
			},
		},
		movesStart(),
		backupsStart(),
		conversionsStart(),
		workerConversionStart(),
		workerTorrentStart(),
		tasksStart(),
	}
}

// workerConversionStart holds den's own update: its Converting Role
// starts no run of the Conversion placed on it until the hold lifts.
func workerConversionStart() updatingStart {
	var c convWorld
	return updatingStart{
		site: "a Worker's Role: a Conversion run",
		node: "den",
		launch: func(t *testing.T, _ func()) *sim.World {
			c = launchHeldConversion(t)
			return c.w
		},
		start: func(_ *testing.T, _ *sim.World, hold func()) {
			hold()
			c.derive(720)
		},
		waiting: func(*testing.T, *sim.World) string {
			if ran := c.conv.Ran(brickSource); ran > 0 {
				return "den ran the Conversion"
			}
			return ""
		},
		ran: func(*testing.T, *sim.World) bool { return c.conv.Ran(brickSource) > 0 },
	}
}

// workerTorrentStart holds den's own update: its built-in client adds
// no torrent from intent until the hold lifts, and the Admin sees it
// waiting while den finishes its work.
func workerTorrentStart() updatingStart {
	var s seeded
	return updatingStart{
		site:   "a Worker's Role: a built-in torrent added from intent",
		node:   "den",
		launch: func(t *testing.T, _ func()) *sim.World { return launchMoves(t) },
		start: func(t *testing.T, w *sim.World, hold func()) {
			hold()
			s = grab(t, w, client{"den", ""})
		},
		waiting: func(t *testing.T, w *sim.World) string {
			if slices.Contains(startedBy(w, s), "den") {
				return "den started the torrent"
			}
			if r := retryRows(t, w)[s.id.String()]; r.State != "queued" || r.Hold != "draining" {
				return "the torrent reads " + r.State + " held " + r.Hold
			}
			return ""
		},
		ran: func(_ *testing.T, w *sim.World) bool { return slices.Contains(startedBy(w, s), "den") },
	}
}

// launchHeldConversion converts on den, whose runs of Brick Lane Echo
// hold until the test ends.
func launchHeldConversion(t *testing.T) convWorld {
	conv := simtest.NewConversions()
	conv.Cue(brickSource, simtest.Hold)
	return launchConverting(t, conv, []string{"den"})
}

// tasksStart runs Housekeeping now while home updates: every unit skips,
// and the task runs again once the hold lifts.
func tasksStart() updatingStart {
	var held int64
	newest := func(t *testing.T, w *sim.World) (int64, string, []string) {
		d := simtest.GetTask(t, w.API(), "housekeeping")
		var outcomes []string
		for _, u := range d.Runs[0].Units {
			outcomes = append(outcomes, u.Outcome)
		}
		return d.Runs[0].ID, d.Runs[0].Result, outcomes
	}
	return updatingStart{
		site:   "tasks: each unit",
		launch: func(t *testing.T, _ func()) *sim.World { return sim.Launch(t, simtest.Home(t)) },
		start: func(t *testing.T, w *sim.World, hold func()) {
			hold()
			held = simtest.RunNow(t, w.API(), "housekeeping")
		},
		waiting: func(t *testing.T, w *sim.World) string {
			id, _, outcomes := newest(t, w)
			if id != held || slices.ContainsFunc(outcomes, func(o string) bool { return o != "skipped" }) {
				return "Housekeeping's newest run is " + strings.Join(outcomes, ", ")
			}
			return ""
		},
		ran: func(t *testing.T, w *sim.World) bool {
			id, result, _ := newest(t, w)
			return id != held && result == "succeeded"
		},
	}
}

// movesStart refuses a Move's start while home updates, and starts it
// once the hold lifts.
func movesStart() updatingStart {
	var mw movestest.World
	return updatingStart{
		site: "moves: a start",
		launch: func(t *testing.T, _ func()) *sim.World {
			mw = movestest.Launch(t)
			return mw.World
		},
		start: func(t *testing.T, _ *sim.World, hold func()) {
			plan := previewOver(t, mw, "movies-f")
			hold()
			if code := problemCode(t, "startMoves while updating", startOver(mw, plan.Token, 1), http.StatusConflict); code != "updating" {
				t.Errorf("startMoves while updating answered %s, want updating", code)
			}
		},
		waiting: func(*testing.T, *sim.World) string { return "" },
		ran: func(t *testing.T, _ *sim.World) bool {
			return startOver(mw, previewOver(t, mw, "movies-f").Token, 1).Status == http.StatusAccepted
		},
	}
}

// backupsStart presses Back up now while home updates: the Backup task
// skips every unit then, so the press is refused at once and answers 202
// once the hold lifts.
func backupsStart() updatingStart {
	backUpNow := func(w *sim.World) worldtest.Reply {
		return w.API().Admin("home", http.MethodPost, "/api/v1/backups", "")
	}
	return updatingStart{
		site:   "backups: Back up now",
		launch: func(t *testing.T, _ func()) *sim.World { return sim.Launch(t, simtest.Home(t)) },
		start: func(t *testing.T, w *sim.World, hold func()) {
			hold()
			if code := problemCode(t, "backUpNow while updating", backUpNow(w), http.StatusConflict); code != "updating" {
				t.Errorf("backUpNow while updating answered %s, want updating", code)
			}
		},
		waiting: func(*testing.T, *sim.World) string { return "" },
		ran:     func(_ *testing.T, w *sim.World) bool { return backUpNow(w).Status == http.StatusAccepted },
	}
}

// conversionsStart makes a 720p Target while home updates: its
// Conversion isn't placed until the hold lifts.
func conversionsStart() updatingStart {
	var c convWorld
	return updatingStart{
		site: "conversions: placement",
		launch: func(t *testing.T, _ func()) *sim.World {
			c = launchHeldConversion(t)
			return c.w
		},
		start: func(_ *testing.T, _ *sim.World, hold func()) {
			hold()
			c.derive(720)
		},
		waiting: func(*testing.T, *sim.World) string {
			if on := c.row().on(); on != "" {
				return "the 720p Conversion was placed on " + on
			}
			return ""
		},
		ran: func(*testing.T, *sim.World) bool { return c.row().on() != "" },
	}
}

func (row updatingStart) check(t *testing.T) {
	var held atomic.Pointer[jobs.UpdateHold]
	var once atomic.Bool
	hold := func() {
		if once.CompareAndSwap(false, true) {
			held.Load().Hold(t.Context(), "update-1")
		}
	}
	w := row.launch(t, hold)
	held.Store(w.Node(cmp.Or(row.node, "home")).Half().Updating)
	row.start(t, w, hold)
	time.Sleep(simtest.Settled)
	synctest.Wait()
	if !once.Load() {
		t.Fatal("the row never held home's update")
	}
	if moved := row.waiting(t, w); moved != "" {
		t.Errorf("while updating %s, want the start to wait", moved)
	}
	held.Load().Release(t.Context(), "update-1")
	for range woken / time.Second {
		if row.ran(t, w) {
			return
		}
		time.Sleep(time.Second)
	}
	t.Errorf("%s didn't run within %s of the lift", row.site, woken)
}

// pressGrabStarts holds home's update with a Manual search open, then
// presses Search, which queues, and each grab start, which refuses.
func pressGrabStarts(t *testing.T, w *sim.World, hold func()) {
	a := w.API()
	work := simtest.AddOrchard(t, w)
	manual := searchByHand(t, w, work, `{}`)
	hold()
	if r := a.Admin("home", http.MethodPost, "/api/v1/works/"+work+"/search", ""); r.Status != http.StatusAccepted {
		t.Errorf("searchWork while updating = %d %s, want 202, queued", r.Status, r.Body)
	}
	for _, press := range []struct{ name, path, body string }{
		{"grabFromManualSearch", "/works/" + work + "/manual-search/grabs", pickBody(t, manual)},
		{"startManualSearch", "/works/" + work + "/manual-search", `{"again":true}`},
		{"grabWaiting", "/works/" + work + "/waits/grab", `{}`},
	} {
		if r := a.Admin("home", http.MethodPost, "/api/v1"+press.path, press.body); r.Status != http.StatusConflict || !strings.Contains(r.Body, `"code":"updating"`) {
			t.Errorf("%s while updating = %d %s, want 409 updating", press.name, r.Status, r.Body)
		}
	}
}

// holdAtDownloading launches home holding its update once a Grab's
// download is done, before its Import.
func holdAtDownloading(t *testing.T, hold func()) *sim.World {
	return sim.Launch(t, simtest.Home(t), sim.WithWalk(), sim.Edit(func(name string, e *node.Env) {
		if name == "home" {
			e.Test.BeforeStep = func(_ context.Context, s grabs.Stage) {
				if s == grabs.Downloading {
					hold()
				}
			}
		}
	}))
}

// pickBody grabs the first Release v offers.
func pickBody(t *testing.T, v manualSheet) string {
	t.Helper()
	o := v.Plan.Rows[0].Choices[0]
	body, err := json.Marshal(map[string]any{"manualSearchId": v.ID, "picks": []any{map[string]any{"releaseId": o.Release.ID, "cells": o.Cells, "lifts": o.Lifts}}})
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}

func imported(t *testing.T, w *sim.World) bool {
	gs := simtest.GrabsListed(t, w)
	return len(gs) == 1 && gs[0].Stage == "imported"
}

func stagesOf(gs []simtest.GrabView) string {
	stages := make([]string, len(gs))
	for i, g := range gs {
		stages[i] = g.Stage
	}
	return "[" + strings.Join(stages, ", ") + "]"
}
