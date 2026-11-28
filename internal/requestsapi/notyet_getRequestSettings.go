package requestsapi

import (
	"context"

	"github.com/jatassi/slipstream/internal/identity"
)

func getRequestSettings(Owner) func(context.Context, identity.Admin, *struct{}) (*settingsOutput, error) {
	return notBuilt
}
