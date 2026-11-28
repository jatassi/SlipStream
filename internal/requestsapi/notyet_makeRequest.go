package requestsapi

import (
	"context"

	"github.com/jatassi/slipstream/internal/identity"
)

func makeRequest(Owner) func(context.Context, identity.Account, *makeRequestInput) (*madeOutput, error) {
	return notBuilt
}
