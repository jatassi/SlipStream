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
	Key          string  `json:"key"`
	WorkID       *string `json:"workId"`
	Availability string  `json:"availability"`
}

type searched struct {
	Results []found `json:"results"`
}

func search(t *testing.T, w *requeststest.World, as requeststest.Person, ct requeststest.Type, query string) requeststest.Answer {
	t.Helper()
	return w.Call(t, as, http.MethodGet, "/api/v1/account/requests/search?contentType="+ct.ID+"&query="+url.QueryEscape(query), nil)
}

// A search result reads playable when everything released is ready to
// watch, partly when some of it is, and none otherwise. The shelves' files
// are in the library from the start.
func TestSearchAvailability(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := requeststest.New(t, requeststest.ShelvesInRoots())
		sam := w.Member(t, "Sam Reed", nil)
		one, many := w.Types(t, sam)
		for _, c := range []struct {
			name      string
			ct        requeststest.Type
			query     string
			add       bool
			inLibrary bool
			want      string
		}{
			{"its one released Item has a file", one, "Lanterns at Low Tide", false, true, "playable"},
			{"three of four released Items have files", many, "The Tin Signal", false, true, "partly"},
			{"added with no file", one, "The Quiet Orchard", true, true, "none"},
			{"not in the library", one, "Nightfall", false, false, "none"},
		} {
			key := w.Key(t, c.ct, c.query)
			if c.add {
				w.Add(t, c.ct, key)
			}
			got := requeststest.Decode[searched](t, search(t, w, sam, c.ct, c.query), http.StatusOK)
			i := slices.IndexFunc(got.Results, func(r found) bool { return r.Key == key })
			if i < 0 {
				t.Errorf("%s: searching %q found %+v, want %s among them", c.name, c.query, got.Results, key)
				continue
			}
			if r := got.Results[i]; r.Availability != c.want || (r.WorkID != nil) != c.inLibrary {
				t.Errorf("%s: %s reads %s with workId %v, want %s and in the library %v", c.name, key, r.Availability, r.WorkID, c.want, c.inLibrary)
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

type sheetItem struct {
	Label      string  `json:"label"`
	Playable   bool    `json:"playable"`
	Monitored  bool    `json:"monitored"`
	Released   bool    `json:"released"`
	ReleaseDay *string `json:"releaseDay"`
	Request    *struct {
		ID        string `json:"id"`
		Mine      bool   `json:"mine"`
		Following bool   `json:"following"`
	} `json:"request"`
}

type sheet struct {
	WorkID *string `json:"workId"`
	Grows  bool    `json:"grows"`
	Levels []struct {
		Items []sheetItem `json:"items"`
	} `json:"levels"`
	Items []sheetItem `json:"items"`
}

func (s sheet) items() []sheetItem {
	out := s.Items
	for _, l := range s.Levels {
		out = append(out, l.Items...)
	}
	return out
}

// The sheet of a Work in the library reads its files, and of one that
// isn't reads the catalog's release days with nothing Playable.
func TestSheet(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := requeststest.New(t, requeststest.ShelvesInRoots())
		sam := w.Member(t, "Sam Reed", nil)
		one, many := w.Types(t, sam)
		for _, c := range []struct {
			name      string
			ct        requeststest.Type
			query     string
			inLibrary bool
			levels    int
			playable  map[string]bool
			day       string
		}{
			{"a series on the shelf", many, "The Tin Signal", true, 2,
				map[string]bool{"Static": true, "Carrier Wave": false, "Dead Air": true, "Sign Off": true}, ""},
			{"a movie not in the library", one, "Nightfall", false, 0, map[string]bool{"Nightfall": false}, "1998-10-30"},
		} {
			key := w.Key(t, c.ct, c.query)
			got := requeststest.Decode[sheet](t, w.Call(t, sam, http.MethodGet, "/api/v1/account/requests/catalog/"+c.ct.ID+"/"+url.PathEscape(key), nil), http.StatusOK)
			items := got.items()
			if (got.WorkID != nil) != c.inLibrary || got.Grows != (c.ct.Items == "many") || len(got.Levels) != c.levels || len(items) != len(c.playable) {
				t.Errorf("%s: the sheet reads %+v, want in the library %v and %d levels holding %v", c.name, got, c.inLibrary, c.levels, c.playable)
				continue
			}
			for _, it := range items {
				want, ok := c.playable[it.Label]
				day := it.ReleaseDay != nil && *it.ReleaseDay == c.day
				if !ok || it.Playable != want || !it.Released || it.Request != nil || !c.inLibrary && it.Monitored || c.day != "" && !day {
					t.Errorf("%s: %+v, want playable %v, released, monitored only in the library, released on %q and no Request", c.name, it, want, c.day)
				}
			}
		}
	})
}
