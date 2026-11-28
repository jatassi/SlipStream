package requests

import (
	"context"

	"github.com/jatassi/slipstream/internal/identity"
)

// Follow makes by a Watcher of id, or with on false stops it.
func (s *Requests) Follow(context.Context, identity.Account, ID, bool) error { return errNotBuilt }
