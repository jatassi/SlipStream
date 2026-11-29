package updatesapi

import (
	"context"

	"github.com/jatassi/slipstream/internal/identity"
)

func previewUpdate(Owner) func(context.Context, identity.Admin, *struct{}) (*previewOutput, error) {
	return notBuilt
}
