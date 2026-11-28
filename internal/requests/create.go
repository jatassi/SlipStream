package requests

import (
	"context"

	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/library"
	"github.com/jatassi/slipstream/internal/works"
)

// Asking is one create, parsed in requestsapi.
type Asking struct {
	Type works.TypeID
	Key  works.Key
	// Ask is the key form; none is the whole Work.
	Ask    library.Picks
	Future bool
	Note   Note
}

// Followable is another active Request a create found covering some of
// what it asked for.
type Followable struct {
	ID ID
	// Requester is the display name, nil for a Former Member.
	Requester *string
	Stage     Stage
	Following bool
}

// Made is a create's Request, and the active Requests that already named
// some of what it asked for.
type Made struct {
	Request Seen
	Covered []Followable
}

func (s *Requests) Create(context.Context, identity.Account, Asking) (Made, error) {
	return Made{}, errNotBuilt
}
