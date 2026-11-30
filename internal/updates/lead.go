package updates

import (
	"slices"
	"time"

	"github.com/jatassi/slipstream/internal/install"
	"github.com/jatassi/slipstream/internal/jobs"
	"github.com/jatassi/slipstream/internal/lifecycle"
	"github.com/jatassi/slipstream/internal/semver"
)

// RunRow is the newest updates_runs row.
type RunRow struct {
	From  semver.Version
	To    semver.Version
	Cause lifecycle.UpdateCause
	// Reason is empty for a run that passed.
	Reason lifecycle.RollbackReason
	Ended  time.Time
}

// Shortfall is updates_state's stored shortfall, from a preflight or a
// backup_failed rollback.
type Shortfall struct {
	Version semver.Version
	Bytes   int64
	Folder  string
	At      time.Time
}

// FeedState is the check's streak, rate limit and last success.
type FeedState struct {
	// LastOK is zero before a check has worked.
	LastOK       time.Time
	FailingSince time.Time
	// Failing is timings.updates.check_failures checks in a row failing.
	Failing bool
	Limited bool
}

// RunView is the Controller's own run as its row and the lead read it.
// Jobs is what its Finishing jobs step waits for.
type RunView struct {
	From  semver.Version
	To    semver.Version
	Cause lifecycle.UpdateCause
	Steps []Stepped
	Jobs  []jobs.Job
}

// Step is the furthest step the run reached.
func (r RunView) Step() RunStep {
	if len(r.Steps) == 0 {
		return 0
	}
	return r.Steps[len(r.Steps)-1].Step
}

// Cancellable is a run that hasn't reached its swap.
func (r RunView) Cancellable() bool {
	for _, s := range r.Steps {
		if s.Step >= StepRestart {
			return false
		}
	}
	return true
}

type LeadFacts struct {
	Self     Self
	Install  install.Kind
	Settings Settings
	// Nodes is this Node first; Rows holds each one's row, in order.
	Nodes     []NodeFacts
	Rows      []Row
	Run       *RunView
	Latest    *RunRow
	Candidate *Candidate
	Space     *Shortfall
	// Back is the version Roll back returns to, while it is offered.
	Back        *semver.Version
	Reconciling bool
	Converting  []NodeName
	// Known is every version on the feed whose manifest verified.
	Known []Known
	// NextWindow is when the Install update task next starts, and
	// WindowDays its days between starts.
	NextWindow time.Time
	WindowDays int
	Check      FeedState
	Now        time.Time
}

type LeadState interface{ lead() }

type (
	Development struct{}
	Updating    struct {
		Node string
		To   semver.Version
		// Others is how many other Nodes are on To.
		Others int
	}
	RollingBack    struct{ To semver.Version }
	RolledBackAuto struct{ Failed, Back semver.Version }
	NeedsAdmin     struct {
		Node    string
		Version semver.Version
		Pull    string
	}
	DockerController struct {
		Version semver.Version
		Pull    string
	}
	SpaceShort struct {
		Version semver.Version
		Bytes   int64
		Next    time.Time
	}
	HeldByReconciling struct{ Version semver.Version }
	HeldByConversion  struct {
		Version semver.Version
		Node    NodeName
		Next    time.Time
	}
	HeldByWait struct {
		Version    semver.Version
		InstallsAt time.Time
		Wait       time.Duration
	}
	DueTonight struct {
		Version semver.Version
		At      time.Time
	}
	// Skipped is a candidate the Install update task passes over, after a
	// manual rollback from it.
	Skipped      struct{ Version semver.Version }
	OnlyTellMe   struct{ Version semver.Version }
	UpdatedToday struct {
		To semver.Version
		At time.Time
		// Back is nil while Roll back isn't offered.
		Back *semver.Version
	}
	CheckFailing struct {
		Since   time.Time
		Version semver.Version
		Nodes   int
	}
	AllUpToDate struct {
		Version semver.Version
		Nodes   int
	}
)

func (Development) lead()       {}
func (Updating) lead()          {}
func (RollingBack) lead()       {}
func (RolledBackAuto) lead()    {}
func (NeedsAdmin) lead()        {}
func (DockerController) lead()  {}
func (SpaceShort) lead()        {}
func (HeldByReconciling) lead() {}
func (HeldByConversion) lead()  {}
func (HeldByWait) lead()        {}
func (DueTonight) lead()        {}
func (Skipped) lead()           {}
func (OnlyTellMe) lead()        {}
func (UpdatedToday) lead()      {}
func (CheckFailing) lead()      {}
func (AllUpToDate) lead()       {}

