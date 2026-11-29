package updatesapi_test

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jatassi/slipstream/internal/api"
	"github.com/jatassi/slipstream/internal/api/ownertest"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/secret"
	"github.com/jatassi/slipstream/internal/storage/storagetest"
	"github.com/jatassi/slipstream/internal/updates"
	"github.com/jatassi/slipstream/internal/updatesapi"
)

type noUpdates struct{}

func (noUpdates) Updates() (*updates.Updates, bool) { return nil, false }

const aNode = "0199f3c0-1111-7000-8000-000000000001"

// ledger is every operation not built yet, by its notyet_ file, with a
// call its schema accepts.
var ledger = []struct {
	op, method, path, body string
}{
	{"getUpdates", http.MethodGet, "/updates", ""},
	{"checkForUpdates", http.MethodPost, "/updates/check", ""},
	{"previewUpdate", http.MethodGet, "/updates/install/preview", ""},
	{"installUpdate", http.MethodPost, "/updates/install", `{"version":"2.5.1"}`},
	{"cancelUpdate", http.MethodPost, "/updates/cancel", ""},
	{"retryNodeUpdate", http.MethodPost, "/updates/nodes/" + aNode + "/retry", ""},
	{"previewRollback", http.MethodGet, "/updates/rollback/preview", ""},
	{"rollBack", http.MethodPost, "/updates/rollback", `{"version":"2.5.0","typed":"2.5.0"}`},
	{"getUpdateSettings", http.MethodGet, "/update-settings", ""},
	{"updateUpdateSettings", http.MethodPatch, "/update-settings", `{"values":{}}`},
}

func documented(t *testing.T) map[string]map[string]any {
	t.Helper()
	r := api.NewRouter(api.Services{})
	updatesapi.Routes(r, noUpdates{})
	var doc struct {
		Paths map[string]map[string]struct {
			OperationID string         `json:"operationId"`
			Responses   map[string]any `json:"responses"`
		} `json:"paths"`
	}
	if err := json.Unmarshal(r.Document(), &doc); err != nil {
		t.Fatal(err)
	}
	out := map[string]map[string]any{}
	for _, methods := range doc.Paths {
		for _, op := range methods {
			out[op.OperationID] = op.Responses
		}
	}
	return out
}

// Each operation answers 501 not_built_yet, and documents it, exactly while
// its notyet_ file stands.
func TestNotYetLedger(t *testing.T) {
	lib := storagetest.Library(t, secret.Schema(), identity.Schema())
	o := ownertest.Serve(t, lib, func(r *api.Router) { updatesapi.Routes(r, noUpdates{}) })
	responses := documented(t)
	listed := map[string]bool{}
	for _, c := range ledger {
		listed[c.op] = true
		_, err := os.Stat("notyet_" + c.op + ".go")
		yet := err == nil
		if _, ok := responses[c.op]; !ok {
			t.Errorf("%s isn't registered", c.op)
			continue
		}
		if _, declared := responses[c.op]["501"]; declared != yet {
			t.Errorf("%s documents 501 = %v, want %v while notyet_%s.go stands = %v", c.op, declared, yet, c.op, yet)
		}
		status, reply := o.CallSignedIn(t, c.method, api.Prefix+c.path, c.body)
		if answered := status == http.StatusNotImplemented && strings.Contains(reply, `"not_built_yet"`); answered != yet {
			t.Errorf("%s %s = %d %s, want not_built_yet = %v", c.method, c.path, status, reply, yet)
		}
	}
	files, err := filepath.Glob("notyet_*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		op := strings.TrimSuffix(strings.TrimPrefix(f, "notyet_"), ".go")
		if op != "test" && !listed[op] {
			t.Errorf("%s has no ledger row", f)
		}
	}
	if len(responses) != len(ledger) {
		t.Errorf("updatesapi registers %d operations, the ledger lists %d", len(responses), len(ledger))
	}
}
