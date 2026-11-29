package updates

import (
	"context"

	"github.com/jatassi/slipstream/internal/lifecycle"
)

func (u *Updates) Pass(context.Context, *lifecycle.Update) error { return errNotBuilt }
