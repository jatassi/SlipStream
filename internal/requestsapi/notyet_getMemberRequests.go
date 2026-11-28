package requestsapi

import (
	"context"

	"github.com/jatassi/slipstream/internal/identity"
)

func getMemberRequests(Owner) func(context.Context, identity.Admin, *accountInput) (*memberRequestsOutput, error) {
	return notBuilt
}
