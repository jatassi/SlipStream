package requestsapi

import (
	"context"

	"github.com/jatassi/slipstream/internal/identity"
)

func updateMemberRequests(Owner) func(context.Context, identity.Admin, *memberRequestsInput) (*memberRequestsOutput, error) {
	return notBuilt
}
