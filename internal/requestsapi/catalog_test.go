package requestsapi_test

import (
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"testing"
	"testing/synctest"
	"time"

	"github.com/jatassi/slipstream/internal/requests/requeststest"
)

type found struct {
	Key      string  `json:"key"`
	Poster   *string `json:"poster"`
	Standing struct {
		WorkID       *string `json:"workId"`
		Availability string  `json:"availability"`
		Request      *struct {
			ID        string `json:"id"`
			Stage     string `json:"stage"`
			Mine      bool   `json:"mine"`
			Following bool   `json:"following"`
		} `json:"request"`
	} `json:"standing"`
}

type searched struct {
	Results []found `json:"results"`
}

func search(t *testing.T, w *requeststest.World, as requeststest.Person, ct requeststest.Type, query string) requeststest.Answer {
	t.Helper()
	return w.Call(t, as, http.MethodGet, "/api/v1/account/requests/search?contentType="+ct.ID+"&query="+url.QueryEscape(query), nil)
}

// A search result reads playable when everything released is ready to
// watch, partly when some of it is, requested when an active Request names
// it, and none otherwise, with the catalog's poster. The shelves' files are
// in the library from the start.
func TestSearchAvailability(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := requeststest.New(t, requeststest.ShelvesInRoots())
		sam, lin := w.Member(t, "Sam Reed", nil), w.Member(t, "Lin Park", nil)
		one, many := w.Types(t, sam)
		orchard := w.Key(t, one, "The Quiet Orchard")
		lins := w.Seed(t, requeststest.Asked{By: lin, ContentType: one.ID, Key: orchard, Label: "The Quiet Orchard"})[0]
		for _, c := range []struct {
			name      string
			ct        requeststest.Type
			query     string
			inLibrary bool
			want      string
			request   string
		}{
			{"its one released Item has a file", one, "Lanterns at Low Tide", true, "playable", ""},
			{"three of four released Items have files", many, "The Tin Signal", true, "partly", ""},
			{"another Member's Pending Request names it", one, "The Quiet Orchard", false, "requested", lins},
			{"not in the library", one, "Nightfall", false, "none", ""},
		} {
			key := w.Key(t, c.ct, c.query)
			got := requeststest.Decode[searched](t, search(t, w, sam, c.ct, c.query), http.StatusOK)
			i := slices.IndexFunc(got.Results, func(r found) bool { return r.Key == key })
			if i < 0 {
				t.Errorf("%s: searching %q found %+v, want %s among them", c.name, c.query, got.Results, key)
				continue
			}
			r, st := got.Results[i], got.Results[i].Standing
			var request string
			if q := st.Request; q != nil && q.Stage == "pending" && !q.Mine && !q.Following {
				request = q.ID
			}
			if st.Availability != c.want || (st.WorkID != nil) != c.inLibrary || r.Poster == nil || request != c.request || (st.Request == nil) != (c.request == "") {
				t.Errorf("%s: %s reads %+v, want %s, in the library %v, a poster and Request %q Pending, not Sam's", c.name, key, r, c.want, c.inLibrary, c.request)
			}
		}
	})
}

// A Member's 61st catalog call in a minute answers 429 with the seconds
// to wait and Retry-After, the next minute answers, and an Admin never
// waits.
func TestSearchingTooOften(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := requeststest.New(t)
		ada := w.Admin(t, "Ada Okafor")
		sam := w.Member(t, "Sam Reed", nil)
		one, _ := w.Types(t, sam)
		path := "/api/v1/account/requests/search?contentType=" + one.ID + "&query=Nightfall"
		for _, p := range []requeststest.Person{sam, ada} {
			for i := range 60 {
				if a := w.Call(t, p, http.MethodGet, path, nil); a.Status != http.StatusOK {
					t.Fatalf("%s's search %d = %d %s, want 200", p.Name, i+1, a.Status, a.Body)
				}
			}
		}
		a, header := w.Raw(t, sam, http.MethodGet, path)
		got := requeststest.Decode[struct {
			Code    string `json:"code"`
			Seconds int    `json:"seconds"`
		}](t, a, http.StatusTooManyRequests)
		if got.Code != "searching_too_often" || got.Seconds != 60 || header.Get("Retry-After") != strconv.Itoa(60) {
			t.Fatalf("Sam's 61st search = %+v with Retry-After %q, want searching_too_often, 60 seconds and Retry-After 60", got, header.Get("Retry-After"))
		}
		if a := w.Call(t, ada, http.MethodGet, path, nil); a.Status != http.StatusOK {
			t.Fatalf("Ada's 61st search = %d %s, want 200", a.Status, a.Body)
		}
		w.Advance(time.Minute)
		if a := w.Call(t, sam, http.MethodGet, path, nil); a.Status != http.StatusOK {
			t.Fatalf("Sam's search a minute on = %d %s, want 200", a.Status, a.Body)
		}
	})
}
