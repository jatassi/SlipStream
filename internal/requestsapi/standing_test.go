package requestsapi_test

import (
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
	"testing"
	"testing/synctest"

	"github.com/jatassi/slipstream/internal/requests/requeststest"
)

// standingRead is the standing object of one read's answer, as JSON.
type standingRead struct {
	ContentType string          `json:"contentType"`
	Key         string          `json:"key"`
	Standing    json.RawMessage `json:"standing"`
}

// compared is s as the three reads must agree on it: a download's
// progress only as present, and the release facts only for a held Work,
// since search reads the catalog's date and the Work read the type's rules.
func compared(t *testing.T, s json.RawMessage) string {
	t.Helper()
	var st map[string]any
	if err := json.Unmarshal(s, &st); err != nil {
		t.Fatalf("%s: %v", s, err)
	}
	if st["workId"] == nil {
		delete(st, "unreleased")
		delete(st, "releaseDay")
	}
	if b, ok := st["request"].(map[string]any); ok && b["progress"] != nil {
		b["progress"] = true
	}
	out, err := json.Marshal(st)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

// A Work's standing reads the same to each Member from search, the
// library and the Work read: one partly ready series two Members
// requested more of, a ready movie, a movie another Member requested
// that one follows, one downloading, one Delayed, one denied, one gone
// and one out in 2099.
func TestStandingAgreesAcrossReads(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := requeststest.New(t, requeststest.ShelvesInRoots(), searchCatalog)
		ada := w.Admin(t, "Ada Okafor")
		sam, lin, noor := w.Member(t, "Sam Reed", nil), w.Member(t, "Lin Park", nil), w.Member(t, "Noor Haddad", nil)
		one, many := w.Types(t, sam)
		q := requester{t: t, w: w, ada: ada, one: one}
		q.downloading(sam)
		brass := w.Key(t, many, "Brass Meridian")
		first := w.Record(t, many.ID, brass).Levels[:1]
		w.Seed(t, requeststest.Asked{By: lin, ContentType: many.ID, Key: brass, Label: "Brass Meridian", Levels: first})
		w.Seed(t, requeststest.Asked{By: sam, ContentType: many.ID, Key: brass, Label: "Brass Meridian", Levels: first})
		q.around(sam, lin)
		works := []struct {
			of      requeststest.Type
			query   string
			shelved bool
		}{
			{many, "Brass Meridian", true},
			{many, "The Tin Signal", true},
			{one, "Lanterns at Low Tide", true},
			{one, "Moth Hollow", false},
			{one, "The Quiet Orchard", false},
			{one, "Iron Bell", false},
			{one, "Ember Lane", false},
			{one, "Glass Pier", false},
			{one, "Paper Comet", false},
		}
		for _, p := range []requeststest.Person{sam, lin, noor} {
			shelf := shelfOf(t, w, p)
			for _, wk := range works {
				agrees(t, w, p, shelf, wk.of, wk.query, wk.shelved)
			}
		}
	})
}

// shelfOf is the standing of each Work of p's library walk, by type and key.
func shelfOf(t *testing.T, w *requeststest.World, p requeststest.Person) map[string]json.RawMessage {
	t.Helper()
	shelf := map[string]json.RawMessage{}
	at := url.Values{"limit": {"50"}}
	for {
		page := requeststest.Decode[struct {
			Rows []standingRead `json:"rows"`
			Next string         `json:"next"`
		}](t, library(t, w, p, at), http.StatusOK)
		for _, r := range page.Rows {
			shelf[r.ContentType+"/"+r.Key] = r.Standing
		}
		if page.Next == "" {
			return shelf
		}
		at.Set("cursor", page.Next)
	}
}

// agrees fails t unless the first result of searching query in of reads
// the same standing to p as the Work read, and as p's library when it
// holds the Work, which it does exactly when shelved.
func agrees(t *testing.T, w *requeststest.World, p requeststest.Person, shelf map[string]json.RawMessage, of requeststest.Type, query string, shelved bool) {
	t.Helper()
	key := w.Key(t, of, query)
	results := requeststest.Decode[struct {
		Results []standingRead `json:"results"`
	}](t, search(t, w, p, of.ID, query), http.StatusOK).Results
	i := slices.IndexFunc(results, func(r standingRead) bool { return r.Key == key })
	if i < 0 {
		t.Fatalf("to %s, searching %q found no %s", p.Name, query, key)
	}
	found := compared(t, results[i].Standing)
	held := requeststest.Decode[standingRead](t, w.Call(t, p, http.MethodGet, "/api/v1/account/works/"+of.ID+"/"+key, nil), http.StatusOK)
	if got := compared(t, held.Standing); got != found {
		t.Errorf("to %s, %s stands %s in the Work read and %s in search", p.Name, query, got, found)
	}
	listed, ok := shelf[of.ID+"/"+key]
	switch {
	case ok != shelved:
		t.Errorf("to %s, the library holds %s: %v, want %v", p.Name, query, ok, shelved)
	case ok && compared(t, listed) != found:
		t.Errorf("to %s, %s stands %s in the library and %s in search", p.Name, query, compared(t, listed), found)
	}
}
