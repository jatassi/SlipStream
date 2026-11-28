package requests

import (
	"context"

	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/roots"
	"github.com/jatassi/slipstream/internal/targets"
)

// Placement is a Work's Profile and root, nil where none is set.
type Placement struct {
	Profile *targets.ProfileID
	Root    *roots.ID
}

// Detail is one Request as the approval sheet reads it.
type Detail struct {
	Row
	InLibrary bool
	// Defaults are what an approval gives a new Work.
	Defaults Placement
	// Work is the Work's own, nil when it isn't in the library.
	Work *Placement
	// SearchItems is how many Items "Approve and search by hand" opens.
	SearchItems int
}

func (s *Requests) Detail(context.Context, identity.Admin, ID) (Detail, error) {
	return Detail{}, errNotBuilt
}
