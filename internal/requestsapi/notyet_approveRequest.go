package requestsapi

import (
	"context"

	"github.com/jatassi/slipstream/internal/identity"
)

func approveRequest(Owner) func(context.Context, identity.Admin, *approveInput) (*approvedOutput, error) {
	return notBuilt
}
