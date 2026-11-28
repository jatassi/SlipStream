package requestsapi

import (
	"context"

	"github.com/jatassi/slipstream/internal/identity"
)

func listMyRequests(Owner) func(context.Context, identity.Account, *memberListInput) (*memberPageOutput, error) {
	return notBuilt
}
