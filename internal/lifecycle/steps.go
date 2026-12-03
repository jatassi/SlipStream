package lifecycle

import (
	"errors"
	"fmt"
	"slices"
)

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

type SendEvent string

// The Go names avoid the restore's Staged, Swapping and Swapped.
const (
	SendRestarted   SendEvent = "restarted"
	SendSnapshotted SendEvent = "snapshotted"
	// SendStaged is nas answering Staged.
	SendStaged SendEvent = "staged"
	// SendSwapped is nas calling Swapped, or Status answering Swapped.
	SendSwapped SendEvent = "swapped"
	// SendTookOver is Status answering TookOver, or Following naming this id.
	SendTookOver SendEvent = "took-over"
	SendFailed   SendEvent = "failed"
	SendCanceled SendEvent = "canceled"
	SendAbandon  SendEvent = "abandon"
	// SendAnnounced is History recorded and its stamp written.
	SendAnnounced SendEvent = "announced"
)

type ReceiveEvent string

const (
	ReceiveRestarted     ReceiveEvent = "restarted"
	ReceiveStreamChecked ReceiveEvent = "stream-checked"
	ReceiveStreamFailed  ReceiveEvent = "stream-failed"
	ReceiveCommitted     ReceiveEvent = "committed"
	// ReceiveWritten is the Handover Write run.
	ReceiveWritten  ReceiveEvent = "written"
	ReceiveGo       ReceiveEvent = "go"
	ReceiveTakeOver ReceiveEvent = "take-over"
	// ReceiveSenderControls is the Discard or Abandoned push, a Controls
	// answer, or a Removed refusal from home.
	ReceiveSenderControls ReceiveEvent = "sender-controls"
)

// Then is what the caller does once the step is written.
type Then uint8

const (
	// Stay keeps running in this process.
	Stay Then = iota
	// Restart is n.Restart after the write.
	Restart
	// Finish deletes the record after the row's file work.
	Finish
)

// SendRow is one row of the Sender table. A Restarted row's To is the
// stage after the start's resume, "" when the record finishes.
type SendRow struct {
	From SendStage
	On   SendEvent
	To   SendStage
	Then Then
}

// ReceiveRow is one row of the Receiver table, as SendRow is.
type ReceiveRow struct {
	From ReceiveStage
	On   ReceiveEvent
	To   ReceiveStage
	Then Then
}

var sendSteps = []SendRow{
	{SendPausing, SendRestarted, SendFreezing, Stay},
	{SendPausing, SendCanceled, SendAborted, Restart},
	{SendFreezing, SendSnapshotted, SendShipping, Stay},
	{SendFreezing, SendFailed, SendAborted, Restart},
	{SendFreezing, SendCanceled, SendAborted, Restart},
	{SendFreezing, SendRestarted, SendAborted, Stay},
	{SendShipping, SendStaged, SendCommitted, Stay},
	{SendShipping, SendFailed, SendAborted, Restart},
	{SendShipping, SendCanceled, SendAborted, Restart},
	{SendShipping, SendRestarted, SendAborted, Stay},
	{SendCommitted, SendRestarted, SendCommitted, Stay},
	{SendCommitted, SendSwapped, SendSteppingDown, Restart},
	{SendCommitted, SendTookOver, SendSteppingDown, Restart},
	{SendCommitted, SendAbandon, SendAbandoned, Restart},
	{SendSteppingDown, SendRestarted, "", Finish},
	{SendAborted, SendRestarted, SendAborted, Stay},
	{SendAborted, SendAnnounced, "", Finish},
	{SendAbandoned, SendRestarted, SendAbandoned, Stay},
	{SendAbandoned, SendAnnounced, "", Finish},
}

var receiveSteps = []ReceiveRow{
	{ReceiveReceiving, ReceiveStreamChecked, ReceiveStaged, Stay},
	{ReceiveReceiving, ReceiveStreamFailed, "", Finish},
	{ReceiveReceiving, ReceiveSenderControls, "", Finish},
	{ReceiveReceiving, ReceiveRestarted, "", Finish},
	{ReceiveStaged, ReceiveCommitted, ReceiveSwapping, Restart},
	{ReceiveStaged, ReceiveSenderControls, "", Finish},
	{ReceiveStaged, ReceiveRestarted, ReceiveStaged, Stay},
	{ReceiveSwapping, ReceiveRestarted, ReceiveSwapping, Stay},
	{ReceiveSwapping, ReceiveWritten, ReceiveSwapped, Stay},
	{ReceiveSwapping, ReceiveTakeOver, ReceiveGoing, Restart},
	{ReceiveSwapping, ReceiveSenderControls, ReceiveSwappingBack, Restart},
	{ReceiveSwapped, ReceiveRestarted, ReceiveSwapped, Stay},
	{ReceiveSwapped, ReceiveTakeOver, ReceiveGoing, Restart},
	{ReceiveSwapped, ReceiveSenderControls, ReceiveSwappingBack, Restart},
	{ReceiveSwapped, ReceiveGo, ReceiveGoing, Restart},
	{ReceiveGoing, ReceiveRestarted, "", Finish},
	{ReceiveSwappingBack, ReceiveRestarted, "", Finish},
}

// ErrNoStep is a stage and event pair a handover table lacks, such as
// Cancel after committed.
var ErrNoStep = errors.New("lifecycle: no such step")

// SendStep answers the stage a Sender at from moves to on, and what the
// caller does once it is written.
func SendStep(from SendStage, on SendEvent) (SendStage, Then, error) {
	for _, s := range sendSteps {
		if s.From == from && s.On == on {
			return s.To, s.Then, nil
		}
	}
	return "", 0, fmt.Errorf("the sending side of a Controller change at %s on %s: %w", from, on, ErrNoStep)
}

// ReceiveStep answers the stage a Receiver at from moves to on, and what
// the caller does once it is written.
func ReceiveStep(from ReceiveStage, on ReceiveEvent) (ReceiveStage, Then, error) {
	for _, s := range receiveSteps {
		if s.From == from && s.On == on {
			return s.To, s.Then, nil
		}
	}
	return "", 0, fmt.Errorf("the receiving side of a Controller change at %s on %s: %w", from, on, ErrNoStep)
}

// SendRows is the Sender table, for handover.CrashPoints and the model check.
func SendRows() []SendRow { return slices.Clone(sendSteps) }

// ReceiveRows is the Receiver table, for handover.CrashPoints and the model check.
func ReceiveRows() []ReceiveRow { return slices.Clone(receiveSteps) }
