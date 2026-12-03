package handover

import (
	"context"
	"time"

	"github.com/jatassi/slipstream/internal/lifecycle"
	handoverv1 "github.com/jatassi/slipstream/internal/pb/slipstream/handover/v1"
)

// Receiver is nas's runner, on a Worker and on paused nas. The record is
// its only memory across restarts.
type Receiver struct {
	svc *Service
	op  *lifecycle.Handover
}

func (r *Receiver) Ship(_ context.Context, _ *handoverv1.ShipRequest) (*handoverv1.ShipResponse, error) {
	return nil, ErrNotBuilt
}

func (r *Receiver) Commit(_ context.Context, _ *handoverv1.CommitRequest) (*handoverv1.CommitResponse, error) {
	return nil, ErrNotBuilt
}

func (r *Receiver) Discard(_ context.Context, _ string) error { return ErrNotBuilt }

func (r *Receiver) Abandoned(_ context.Context, _ string) error { return ErrNotBuilt }

func (r *Receiver) Go(_ context.Context, _ string) error { return ErrNotBuilt }

// TakeOver is nas's Abandon.
func (r *Receiver) TakeOver(_ context.Context, _, _ string) error { return ErrNotBuilt }

// Removed is pairing's removal hook while a record exists: SenderControls.
func (r *Receiver) Removed() {}

// Run is, at staged, Status at each Live change of home; at swapping, the
// Write then Swapped; at swapped, Swapped and Status at each Live change,
// and the Abandon wait.
func (r *Receiver) Run(_ context.Context) error { return ErrNotBuilt }

func (r *Receiver) Progress() Progress { return Progress{} }

func (r *Receiver) Moving() (until time.Time, ok bool) { return time.Time{}, false }
