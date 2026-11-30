package updates

import (
	"testing"

	"github.com/jatassi/slipstream/internal/lifecycle"
)

func TestNextSupervision(t *testing.T) {
	code, ok := 8, 0
	exited, stopped := &code, &ok
	update := func(stage lifecycle.UpdateStage, attempts int) *lifecycle.Update {
		return &lifecycle.Update{From: "2.5.0", To: "2.5.1", Cause: lifecycle.CauseWindow, Stage: stage, Attempts: attempts}
	}
	restore := &lifecycle.Restore{Stage: lifecycle.Staged, Cause: lifecycle.AutomaticRollback, RolledBack: &lifecycle.RolledBack{Reason: lifecycle.TrialFailed}}
	type both struct{ desktop, foreground Action }
	for _, tc := range []struct {
		name    string
		exited  *int
		record  lifecycle.Op
		overdue bool
		want    both
	}{
		{"running at swapped", nil, update(lifecycle.UpdateSwapped, 0), false, both{WaitForChild, WaitForChild}},
		{"running at trial", nil, update(lifecycle.Trial, 1), false, both{WaitForChild, WaitForChild}},
		{"running at swapped past the deadline", nil, update(lifecycle.UpdateSwapped, 0), true, both{KillThenDecide, KillThenDecide}},
		{"running at trial past the deadline", nil, update(lifecycle.Trial, 1), true, both{KillThenDecide, KillThenDecide}},
		{"running at quiescing", nil, update(lifecycle.Quiescing, 0), true, both{WaitForChild, WaitForChild}},
		{"running with the record gone", nil, nil, false, both{ExitZero, WaitForChild}},
		{"running with a restore", nil, restore, true, both{ExitZero, WaitForChild}},
		{"exited at swapped", exited, update(lifecycle.UpdateSwapped, 0), false, both{PutBackAndStartFrom, PutBackAndStartFrom}},
		{"exited at trial within the limit", exited, update(lifecycle.Trial, 1), false, both{StartAgain, StartAgain}},
		{"exited at trial at the limit", exited, update(lifecycle.Trial, 2), false, both{StartAgain, StartAgain}},
		{"stopped at trial", stopped, update(lifecycle.Trial, 1), false, both{ExitWithChild, ExitWithChild}},
		{"exited with a restore", exited, restore, false, both{ExitZero, ExitWithChild}},
		{"exited with the record gone", exited, nil, false, both{ExitWithChild, ExitWithChild}},
		{"exited at quiescing", exited, update(lifecycle.Quiescing, 0), false, both{ExitWithChild, ExitWithChild}},
		{"exited at swapping", exited, update(lifecycle.Swapping, 0), false, both{ExitWithChild, ExitWithChild}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			o := Observation{Exited: tc.exited, Record: tc.record, Present: tc.record != nil, Limit: 2, Overdue: tc.overdue}
			got := both{NextSupervision(o, false), NextSupervision(o, true)}
			if got != tc.want {
				t.Errorf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}
