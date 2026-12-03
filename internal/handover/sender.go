package handover

import (
	"context"
	"time"

	"github.com/jatassi/slipstream/internal/lifecycle"
)

// ChunkSize is the bytes one Ship call carries.
const ChunkSize = 1 << 20

// Sender is paused home's runner. The record is its only memory across
// restarts.
type Sender struct {
	svc *Service
	op  *lifecycle.Handover
}

// Run drives the record from its stage until a row says Restart or ctx
// ends. Every Advance happens before the effect it licenses.
func (s *Sender) Run(_ context.Context) error { return ErrNotBuilt }

// Cancel is ErrCommitted from committed on.
func (s *Sender) Cancel(_ string) error { return ErrNotBuilt }

// Abandon is ErrTyped or ErrNotAbandonable when it can't.
func (s *Sender) Abandon(_ context.Context, _, _ string) error { return ErrNotBuilt }

// Swapped answers HandoverPeerService.Swapped on paused home.
func (s *Sender) Swapped(_ string) (Answer, error) { return 0, ErrNotBuilt }

// Following is a Following push naming this id: TookOver.
func (s *Sender) Following(_ string) error { return ErrNotBuilt }

func (s *Sender) Progress() Progress { return Progress{} }

func (s *Sender) Moving() (until time.Time, ok bool) { return time.Time{}, false }
