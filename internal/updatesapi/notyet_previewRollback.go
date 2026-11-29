package updatesapi

import (
	"context"

	"github.com/jatassi/slipstream/internal/identity"
)

func previewRollback(Owner) func(context.Context, identity.Admin, *struct{}) (*rollbackPreviewOutput, error) {
	return notBuilt
}
