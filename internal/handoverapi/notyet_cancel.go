package handoverapi

import (
	"context"
	"net/http"

	"github.com/jatassi/slipstream/internal/api"
	"github.com/jatassi/slipstream/internal/identity"
)

func cancelHandover(o *api.Owner) {
	api.Register(o, api.ReconfirmedSession, api.Op{
		ID:          "cancelHandover",
		Method:      http.MethodPost,
		Path:        "/handover/cancel",
		Summary:     "Cancel the Controller change before it commits. The Controller restarts as it was",
		Status:      http.StatusAccepted,
		Errors:      []*api.Code{Committed, NotRunning},
		WhileMoving: true,
	}, func(context.Context, identity.Admin, *struct{}) (*struct{}, error) {
		return nil, api.NotBuiltYet
	})
}
