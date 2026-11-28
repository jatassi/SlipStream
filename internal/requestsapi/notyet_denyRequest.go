package requestsapi

import (
	"context"

	"github.com/jatassi/slipstream/internal/identity"
)

func denyRequest(Owner) func(context.Context, identity.Admin, *denyInput) (*struct{}, error) {
	return notBuilt
}
