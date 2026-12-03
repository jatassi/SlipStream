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
// removed, which turns a staged Receiver into ResumeLeftovers and leaves a
// finished Receiver's half to the claim.
func StartOf(op *lifecycle.Handover, worker bool) Start {
	if op.Send != nil {
		to, _, err := lifecycle.SendStep(op.Send.Stage, lifecycle.SendRestarted)
		if err != nil {
			panic(err)
		}
		st := sendStarts[op.Send.Stage]
		st.Send = to
		return st
	}
	from := op.Receive.Stage
	to, _, err := lifecycle.ReceiveStep(from, lifecycle.ReceiveRestarted)
	if err != nil {
		panic(err)
	}
	st := receiveStarts[from]
	switch {
	case from == lifecycle.ReceiveStaged && !worker:
		return Start{Resume: ResumeLeftovers, Half: HalfByClaim}
	case from == lifecycle.ReceiveReceiving && !worker:
		st.Half = HalfByClaim
	}
	st.Receive = to
	return st
}

// sendStarts and receiveStarts are each Restarted row's Then: the file
// work, the half and the runner. The stage after comes from lifecycle's
// rows.
var sendStarts = map[lifecycle.SendStage]Start{
	lifecycle.SendPausing:      {Half: HalfPaused, Run: RunSender},
	lifecycle.SendFreezing:     {Half: HalfController, Run: RunRelease},
	lifecycle.SendShipping:     {Half: HalfController, Run: RunRelease},
	lifecycle.SendCommitted:    {Half: HalfPaused, Run: RunSender},
	lifecycle.SendSteppingDown: {Resume: ResumeStepDown, Half: HalfWorker},
	lifecycle.SendAborted:      {Half: HalfController, Run: RunRelease},
	lifecycle.SendAbandoned:    {Half: HalfController, Run: RunRelease},
}

var receiveStarts = map[lifecycle.ReceiveStage]Start{
	lifecycle.ReceiveReceiving:    {Resume: ResumeLeftovers, Half: HalfWorker},
	lifecycle.ReceiveStaged:       {Half: HalfWorker, Run: RunStaged},
	lifecycle.ReceiveSwapping:     {Resume: ResumeSwap, Half: HalfPaused, Run: RunReceiver},
	lifecycle.ReceiveSwapped:      {Half: HalfPaused, Run: RunReceiver},
	lifecycle.ReceiveGoing:        {Resume: ResumeDropAside, Half: HalfController},
	lifecycle.ReceiveSwappingBack: {Resume: ResumeSwapBack, Half: HalfWorker},
}

// Step names one crash point: the record's side and stage, and the step
// about to run.
type Step struct {
	// Side is "sender" or "receiver".
	Side  string
	Stage string
	// Do is the step: a resume's file step ("pairing", "wipe",
	// "snapshot", "artwork", "leftovers", "swap", "aside-pairing",
	// "drop-aside", "restore-pairing", "aside", "finish"), "restarted"
	// for a start with no file work, an effect ("commit-send", "write"),
	// or the event a runner is about to advance on.
	Do string
}

// resumeSteps is each Resume's file steps in order, each read from what
// exists. A row that finishes ends in "finish".
var resumeSteps = map[Resume][]string{
	ResumeStepDown:  {"pairing", "wipe", "snapshot", "artwork", "finish"},
	ResumeLeftovers: {"leftovers", "finish"},
	ResumeSwap:      {"swap", "aside-pairing"},
	ResumeDropAside: {"drop-aside", "finish"},
	ResumeSwapBack:  {"wipe", "restore-pairing", "leftovers", "aside", "finish"},
}

// effects is the step a runner takes at a stage that isn't a record write:
// home resending Commit at committed, and nas running the Handover Write
// at swapping.
var effects = map[[2]string]string{
	{"sender", string(lifecycle.SendCommitted)}:     "commit-send",
	{"receiver", string(lifecycle.ReceiveSwapping)}: "write",
}

// CrashPoints is every Step the resume and the runners pass to
// Config.Before, in table order, derived from lifecycle.SendRows and
// ReceiveRows: each Restarted row's file steps, or "restarted" when it has
// none, then the stage's effect, and each other row's event.
func CrashPoints() []Step {
	var out []Step
	add := func(side, stage, on string, restarted bool, resume Resume) {
		if !restarted {
			out = append(out, Step{side, stage, on})
			return
		}
		steps := resumeSteps[resume]
		if len(steps) == 0 {
			steps = []string{on}
		}
		for _, do := range steps {
			out = append(out, Step{side, stage, do})
		}
		if do, ok := effects[[2]string{side, stage}]; ok {
			out = append(out, Step{side, stage, do})
		}
	}
	for _, r := range lifecycle.SendRows() {
		add("sender", string(r.From), string(r.On), r.On == lifecycle.SendRestarted, sendStarts[r.From].Resume)
	}
	for _, r := range lifecycle.ReceiveRows() {
		add("receiver", string(r.From), string(r.On), r.On == lifecycle.ReceiveRestarted, receiveStarts[r.From].Resume)
	}
	return out
}
