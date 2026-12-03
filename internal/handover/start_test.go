package handover_test

import (
	"testing"
	"time"

	"github.com/jatassi/slipstream/internal/handover"
	"github.com/jatassi/slipstream/internal/lifecycle"
)

func sendAt(stage lifecycle.SendStage) *lifecycle.Handover {
	return &lifecycle.Handover{ID: "c0ffee", Send: &lifecycle.Send{Stage: stage}}
}

func receiveAt(stage lifecycle.ReceiveStage) *lifecycle.Handover {
	return &lifecycle.Handover{ID: "c0ffee", Receive: &lifecycle.Receive{Stage: stage}}
}

// TestStartOf holds design.md's walk 11: what a start does with each record
// it finds, with pairing.json a Worker's and not. Every Restarted row of
// both tables has a row here and a crash point.
func TestStartOf(t *testing.T) {
	both := []bool{true, false}
	rows := []struct {
		op     *lifecycle.Handover
		worker []bool
		want   handover.Start
	}{
		{sendAt("pausing"), both, handover.Start{Send: "freezing", Half: handover.HalfPaused, Run: handover.RunSender}},
		{sendAt("freezing"), both, handover.Start{Send: "aborted", Half: handover.HalfController, Run: handover.RunRelease}},
		{sendAt("shipping"), both, handover.Start{Send: "aborted", Half: handover.HalfController, Run: handover.RunRelease}},
		{sendAt("committed"), both, handover.Start{Send: "committed", Half: handover.HalfPaused, Run: handover.RunSender}},
		{sendAt("stepping-down"), both, handover.Start{Resume: handover.ResumeStepDown, Half: handover.HalfWorker}},
		{sendAt("aborted"), both, handover.Start{Send: "aborted", Half: handover.HalfController, Run: handover.RunRelease}},
		{sendAt("abandoned"), both, handover.Start{Send: "abandoned", Half: handover.HalfController, Run: handover.RunRelease}},
		{receiveAt("receiving"), []bool{true}, handover.Start{Resume: handover.ResumeLeftovers, Half: handover.HalfWorker}},
		{receiveAt("receiving"), []bool{false}, handover.Start{Resume: handover.ResumeLeftovers, Half: handover.HalfByClaim}},
		{receiveAt("staged"), []bool{true}, handover.Start{Receive: "staged", Half: handover.HalfWorker, Run: handover.RunStaged}},
		{receiveAt("staged"), []bool{false}, handover.Start{Resume: handover.ResumeLeftovers, Half: handover.HalfByClaim}},
		{receiveAt("swapping"), both, handover.Start{Receive: "swapping", Resume: handover.ResumeSwap, Half: handover.HalfPaused, Run: handover.RunReceiver}},
		{receiveAt("swapped"), both, handover.Start{Receive: "swapped", Half: handover.HalfPaused, Run: handover.RunReceiver}},
		{receiveAt("going"), both, handover.Start{Resume: handover.ResumeDropAside, Half: handover.HalfController}},
		{receiveAt("swapping-back"), both, handover.Start{Resume: handover.ResumeSwapBack, Half: handover.HalfWorker}},
	}
	covered := map[handover.Step]bool{}
	for _, r := range rows {
		at := atOf(r.op)
		covered[at] = true
		for _, worker := range r.worker {
			if got := handover.StartOf(r.op, worker); got != r.want {
				t.Errorf("StartOf(%s %s, worker %v) = %+v; want %+v", at.Side, at.Stage, worker, got, r.want)
			}
		}
	}
	restartedRowsHaveCrashPoints(t, covered)
}

func atOf(op *lifecycle.Handover) handover.Step {
	if op.Send != nil {
		return handover.Step{Side: "sender", Stage: string(op.Send.Stage)}
	}
	return handover.Step{Side: "receiver", Stage: string(op.Receive.Stage)}
}

