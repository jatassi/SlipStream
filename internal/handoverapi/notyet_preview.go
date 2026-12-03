package handoverapi

import (
	"context"
	"net/http"

	"github.com/jatassi/slipstream/internal/api"
	"github.com/jatassi/slipstream/internal/identity"
)

func previewHandover(o *api.Owner) {
	api.Register(o, api.Admin, api.Op{
		ID:      "getHandoverPreview",
		Method:  http.MethodGet,
		Path:    "/nodes/{id}/handover/preview",
		Summary: "Check whether a Worker can become the Controller, and what changes if it does",
		Status:  http.StatusOK,
		Errors:  []*api.Code{nodeNotFound},
	}, func(context.Context, identity.Admin, *idInput) (*previewOutput, error) {
		return nil, api.NotBuiltYet
	})
}
