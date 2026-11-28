package requestsapi

import (
	"context"

	"github.com/jatassi/slipstream/internal/identity"
)

func getRequestable(Owner) func(context.Context, identity.Account, *catalogInput) (*sheetOutput, error) {
	return notBuilt
}
