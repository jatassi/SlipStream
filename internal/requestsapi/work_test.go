package requestsapi_test

import (
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/jatassi/slipstream/fakes/scenario"
	"github.com/jatassi/slipstream/internal/requests/requeststest"
)

type workItem struct {
	Label      string   `json:"label"`
	Code       string   `json:"code"`
	Playable   bool     `json:"playable"`
	Released   bool     `json:"released"`
	ReleaseDay *string  `json:"releaseDay"`
	Cuts       []string `json:"cuts"`
	Request    *struct {
		ID        string  `json:"id"`
		Mine      bool    `json:"mine"`
		Following bool    `json:"following"`
		Requester *string `json:"requester"`
	} `json:"request"`
}

type memberWork struct {
	InLibrary bool `json:"inLibrary"`
	Grows     bool `json:"grows"`
	Fields    []struct {
		Key string `json:"key"`
	} `json:"fields"`
	Standing struct {
		Ready struct {
			Released int `json:"released"`
			Playable int `json:"playable"`
		} `json:"ready"`
	} `json:"standing"`
	Levels []struct {
		Items []workItem `json:"items"`
	} `json:"levels"`
	Items    []workItem `json:"items"`
	Requests []struct {
		ID string `json:"id"`
	} `json:"requests"`
}

func (w memberWork) items() []workItem {
	out := w.Items
	for _, l := range w.Levels {
		out = append(out, l.Items...)
	}
	return out
}

// mark is what a Work's Item should read: its code, whether it is
// Playable, its cuts, and the Request naming it, "" for none, with its
// requester.
type mark struct {
	code            string
	playable        bool
	cuts            string
	request         string
	mine, following bool
	requester       string
}

func (it workItem) mark() mark {
	m := mark{code: it.Code, playable: it.Playable, cuts: strings.Join(it.Cuts, ",")}
	if r := it.Request; r != nil {
		m.request, m.mine, m.following, m.requester = r.ID, r.Mine, r.Following, deref(r.Requester)
	}
	return m
}

func workPath(ct, key string) string {
	return "/api/v1/account/works/" + ct + "/" + url.PathEscape(key)
}

func nodeLabeled(t *testing.T, nodes []requeststest.Node, label string) requeststest.Node {
	t.Helper()
	i := slices.IndexFunc(nodes, func(n requeststest.Node) bool { return n.Label == label })
	if i < 0 {
		t.Fatalf("no %q among %+v", label, nodes)
	}
	return nodes[i]
}

// extendedLanterns shelves an Extended cut of Lanterns at Low Tide beside
// its standard one.
func extendedLanterns(s *scenario.Scenario) {
	for i, f := range s.Library.Folders {
		if f.Folder != "shelf-movies" {
			continue
		}
		cut := f.Files[0]
		cut.Path = strings.Replace(cut.Path, ".mkv", " {edition-Extended}.mkv", 1)
		s.Library.Folders[i].Files = append(s.Library.Folders[i].Files, cut)
	}
}

// workRow is a Work's page as as reads it: whether the library holds it,
// its levels, its released and ready Items, the active Requests on it,
// each Item's mark, and the day each Item came out unless day is "".
type workRow struct {
	name      string
	as        requeststest.Person
	ct        requeststest.Type
	key       string
	inLibrary bool
	levels    int
	released  int
	playable  int
	requests  []string
	items     map[string]mark
	day       string
}

func (c workRow) check(t *testing.T, w *requeststest.World) {
	t.Helper()
	got := requeststest.Decode[memberWork](t, w.Call(t, c.as, http.MethodGet, workPath(c.ct.ID, c.key), nil), http.StatusOK)
	var requests []string
	for _, r := range got.Requests {
		requests = append(requests, r.ID)
	}
	if got.InLibrary != c.inLibrary || got.Grows != (c.ct.Items == "many") || len(got.Levels) != c.levels || len(got.items()) != len(c.items) ||
		got.Standing.Ready.Released != c.released || got.Standing.Ready.Playable != c.playable || !slices.Equal(requests, c.requests) {
		t.Errorf("%s: reads %+v, want in the library %v, %d levels holding %v, %d of %d released Items ready and Requests %v", c.name, got, c.inLibrary, c.levels, c.items, c.playable, c.released, c.requests)
		return
	}
	for _, f := range got.Fields {
		if strings.HasSuffix(f.Key, "_id") {
			t.Errorf("%s: carries the Admin's field %s", c.name, f.Key)
		}
	}
	for _, it := range got.items() {
		onDay := c.day == "" || it.ReleaseDay != nil && *it.ReleaseDay == c.day
		if want, ok := c.items[it.Label]; !ok || it.mark() != want || !it.Released || !onDay {
			t.Errorf("%s: %s reads %+v, want %+v, released on %q", c.name, it.Label, it.mark(), want, c.day)
		}
	}
}

