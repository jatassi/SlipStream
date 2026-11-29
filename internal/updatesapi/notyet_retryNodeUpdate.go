package updatesapi

import (
	"context"

	"github.com/jatassi/slipstream/internal/identity"
)

func retryNodeUpdate(Owner) func(context.Context, identity.Admin, *nodeInput) (*struct{}, error) {
	return notBuilt
}
