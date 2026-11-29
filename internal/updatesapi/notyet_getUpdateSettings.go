package updatesapi

import (
	"context"

	"github.com/jatassi/slipstream/internal/identity"
)

func getUpdateSettings(Owner) func(context.Context, identity.Admin, *struct{}) (*settingsOutput, error) {
	return notBuilt
}