// LeadAction is what the Admin may do now.
type LeadAction uint8

const (
	CheckNow LeadAction = iota
	UpdateNow
	CancelUpdate
	RollBackNow
)

type leadRow func(f LeadFacts) (LeadState, []LeadAction, bool)

// leadRows is the spec's lead table in order, with deviation 8's: a
// development or Docker Controller never reads a window it doesn't have.
var leadRows = []leadRow{
	development, inProgress, rolledBackAuto, needsAdmin, dockerController,
	spaceShort, heldByReconciling, heldByConversion, heldByWait, dueTonight, skipped, onlyTellMe,
	updatedToday, checkFailing,
}

// Lead is the first row of the lead table the facts match, and the
// actions it offers.
func Lead(f LeadFacts) (LeadState, []LeadAction) {
	for _, row := range leadRows {
		if s, actions, ok := row(f); ok {
			return s, actions
		}
	}
	return AllUpToDate{Version: f.Self.Version, Nodes: len(f.Nodes)}, f.withRollBack(CheckNow)
}

func (f LeadFacts) withRollBack(actions ...LeadAction) []LeadAction {
	if f.Back != nil {
		return append([]LeadAction{RollBackNow}, actions...)
	}
	return actions
}

var installs = []LeadAction{UpdateNow, CheckNow}

func development(f LeadFacts) (LeadState, []LeadAction, bool) {
	return Development{}, nil, f.Self.Development()
}

// inProgress is the Controller's own run, then a Worker converging on the
// Controller's version, up after an update or down after a rollback.
func inProgress(f LeadFacts) (LeadState, []LeadAction, bool) {
	if r := f.Run; r != nil {
		var actions []LeadAction
		if r.Cancellable() {
			actions = []LeadAction{CancelUpdate}
		}
		if r.Cause == lifecycle.CauseRollback {
			return RollingBack{To: r.To}, actions, true
		}
		return Updating{Node: f.Nodes[0].Name, To: r.To, Others: f.on(r.To, 0)}, actions, true
	}
	for i, row := range f.Rows {
		if !converging(row) {
			continue
		}
		if f.Latest != nil && f.Latest.Cause == lifecycle.CauseRollback {
			return RollingBack{To: f.Self.Version}, nil, true
		}
		return Updating{Node: f.Nodes[i].Name, To: f.Self.Version, Others: f.on(f.Self.Version, i)}, nil, true
	}
	return nil, nil, false
}

func converging(r Row) bool {
	switch r.(type) {
	case Downloading, FinishingJobs, Restarting, StartupCheck:
		return true
	}
	return false
}

func (f LeadFacts) on(v semver.Version, but int) int {
	n := 0
	for i, node := range f.Nodes {
		if i == but || node.Build == nil {
			continue
		}
		if built, ok := semver.Release(node.Build.Version); ok && built.Compare(v) == 0 {
			n++
		}
	}
	return n
}

// rolledBackAuto is deviation 7: the latest run's start-up check failed
// and its version is still the newest above this one.
func rolledBackAuto(f LeadFacts) (LeadState, []LeadAction, bool) {
	l, c := f.Latest, f.Candidate
	if l == nil || l.Reason != lifecycle.TrialFailed || c == nil || c.Version.Compare(l.To) != 0 {
		return nil, nil, false
	}
	return RolledBackAuto{Failed: l.To, Back: l.From}, installs, true
}

func needsAdmin(f LeadFacts) (LeadState, []LeadAction, bool) {
	for i, row := range f.Rows {
		if m, ok := row.(Manual); ok {
			return NeedsAdmin{Node: f.Nodes[i].Name, Version: f.Nodes[i].Want, Pull: m.Pull}, f.withRollBack(CheckNow), true
		}
	}
	return nil, nil, false
}

func dockerController(f LeadFacts) (LeadState, []LeadAction, bool) {
	if f.Install != install.Docker || f.Candidate == nil {
		return nil, nil, false
	}
	return DockerController{Version: f.Candidate.Version, Pull: pullOf(f.Candidate.Version)}, []LeadAction{CheckNow}, true
}

