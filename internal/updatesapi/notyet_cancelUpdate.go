package updatesapi

import (
	"context"

	"github.com/jatassi/slipstream/internal/identity"
)

func cancelUpdate(Owner) func(context.Context, identity.Admin, *struct{}) (*struct{}, error) {
	return notBuilt
}
