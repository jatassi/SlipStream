package handoverapi

import (
	"context"
	"net/http"

	"github.com/jatassi/slipstream/internal/api"
	"github.com/jatassi/slipstream/internal/identity"
)

func getHandover(o *api.Owner) {
	api.Register(o, api.Confirmed, api.Op{
		ID:          "getHandover",
		Method:      http.MethodGet,
		Path:        "/handover",
		Summary:     "Get the progress of the Controller change running on this Node. A Member gets its stage and when the pause should end",
		Status:      http.StatusOK,
		Errors:      []*api.Code{NotRunning},
		WhileMoving: true,
	}, func(context.Context, identity.Account, *struct{}) (*progressOutput, error) {
		return nil, api.NotBuiltYet
	})
}
