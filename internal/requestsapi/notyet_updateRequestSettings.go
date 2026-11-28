package requestsapi

import (
	"context"

	"github.com/jatassi/slipstream/internal/identity"
)

func updateRequestSettings(Owner) func(context.Context, identity.Admin, *settingsInput) (*settingsOutput, error) {
	return notBuilt
}
