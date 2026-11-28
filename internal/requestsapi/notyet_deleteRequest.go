package requestsapi

import (
	"context"

	"github.com/jatassi/slipstream/internal/identity"
)

func deleteRequest(Owner) func(context.Context, identity.Admin, *idInput) (*struct{}, error) {
	return notBuilt
}
