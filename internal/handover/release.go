package handover

import (
	"context"

	"github.com/jatassi/slipstream/internal/lifecycle"
)

// Release is home's running Controller at aborted or abandoned.
type Release struct {
	svc *Service
	op  *lifecycle.Handover
}

// Run pushes Discard (aborted) or Abandoned (abandoned) to the peer once,
// best effort, then waits for Announce.
func (r *Release) Run(_ context.Context) error { return ErrNotBuilt }

// Announce runs Config.Release in the first Write after the catalog seals,
// then advances Announced and finishes.
func (r *Release) Announce(_ context.Context) error { return ErrNotBuilt }
