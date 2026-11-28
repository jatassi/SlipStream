package requests

import (
	"context"

	"github.com/jatassi/slipstream/internal/identity"
)

// Seen is a Row as one Account sees it. Its Note and Reason are empty
// unless the viewer made or follows the Request or is an Admin.
type Seen struct {
	Row
	Mine      bool
	Following bool
}

func (s *Requests) One(context.Context, identity.Account, ID) (Seen, error) {
	return Seen{}, errNotBuilt
}
