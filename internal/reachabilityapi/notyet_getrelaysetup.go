package reachabilityapi

import (
	"context"

	"github.com/jatassi/slipstream/internal/identity"
)

func (handlers) relaySetup(context.Context, identity.Admin, *struct{}) (*relaySetupOutput, error) {
	return nil, notBuiltYet
}
