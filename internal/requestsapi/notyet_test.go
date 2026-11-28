package requestsapi_test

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
	"github.com/jatassi/slipstream/internal/metadata/artwork"
	"github.com/jatassi/slipstream/internal/requests"
	"github.com/jatassi/slipstream/internal/requestsapi"
	"github.com/jatassi/slipstream/internal/secret"
	"github.com/jatassi/slipstream/internal/storage/storagetest"
)

type noRequests struct{}

func (noRequests) Requests() (*requests.Requests, bool) { return nil, false }

func (noRequests) Minter() (artwork.Minter, bool) { return artwork.Minter{}, false }

const (
	anID = "0199f3c0-1111-7000-8000-000000000001"
	ids  = `{"ids":["` + anID + `"]}`
)

// ledger is every operation not built yet, by its notyet_ file, with a
// call its schema accepts.
var ledger = []struct {
	op, method, path, call, body string
}{
	{"getMyRequestsStatus", http.MethodGet, "/account/requests/status", "", ""},
	{"searchRequestable", http.MethodGet, "/account/requests/search", "?contentType=shelf&query=arrival", ""},
	{"getRequestable", http.MethodGet, "/account/requests/catalog/{contentType}/{key}", "", ""},
	{"makeRequest", http.MethodPost, "/account/requests", "", `{"contentType":"shelf","key":"tmdb:1"}`},
	{"listMyRequests", http.MethodGet, "/account/requests", "", ""},
	{"getMyRequest", http.MethodGet, "/account/requests/{id}", "", ""},
	{"cancelRequest", http.MethodDelete, "/account/requests/{id}", "", ""},
	{"followRequest", http.MethodPut, "/account/requests/{id}/following", "", ""},
	{"unfollowRequest", http.MethodDelete, "/account/requests/{id}/following", "", ""},
	{"listRequests", http.MethodGet, "/requests", "", ""},
	{"getRequest", http.MethodGet, "/requests/{id}", "", ""},
	{"approveRequest", http.MethodPost, "/requests/{id}/approve", "", `{}`},
	{"denyRequest", http.MethodPost, "/requests/{id}/deny", "", `{"reason":"Already on disc"}`},
	{"deleteRequest", http.MethodDelete, "/requests/{id}", "", ""},
	{"approveRequests", http.MethodPost, "/requests/approve", "", ids},
	{"denyRequests", http.MethodPost, "/requests/deny", "", `{"ids":["` + anID + `"],"reason":"Already on disc"}`},
	{"deleteRequests", http.MethodPost, "/requests/delete", "", ids},
	{"getRequestSettings", http.MethodGet, "/requests/settings", "", ""},
	{"updateRequestSettings", http.MethodPut, "/requests/settings", "", `{"values":{}}`},
	{"getMemberRequests", http.MethodGet, "/accounts/{id}/requests", "", ""},
	{"updateMemberRequests", http.MethodPut, "/accounts/{id}/requests", "", `{"autoApprove":true}`},
	{"listRequestUsage", http.MethodGet, "/requests/usage", "", ""},
}

func documented(t *testing.T) map[string]map[string]any {
	t.Helper()
	r := api.NewRouter(api.Services{})
	requestsapi.Routes(r, noRequests{})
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
	o := ownertest.Serve(t, lib, func(r *api.Router) { requestsapi.Routes(r, noRequests{}) })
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
		path := strings.NewReplacer("{id}", anID, "{contentType}", "shelf", "{key}", "tmdb:1").Replace(c.path) + c.call
		status, reply := o.CallSignedIn(t, c.method, api.Prefix+path, c.body)
		if answered := status == http.StatusNotImplemented && strings.Contains(reply, `"not_built_yet"`); answered != yet {
			t.Errorf("%s %s = %d %s, want not_built_yet = %v", c.method, path, status, reply, yet)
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
}
