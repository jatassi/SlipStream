package updatesapi

import (
	"context"

	"github.com/jatassi/slipstream/internal/identity"
)

func checkForUpdates(Owner) func(context.Context, identity.Admin, *struct{}) (*struct{}, error) {
	return notBuilt
}
