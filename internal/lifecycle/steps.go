package lifecycle

import "fmt"

// UpdateEvent is what happened to an update, which UpdateStep turns into
// its next stage.
type UpdateEvent string

const (
	// Canceled is Cancel, or a crash found at quiescing.
	Canceled UpdateEvent = "canceled"
	// Quiesced is the Node stopped to swap.
	Quiesced UpdateEvent = "quiesced"
	// Moved is one move Done.
	Moved UpdateEvent = "moved"
	// AllMoved is every move Done.
	AllMoved UpdateEvent = "all-moved"
	// Started is To starting an attempt within the limit.
	Started UpdateEvent = "started"
	Passed  UpdateEvent = "passed"
	// RollsBack is the record becoming a restore that carries RolledBack.
	RollsBack UpdateEvent = "rolls-back"
)

// UpdateEnd is what the caller writes after a step.
type UpdateEnd uint8

const (
	// Continues is an Advance of the update at the stage UpdateStep
	// answers.
	Continues UpdateEnd = iota
	// Finishes is Finish.
	Finishes
	// Restores is an Advance to a restore carrying RolledBack.
	Restores
)

// updateSteps is every planned transition of an update. The crash rows,
// what a start does with a stage it finds, are the updater's.
var updateSteps = []struct {
	From UpdateStage
	On   UpdateEvent
	To   UpdateStage
	End  UpdateEnd
}{
	{Quiescing, Canceled, "", Finishes},
	{Quiescing, Quiesced, Swapping, Continues},
	{Quiescing, RollsBack, "", Restores},
	{Swapping, Moved, Swapping, Continues},
	{Swapping, AllMoved, UpdateSwapped, Continues},
	{UpdateSwapped, Started, Trial, Continues},
	{UpdateSwapped, RollsBack, "", Restores},
	{Trial, Started, Trial, Continues},
	{Trial, Passed, "", Finishes},
	{Trial, RollsBack, "", Restores},
}

// UpdateStep answers the stage an update at from moves to on, and what
// the caller writes. A pair the table lacks is an error, so a stage
// written by hand fails at once.
func UpdateStep(from UpdateStage, on UpdateEvent) (UpdateStage, UpdateEnd, error) {
	for _, s := range updateSteps {
		if s.From == from && s.On == on {
			return s.To, s.End, nil
		}
	}
	return "", 0, fmt.Errorf("an update at %s has no step on %s", from, on)
}