func spaceShort(f LeadFacts) (LeadState, []LeadAction, bool) {
	s, c := f.Space, f.Candidate
	if s == nil || c == nil || c.Version.Compare(s.Version) != 0 {
		return nil, nil, false
	}
	return SpaceShort{Version: s.Version, Bytes: s.Bytes, Next: f.next()}, installs, true
}

// automatic is a candidate the Install update task installs on its own.
func (f LeadFacts) automatic() bool {
	return f.Candidate != nil && !f.Candidate.Skipped && f.Settings.Install == InstallAutomatic
}

// next is the window's next start, now while the task runs.
func (f LeadFacts) next() time.Time {
	if f.NextWindow.IsZero() {
		return f.Now
	}
	return f.NextWindow
}

func heldByReconciling(f LeadFacts) (LeadState, []LeadAction, bool) {
	if !f.automatic() || !f.Reconciling {
		return nil, nil, false
	}
	return HeldByReconciling{Version: f.Candidate.Version}, installs, true
}

// heldByConversion is a Conversion running before the version has held
// its one window.
func heldByConversion(f LeadFacts) (LeadState, []LeadAction, bool) {
	if !f.automatic() || len(f.Converting) == 0 || f.Candidate.HeldAt != nil {
		return nil, nil, false
	}
	return HeldByConversion{Version: f.Candidate.Version, Node: f.Converting[0], Next: f.next()}, installs, true
}

// heldByWait is a wait that hasn't ended: the version installs in the
// first window at or after its end.
func heldByWait(f LeadFacts) (LeadState, []LeadAction, bool) {
	if !f.automatic() {
		return nil, nil, false
	}
	ready, at := f.Candidate.Published.Add(f.Settings.Wait), f.next()
	if !f.Now.Before(ready) {
		return nil, nil, false
	}
	for days := 1; at.Before(ready); days++ {
		at = f.next().AddDate(0, 0, days*f.WindowDays)
	}
	return HeldByWait{Version: f.Candidate.Version, InstallsAt: at, Wait: f.Settings.Wait}, installs, true
}

func dueTonight(f LeadFacts) (LeadState, []LeadAction, bool) {
	if !f.automatic() {
		return nil, nil, false
	}
	return DueTonight{Version: f.Candidate.Version, At: f.next()}, installs, true
}

func skipped(f LeadFacts) (LeadState, []LeadAction, bool) {
	if f.Candidate == nil || !f.Candidate.Skipped || f.Settings.Install != InstallAutomatic {
		return nil, nil, false
	}
	return Skipped{Version: f.Candidate.Version}, installs, true
}

func onlyTellMe(f LeadFacts) (LeadState, []LeadAction, bool) {
	if f.Candidate == nil {
		return nil, nil, false
	}
	return OnlyTellMe{Version: f.Candidate.Version}, installs, true
}

// installedToday is a run to this version that passed in the last day.
func (f LeadFacts) installedToday() bool {
	l := f.Latest
	return l != nil && l.Reason == "" && l.To.Compare(f.Self.Version) == 0 && f.Now.Sub(l.Ended) < 24*time.Hour
}

func updatedToday(f LeadFacts) (LeadState, []LeadAction, bool) {
	if !f.installedToday() {
		return nil, nil, false
	}
	return UpdatedToday{To: f.Latest.To, At: f.Latest.Ended, Back: f.Back}, f.withRollBack(CheckNow), true
}

// WhatsNew is every version after this one up to the candidate, or, the
// day of an install, the versions it installed; newest first.
func (f LeadFacts) WhatsNew() []Known {
	if f.Candidate != nil {
		return f.Candidate.Notes
	}
	if !f.installedToday() {
		return nil
	}
	var out []Known
	for _, k := range f.Known {
		if f.Latest.From.Less(k.Version) && !f.Latest.To.Less(k.Version) {
			out = append(out, k)
		}
	}
	slices.SortFunc(out, func(a, b Known) int { return b.Version.Compare(a.Version) })
	return out
}

func checkFailing(f LeadFacts) (LeadState, []LeadAction, bool) {
	if !f.Check.Failing {
		return nil, nil, false
	}
	since := f.Check.LastOK
	if since.IsZero() {
		since = f.Check.FailingSince
	}
	return CheckFailing{Since: since, Version: f.Self.Version, Nodes: len(f.Nodes)}, []LeadAction{CheckNow}, true
}
