package updatesapi

import (
	"context"

	"github.com/jatassi/slipstream/internal/identity"
)

func rollBack(Owner) func(context.Context, identity.Admin, *rollBackInput) (*struct{}, error) {
	return notBuilt
}
