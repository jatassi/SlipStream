package requestsapi

import (
	"context"

	"github.com/jatassi/slipstream/internal/identity"
)

func denyRequests(Owner) func(context.Context, identity.Admin, *denyManyInput) (*outcomesOutput, error) {
	return notBuilt
}
