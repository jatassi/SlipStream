package tasks

import (
	"context"
	"time"

	"github.com/jatassi/slipstream/internal/live"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/setting"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/tasks/internal/db"
)

type (
	TaskID  = db.TaskID
	RunID   = db.RunID
	UnitKey = db.UnitKey
	Overdue = db.Overdue
	Trigger = db.Trigger
	Outcome = db.Outcome
	Result  = db.Result
)

const (
	// FollowGlobal declares that a task does what tasks.overdue says.
	FollowGlobal Overdue = ""
	// CatchUp runs an overdue task once now, however many slots it missed.
	CatchUp Overdue = "catch-up"
	// Wait records the missed slots as passed and waits for the next one.
	Wait Overdue = "wait"
)

const (
	BySchedule Trigger = "schedule"
	ByCatchUp  Trigger = "catch-up"
	ByRunNow   Trigger = "run-now"
	ByReturn   Trigger = "returned"
	// ByEvent is a run another feature started, such as a root's first
	// Ready report.
	ByEvent Trigger = "event"
)

const (
	Succeeded Outcome = "succeeded"
	Failed    Outcome = "failed"
	Skipped   Outcome = "skipped"
	Canceled  Outcome = "canceled"
)

const (
	RunSucceeded Result = "succeeded"
	RunPartial   Result = "partial"
	RunFailed    Result = "failed"
	RunSkipped   Result = "skipped"
	RunCanceled  Result = "canceled"
)

// Task is one Scheduled task as its owner declares it beside the code that
// does the work. A task is shown while Units lists one or more, or while
// Shown says so when it declares Shown.
type Task struct {
	ID      TaskID
	Name    string
	About   string
	Group   Group
	Cadence Cadence
	// Overdue is the task's rule when its override is null.
	Overdue Overdue
	// FixedOverdue makes Overdue the task's only rule: no override is
	// shown or honored.
	FixedOverdue bool
	// Noun counts units in a run's summary and its progress: "5 of 6 steps".
	Noun setting.Noun
	// Units lists what a run acts on, in the order the units run.
	Units func(ctx context.Context, r storage.Reader[storage.Library]) ([]Unit, error)
	// Run does one unit's work. The runner classifies its error.
	Run func(ctx context.Context, u Unit, p *Progress) error
	// Follows is the events after which Units may answer differently, so
	// open pages refetch the task.
	Follows []live.Event
	// Health is the warning category; "" is scheduled-tasks.
	Health string
	// Shown decides whether the task is listed, apart from its units. A
	// shown task with no units still opens a run, which succeeds with
	// "0 <Noun.Many>".
	Shown func(ctx context.Context, r storage.Reader[storage.Library]) (bool, error)
	// Off reports whether its owner's setting has each run skip, so the
	// Tasks page says the task is off instead of when it runs next.
	Off func(ctx context.Context, r storage.Reader[storage.Library]) (bool, error)
	// Prepare runs in the run's goroutine once the run is open and before
	// Units lists its units, outside any Read, so it may reach the network
	// and record what it learns in its owner's rows for Units to read. It
	// can't fail the run. A task with Prepare declares Shown, since its
	// units aren't known before it opens.
	Prepare func(ctx context.Context, trigger Trigger)
	// Tuning is settings the task's owner stores, shown on the task's page
	// and changed through PATCH /tasks/{id}.
	Tuning setting.Panel
	// WhileReconciling is what a run does while a restored Controller is
	// Reconciling. Every task declares it.
	WhileReconciling WhileReconciling
}

// WhileReconciling is Runs or Pauses. Its zero value is no declaration,
// which Open refuses.
type WhileReconciling uint8

const (
	_ WhileReconciling = iota
	// Runs runs as at any other time.
	Runs
	// Pauses ends each unit skipped before it starts, and has the task run
	// again once Reconciling ends.
	Pauses
)

