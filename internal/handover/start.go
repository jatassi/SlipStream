package handover

import "github.com/jatassi/slipstream/internal/lifecycle"

// Half is which half a start builds.
type Half uint8

const (
	// HalfByClaim is today's switch on the claim.
	HalfByClaim Half = iota
	// HalfPaused is startPaused with the record's peer.
	HalfPaused
	// HalfController is startController on this disk's library, whatever
	// pairing says.
	HalfController
	HalfWorker
)

// Resume is the file work node's resume does for a Restarted row, before
// library.db opens.
type Resume uint8

const (
	ResumeNone Resume = iota
	// ResumeStepDown is pairing.WriteStepDown, Dir.Wipe, the snapshot, the
	// artwork folder, then Finish.
	ResumeStepDown
	// ResumeLeftovers is Dir.Leftovers, then Finish.
	ResumeLeftovers
	// ResumeSwap is Dir.Swap and Dir.AsidePairing. The Write advances
	// later.
	ResumeSwap
	// ResumeDropAside is Dir.DropAsidePairing, then Finish.
	ResumeDropAside
	// ResumeSwapBack is Dir.Wipe, Dir.RestorePairing, Dir.Leftovers,
	// Dir.Aside, then Finish.
	ResumeSwapBack
)

// Run is which runner a start starts.
type Run uint8

const (
	RunNone Run = iota
	// RunSender is paused home's Sender.Run.
	RunSender
	// RunReceiver is paused nas: the Write once, then Receiver.Run.
	RunReceiver
	// RunStaged is a Worker at staged: Receiver.Run.
	RunStaged
	// RunRelease is a Controller at aborted or abandoned: the push once,
	// then the abort Write and Finish.
	RunRelease
)

type Start struct {
	// Send is the stage after Restarted, "" when finished or a Receiver.
	Send lifecycle.SendStage
	// Receive is the stage after Restarted, "" when finished or a Sender.
	Receive lifecycle.ReceiveStage
	Resume  Resume
	Half    Half
	Run     Run
}

// StartOf applies the Restarted row to op and answers the start. worker is
// pairing.IsWorker(dataDir): false when pairing.json is missing or
// removed, which turns a staged Receiver into ResumeLeftovers.
func StartOf(_ *lifecycle.Handover, _ bool) Start { return Start{} }

// Step names one crash point: the record's side and stage, and the step
// about to run.
type Step struct {
	// Side is "sender" or "receiver".
	Side  string
	Stage string
	// Do is the step: "advance", "swap", "aside-pairing", "write",
	// "wipe", "pairing", "artwork", "finish", "commit-send" and the rest.
	Do string
}

// CrashPoints is every Step the resume and the runners pass to
// Config.Before, in table order, derived from lifecycle.SendRows and
// ReceiveRows.
func CrashPoints() []Step { return nil }
