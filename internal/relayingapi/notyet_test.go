package relayingapi_test

import (
	"encoding/json"
	"net/http"
	"slices"
	"testing"

	"github.com/jatassi/slipstream/internal/api"
	"github.com/jatassi/slipstream/internal/api/ownertest"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/relayingapi"
	"github.com/jatassi/slipstream/internal/secret"
	"github.com/jatassi/slipstream/internal/storage/storagetest"
)

// The ledger is every operation S52 (Relay Node) declared before building
// it. The lane that builds one deletes its row and its notyet_<op>.go.
func TestNotYetLedger(t *testing.T) {
	ledger := []struct{ op, method, path, body string }{
		{"getNodeRelay", http.MethodGet, "/api/v1/nodes/0192e3a4-5b6c-7d8e-9f0a-1b2c3d4e5f60/relay", ""},
	}
	r := api.NewRouter(api.Services{})
	relayingapi.Routes(r)
	var want []string
	for _, c := range ledger {
		want = append(want, c.op)
	}
	if got := notYet(t, r.Document()); !slices.Equal(got, slices.Sorted(slices.Values(want))) {
		t.Errorf("operations that may answer not_built_yet = %v, want the ledger's %v", got, want)
	}
	o := ownertest.Serve(t, storagetest.Library(t, secret.Schema(), identity.Schema()), relayingapi.Routes)
	for _, c := range ledger {
		if status, reply := o.Call(t, c.method, c.path, c.body); status != http.StatusNotImplemented || codeOf(reply) != "not_built_yet" {
			t.Errorf("%s: %d %s, want 501 not_built_yet", c.op, status, reply)
		}
	}
}

func codeOf(reply string) string {
	var p struct {
		Code string `json:"code"`
	}
	_ = json.Unmarshal([]byte(reply), &p)
	return p.Code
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