// PausedWhileUpdating is the skip each unit ends with while this Node
// updates.
func PausedWhileUpdating(name string) error {
	return SkipOwned("Skipped because SlipStream is updating. " + name + " starts again once the update finishes.")
}

// PausedWhileReconciling is the skip a paused task's unit ends with.
func PausedWhileReconciling(name string) error {
	return SkipOwned("Skipped because SlipStream is Reconciling after a restore. " + name + " starts again once Reconciling finishes.")
}

type Group struct{ roles role.Group }

// ControllerGroup holds tasks no Role does.
var ControllerGroup = Group{}

func GroupOf(g role.Group) Group { return Group{roles: g} }

func (g Group) String() string {
	if g == ControllerGroup {
		return "controller"
	}
	return string(g.roles)
}

// Cadence is Every or InWindow.
type Cadence interface{ cadence() }

// Every runs a task every Interval, plus jitter. AtStart also runs it
// each time the clock starts.
type Every struct {
	Interval setting.Duration
	AtStart  bool
}

// InWindow starts a task in the Maintenance window every Days. Spread
// delays each scheduled start by an offset under Spread, or under the
// window's length when that is shorter, fixed per window opening by its
// date and the Controller's id. Run now and catch-up ignore it. Window
// tasks after it in the catalog wait while it waits for its offset.
type InWindow struct {
	Days   setting.Duration
	Spread time.Duration
}

func (Every) cadence()    {}
func (InWindow) cadence() {}

func (t Task) Setting() setting.Duration {
	switch c := t.Cadence.(type) {
	case Every:
		return c.Interval
	case InWindow:
		return c.Days
	}
	panic("tasks: a task without a cadence")
}

type Unit struct {
	Key   UnitKey
	Label string
	Place Place
}

type Place struct {
	kind placeKind
	node role.NodeID
	role role.Name
}

type placeKind uint8

const (
	onController placeKind = iota
	tiedTo
	portableOn
)

func OnController() Place { return Place{} }

// TiedTo runs a unit on node and never elsewhere; one that couldn't run is
// due when node returns.
func TiedTo(node role.NodeID) Place { return Place{kind: tiedTo, node: node} }

// PortableOn runs a unit of r's work homed on home on the Node the roster
// routes it to at each slot: home while it may, another holder of r once
// home lapses. One that couldn't run waits for the next slot.
func PortableOn(r role.Name, home role.NodeID) Place {
	return Place{kind: portableOn, node: home, role: r}
}

// Node is the Node the unit runs on, false on the Controller.
func (p Place) Node() (role.NodeID, bool) { return p.node, p.kind != onController }

// Progress reports how far one unit is, and how it ended. A zero Progress,
// which a test runs a unit with, reports no step.
type Progress struct {
	step    func(Step)
	note    string
	trigger Trigger
}

// Step is how far a unit is in its current phase. Phase is the task's own
// key, such as "listing". Total is nil while it is unknown.
type Step struct {
	Phase string `json:"phase"`
	Done  int    `json:"done" minimum:"0"`
	Total *int   `json:"total" minimum:"0"`
}

// Trigger is what opened the unit's run.
func (p *Progress) Trigger() Trigger { return p.trigger }

// Step reports the unit's step. Frames are throttled per unit, so a unit
// that steps often never hides another's.
func (p *Progress) Step(st Step) {
	if p.step != nil {
		p.step(st)
	}
}

// Note is the unit's outcome in one sentence, such as "Queued 212 groups for
// search.". Its line shows it when the unit succeeds, and a run of that one
// unit is summarized by it.
func (p *Progress) Note(text string) { p.note = text }

// SkipError ends a unit Skipped with Cause. An Owned skip's cause is raised
// by its feature's own Health category, so it never counts toward the task's
// Scheduled tasks item.
type SkipError struct {
	Cause string
	Owned bool
}

func (e *SkipError) Error() string { return e.Cause }

func Skip(cause string) error { return &SkipError{Cause: cause} }

func SkipOwned(cause string) error { return &SkipError{Cause: cause, Owned: true} }
