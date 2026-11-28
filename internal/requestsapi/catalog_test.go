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
	Poster       *string `json:"poster"`
	Availability string  `json:"availability"`
	Request      *struct {
		ID        string `json:"id"`
		Stage     string `json:"stage"`
		Mine      bool   `json:"mine"`
		Following bool   `json:"following"`
	} `json:"request"`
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
			r := got.Results[i]
			var request string
			if q := r.Request; q != nil && q.Stage == "pending" && !q.Mine && !q.Following {
				request = q.ID
			}
			if r.Availability != c.want || (r.WorkID != nil) != c.inLibrary || r.Poster == nil || request != c.request || (r.Request == nil) != (c.request == "") {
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

// reads is whether it reads want, released, unmonitored unless inLibrary,
// and on day unless day is "".
func (it sheetItem) reads(want mark, inLibrary bool, day string) bool {
	is := mark{playable: it.Playable}
	if r := it.Request; r != nil {
		is.request, is.mine, is.following = r.ID, r.Mine, r.Following
	}
	onDay := day == "" || it.ReleaseDay != nil && *it.ReleaseDay == day
	return is == want && it.Released && (inLibrary || !it.Monitored) && onDay
}

// mark is what a sheet Item should read: whether it is Playable, and the
// active Request naming it, "" for none.
type mark struct {
	playable        bool
	request         string
	mine, following bool
}

func nodeLabeled(t *testing.T, nodes []requeststest.Node, label string) requeststest.Node {
	t.Helper()
	i := slices.IndexFunc(nodes, func(n requeststest.Node) bool { return n.Label == label })
	if i < 0 {
		t.Fatalf("no %q among %+v", label, nodes)
	}
	return nodes[i]
}

// The sheet of a Work in the library reads its files, and of one that
// isn't reads the catalog's release days with nothing Playable. Each Item
// names the active Request the caller made or follows ahead of another's.
func TestSheet(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := requeststest.New(t, requeststest.ShelvesInRoots())
		sam, lin, noor := w.Member(t, "Sam Reed", nil), w.Member(t, "Lin Park", nil), w.Member(t, "Noor Haddad", nil)
		one, many := w.Types(t, sam)
		tin, night := w.Key(t, many, "The Tin Signal"), w.Key(t, one, "Nightfall")
		rec := w.Record(t, many.ID, tin)
		s1, s2 := rec.Levels[0], rec.Levels[1]
		carrier := nodeLabeled(t, rec.Items[s1.Key], "Carrier Wave")
		ids := w.Seed(t,
			requeststest.Asked{By: lin, ContentType: many.ID, Key: tin, Label: rec.Label, Items: []requeststest.ItemPick{{Node: carrier, In: &s1}}},
			requeststest.Asked{By: noor, ContentType: many.ID, Key: tin, Label: rec.Label, Levels: []requeststest.Node{s1}},
			requeststest.Asked{By: sam, ContentType: many.ID, Key: tin, Label: rec.Label, Levels: []requeststest.Node{s2}},
			requeststest.Asked{By: sam, ContentType: one.ID, Key: night, Label: "Nightfall"},
		)
		noors, sams, samsNight := ids[1], ids[2], ids[3]
		if a := w.Call(t, sam, http.MethodPut, mine+"/"+noors+"/following", nil); a.Status != http.StatusNoContent {
			t.Fatalf("Sam following Noor's Request = %d %s, want 204", a.Status, a.Body)
		}
		followed, own := mark{request: noors, following: true}, mark{request: sams, mine: true}
		for _, c := range []struct {
			name      string
			ct        requeststest.Type
			key       string
			inLibrary bool
			levels    int
			items     map[string]mark
			day       string
		}{
			{"a series on the shelf", many, tin, true, 2, map[string]mark{
				"Static":       {true, followed.request, false, true},
				"Carrier Wave": followed,
				"Dead Air":     {true, own.request, true, false},
				"Sign Off":     {true, own.request, true, false},
			}, ""},
			{"a movie not in the library", one, night, false, 0, map[string]mark{"Nightfall": {request: samsNight, mine: true}}, "1998-10-30"},
		} {
			got := requeststest.Decode[sheet](t, w.Call(t, sam, http.MethodGet, "/api/v1/account/requests/catalog/"+c.ct.ID+"/"+url.PathEscape(c.key), nil), http.StatusOK)
			if (got.WorkID != nil) != c.inLibrary || got.Grows != (c.ct.Items == "many") || len(got.Levels) != c.levels || len(got.items()) != len(c.items) {
				t.Errorf("%s: the sheet reads %+v, want in the library %v and %d levels holding %v", c.name, got, c.inLibrary, c.levels, c.items)
				continue
			}
			for _, it := range got.items() {
				if want, ok := c.items[it.Label]; !ok || !it.reads(want, c.inLibrary, c.day) {
					t.Errorf("%s: %s reads %+v, want %+v, released, monitored only in the library, released on %q", c.name, it.Label, it, want, c.day)
				}
			}
		}
	})
}
