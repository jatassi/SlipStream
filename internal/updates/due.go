package updates

import (
	"time"

	"github.com/jatassi/slipstream/internal/install"
	"github.com/jatassi/slipstream/internal/lifecycle"
	"github.com/jatassi/slipstream/internal/tasks"
)

// NodeName is a Node's name, as the lead and the preview say it.
type NodeName string

type DueFacts struct {
	Self        Self
	Install     install.Kind
	Trigger     tasks.Trigger
	Settings    Settings
	Candidate   *Candidate
	Now         time.Time
	Reconciling bool
	// Busy is a lifecycle record existing.
	Busy bool
	// Converting is the Nodes of running Conversions.
	Converting []NodeName
}

type Decision interface{ decision() }

type (
	Start struct{ Cause lifecycle.UpdateCause }
	// Skip is a task outcome with its own tasks.SkipOwned sentence.
	Skip struct{ Why SkipReason }
	Wait struct{ Until time.Time }
	// Hold is the Write that sets held_at.
	Hold struct{ Nodes []NodeName }
)

func (Start) decision() {}
func (Skip) decision()  {}
func (Wait) decision()  {}
func (Hold) decision()  {}

type SkipReason uint8

func Due(DueFacts) Decision { return nil }

// Tasks is update-install, then update-check.
func (u *Updates) Tasks() []tasks.Task { return nil }
