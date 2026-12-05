package handover_test

import (
	"log/slog"
	"testing"
	"time"

	"github.com/jatassi/slipstream/internal/handover"
	"github.com/jatassi/slipstream/internal/lifecycle"
)

// TestAStepBeforeTheSenderRunsRestartsWithoutFailing holds paused home's
// start: nas's Swapped or Following, or the Admin's Cancel, can move the
// record between the paused start and the runner's first read, and the
// Node then restarts for that step instead of failing.
func TestAStepBeforeTheSenderRunsRestartsWithoutFailing(t *testing.T) {
	committed := lifecycle.Send{Stage: lifecycle.SendCommitted, Commit: &lifecycle.Commit{Generation: 2}}
	for _, row := range []struct {
		name string
		from lifecycle.Send
		step func(*handover.Sender) error
		want lifecycle.SendStage
	}{
		{"nas answers Swapped at committed", committed, func(s *handover.Sender) error { _, err := s.Swapped("a"); return err }, lifecycle.SendSteppingDown},
		{"nas pushes Following at committed", committed, func(s *handover.Sender) error { return s.Following("a") }, lifecycle.SendSteppingDown},
		{"the Admin cancels at freezing", lifecycle.Send{Stage: lifecycle.SendFreezing}, func(s *handover.Sender) error { return s.Cancel("admin") }, lifecycle.SendAborted},
	} {
		t.Run(row.name, func(t *testing.T) {
			dir := lifecycle.Dir{Path: t.TempDir()}
			send := row.from
			op := &lifecycle.Handover{ID: "a", Send: &send}
			if err := dir.Begin(op); err != nil {
				t.Fatal(err)
			}
			restarts := 0
			svc := handover.New(handover.Config{
				Dir:     dir,
				Clock:   time.Now,
				Restart: func() error { restarts++; return nil },
				Log:     slog.New(slog.DiscardHandler),
			})
			snd := svc.Sender(op)
			if err := row.step(snd); err != nil {
				t.Fatal(err)
			}
			if err := snd.Run(t.Context()); err != nil {
				t.Errorf("Run after the step = %v, want nil", err)
			}
			if restarts != 1 {
				t.Errorf("the Node restarted %d times, want once", restarts)
			}
			if stage := sendStage(t, dir); stage != row.want {
				t.Errorf("the record is at %s, want %s", stage, row.want)
			}
		})
	}
}

func sendStage(t *testing.T, dir lifecycle.Dir) lifecycle.SendStage {
	t.Helper()
	op, _, err := dir.Read()
	if err != nil {
		t.Fatal(err)
	}
	h, ok := op.(*lifecycle.Handover)
	if !ok {
		t.Fatalf("the record is %T, want a Controller change", op)
	}
	return h.Send.Stage
}
