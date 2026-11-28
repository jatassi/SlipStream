package requeststest

import (
	"net/http"
	"testing"

	"github.com/jatassi/slipstream/fakes/scenario"
)

// NoRoots launches the World with no root, so an approval can't add a Work.
func NoRoots() Option {
	return func(s *scenario.Scenario) { s.Library.Roots = nil }
}

// Item is one Item of a Work.
type Item struct {
	Key       string `json:"key"`
	Monitored bool   `json:"monitored"`
}

// Work is a library Work as the API serves it.
type Work struct {
	Items []Item `json:"items"`
	Root  *struct {
		ID string `json:"id"`
	} `json:"root"`
}

// MonitorAll has the Admin as monitor every Item of Work id, and Items a
// refresh adds when monitorNew.
func (w *World) MonitorAll(t *testing.T, as Person, id string, monitorNew bool) {
	t.Helper()
	set := map[string]any{"workIds": []string{id}, "preset": "all", "monitorNew": monitorNew, "includeAsides": false, "preview": false}
	if a := w.Call(t, as, http.MethodPut, "/api/v1/works/monitoring", set); a.Status != http.StatusOK {
		t.Fatalf("monitoring %s = %d %s, want 200", id, a.Status, a.Body)
	}
}

// Work is the library's Work id, as the Admin as reads it.
func (w *World) Work(t *testing.T, as Person, id string) Work {
	t.Helper()
	return Decode[Work](t, w.Call(t, as, http.MethodGet, "/api/v1/works/"+id, nil), http.StatusOK)
}

// Kinds is the kind of each History entry as reads them, newest first.
// History needs an Account, so the API key can't read it.
func (w *World) Kinds(t *testing.T, as Person) []string {
	t.Helper()
	page := Decode[struct {
		Entries []struct {
			Kind string `json:"kind"`
		} `json:"entries"`
	}](t, w.Call(t, as, http.MethodGet, "/api/v1/history?limit=100", nil), http.StatusOK)
	kinds := make([]string, len(page.Entries))
	for i, e := range page.Entries {
		kinds[i] = e.Kind
	}
	return kinds
}

// AutoApprove has the Admin as approve p's Requests automatically, up to
// weekly a week for each Content Type in weekly and the default for the rest.
func (w *World) AutoApprove(t *testing.T, as, p Person, weekly map[string]int) {
	t.Helper()
	limits := []map[string]any{}
	for ct, n := range weekly {
		limits = append(limits, map[string]any{"contentType": ct, "weekly": n})
	}
	if a := w.Call(t, as, http.MethodPut, "/api/v1/accounts/"+p.Account+"/requests", map[string]any{"autoApprove": true, "limits": limits}); a.Status != http.StatusOK {
		t.Fatalf("auto-approving %s = %d %s, want 200", p.Name, a.Status, a.Body)
	}
}
