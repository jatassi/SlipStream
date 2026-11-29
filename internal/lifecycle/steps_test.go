package lifecycle_test

import (
	"testing"

	"github.com/jatassi/slipstream/internal/lifecycle"
)

// TestUpdateStepFollowsTheTable holds every planned transition of an
// update, and refuses every other pair of stage and event.
func TestUpdateStepFollowsTheTable(t *testing.T) {
	type step struct {
		to  lifecycle.UpdateStage
		end lifecycle.UpdateEnd
	}
	type pair struct {
		from lifecycle.UpdateStage
		on   lifecycle.UpdateEvent
	}
	planned := map[pair]step{
		{"quiescing", "canceled"}:   {"", lifecycle.Finishes},
		{"quiescing", "quiesced"}:   {"swapping", lifecycle.Continues},
		{"quiescing", "rolls-back"}: {"", lifecycle.Restores},
		{"swapping", "moved"}:       {"swapping", lifecycle.Continues},
		{"swapping", "all-moved"}:   {"swapped", lifecycle.Continues},
		{"swapped", "started"}:      {"trial", lifecycle.Continues},
		{"swapped", "rolls-back"}:   {"", lifecycle.Restores},
		{"trial", "started"}:        {"trial", lifecycle.Continues},
		{"trial", "passed"}:         {"", lifecycle.Finishes},
		{"trial", "rolls-back"}:     {"", lifecycle.Restores},
	}
	stages := []lifecycle.UpdateStage{lifecycle.Quiescing, lifecycle.Swapping, lifecycle.UpdateSwapped, lifecycle.Trial, "staged"}
	events := []lifecycle.UpdateEvent{lifecycle.Canceled, lifecycle.Quiesced, lifecycle.Moved, lifecycle.AllMoved, lifecycle.Started, lifecycle.Passed, lifecycle.RollsBack, "resumed"}
	for _, from := range stages {
		for _, on := range events {
			to, end, err := lifecycle.UpdateStep(from, on)
			want, ok := planned[pair{from, on}]
			if ok != (err == nil) || to != want.to || end != want.end {
				t.Errorf("UpdateStep(%s, %s) = %q, %d, %v; want %q, %d, planned %v", from, on, to, end, err, want.to, want.end, ok)
			}
		}
	}
}
