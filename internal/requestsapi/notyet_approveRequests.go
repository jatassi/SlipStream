package requestsapi

import (
	"context"

	"github.com/jatassi/slipstream/internal/identity"
)

func approveRequests(Owner) func(context.Context, identity.Admin, *batchInput) (*outcomesOutput, error) {
	return notBuilt
}
