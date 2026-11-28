package requestsapi

import (
	"context"

	"github.com/jatassi/slipstream/internal/identity"
)

func listRequestUsage(Owner) func(context.Context, identity.Admin, *struct{}) (*usageOutput, error) {
	return notBuilt
}
