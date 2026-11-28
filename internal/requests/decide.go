package requests

import (
	"context"

	"github.com/jatassi/slipstream/internal/identity"
)

func (s *Requests) Deny(context.Context, identity.Admin, ID, Reason) error { return errNotBuilt }

func (s *Requests) Delete(context.Context, identity.Admin, ID) error { return errNotBuilt }
