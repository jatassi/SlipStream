package handover

import (
	"time"

	"github.com/jatassi/slipstream/internal/lifecycle"
)

type Outcome string

const (
	OutcomeChanged Outcome = "changed"
	OutcomeFailed  Outcome = "failed"
)

// Stamp is nodes_generation's last change this library recorded.
type Stamp struct {
	ID      string
	Outcome Outcome
}

type Answer uint8

const (
	// AnswerWait is home at pausing to committed with this id.
	AnswerWait Answer = iota + 1
	// AnswerSwapped is nas at swapping or swapped with this id.
	AnswerSwapped
	// AnswerGo is home answering Swapped at committed or stepping-down.
	AnswerGo
	// AnswerControls is home running the library: aborted, abandoned, or
	// no live record of the id.
	AnswerControls
	// AnswerTookOver is nas a Controller stamped (id, changed).
	AnswerTookOver
)

// StatusOf is the answer to Status(id) from this machine's record, its
// library's stamp, and whether it runs a control half.
func StatusOf(_ *lifecycle.Handover, _ string, _ Stamp, _ bool) Answer { return 0 }

type Abandon struct {
	Since   time.Time
	Offered bool
}

// AbandonOffer is offered on home at committed, and on nas at swapping or
// swapped, once now - since >= after. since is the later of the paused
// start and the peer's last answer (home) or last Live session (nas).
func AbandonOffer(_ *lifecycle.Handover, _, _ time.Time, _ time.Duration) Abandon {
	return Abandon{}
}
