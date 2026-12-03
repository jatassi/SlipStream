package handoverapi

import (
	"context"
	"net/http"

	"github.com/jatassi/slipstream/internal/api"
	"github.com/jatassi/slipstream/internal/identity"
)

func startHandover(o *api.Owner) {
	api.Register(o, api.ReconfirmedSession, api.Op{
		ID:      "startHandover",
		Method:  http.MethodPost,
		Path:    "/nodes/{id}/handover",
		Summary: "Make a Worker the Controller. The Controller pauses and restarts to copy the library to it",
		Status:  http.StatusAccepted,
		Errors:  []*api.Code{api.LifecycleBusy, Refused.Code, nodeNotFound},
	}, func(context.Context, identity.Admin, *startInput) (*startedOutput, error) {
		return nil, api.NotBuiltYet
	})
}
