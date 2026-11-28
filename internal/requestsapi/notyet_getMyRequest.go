package requestsapi

import (
	"context"

	"github.com/jatassi/slipstream/internal/identity"
)

func getMyRequest(Owner) func(context.Context, identity.Account, *idInput) (*memberRequestOutput, error) {
	return notBuilt
}
