package conversions

import (
	"context"
	"slices"
	"testing"

	"github.com/jatassi/slipstream/internal/jobs"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/storage"
)

// TestReconcilingHaltsAndUpdatingOnlyStopsNewStarts: while Reconciling a
// pass changes nothing; while this Node updates it places nothing new but
// still settles what runs, so a lapsed Node's Conversion goes back to the
// queue.
func TestReconcilingHaltsAndUpdatingOnlyStopsNewStarts(t *testing.T) {
	cases := []struct {
		name              string
		gate              jobs.Reason
		placed, putBackOn bool
	}{
		{name: "open", gate: jobs.Open, placed: true, putBackOn: true},
		{name: "reconciling", gate: jobs.Reconciling},
		{name: "updating", gate: jobs.Updating, putBackOn: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			w := newController(t)
			w.hold(w.attic, w.den)
			w.lapsed[w.attic] = true
			w.proveAt(t, w.den, sigA, true)
			queued := w.seed(t, seed{Stage: StageQueued})
			running := w.seed(t, seed{Stage: StageRunning, Node: &w.attic, Attempt: 1})
			w.reconciling = c.gate == jobs.Reconciling
			if c.gate == jobs.Updating {
				w.updating.Hold(t.Context(), "run-1")
			}
			w.pass(t)
			if got := w.read(t, queued.ID); (got.Node != nil) != c.placed {
				t.Errorf("the queued Conversion is %s on %v, want placed %v", got.Stage, got.Node, c.placed)
			}
			if got := w.read(t, running.ID); (got.Node == nil || *got.Node != w.attic) != c.putBackOn {
				t.Errorf("the lapsed Node's Conversion is %s on %v, want put back %v", got.Stage, got.Node, c.putBackOn)
			}
		})
	}
}

// TestPutBackAllQueuesEveryPlacedConversion: an update's stop names every
// placed Conversion with its Node, then queues each again as put back,
// not failed, and moves retries pinned to a Node on. A Conversion whose
// bytes are in the root stays.
func TestPutBackAllQueuesEveryPlacedConversion(t *testing.T) {
	w := newController(t)
	placed := []Row{
		w.seed(t, seed{Stage: StageRunning, Node: &w.den, Attempt: 1}),
		w.seed(t, seed{Stage: StageCopying, Node: &w.attic, Attempt: 1}),
		w.seed(t, seed{Stage: StageReturning, Node: &w.den, Attempt: 1}),
	}
	pinned := w.seed(t, seed{Stage: StageQueued, Pin: &w.den, Failed: []role.NodeID{w.den}, Attempt: 1})
	checking := w.seed(t, seed{Stage: StageChecking, Node: &w.attic, Attempt: 1})

	jobsOf := func() (names []string, on []string) {
		t.Helper()
		err := w.lib.Read(t.Context(), func(ctx context.Context, r storage.Reader[storage.Library]) error {
			js, err := w.c.Running(ctx, r)
			for _, j := range js {
				names = append(names, j.Kind+" "+j.Label+" on "+j.Node)
			}
			if err != nil {
				return err
			}
			on, err = w.c.RunningOn(ctx, r)
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		slices.Sort(names)
		slices.Sort(on)
		return names, on
	}
	names, on := jobsOf()
	if want := []string{"conversion Heat on Attic", "conversion Heat on Den", "conversion Heat on Den"}; !slices.Equal(names, want) {
		t.Errorf("Running = %q, want %q", names, want)
	}
	if want := []string{"Attic", "Den"}; !slices.Equal(on, want) {
		t.Errorf("RunningOn = %q, want %q", on, want)
	}

	w.write(t, w.c.PutBackAll)
	for _, r := range placed {
		if got := w.read(t, r.ID); got.Stage != StageQueued || got.Node != nil {
			t.Errorf("a %s Conversion is %s on %v after PutBackAll, want queued", r.Stage, got.Stage, got.Node)
		}
		if a := w.attempts(t, r.ID); a[len(a)-1].Outcome != AttemptPutBack {
			t.Errorf("a %s Conversion's attempt ended %q, want %q", r.Stage, a[len(a)-1].Outcome, AttemptPutBack)
		}
	}
	if got := w.read(t, pinned.ID); got.Pin != nil {
		t.Errorf("the retry is still pinned to %v", *got.Pin)
	}
	if got := w.read(t, checking.ID); got.Stage != StageChecking {
		t.Errorf("the checking Conversion is %s, want checking", got.Stage)
	}
	if names, on := jobsOf(); len(names) > 0 || len(on) > 0 {
		t.Errorf("after PutBackAll Running = %q, RunningOn = %q", names, on)
	}
}
