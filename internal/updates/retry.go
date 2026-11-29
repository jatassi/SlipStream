package updates

import (
	"context"

	"github.com/jatassi/slipstream/internal/nodes"
)

func (u *Updates) Retry(context.Context, nodes.ID) error { return errNotBuilt }
