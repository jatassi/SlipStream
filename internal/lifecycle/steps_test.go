package lifecycle_test

import (
	"errors"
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

// TestHandoverSteps holds design.md's Sender and Receiver tables row for
// row, and refuses every other pair of stage and event with ErrNoStep.
func TestHandoverSteps(t *testing.T) {
	type step struct {
		to   string
		then lifecycle.Then
	}
	stay, restart, finish := lifecycle.Stay, lifecycle.Restart, lifecycle.Finish
	send := map[[2]string]step{
		{"pausing", "restarted"}:       {"freezing", stay},
		{"pausing", "canceled"}:        {"aborted", restart},
		{"freezing", "snapshotted"}:    {"shipping", stay},
		{"freezing", "failed"}:         {"aborted", restart},
		{"freezing", "canceled"}:       {"aborted", restart},
		{"freezing", "restarted"}:      {"aborted", stay},
		{"shipping", "staged"}:         {"committed", stay},
		{"shipping", "failed"}:         {"aborted", restart},
		{"shipping", "canceled"}:       {"aborted", restart},
		{"shipping", "restarted"}:      {"aborted", stay},
		{"committed", "restarted"}:     {"committed", stay},
		{"committed", "swapped"}:       {"stepping-down", restart},
		{"committed", "took-over"}:     {"stepping-down", restart},
		{"committed", "abandon"}:       {"abandoned", restart},
		{"stepping-down", "restarted"}: {"", finish},
		{"aborted", "restarted"}:       {"aborted", stay},
		{"aborted", "announced"}:       {"", finish},
		{"abandoned", "restarted"}:     {"abandoned", stay},
		{"abandoned", "announced"}:     {"", finish},
	}
	receive := map[[2]string]step{
		{"receiving", "stream-checked"}:  {"staged", stay},
		{"receiving", "stream-failed"}:   {"", finish},
		{"receiving", "sender-controls"}: {"", finish},
		{"receiving", "restarted"}:       {"", finish},
		{"staged", "committed"}:          {"swapping", restart},
		{"staged", "sender-controls"}:    {"", finish},
		{"staged", "restarted"}:          {"staged", stay},
		{"swapping", "restarted"}:        {"swapping", stay},
		{"swapping", "written"}:          {"swapped", stay},
		{"swapping", "take-over"}:        {"going", restart},
		{"swapping", "sender-controls"}:  {"swapping-back", restart},
		{"swapped", "restarted"}:         {"swapped", stay},
		{"swapped", "take-over"}:         {"going", restart},
		{"swapped", "sender-controls"}:   {"swapping-back", restart},
		{"swapped", "go"}:                {"going", restart},
		{"going", "restarted"}:           {"", finish},
		{"swapping-back", "restarted"}:   {"", finish},
	}
	sendStages := []string{"pausing", "freezing", "shipping", "committed", "stepping-down", "aborted", "abandoned", "staged"}
	sendEvents := []string{"restarted", "snapshotted", "staged", "swapped", "took-over", "failed", "canceled", "abandon", "announced", "go"}
	receiveStages := []string{"receiving", "staged", "swapping", "swapped", "going", "swapping-back", "committed"}
	receiveEvents := []string{"restarted", "stream-checked", "stream-failed", "committed", "written", "go", "take-over", "sender-controls", "canceled"}
	check := func(side, from, on string, to string, then lifecycle.Then, err error, planned map[[2]string]step) {
		want, ok := planned[[2]string{from, on}]
		if ok != (err == nil) || !ok && !errors.Is(err, lifecycle.ErrNoStep) || to != want.to || then != want.then {
			t.Errorf("%s(%s, %s) = %q, %d, %v; want %q, %d, planned %v", side, from, on, to, then, err, want.to, want.then, ok)
		}
	}
	for _, from := range sendStages {
		for _, on := range sendEvents {
			to, then, err := lifecycle.SendStep(lifecycle.SendStage(from), lifecycle.SendEvent(on))
			check("SendStep", from, on, string(to), then, err, send)
		}
	}
	for _, from := range receiveStages {
		for _, on := range receiveEvents {
			to, then, err := lifecycle.ReceiveStep(lifecycle.ReceiveStage(from), lifecycle.ReceiveEvent(on))
			check("ReceiveStep", from, on, string(to), then, err, receive)
		}
	}
	for _, r := range lifecycle.SendRows() {
		check("SendRows", string(r.From), string(r.On), string(r.To), r.Then, nil, send)
	}
	for _, r := range lifecycle.ReceiveRows() {
		check("ReceiveRows", string(r.From), string(r.On), string(r.To), r.Then, nil, receive)
	}
}
