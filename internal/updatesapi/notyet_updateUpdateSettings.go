package updatesapi

import (
	"context"

	"github.com/jatassi/slipstream/internal/identity"
)

func updateUpdateSettings(Owner) func(context.Context, identity.Admin, *settingsInput) (*settingsOutput, error) {
	return notBuilt
}
