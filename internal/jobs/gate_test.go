package jobs

import (
	"context"
	"errors"
	"testing"

	"github.com/jatassi/slipstream/internal/live"
	"github.com/jatassi/slipstream/internal/storage"
)

func TestTheGateAnswersReconcilingBeforeUpdating(t *testing.T) {
	errRead := errors.New("read failed")
	reading := func(reconciling bool, err error) func(context.Context, storage.Reader[storage.Library]) (bool, error) {
		return func(context.Context, storage.Reader[storage.Library]) (bool, error) { return reconciling, err }
	}
	cases := []struct {
		name        string
		reconciling func(context.Context, storage.Reader[storage.Library]) (bool, error)
		held        bool
		want        Reason
		wantErr     error
	}{
		{name: "a Worker, not updating", want: Open},
		{name: "a Worker, updating", held: true, want: Updating},
		{name: "open", reconciling: reading(false, nil), want: Open},
		{name: "updating", reconciling: reading(false, nil), held: true, want: Updating},
		{name: "reconciling", reconciling: reading(true, nil), want: Reconciling},
		{name: "reconciling while updating", reconciling: reading(true, nil), held: true, want: Reconciling},
		{name: "a failed read while updating", reconciling: reading(false, errRead), held: true, want: Open, wantErr: errRead},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			hold := NewUpdateHold(live.NewHub([]live.Event{ChangedEvent}))
			if c.held {
				hold.Hold(t.Context(), "run-1")
			}
			got, err := Gate{Reconciling: c.reconciling, Updating: hold}.Start(t.Context(), nil)
			if got != c.want || !errors.Is(err, c.wantErr) {
				t.Fatalf("Start = %v, %v; want %v, %v", got, err, c.want, c.wantErr)
			}
		})
	}
}
