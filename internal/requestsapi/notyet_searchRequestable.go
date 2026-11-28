package requestsapi

import (
	"context"

	"github.com/jatassi/slipstream/internal/identity"
)

func searchRequestable(Owner) func(context.Context, identity.Account, *searchInput) (*searchOutput, error) {
	return notBuilt
}