// A Member's read of a Work in the library reads its files, and of one
// that isn't reads the catalog's release days with nothing Playable. Each
// Item reads its code, "S02E05", or its position when the type places
// none, and names the active Request the caller made or follows ahead of
// another's, with its requester, and its cuts beyond the standard one.
// Fields placed for Admins under Details are left out. A key the catalog
// lacks is not_found and a type Members can't request not_requestable.
func TestMemberWork(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := requeststest.New(t, extendedLanterns, requeststest.ShelvesInRoots())
		sam, lin, noor := w.Member(t, "Sam Reed", nil), w.Member(t, "Lin Park", nil), w.Member(t, "Noor Haddad", nil)
		one, many := w.Types(t, sam)
		tin, night, lanterns := w.Key(t, many, "The Tin Signal"), w.Key(t, one, "Nightfall"), w.Key(t, one, "Lanterns at Low Tide")
		rec := w.Record(t, many.ID, tin)
		s1, s2 := rec.Levels[0], rec.Levels[1]
		carrier := nodeLabeled(t, rec.Items[s1.Key], "Carrier Wave")
		ids := w.Seed(t,
			requeststest.Asked{By: lin, ContentType: many.ID, Key: tin, Label: rec.Label, Items: []requeststest.ItemPick{{Node: carrier, In: &s1}}},
			requeststest.Asked{By: noor, ContentType: many.ID, Key: tin, Label: rec.Label, Levels: []requeststest.Node{s1}},
			requeststest.Asked{By: sam, ContentType: many.ID, Key: tin, Label: rec.Label, Levels: []requeststest.Node{s2}},
			requeststest.Asked{By: sam, ContentType: one.ID, Key: night, Label: "Nightfall"},
		)
		lins, noors, sams, samsNight := ids[0], ids[1], ids[2], ids[3]
		for _, f := range []struct {
			who requeststest.Person
			id  string
		}{{sam, noors}, {lin, sams}} {
			if a := w.Call(t, f.who, http.MethodPut, mine+"/"+f.id+"/following", nil); a.Status != http.StatusNoContent {
				t.Fatalf("%s following %s = %d %s, want 204", f.who.Name, f.id, a.Status, a.Body)
			}
		}
		samsFor := func(code string, mine, following bool) mark {
			return mark{code: code, playable: true, request: sams, mine: mine, following: following, requester: "Sam Reed"}
		}
		tinRequests := []string{lins, noors, sams}
		for _, c := range []workRow{
			{"a series on the shelf", sam, many, tin, true, 2, 4, 3, tinRequests, map[string]mark{
				"Static":       {code: "S01E01", playable: true, request: noors, following: true, requester: "Noor Haddad"},
				"Carrier Wave": {code: "S01E02", request: noors, following: true, requester: "Noor Haddad"},
				"Dead Air":     samsFor("S02E05", true, false),
				"Sign Off":     samsFor("S02E06", true, false),
			}, ""},
			{"the same as Lin reads it", lin, many, tin, true, 2, 4, 3, tinRequests, map[string]mark{
				"Static":       {code: "S01E01", playable: true, request: noors, requester: "Noor Haddad"},
				"Carrier Wave": {code: "S01E02", request: lins, mine: true, requester: "Lin Park"},
				"Dead Air":     samsFor("S02E05", false, true),
				"Sign Off":     samsFor("S02E06", false, true),
			}, ""},
			{"a movie on the shelf in two cuts", sam, one, lanterns, true, 0, 1, 1, nil, map[string]mark{"Lanterns at Low Tide": {code: "1", playable: true, cuts: "Extended"}}, ""},
			{"a movie not in the library", sam, one, night, false, 0, 0, 0, []string{samsNight}, map[string]mark{"Nightfall": {code: "1", request: samsNight, mine: true, requester: "Sam Reed"}}, "1998-10-30"},
		} {
			c.check(t, w)
		}
		for _, c := range []struct {
			name, ct, key string
			status        int
			code          string
		}{
			{"a key the catalog lacks", one.ID, "99999999", http.StatusNotFound, "not_found"},
			{"a type Members can't request", "shelf", lanterns, http.StatusUnprocessableEntity, "not_requestable"},
		} {
			if a := w.Call(t, sam, http.MethodGet, workPath(c.ct, c.key), nil); a.Status != c.status || refusalOf(t, a).Code != c.code {
				t.Errorf("%s: answered %d %s, want %d %s", c.name, a.Status, a.Body, c.status, c.code)
			}
		}
	})
}

