package updatesapi

import (
	"context"

	"github.com/jatassi/slipstream/internal/identity"
)

func installUpdate(Owner) func(context.Context, identity.Admin, *installInput) (*struct{}, error) {
	return notBuilt
}
