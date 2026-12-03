package handoverapi

import (
	"context"
	"net/http"

	"github.com/jatassi/slipstream/internal/api"
	"github.com/jatassi/slipstream/internal/identity"
)

func abandonHandover(o *api.Owner) {
	api.Register(o, api.ReconfirmedSession, api.Op{
		ID:          "abandonHandover",
		Method:      http.MethodPost,
		Path:        "/handover/abandon",
		Summary:     "Finish the Controller change without the other machine, once it hasn't been heard from for the wait. This machine restarts as the Controller",
		Status:      http.StatusAccepted,
		Errors:      []*api.Code{NotAbandonable, TypedMismatch, NotRunning},
		WhileMoving: true,
	}, func(context.Context, identity.Admin, *abandonInput) (*struct{}, error) {
		return nil, api.NotBuiltYet
	})
}