// restartedRowsHaveCrashPoints fails a Restarted row that TestStartOf's
// table or CrashPoints lacks, and a crash point listed twice.
func restartedRowsHaveCrashPoints(t *testing.T, covered map[handover.Step]bool) {
	t.Helper()
	points := map[handover.Step]bool{}
	for _, p := range handover.CrashPoints() {
		if points[p] {
			t.Errorf("CrashPoints lists %+v twice", p)
		}
		points[p] = true
		points[handover.Step{Side: p.Side, Stage: p.Stage}] = true
	}
	restarted := func(side, stage string) {
		at := handover.Step{Side: side, Stage: stage}
		if !covered[at] {
			t.Errorf("the Restarted row at %s %s has no StartOf row here", side, stage)
		}
		if !points[at] {
			t.Errorf("CrashPoints lists no step at the Restarted row %s %s", side, stage)
		}
	}
	for _, r := range lifecycle.SendRows() {
		if r.On == lifecycle.SendRestarted {
			restarted("sender", string(r.From))
		}
	}
	for _, r := range lifecycle.ReceiveRows() {
		if r.On == lifecycle.ReceiveRestarted {
			restarted("receiver", string(r.From))
		}
	}
}

// TestStatusOf holds design.md's "Status answers": only a running
// Controller answers Controls, and each answer for an id moves one way.
func TestStatusOf(t *testing.T) {
	const id = "c0ffee"
	changed := handover.Stamp{ID: id, Outcome: handover.OutcomeChanged}
	failed := handover.Stamp{ID: id, Outcome: handover.OutcomeFailed}
	other := &lifecycle.Handover{ID: "beef", Send: &lifecycle.Send{Stage: "committed"}}
	rows := []struct {
		name     string
		op       *lifecycle.Handover
		stamp    handover.Stamp
		controls bool
		want     handover.Answer
	}{
		{"home pausing, still the Controller", sendAt("pausing"), handover.Stamp{}, true, handover.AnswerWait},
		{"home freezing", sendAt("freezing"), handover.Stamp{}, false, handover.AnswerWait},
		{"home shipping", sendAt("shipping"), handover.Stamp{}, false, handover.AnswerWait},
		{"home committed", sendAt("committed"), handover.Stamp{}, false, handover.AnswerWait},
		{"home aborted", sendAt("aborted"), handover.Stamp{}, true, handover.AnswerControls},
		{"home abandoned", sendAt("abandoned"), failed, true, handover.AnswerControls},
		{"nas swapping", receiveAt("swapping"), handover.Stamp{}, false, handover.AnswerSwapped},
		{"nas swapped", receiveAt("swapped"), handover.Stamp{}, false, handover.AnswerSwapped},
		{"nas a Controller after the change", nil, changed, true, handover.AnswerTookOver},
		{"home a Controller after an abort", nil, failed, true, handover.AnswerControls},
		{"a Controller never paused for the id", nil, handover.Stamp{ID: "beef", Outcome: handover.OutcomeChanged}, true, handover.AnswerControls},
		{"a paused home of another id", other, handover.Stamp{}, false, handover.AnswerWait},
		{"a Worker with no record", nil, changed, false, handover.AnswerWait},
	}
	for _, r := range rows {
		if got := handover.StatusOf(r.op, id, r.stamp, r.controls); got != r.want {
			t.Errorf("%s: StatusOf = %d; want %d", r.name, got, r.want)
		}
	}
}

// TestAbandonOffer holds design.md's walk 12: home offers at committed,
// nas at swapping and swapped, once abandon_after has passed since the
// later of the paused start and the other machine's last word.
func TestAbandonOffer(t *testing.T) {
	since := time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)
	const after = 30 * time.Minute
	rows := []struct {
		op      *lifecycle.Handover
		waited  time.Duration
		offered bool
	}{
		{sendAt("committed"), after, true},
		{sendAt("committed"), after - time.Second, false},
		{sendAt("shipping"), 2 * after, false},
		{sendAt("stepping-down"), 2 * after, false},
		{receiveAt("swapping"), after, true},
		{receiveAt("swapped"), after, true},
		{receiveAt("swapped"), after - time.Second, false},
		{receiveAt("staged"), 2 * after, false},
	}
	for _, r := range rows {
		want := handover.Abandon{Since: since, Offered: r.offered}
		if got := handover.AbandonOffer(r.op, since, since.Add(r.waited), after); got != want {
			t.Errorf("AbandonOffer(%+v %+v, after %s) = %+v; want %+v", r.op.Send, r.op.Receive, r.waited, got, want)
		}
	}
}
