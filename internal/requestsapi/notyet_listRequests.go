package requestsapi

import (
	"context"

	"github.com/jatassi/slipstream/internal/identity"
)

func listRequests(Owner) func(context.Context, identity.Admin, *listInput) (*adminPageOutput, error) {
	return notBuilt
}
