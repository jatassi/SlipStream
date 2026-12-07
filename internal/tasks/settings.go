package tasks

import (
	"context"
	"maps"
	"slices"
	"time"

	"github.com/jatassi/slipstream/internal/setting"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/tasks/internal/db"
)

var (
	MaintenanceWindow = setting.Window{Key: "tasks.window", Label: "Maintenance window", Default: setting.Span{Start: 4 * 60, End: 6 * 60}}
	JitterPercent     = setting.Count{Key: "tasks.jitterPercent", Label: "Jitter", Default: 10, Min: 0, Max: 50, Unit: setting.Noun{One: "%", Many: "%"}}
	JitterCap         = setting.Duration{Key: "tasks.jitterCap", Label: "Longest jitter", Default: 5 * time.Minute, Min: 0, Max: time.Hour, Step: time.Second}
	RunsKept          = setting.Count{Key: "tasks.runsKept", Label: "Runs kept per task", Default: 50, Min: 1, Max: 1000, Unit: setting.Noun{One: "run", Many: "runs"}}
	HeaderDelay       = setting.Duration{Key: "tasks.headerDelay", Label: "Show a scheduled run in the top bar after", Default: 5 * time.Second, Min: 0, Max: 5 * time.Minute, Step: time.Second}
	PartialWarnAfter  = setting.Count{Key: "tasks.partialWarnIntervals", Label: "Warn on Health when a unit hasn't succeeded for", Default: 3, Min: 1, Max: 100, Unit: setting.Noun{One: "interval", Many: "intervals"}}
	OverdueRule       = setting.Choice[Overdue]{Key: "tasks.overdue", Label: "Overdue tasks", Default: CatchUp, Options: overdueOptions}
)

var overdueOptions = []setting.Option[Overdue]{{Value: CatchUp, Label: "Catch up"}, {Value: Wait, Label: "Wait"}}

// Schedule is the schedule settings' overrides, each nil at its default.
type Schedule struct {
	Window                                                            *setting.Span
	JitterPercent, JitterCap, RunsKept, HeaderDelay, PartialWarnAfter *int64
	Overdue                                                           *Overdue
}

// ScheduleChange is the schedule settings to store, each nil to leave.
type ScheduleChange struct {
	Window                                                            *setting.Stored[setting.Span]
	JitterPercent, JitterCap, RunsKept, HeaderDelay, PartialWarnAfter *setting.Stored[int64]
	Overdue                                                           *setting.Stored[Overdue]
}

func scheduleOf(row db.TasksSetting) Schedule {
	s := Schedule{
		JitterPercent: row.JitterPercent, JitterCap: row.JitterCapSeconds, RunsKept: row.RunsKept,
		HeaderDelay: row.HeaderDelaySeconds, PartialWarnAfter: row.PartialWarnIntervals, Overdue: row.Overdue,
	}
	if row.WindowStart != nil && row.WindowEnd != nil {
		s.Window = &setting.Span{Start: int(*row.WindowStart), End: int(*row.WindowEnd)}
	}
	return s
}

func (s *Scheduler) Schedule(ctx context.Context) (Schedule, error) {
	row, err := db.New(s.cfg.Library).GetSettings(ctx)
	return scheduleOf(row), err
}

// SetSchedule stores the change and plans again.
func (s *Scheduler) SetSchedule(ctx context.Context, c ScheduleChange) error {
	err := s.cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[file]) error {
		q := db.New(tx)
		row, err := q.GetSettings(ctx)
		if err != nil {
			return err
		}
		if c.Window != nil {
			row.WindowStart, row.WindowEnd = nil, nil
			if w := c.Window.Override(); w != nil {
				row.WindowStart, row.WindowEnd = new(int64(w.Start)), new(int64(w.End))
			}
		}
		for _, f := range []struct {
			change *setting.Stored[int64]
			column **int64
		}{
			{c.JitterPercent, &row.JitterPercent},
			{c.JitterCap, &row.JitterCapSeconds},
			{c.RunsKept, &row.RunsKept},
			{c.HeaderDelay, &row.HeaderDelaySeconds},
			{c.PartialWarnAfter, &row.PartialWarnIntervals},
		} {
			if f.change != nil {
				*f.column = f.change.Override()
			}
		}
		if c.Overdue != nil {
			row.Overdue = c.Overdue.Override()
		}
		return q.SetSettings(ctx, db.SetSettingsParams{
			WindowStart: row.WindowStart, WindowEnd: row.WindowEnd, JitterPercent: row.JitterPercent,
			JitterCapSeconds: row.JitterCapSeconds, RunsKept: row.RunsKept, HeaderDelaySeconds: row.HeaderDelaySeconds,
			PartialWarnIntervals: row.PartialWarnIntervals, Overdue: row.Overdue,
		})
	})
	if err != nil {
		return err
	}
	s.changed(ctx, everyTask)
	s.Wake()
	return nil
}