// A Member's Request names, to its requester alone, who it passes to on a
// cancel and how it was approved, and to whoever made or follows it, the
// Admin who denied it. A create refused because another Request already
// names the ask says what that Request names.
func TestMemberRequestFacts(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := requeststest.New(t, requeststest.ShelvesInRoots())
		ada := w.Admin(t, "Ada Okafor")
		sam, lin, noor := w.Member(t, "Sam Reed", nil), w.Member(t, "Lin Park", nil), w.Member(t, "Noor Haddad", nil)
		one, many := w.Types(t, sam)
		tin := w.Key(t, many, "The Tin Signal")
		rec := w.Record(t, many.ID, tin)
		s1 := rec.Levels[0]
		carrier := nodeLabeled(t, rec.Items[s1.Key], "Carrier Wave")
		ids := w.Seed(t,
			requeststest.Asked{By: sam, ContentType: many.ID, Key: tin, Label: rec.Label, Items: []requeststest.ItemPick{{Node: carrier, In: &s1}}},
			requeststest.Asked{By: sam, ContentType: one.ID, Key: w.Key(t, one, "Nightfall"), Label: "Nightfall"},
		)
		carriers, nightfall := ids[0], ids[1]
		w.AutoApprove(t, ada, sam, map[string]int{one.ID: 3})
		orchardID := requeststest.Decode[struct {
			Request struct {
				ID string `json:"id"`
			} `json:"request"`
		}](t, w.Call(t, sam, http.MethodPost, mine, asked{ContentType: one.ID, Key: w.Key(t, one, "The Quiet Orchard")}), http.StatusCreated).Request.ID
		for _, step := range []struct {
			who          requeststest.Person
			method, path string
			body         any
		}{
			{lin, http.MethodPut, mine + "/" + carriers + "/following", nil},
			{noor, http.MethodPut, mine + "/" + nightfall + "/following", nil},
			{ada, http.MethodPost, "/api/v1/requests/" + nightfall + "/deny", map[string]string{"reason": "Not this week"}},
		} {
			if a := w.Call(t, step.who, step.method, step.path, step.body); a.Status != http.StatusNoContent {
				t.Fatalf("%s %s = %d %s, want 204", step.who.Name, step.path, a.Status, a.Body)
			}
		}
		type facts struct{ followedBy, approval, deniedBy string }
		for _, c := range []struct {
			name string
			as   requeststest.Person
			id   string
			want facts
		}{
			{"Sam's Pending Request Lin follows", sam, carriers, facts{"Lin Park", "null", "null"}},
			{"the same as Lin reads it", lin, carriers, facts{"null", "null", "null"}},
			{"Sam's Request approved within his limit", sam, orchardID, facts{"null", "auto", "null"}},
			{"the same as Lin reads it", lin, orchardID, facts{"null", "null", "null"}},
			{"Sam's denied Request", sam, nightfall, facts{"Noor Haddad", "null", "Ada Okafor"}},
			{"the same as Noor, who follows it, reads it", noor, nightfall, facts{"null", "null", "Ada Okafor"}},
			{"the same as Lin reads it", lin, nightfall, facts{"null", "null", "null"}},
		} {
			got := requeststest.Decode[struct {
				FollowedBy *string `json:"followedBy"`
				Approval   *string `json:"approval"`
				DeniedBy   *string `json:"deniedBy"`
			}](t, w.Call(t, c.as, http.MethodGet, mine+"/"+c.id, nil), http.StatusOK)
			if f := (facts{deref(got.FollowedBy), deref(got.Approval), deref(got.DeniedBy)}); f != c.want {
				t.Errorf("%s: reads %+v, want %+v", c.name, f, c.want)
			}
		}
		a := w.Call(t, noor, http.MethodPost, mine, asked{ContentType: many.ID, Key: tin, Levels: []string{s1.Key}})
		got := requeststest.Decode[struct {
			Code     string `json:"code"`
			Requests []struct {
				ID     string `json:"id"`
				Covers struct {
					Levels []struct {
						Label string `json:"label"`
					} `json:"levels"`
					Items []struct {
						Label string `json:"label"`
					} `json:"items"`
				} `json:"covers"`
			} `json:"requests"`
		}](t, a, http.StatusConflict)
		if len(got.Requests) != 1 || got.Requests[0].ID != carriers || len(got.Requests[0].Covers.Levels) != 0 ||
			len(got.Requests[0].Covers.Items) != 1 || got.Requests[0].Covers.Items[0].Label != carrier.Label {
			t.Errorf("Noor requesting %s refused naming %+v, want Sam's Request covering %s alone", s1.Label, got, carrier.Label)
		}
	})
}
