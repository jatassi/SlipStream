package requeststest

import (
	"net/http"
	"net/url"
	"testing"
)

// Level is one level of a catalog record or a Work, by key.
type Level struct {
	ID    string `json:"id"`
	Key   string `json:"key"`
	Label string `json:"label"`
}

// Item is one Item of a catalog record or a Work, by key.
type Item struct {
	ID        string  `json:"id"`
	LevelID   *string `json:"levelId"`
	Key       string  `json:"key"`
	Monitored bool    `json:"monitored"`
}

// Tree is a catalog record or a Work as the API serves it.
type Tree struct {
	ID         string  `json:"id"`
	MonitorNew bool    `json:"monitorNew"`
	Levels     []Level `json:"levels"`
	Items      []Item  `json:"items"`
	Root       *struct {
		ID string `json:"id"`
	} `json:"root"`
}

// Under is the keys of t's Items in level, in t's order.
func (t Tree) Under(level string) []string {
	var id string
	for _, l := range t.Levels {
		if l.Key == level {
			id = l.ID
		}
	}
	var out []string
	for _, it := range t.Items {
		if it.LevelID != nil && *it.LevelID == id {
			out = append(out, it.Key)
		}
	}
	return out
}

// Record is the catalog's record of key, as the Admin as reads it.
func (w *World) Record(t *testing.T, as Person, ct Type, key string) Tree {
	t.Helper()
	return Decode[struct {
		Work Tree `json:"work"`
	}](t, w.Call(t, as, http.MethodGet, "/api/v1/content-types/"+ct.ID+"/catalog/"+url.PathEscape(key), nil), http.StatusOK).Work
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
func (w *World) Work(t *testing.T, as Person, id string) Tree {
	t.Helper()
	return Decode[Tree](t, w.Call(t, as, http.MethodGet, "/api/v1/works/"+id, nil), http.StatusOK)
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
