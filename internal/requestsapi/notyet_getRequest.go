package requestsapi

import (
	"context"

	"github.com/jatassi/slipstream/internal/identity"
)

func getRequest(Owner) func(context.Context, identity.Admin, *idInput) (*detailOutput, error) {
	return notBuilt
}
