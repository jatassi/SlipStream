package updates

import (
	"context"
	"runtime"
	"time"

	"github.com/jatassi/slipstream/internal/install"
	"github.com/jatassi/slipstream/internal/jobs"
	"github.com/jatassi/slipstream/internal/nodes"
	"github.com/jatassi/slipstream/internal/semver"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/updates/internal/db"
)

// NodeFailure is a Worker's reported failure, from updates_node_failures.
type NodeFailure struct {
	Version semver.Version
	Failure Failure
	At      time.Time
}

func nodeFailureOf(row db.UpdatesNodeFailure) NodeFailure {
	v, _ := semver.Parse(row.Version)
	return NodeFailure{Version: v, Failure: failureOf(row.Failure), At: row.At.Time()}
}

type NodeFacts struct {
	ID   nodes.ID
	Name string
	// Self is the Controller.
	Self    bool
	Live    bool
	Matched bool
	// Build is nil before the Node's first Hello.
	Build   *Build
	Fetch   *fetch
	Failure *NodeFailure
	// Placed is the Controller's own placements on the Node, for Finishing
	// jobs.
	Placed []jobs.Job
	InStep bool
	Run    *RunView
	Want   semver.Version
	// Candidate is the version Update now installs, nil while there is
	// none.
	Candidate *semver.Version
}

type Row interface{ row() }

type (
	UpToDate struct{}
	// Available is a Node on the Controller's version while a newer one
	// is out.
	Available   struct{ Version semver.Version }
	Downloading struct {
		Version semver.Version
		Percent int
		// ForNode is the Controller fetching this Node's set.
		ForNode bool
	}
	FinishingJobs struct{ Jobs []jobs.Job }
	Restarting    struct{}
	StartupCheck  struct{}
	// Failed offers Retry.
	Failed struct {
		Failure Failure
		Version semver.Version
	}
	// Manual is a Docker Node's pull command.
	Manual         struct{ Pull string }
	Offline        struct{}
	DevelopmentRow struct{}
)

func (UpToDate) row()       {}
func (Available) row()      {}
func (Downloading) row()    {}
func (FinishingJobs) row()  {}
func (Restarting) row()     {}
func (StartupCheck) row()   {}
func (Failed) row()         {}
func (Manual) row()         {}
func (Offline) row()        {}
func (DevelopmentRow) row() {}

// RowOf is a Node's row on the Updates section and its Node page, top
// case first. A Worker downloads, finishes its jobs once its download is
// done, restarts while its link is down after that, and runs its start-up
// check from a matched Hello until it is in step.
func RowOf(f NodeFacts) Row {
	if f.Self {
		return controllerRow(f)
	}
	fetched := f.Fetch != nil && f.Fetch.Version.Compare(f.Want) == 0
	switch {
	case !f.Live && fetched && !f.Fetch.Done.IsZero():
		return Restarting{}
	case !f.Live:
		return Offline{}
	case f.Build == nil:
		return UpToDate{}
	}
	if _, ok := f.Build.release(); !ok {
		return DevelopmentRow{}
	}
	switch {
	case f.InStep:
		return current(f)
	case f.Matched:
		return StartupCheck{}
	case f.Build.Platform.Kind == install.Docker:
		return Manual{Pull: pullOf(f.Want)}
	case f.Failure != nil && f.Failure.Version.Compare(f.Want) == 0:
		return Failed{Failure: f.Failure.Failure, Version: f.Want}
	case fetched && !f.Fetch.Done.IsZero():
		return FinishingJobs{Jobs: f.Placed}
	case fetched:
		return Downloading{Version: f.Want, Percent: percentOf(*f.Fetch), ForNode: f.Fetch.ForNode}
	}
	return Downloading{Version: f.Want}
}

// controllerRow is the Controller's own run by its furthest step.
func controllerRow(f NodeFacts) Row {
	if _, ok := f.Build.release(); !ok {
		return DevelopmentRow{}
	}
	if f.Run == nil {
		return current(f)
	}
	switch f.Run.Step() {
	case StepPreflight, StepDownload:
		return Downloading{Version: f.Run.To}
	case StepFinishingJobs:
		return FinishingJobs{Jobs: f.Run.Jobs}
	case StepRestart:
		return Restarting{}
	case StepStartupCheck:
		return StartupCheck{}
	case StepPassed:
	}
	return UpToDate{}
}

func current(f NodeFacts) Row {
	if f.Candidate != nil {
		return Available{Version: *f.Candidate}
	}
	return UpToDate{}
}

// percentOf stays below 100 until the download is done.
func percentOf(f fetch) int {
	if f.Total <= 0 {
		return 0
	}
	return int(min(f.Sent*100/f.Total, 99))
}

// Nodes is the facts for the Controller's row and the row of each Node
// that has reported its build, read once in r: its build and failure,
// the Controller's fetch for it, how its link stands and the jobs the
// Controller placed on it.
func (u *Updates) Nodes(ctx context.Context, r storage.Reader[storage.Library]) ([]NodeFacts, error) {
	q := db.New(r)
	builds, err := q.NodeBuilds(ctx)
	if err != nil {
		return nil, err
	}
	failed, err := q.NodeFailures(ctx)
	if err != nil {
		return nil, err
	}
	failures := map[nodes.ID]NodeFailure{}
	for _, row := range failed {
		failures[row.NodeID] = nodeFailureOf(row)
	}
	placed := map[string][]jobs.Job{}
	for _, o := range u.cfg.Jobs {
		js, err := o.Running(ctx, r)
		if err != nil {
			return nil, err
		}
		for _, j := range js {
			placed[j.Node] = append(placed[j.Node], j)
		}
	}
	self := u.selfBuild()
	byNode := map[nodes.ID]*Build{u.cfg.Roster.Self(): &self}
	order := []nodes.ID{u.cfg.Roster.Self()}
	for _, row := range builds {
		if _, ok := byNode[row.NodeID]; !ok {
			b := buildOf(row)
			byNode[row.NodeID] = &b
			order = append(order, row.NodeID)
		}
	}
	board := u.cfg.Roster.Board()
	var out []NodeFacts
	for _, id := range order {
		v, ok := board.Node(id)
		if !ok || v.Removed {
			continue
		}
		f := NodeFacts{
			ID: v.ID, Name: v.Name, Self: v.Controller, Want: u.cfg.Self.Version, Build: byNode[id],
			Live: v.Standing == nodes.InStep || v.Standing == nodes.MismatchedNode, Matched: v.Standing == nodes.InStep, InStep: v.Standing == nodes.InStep,
			Fetch: u.serving.fetchOf(id), Placed: placed[v.Name],
		}
		if failure, ok := failures[id]; ok {
			f.Failure = &failure
		}
		out = append(out, f)
	}
	return out, nil
}

func (u *Updates) selfBuild() Build {
	b := Build{Platform: Platform{OS: runtime.GOOS, Arch: runtime.GOARCH, Kind: u.cfg.Install}}
	if u.cfg.Self.Development() {
		b.Platform.Kind = install.Dev
		return b
	}
	b.Version = u.cfg.Self.Version.Tag()
	return b
}
