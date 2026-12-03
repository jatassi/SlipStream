package tasks_test

import (
	"context"
	"log/slog"
	"math/rand/v2"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/jatassi/slipstream/internal/jobs"
	"github.com/jatassi/slipstream/internal/jobs/jobstest"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/storage/storagetest"
	"github.com/jatassi/slipstream/internal/tasks"
)

func openGated(t *testing.T, lib *storage.DB[storage.Library], reconciling *atomic.Bool, hold *jobs.UpdateHold, catalog ...tasks.Task) *tasks.Scheduler {
	t.Helper()
	s, err := tasks.Open(t.Context(), tasks.Config{
		Library: lib, Catalog: catalog, Roster: roster{}, Zone: func() *time.Location { return time.UTC }, Rand: rand.New(rand.NewPCG(1, 2)), //nolint:gosec // seeded on purpose so tests replay
		Hub: newHub(t), Changed: quiet{}, Progressed: still{}, Log: slog.New(slog.DiscardHandler),
		Gate: jobs.Gate{
			Reconciling: func(context.Context, storage.Reader[storage.Library]) (bool, error) { return reconciling.Load(), nil },
			Updating:    hold,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// TestAPausedRunCatchesUpAtTheEnd runs a task that pauses while
// Reconciling and one that runs, behind each reason the gate answers: a
// unit the gate pauses ends skipped, and its task runs again once the
// reason ends.
func TestAPausedRunCatchesUpAtTheEnd(t *testing.T) {
	const (
		reconcilingCause = "Skipped because SlipStream is Reconciling after a restore. Backlog search starts again once Reconciling finishes."
		updatingCause    = "Skipped because SlipStream is updating. Backlog search starts again once the update finishes."
	)
	for _, c := range []behindTheGate{
		{
			name:  "Reconciling pauses only the task that pauses",
			begin: func(_ context.Context, reconciling *atomic.Bool, _ *jobs.UpdateHold) { reconciling.Store(true) },
			end: func(_ context.Context, s *tasks.Scheduler, reconciling *atomic.Bool, _ *jobs.UpdateHold) {
				reconciling.Store(false)
				s.Reconciled()
			},
			cause: reconcilingCause, tidyRan: 3,
		},
		{
			name:  "an update pauses every task",
			begin: func(ctx context.Context, _ *atomic.Bool, hold *jobs.UpdateHold) { hold.Hold(ctx, "run") },
			end: func(ctx context.Context, s *tasks.Scheduler, _ *atomic.Bool, hold *jobs.UpdateHold) {
				hold.Release(ctx, "run")
				s.Lifted()
			},
			cause: updatingCause, tidyRan: 0,
		},
	} {
		t.Run(c.name, func(t *testing.T) { synctest.Test(t, c.catchUp) })
	}
}

type behindTheGate struct {
	name string
	// begin and end start and end the reason.
	begin func(ctx context.Context, reconciling *atomic.Bool, hold *jobs.UpdateHold)
	end   func(ctx context.Context, s *tasks.Scheduler, reconciling *atomic.Bool, hold *jobs.UpdateHold)
	cause string
	// tidyRan is the units the task that runs while Reconciling runs
	// behind the reason.
	tidyRan int32
}

func (c behindTheGate) catchUp(t *testing.T) {
	lib := storagetest.Library(t, tasks.Schema())
	var reconciling atomic.Bool
	hold := jobstest.Hold()
	c.begin(t.Context(), &reconciling, hold)
	var ran, keptRunning atomic.Int32
	paused := tidy(released())
	paused.ID, paused.Name, paused.WhileReconciling = "backlog", "Backlog search", tasks.Pauses
	paused.Run = func(context.Context, tasks.Unit, *tasks.Progress) error { ran.Add(1); return nil }
	running := tidy(released())
	running.Run = func(context.Context, tasks.Unit, *tasks.Progress) error { keptRunning.Add(1); return nil }
	s := openGated(t, lib, &reconciling, hold, paused, running)
	clock(t, s)
	for _, id := range []tasks.TaskID{"backlog", "tidy"} {
		if _, err := s.RunNow(t.Context(), id, admin); err != nil {
			t.Fatal(err)
		}
	}
	synctest.Wait()
	if ran.Load() != 0 || keptRunning.Load() != c.tidyRan {
		t.Fatalf("behind the gate the paused task ran %d units and the other %d, want 0 and %d", ran.Load(), keptRunning.Load(), c.tidyRan)
	}
	want := []string{"backlog|a|skipped|" + c.cause + "|1"}
	if got := rows(t, lib, "SELECT task_id, unit_key, last_outcome, last_cause, last_owned FROM tasks_unit WHERE task_id = 'backlog' AND unit_key = 'a'"); !equal(got, want) {
		t.Fatalf("the paused unit = %q, want %q", got, want)
	}
	c.end(t.Context(), s, &reconciling, hold)
	synctest.Wait()
	if ran.Load() != 3 || keptRunning.Load() != 3 {
		t.Fatalf("once the gate opened the tasks ran %d and %d units, want 3 and 3", ran.Load(), keptRunning.Load())
	}
	if got := rows(t, lib, "SELECT kind, result FROM tasks_run WHERE task_id = 'backlog' ORDER BY id"); !equal(got, []string{"run-now|skipped", "schedule|succeeded"}) {
		t.Fatalf("the paused task's runs = %q, want a skipped Run now and a scheduled run that succeeded", got)
	}
}

func TestATaskThatDeclaresNoWhileReconcilingIsRefused(t *testing.T) {
	lib := storagetest.Library(t, tasks.Schema())
	bare := tidy(nil)
	bare.WhileReconciling = 0
	defer func() {
		if recover() == nil {
			t.Fatal("Open took a task that declares no WhileReconciling")
		}
	}()
	open(t, lib, bare)
}
