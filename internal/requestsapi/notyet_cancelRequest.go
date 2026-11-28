package requestsapi

import (
	"context"

	"github.com/jatassi/slipstream/internal/identity"
)

func cancelRequest(Owner) func(context.Context, identity.Account, *idInput) (*struct{}, error) {
	return notBuilt
}
