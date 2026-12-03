package handoverapi_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/jatassi/slipstream/internal/api"
	"github.com/jatassi/slipstream/internal/api/ownertest"
	"github.com/jatassi/slipstream/internal/handoverapi"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/secret"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/storage/storagetest"
)

type idle struct{}

func (idle) Handover() (handoverapi.Handover, bool) { return nil, false }

// TestNotYetLedger lists every operation that answers not_built_yet. The
// lane that builds an operation deletes its row with its notyet file.
func TestNotYetLedger(t *testing.T) {
	lib := storagetest.Library(t, secret.Schema(), identity.Schema())
	o := ownertest.Serve(t, lib, func(r *api.Router) { handoverapi.Routes(r, idle{}) })
	node := "/api/v1/nodes/" + storage.NewUUID().String()
	for _, op := range []struct{ method, path, body string }{
		{http.MethodGet, node + "/handover/preview", ""},
		{http.MethodPost, node + "/handover", `{"continueWithout":[]}`},
		{http.MethodGet, "/api/v1/handover", ""},
		{http.MethodPost, "/api/v1/handover/cancel", ""},
		{http.MethodPost, "/api/v1/handover/abandon", `{"typed":"nas is off"}`},
	} {
		status, reply := o.CallSignedIn(t, op.method, op.path, op.body)
		if status != http.StatusNotImplemented || !strings.Contains(reply, `"not_built_yet"`) {
			t.Errorf("%s %s = %d %s, want 501 not_built_yet", op.method, op.path, status, reply)
		}
	}
}
