package requests

import (
	"context"

	"github.com/jatassi/slipstream/internal/identity"
)

type OutcomeKind uint8

const (
	OutcomeApproved OutcomeKind = iota + 1
	OutcomeDenied
	OutcomeDeleted
	OutcomeNotPending
	OutcomeNotFound
	OutcomeTypeOff
	OutcomeNoRoot
	OutcomeCatalogUnreachable
)

// Outcome is one Request's part of a batch.
type Outcome struct {
	ID ID
	Is OutcomeKind
}

func (s *Requests) ApproveMany(context.Context, identity.Admin, []ID) ([]Outcome, error) {
	return nil, errNotBuilt
}

func (s *Requests) DenyMany(context.Context, identity.Admin, []ID, Reason) ([]Outcome, error) {
	return nil, errNotBuilt
}

func (s *Requests) DeleteMany(context.Context, identity.Admin, []ID) ([]Outcome, error) {
	return nil, errNotBuilt
}
