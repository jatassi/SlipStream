package requests

import (
	"context"
	"time"

	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/works"
)

// Status is what a Member may ask for this week.
type Status struct {
	Open        bool
	AutoApprove bool
	Zone        *time.Location
	Types       []TypeUse
}

// TypeUse is one requestable type's limit and this week's use of it.
type TypeUse struct {
	Type   works.TypeID
	Noun   works.Noun
	Used   int
	Limit  Limit
	Renews time.Time
}

func (s *Requests) Status(context.Context, identity.Account) (Status, error) {
	return Status{}, errNotBuilt
}
