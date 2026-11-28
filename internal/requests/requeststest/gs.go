package requeststest

import (
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/jatassi/slipstream/fakes/scenario"
	"github.com/jatassi/slipstream/internal/identity"
)

// ShelvesInRoots writes each shelf-<name> folder's files into the folder
// <name> too, so a root's folder holds them before the root is made.
func ShelvesInRoots() Option {
	return func(s *scenario.Scenario) {
		for _, f := range s.Library.Folders {
			if name, ok := strings.CutPrefix(f.Folder, "shelf-"); ok {
				s.Library.Folders = append(s.Library.Folders, scenario.LibraryFolder{Folder: name, Files: f.Files})
			}
		}
	}
}

// Type is a Content Type of the World's, as GET /content-types reads it.
type Type struct {
	ID    string `json:"id"`
	Items string `json:"items"`
}

// Types is the World's Content Types as as reads them: the one whose
// Works hold one Item, then the one whose Works hold many.
func (w *World) Types(t *testing.T, as Person) (one, many Type) {
	t.Helper()
	list := Decode[struct {
		ContentTypes []Type `json:"contentTypes"`
	}](t, w.Call(t, as, http.MethodGet, "/api/v1/content-types", nil), http.StatusOK)
	for _, ct := range list.ContentTypes {
		switch ct.Items {
		case "one":
			one = ct
		case "many":
			many = ct
		}
	}
	if one.ID == "" || many.ID == "" {
		t.Fatalf("the World's Content Types are %+v, want one of each Items shape", list.ContentTypes)
	}
	return one, many
}

// Key is the catalog key of the first result the Admin's search of ct for
// query finds.
func (w *World) Key(t *testing.T, ct Type, query string) string {
	t.Helper()
	found := Decode[struct {
		Candidates []struct {
			Key string `json:"key"`
		} `json:"candidates"`
	}](t, w.Keyed(t, http.MethodGet, "/api/v1/content-types/"+ct.ID+"/catalog?query="+url.QueryEscape(query), nil), http.StatusOK)
	if len(found.Candidates) == 0 {
		t.Fatalf("the catalog of %s has nothing for %q", ct.ID, query)
	}
	return found.Candidates[0].Key
}

// Add adds key of ct to the library with nothing monitored, answering the
// Work's id.
func (w *World) Add(t *testing.T, ct Type, key string) string {
	t.Helper()
	added := Decode[struct {
		Work struct {
			ID string `json:"id"`
		} `json:"work"`
	}](t, w.Keyed(t, http.MethodPost, "/api/v1/works", map[string]string{"contentType": ct.ID, "key": key, "preset": "none"}), http.StatusOK)
	return added.Work.ID
}

// Raw is as's call to the Controller's path with its reply's header.
func (w *World) Raw(t *testing.T, as Person, method, p string) (Answer, http.Header) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), method, w.API().Node(controller).URL+p, http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Cookie", identity.CookieName+"="+as.Session)
	res, err := w.sim.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(res.Body)
	if cerr := res.Body.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		t.Fatal(err)
	}
	return Answer{Status: res.StatusCode, Body: string(body)}, res.Header
}
