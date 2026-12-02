package reachabilityapi_test

import (
	"encoding/json"
	"net/http"
	"slices"
	"testing"

	"github.com/jatassi/slipstream/internal/api"
	"github.com/jatassi/slipstream/internal/api/ownertest"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/reachability/judge/judgetest"
	"github.com/jatassi/slipstream/internal/reachabilityapi"
	"github.com/jatassi/slipstream/internal/secret"
	"github.com/jatassi/slipstream/internal/storage/storagetest"
)

// The ledger is every operation, or branch of one, S52 (Relay Node)
// declared before building it. The lane that builds one deletes its row and
// its notyet_<op>.go.
func TestNotYetLedger(t *testing.T) {
	den, id := judgetest.Den.String(), "0192e3a4-5b6c-7d8e-9f0a-1b2c3d4e5f60"
	ledger := []struct{ op, method, path, body string }{
		{"addExposure", http.MethodPost, "/api/v1/remote-access/exposures", `{"kind":"named-port","transport":"tcp","publicPort":25565,"target":"` + den + `"}`},
		{"editExposure", http.MethodPatch, "/api/v1/remote-access/exposures/" + id, `{"relayed":true}`},
		{"editExposure", http.MethodPatch, "/api/v1/remote-access/exposures/" + id, `{"port":{"transport":"udp","publicPort":25565,"target":"` + den + `","local":"127.0.0.1:25566"}}`},
		{"getRelaySetup", http.MethodGet, "/api/v1/remote-access/relay-setup", ""},
		{"addPlexRelayUrls", http.MethodPost, "/api/v1/remote-access/exposures/" + id + "/plex-urls", ""},
	}
	r := api.NewRouter(api.Services{})
	reachabilityapi.Routes(r, controller{})
	var want []string
	for _, c := range ledger {
		want = append(want, c.op)
	}
	if want = slices.Compact(slices.Sorted(slices.Values(want))); !slices.Equal(notYet(t, r.Document()), want) {
		t.Errorf("operations that may answer not_built_yet = %v, want the ledger's %v", notYet(t, r.Document()), want)
	}
	o := ownertest.Serve(t, storagetest.Library(t, secret.Schema(), identity.Schema()), func(r *api.Router) { reachabilityapi.Routes(r, controller{}) })
	for _, c := range ledger {
		if status, reply := o.Call(t, c.method, c.path, c.body); status != http.StatusNotImplemented || codeOf(reply) != "not_built_yet" {
			t.Errorf("%s %s: %d %s, want 501 not_built_yet", c.op, c.body, status, reply)
		}
	}
}

// notYet is each operation in doc that may answer 501, sorted.
func notYet(t *testing.T, doc []byte) []string {
	t.Helper()
	var d struct {
		Paths map[string]map[string]struct {
			OperationID string         `json:"operationId"`
			Responses   map[string]any `json:"responses"`
		} `json:"paths"`
	}
	if err := json.Unmarshal(doc, &d); err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, ops := range d.Paths {
		for _, op := range ops {
			if _, ok := op.Responses["501"]; ok {
				out = append(out, op.OperationID)
			}
		}
	}
	return slices.Sorted(slices.Values(out))
}