// Every is task id's cadence override in seconds, nil at its default,
// whether the task is shown or not: a feature's section that shows the
// task's cadence beside its own settings reads it here.
func (s *Scheduler) Every(ctx context.Context, id TaskID) (*int64, error) {
	if _, ok := s.byID[id]; !ok {
		return nil, ErrUnknownTask
	}
	var every *int64
	err := s.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[file]) error {
		var err error
		every, err = s.EveryIn(ctx, r, id)
		return err
	})
	return every, err
}

// EveryIn is Every read in r, for a reader that is already inside a Read
// or a Write.
func (s *Scheduler) EveryIn(ctx context.Context, r storage.Reader[file], id TaskID) (*int64, error) {
	if _, ok := s.byID[id]; !ok {
		return nil, ErrUnknownTask
	}
	rows, err := db.New(r).ListTasks(ctx)
	if i := slices.IndexFunc(rows, func(row db.TasksTask) bool { return row.ID == id }); i >= 0 {
		return rows[i].EverySeconds, err
	}
	return nil, err
}

// Cadences is how a feature whose settings show its tasks' cadences reads
// and stores them: the Scheduler.
type Cadences interface {
	Every(ctx context.Context, id TaskID) (*int64, error)
	EveryIn(ctx context.Context, r storage.Reader[file], id TaskID) (*int64, error)
	SetCadence(ctx context.Context, id TaskID, v setting.Stored[int64]) error
	Next(ctx context.Context, id TaskID) (time.Time, error)
}

// SetCadence stores the task's cadence override in seconds, which the
// next plan reads.
func (s *Scheduler) SetCadence(ctx context.Context, id TaskID, v setting.Stored[int64]) error {
	err := s.cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[file]) error {
		return s.SetCadenceIn(ctx, tx, id, v)
	})
	if err != nil {
		return err
	}
	s.CadenceSet(ctx, id)
	return nil
}

// SetCadenceIn is SetCadence inside the caller's Write, which calls
// CadenceSet once tx commits.
func (s *Scheduler) SetCadenceIn(ctx context.Context, tx *storage.Tx[file], id TaskID, v setting.Stored[int64]) error {
	if _, ok := s.byID[id]; !ok {
		return ErrUnknownTask
	}
	return db.New(tx).SetTaskEvery(ctx, db.SetTaskEveryParams{ID: id, EverySeconds: v.Override()})
}

// CadenceSet plans again with id's cadence, once the Write that set it
// commits.
func (s *Scheduler) CadenceSet(ctx context.Context, id TaskID) {
	s.changed(ctx, id)
	s.Wake()
}

// SetOverdue stores the task's overdue override. A task that fixes its
// rule has no such setting.
func (s *Scheduler) SetOverdue(ctx context.Context, id TaskID, v setting.Stored[Overdue]) error {
	if s.byID[id].FixedOverdue {
		return &setting.UnknownKeyError{Key: "tasks." + string(id) + ".overdue"}
	}
	return s.setTask(ctx, id, func(ctx context.Context, q *db.Queries) error {
		return q.SetTaskOverdue(ctx, db.SetTaskOverdueParams{ID: id, Overdue: v.Override()})
	})
}

// SetTuning changes the task's Tuning by key, all or none. A task with no
// Tuning refuses every key.
func (s *Scheduler) SetTuning(ctx context.Context, id TaskID, p setting.Patch) error {
	t, ok := s.byID[id]
	switch {
	case !ok:
		return ErrUnknownTask
	case len(p) == 0:
		return nil
	case t.Tuning == nil:
		return &setting.UnknownKeyError{Key: slices.Sorted(maps.Keys(p))[0]}
	}
	if err := t.Tuning.Apply(ctx, p); err != nil {
		return err
	}
	s.changed(ctx, id)
	s.Wake()
	return nil
}

func (s *Scheduler) setTask(ctx context.Context, id TaskID, set func(context.Context, *db.Queries) error) error {
	if _, ok := s.byID[id]; !ok {
		return ErrUnknownTask
	}
	err := s.cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[file]) error {
		return set(ctx, db.New(tx))
	})
	if err != nil {
		return err
	}
	s.changed(ctx, id)
	s.Wake()
	return nil
}

// PruneRuns keeps the newest runs_kept finished runs of each task and
// never deletes an open one.
func PruneRuns(ctx context.Context, lib *storage.DB[file]) error {
	return lib.Write(ctx, func(ctx context.Context, tx *storage.Tx[file]) error {
		q := db.New(tx)
		row, err := q.GetSettings(ctx)
		if err != nil {
			return err
		}
		return q.PruneRuns(ctx, RunsKept.Value(row.RunsKept))
	})
}

// sinceOf is when each unit last succeeded, leaving out a unit whose last
// skip its feature's own Health category raises.
func sinceOf(units []db.TasksUnit) []unitSince {
	since := make([]unitSince, 0, len(units))
	for _, u := range units {
		if u.LastOwned {
			continue
		}
		at := u.LastSuccessAt
		if at.IsZero() {
			at = u.FirstSeenAt
		}
		since = append(since, unitSince{label: u.Label, at: at.Time()})
	}
	return since
}
