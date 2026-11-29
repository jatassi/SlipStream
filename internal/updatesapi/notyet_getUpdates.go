package updatesapi

import (
	"context"

	"github.com/jatassi/slipstream/internal/identity"
)

func getUpdates(Owner) func(context.Context, identity.Admin, *struct{}) (*viewOutput, error) {
	return notBuilt
}
