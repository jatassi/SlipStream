package requestsapi

import (
	"context"

	"github.com/jatassi/slipstream/internal/identity"
)

func getMyRequestsStatus(Owner) func(context.Context, identity.Account, *struct{}) (*statusOutput, error) {
	return notBuilt
}
