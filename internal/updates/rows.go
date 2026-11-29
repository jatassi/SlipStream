package updates

import (
	"github.com/jatassi/slipstream/internal/jobs"
	"github.com/jatassi/slipstream/internal/nodes"
	"github.com/jatassi/slipstream/internal/semver"
)

// NodeFailure is a Worker's reported failure.
type NodeFailure struct{}

// RunView is the Controller's own run as its row and the lead read it.
type RunView struct{}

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
}

type Row interface{ row() }

type (
	UpToDate    struct{}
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
func (Downloading) row()    {}
func (FinishingJobs) row()  {}
func (Restarting) row()     {}
func (StartupCheck) row()   {}
func (Failed) row()         {}
func (Manual) row()         {}
func (Offline) row()        {}
func (DevelopmentRow) row() {}

func RowOf(NodeFacts) Row { return nil }
