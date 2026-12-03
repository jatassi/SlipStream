package requestsapi

import (
	"context"

	"github.com/jatassi/slipstream/internal/identity"
)

func getMemberWork(Owner) func(context.Context, identity.Account, *workInput) (*memberWorkOutput, error) {
	return func(context.Context, identity.Account, *workInput) (*memberWorkOutput, error) {
		return nil, catalogNotFound.Because("Search again and pick one of the results.")
	}
}
