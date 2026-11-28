package requests

import (
	"context"

	"github.com/jatassi/slipstream/internal/identity"
)

// Cancel takes back by's Pending Request, passing it to its earliest
// Watcher when it has one.
func (s *Requests) Cancel(context.Context, identity.Account, ID) error { return errNotBuilt }
