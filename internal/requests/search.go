package requests

import (
	"context"

	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/works"
)

type Availability uint8

const (
	AvailabilityNone Availability = iota
	AvailabilityPartly
	AvailabilityRequested
	AvailabilityPlayable
)

// Brief is the active Request a search result or a covered pick names.
type Brief struct {
	ID        ID
	Stage     Stage
	Mine      bool
	Following bool
}

// Found is one search result with what the library has of it.
type Found struct {
	Candidate    works.Candidate
	Availability Availability
	// Request is nil when no active Request names it.
	Request *Brief
}

func (s *Requests) Search(context.Context, identity.Account, works.TypeID, string) ([]Found, error) {
	return nil, errNotBuilt
}
