package requestsapi_test

import (
	"encoding/json"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/jatassi/slipstream/fakes/fault"
	"github.com/jatassi/slipstream/fakes/scenario"
	"github.com/jatassi/slipstream/internal/history/entry"
	"github.com/jatassi/slipstream/internal/requests/requeststest"
)

// quiet turns Backlog search and RSS sync off, so a search a Work reads
// is one an approval queued.
func quiet(s *scenario.Scenario) {
	off := false
	s.Library.AutomaticSearch = &scenario.LibraryAutomaticSearch{BacklogSearch: &off, RSSSync: &off}
}

// as is who calls: a signed-in Person, or the API key when nil.
type as struct {
	p *requeststest.Person
}

func (a as) call(t *testing.T, w *requeststest.World, method, path string, body any) requeststest.Answer {
	t.Helper()
	if a.p == nil {
		return w.Keyed(t, method, path, body)
	}
	return w.Call(t, *a.p, method, path, body)
}

// subject is who History names for a.
func (a as) subject() string {
	if a.p == nil {
		return entry.Actor{APIKey: true}.Subject()
	}
	return entry.Actor{Name: a.p.Name}.Subject()
}

type problem struct {
	Code   string `json:"code"`
	Errors []struct {
		Location string `json:"location"`
	} `json:"errors"`
}

func codeOf(t *testing.T, a requeststest.Answer) string {
	t.Helper()
	var p problem
	if err := json.Unmarshal([]byte(a.Body), &p); err != nil {
		t.Fatalf("answered %d %s: %v", a.Status, a.Body, err)
	}
	return p.Code
}

// held is what the library holds of contentType's key: whether it is in
// the library, its id, and the keys of its monitored Items, sorted.
type held struct {
	in        bool
	id        string
	monitored []string
}

func heldOf(t *testing.T, w *requeststest.World, contentType, key string) held {
	t.Helper()
	p := requeststest.Decode[struct {
		InLibrary bool `json:"inLibrary"`
		Work      struct {
			ID    string `json:"id"`
			Items []struct {
				Key       string `json:"key"`
				Monitored bool   `json:"monitored"`
			} `json:"items"`
		} `json:"work"`
	}](t, w.Keyed(t, http.MethodGet, "/api/v1/content-types/"+contentType+"/catalog/"+key, nil), http.StatusOK)
	h := held{in: p.InLibrary, monitored: []string{}}
	if !p.InLibrary {
		return h
	}
	h.id = p.Work.ID
	for _, it := range p.Work.Items {
		if it.Monitored {
			h.monitored = append(h.monitored, it.Key)
		}
	}
	slices.Sort(h.monitored)
	return h
}

// typeIDs is the id of the World's Content Type whose Works hold one
// Item, and of the one whose Works hold many.
func typeIDs(t *testing.T, w *requeststest.World, by requeststest.Person) (one, many string) {
	t.Helper()
	o, m := w.Types(t, by)
	return o.ID, m.ID
}

// queued is whether a search for Work id is queued, running or done.
func queued(t *testing.T, w *requeststest.World, id string) bool {
	t.Helper()
	s := requeststest.Decode[struct {
		Groups []struct {
			State  string     `json:"state"`
			LastAt *time.Time `json:"lastSearchedAt"`
		} `json:"groups"`
	}](t, w.Keyed(t, http.MethodGet, "/api/v1/works/"+id+"/searching", nil), http.StatusOK)
	return slices.ContainsFunc(s.Groups, func(g struct {
		State  string     `json:"state"`
		LastAt *time.Time `json:"lastSearchedAt"`
	}) bool {
		return g.State != "idle" || g.LastAt != nil
	})
}

type recorded struct {
	kind  string
	lines []string
}

// historySince is each History entry after the first before of them,
// oldest first, with its lines.
func historySince(t *testing.T, w *requeststest.World, before int) []recorded {
	t.Helper()
	page := requeststest.Decode[struct {
		Entries []struct {
			ID   int64  `json:"id"`
			Kind string `json:"kind"`
		} `json:"entries"`
	}](t, w.Keyed(t, http.MethodGet, "/api/v1/history", nil), http.StatusOK)
	fresh := page.Entries[:len(page.Entries)-before]
	out := make([]recorded, len(fresh))
	for i, e := range fresh {
		one := requeststest.Decode[struct {
			Lines []string `json:"lines"`
		}](t, w.Keyed(t, http.MethodGet, "/api/v1/history/"+jsonInt(e.ID)+"?zone=UTC", nil), http.StatusOK)
		out[len(fresh)-1-i] = recorded{kind: e.Kind, lines: one.Lines}
	}
	return out
}

func jsonInt(n int64) string { return strconv.FormatInt(n, 10) }

// kindsBy is the kind of each Requests and Works entry, sorted, and
// whether every Requests entry names by as who acted.
func kindsBy(rs []recorded, by string) ([]string, bool) {
	kinds := []string{}
	all := true
	for _, r := range rs {
		switch {
		case strings.HasPrefix(r.kind, "request_"):
			all = all && slices.ContainsFunc(r.lines, func(l string) bool { return strings.HasPrefix(l, by+" ") })
		case !strings.HasPrefix(r.kind, "works_"):
			continue
		}
		kinds = append(kinds, r.kind)
	}
	slices.Sort(kinds)
	return kinds, all
}

// uncached turns the metadata cache off, so each Prepare fetches.
func uncached(t *testing.T, w *requeststest.World) {
	t.Helper()
	if a := w.Keyed(t, http.MethodPatch, "/api/v1/metadata/settings", map[string]any{"values": map[string]int{"metadata.cacheFor": 0}}); a.Status != http.StatusOK {
		t.Fatalf("turning the metadata cache off = %d %s", a.Status, a.Body)
	}
}

// stageOf is Request id's stage, or the code its read answers.
func stageOf(t *testing.T, w *requeststest.World, id string) string {
	t.Helper()
	a := w.Keyed(t, http.MethodGet, "/api/v1/requests/"+id, nil)
	if a.Status != http.StatusOK {
		return codeOf(t, a)
	}
	return requeststest.Decode[struct {
		Stage string `json:"stage"`
	}](t, a, http.StatusOK).Stage
}

// refused is whether a is a status problem with code, its first error at
// location when location isn't empty.
func refused(t *testing.T, a requeststest.Answer, status int, code, location string) bool {
	t.Helper()
	if a.Status != status {
		return false
	}
	var p problem
	if err := json.Unmarshal([]byte(a.Body), &p); err != nil {
		t.Fatalf("answered %d %s: %v", a.Status, a.Body, err)
	}
	return p.Code == code && (location == "" || (len(p.Errors) == 1 && p.Errors[0].Location == location))
}

// keysIn is the keys of record's Items in levels, sorted, or of its
// Items in no level when levels is nil.
func keysIn(r requeststest.Record, levels []requeststest.Node) []string {
	keys := []string{}
	for _, it := range r.Loose {
		if levels == nil {
			keys = append(keys, it.Key)
		}
	}
	for _, l := range levels {
		for _, it := range r.Items[l.Key] {
			keys = append(keys, it.Key)
		}
	}
	slices.Sort(keys)
	return keys
}

// itemPicksOf is every Item of r in a level as a pick.
func itemPicksOf(r requeststest.Record) []requeststest.ItemPick {
	var out []requeststest.ItemPick
	for _, l := range r.Levels {
		for _, it := range r.Items[l.Key] {
			out = append(out, requeststest.ItemPick{Node: it, In: &l})
		}
	}
	return out
}

type action struct {
	name   string
	method string
	path   string
	body   any
}

func (d action) on(t *testing.T, w *requeststest.World, by as, id string) requeststest.Answer {
	t.Helper()
	return by.call(t, w, d.method, "/api/v1/requests/"+id+d.path, d.body)
}

var (
	approve = action{"approve", http.MethodPost, "/approve", map[string]any{}}
	byHand  = action{"by hand", http.MethodPost, "/approve", map[string]any{"search": "by-hand"}}
	deny    = action{"deny", http.MethodPost, "/deny", map[string]any{"reason": "Already on disc"}}
	del     = action{"delete", http.MethodDelete, "", nil}
)

// decision is one Admin action on a Request in one state and what it
// leaves.
type decision struct {
	state     string
	ask       requeststest.Asked
	do        action
	by        as
	status    int
	code      string
	readBack  string
	monitored []string
	searched  bool
	history   []string
}

func (c decision) check(t *testing.T, w *requeststest.World, id string) {
	t.Helper()
	name := c.state + " " + c.do.name
	before := len(w.History(t))
	if a := c.do.on(t, w, c.by, id); a.Status != c.status || (c.code != "" && codeOf(t, a) != c.code) {
		t.Errorf("%s: answered %d %s, want %d %s", name, a.Status, a.Body, c.status, c.code)
	}
	w.Settled(t)
	if got := stageOf(t, w, id); got != c.readBack {
		t.Errorf("%s: the Request reads %s, want %s", name, got, c.readBack)
	}
	h := heldOf(t, w, c.ask.ContentType, c.ask.Key)
	want := c.monitored
	if want == nil {
		want = []string{}
	}
	if h.in != (c.monitored != nil) || !slices.Equal(h.monitored, want) {
		t.Errorf("%s: the library holds the Work %v, monitoring %v, want %v and %v", name, h.in, h.monitored, c.monitored != nil, want)
	}
	if h.in && queued(t, w, h.id) != c.searched {
		t.Errorf("%s: searched = %v, want %v", name, !c.searched, c.searched)
	}
	kinds, named := kindsBy(historySince(t, w, before), c.by.subject())
	if !slices.Equal(kinds, c.history) || !named {
		t.Errorf("%s: History recorded %v naming %q %v, want %v", name, kinds, c.by.subject(), named, c.history)
	}
}

// Each Admin action over each decision a Request can be in: what it
// answers, the Request read back, what the library holds and searches,
// and History with who acted.
func TestApproveDenyDeleteAndByHandOverEachDecision(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := requeststest.New(t, quiet)
		ada := w.Admin(t, "Ada Okafor")
		one, many := typeIDs(t, w, ada)
		sam := w.Member(t, "Sam Reed", nil)
		key := as{}
		admin := as{&ada}
		feature := func(k string) requeststest.Asked {
			return requeststest.Asked{By: sam, ContentType: one, Key: k, Label: w.Record(t, one, k).Label}
		}
		whole := func(k string) []string { return keysIn(w.Record(t, one, k), nil) }
		const boxedKey = "9100201"
		boxed := w.Record(t, many, boxedKey)
		episodes := itemPicksOf(boxed)
		all := keysIn(boxed, boxed.Levels)
		episode := func(i int) requeststest.Asked {
			return requeststest.Asked{By: sam, ContentType: many, Key: boxedKey, Label: boxed.Label, Items: episodes[i : i+1]}
		}
		cases := []decision{
			{"pending", feature("9000101"), approve, admin, 200, "", "searching", whole("9000101"), true, []string{"request_approved", "works_added"}},
			{"pending", feature("9000001"), byHand, key, 200, "", "searching", whole("9000001"), false, []string{"request_approved", "works_added"}},
			{"pending", feature("9000102"), deny, admin, 204, "", "denied", nil, false, []string{"request_denied"}},
			{"pending", feature("9000103"), del, key, 204, "", "not_found", nil, false, []string{"request_deleted"}},
			{"approved", episode(0), approve, admin, 409, "not_pending", "searching", all, true, nil},
			{"approved", episode(1), byHand, key, 409, "not_pending", "searching", all, true, nil},
			{"approved", episode(2), deny, admin, 409, "not_pending", "searching", all, true, nil},
			{"approved", episode(3), del, key, 204, "", "not_found", all, true, []string{"request_deleted"}},
			{"denied", feature("9000104"), approve, admin, 409, "not_pending", "denied", nil, false, nil},
			{"denied", feature("9000104"), byHand, key, 409, "not_pending", "denied", nil, false, nil},
			{"denied", feature("9000104"), deny, admin, 409, "not_pending", "denied", nil, false, nil},
			{"denied", feature("9000104"), del, admin, 204, "", "not_found", nil, false, []string{"request_deleted"}},
			{"deleted", feature("9000105"), approve, admin, 404, "not_found", "not_found", nil, false, nil},
			{"deleted", feature("9000105"), byHand, key, 404, "not_found", "not_found", nil, false, nil},
			{"deleted", feature("9000105"), deny, admin, 404, "not_found", "not_found", nil, false, nil},
			{"deleted", feature("9000105"), del, key, 404, "not_found", "not_found", nil, false, nil},
		}
		asks := make([]requeststest.Asked, len(cases))
		for i, c := range cases {
			asks[i] = c.ask
		}
		ids := w.Seed(t, asks...)
		into := map[string]action{"approved": approve, "denied": deny, "deleted": del}
		for i, c := range cases {
			if to, ok := into[c.state]; ok {
				if a := to.on(t, w, admin, ids[i]); a.Status >= 300 {
					t.Fatalf("making %s %s = %d %s", c.ask.Key, c.state, a.Status, a.Body)
				}
			}
		}
		w.Settled(t)
		for i, c := range cases {
			c.check(t, w, ids[i])
		}
	})
}

// Approving to search by hand answers only the released Items for Manual
// search, though it monitors an episode that airs in 2099 too.
func TestApproveToSearchByHandAnswersOnlyReleasedItems(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := requeststest.New(t, quiet, func(s *scenario.Scenario) {
			for i := range s.TVDB.Series {
				if s.TVDB.Series[i].ID == 9100202 {
					last := &s.TVDB.Series[i].Seasons[len(s.TVDB.Series[i].Seasons)-1]
					last.Episodes = append(last.Episodes, scenario.TVDBEpisode{ID: 9220206, Number: 6, Name: "Meridian", Aired: "2099-01-01"})
				}
			}
		})
		ada := w.Admin(t, "Ada Okafor")
		_, many := typeIDs(t, w, ada)
		const brass = "9100202"
		r := w.Record(t, many, brass)
		ids := w.Seed(t, requeststest.Asked{By: w.Member(t, "Lin Park", nil), ContentType: many, Key: brass, Label: r.Label, Levels: r.Levels})
		done := requeststest.Decode[struct {
			ItemIDs []string `json:"itemIds"`
		}](t, w.Call(t, ada, http.MethodPost, "/api/v1/requests/"+ids[0]+"/approve", map[string]any{"search": "by-hand"}), http.StatusOK)
		w.Settled(t)
		if h := heldOf(t, w, many, brass); len(h.monitored) != 3 || len(done.ItemIDs) != 2 {
			t.Errorf("the approval monitors %v and answers %d Items for Manual search, want 3 monitored and the 2 released", h.monitored, len(done.ItemIDs))
		}
	})
}

// An approval keeps only the picks the Admin left, with a note on the
// rest; one that keeps none, names a pick the Request lacks or chooses a
// Profile for a Work already in the library is refused. The approval
// sheet's detail follows the Work into the library.
func TestApproveWithATrimAndTheDetailBeforeAndAfter(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := requeststest.New(t, quiet)
		ada := w.Admin(t, "Ada Okafor")
		_, many := typeIDs(t, w, ada)
		lin := w.Member(t, "Lin Park", nil)
		const brass = "9100202"
		r := w.Record(t, many, brass)
		ids := w.Seed(t, requeststest.Asked{By: lin, ContentType: many, Key: brass, Label: r.Label, Levels: r.Levels})
		path := "/api/v1/requests/" + ids[0]
		type detail struct {
			InLibrary   bool `json:"inLibrary"`
			SearchItems int  `json:"searchItems"`
			Defaults    struct {
				ProfileID *string `json:"profileId"`
				RootID    *string `json:"rootId"`
			} `json:"defaults"`
			Work *struct {
				ProfileID *string `json:"profileId"`
				RootID    *string `json:"rootId"`
			} `json:"work"`
			Reason string `json:"reason"`
			Picks  struct {
				Levels []struct {
					Key string `json:"key"`
				} `json:"levels"`
			} `json:"picks"`
		}
		d := requeststest.Decode[detail](t, w.Call(t, ada, http.MethodGet, path, nil), http.StatusOK)
		every := len(keysIn(r, r.Levels))
		if d.InLibrary || d.Work != nil || d.SearchItems != every || d.Defaults.ProfileID == nil || d.Defaults.RootID == nil {
			t.Fatalf("the detail before approval reads %+v, want a Work not in the library with defaults and %d Items to search", d, every)
		}
		kept := r.Levels[0]
		keepFirst := map[string]any{"levels": []string{kept.Key}, "items": []string{}}
		refusals := []struct {
			name     string
			body     map[string]any
			status   int
			code     string
			location string
		}{
			{"keeps nothing", map[string]any{"picks": map[string]any{"levels": []string{}, "items": []string{}}}, 422, "invalid", "body.picks"},
			{"keeps a pick it lacks", map[string]any{"picks": map[string]any{"levels": []string{kept.Key}, "items": []string{r.Items[kept.Key][0].Key}}}, 422, "not_a_pick", ""},
		}
		for _, c := range refusals {
			if a := w.Call(t, ada, http.MethodPost, path+"/approve", c.body); !refused(t, a, c.status, c.code, c.location) {
				t.Errorf("an approval that %s = %d %s, want %d %s at %q", c.name, a.Status, a.Body, c.status, c.code, c.location)
			}
		}
		done := requeststest.Decode[struct {
			WorkID  string   `json:"workId"`
			ItemIDs []string `json:"itemIds"`
		}](t, w.Call(t, ada, http.MethodPost, path+"/approve", map[string]any{"picks": keepFirst, "reason": "Season 2 isn't out on disc"}), http.StatusOK)
		w.Settled(t)
		want := keysIn(r, r.Levels[:1])
		if h := heldOf(t, w, many, brass); h.id != done.WorkID || !slices.Equal(h.monitored, want) || len(done.ItemIDs) != len(want) {
			t.Errorf("the approval monitors %v of Work %s answering %d Items, want %v of %s", h.monitored, h.id, len(done.ItemIDs), want, done.WorkID)
		}
		d = requeststest.Decode[detail](t, w.Call(t, ada, http.MethodGet, path, nil), http.StatusOK)
		if !d.InLibrary || d.Work == nil || d.Work.ProfileID == nil || d.Work.RootID == nil || len(d.Picks.Levels) != 1 || d.Picks.Levels[0].Key != kept.Key || d.Reason == "" || d.SearchItems != len(want) {
			t.Errorf("the detail after approval reads %+v, want the Work in the library, its placement, the kept level and the note", d)
		}
		again := w.Seed(t, requeststest.Asked{By: lin, ContentType: many, Key: brass, Label: r.Label, Levels: r.Levels[1:]})
		profile := *d.Work.ProfileID
		if a := w.Call(t, ada, http.MethodPost, "/api/v1/requests/"+again[0]+"/approve", map[string]any{"profileId": profile}); a.Status != 422 || codeOf(t, a) != "not_new" {
			t.Errorf("an approval choosing a Profile for a Work in the library = %d %s, want 422 not_new", a.Status, a.Body)
		}
	})
}

// Two approvals of one new Work whose catalog fetches overlap add it once,
// and each monitors and searches its own picks.
func TestConcurrentApproveOfOneNewWork(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := requeststest.New(t, quiet)
		uncached(t, w)
		ada := w.Admin(t, "Ada Okafor")
		_, many := typeIDs(t, w, ada)
		lin := w.Member(t, "Lin Park", nil)
		noor := w.Member(t, "Noor Haddad", nil)
		const tin = "9100201"
		r := w.Record(t, many, tin)
		ids := w.Seed(t,
			requeststest.Asked{By: lin, ContentType: many, Key: tin, Label: r.Label, Levels: r.Levels[:1]},
			requeststest.Asked{By: noor, ContentType: many, Key: tin, Label: r.Label, Levels: r.Levels[1:2]},
		)
		if _, err := w.Faults().Set(fault.Rule{ID: "hold", Target: "tvdb", Params: map[string]string{"id": tin}, Fault: fault.Delay(5 * time.Second)}); err != nil {
			t.Fatal(err)
		}
		before := len(w.History(t))
		answers := make([]requeststest.Answer, len(ids))
		var wg sync.WaitGroup
		for i, id := range ids {
			wg.Go(func() {
				answers[i] = w.Call(t, ada, http.MethodPost, "/api/v1/requests/"+id+"/approve", map[string]any{})
			})
		}
		wg.Wait()
		works := map[string]bool{}
		for _, a := range answers {
			works[requeststest.Decode[struct {
				WorkID string `json:"workId"`
			}](t, a, http.StatusOK).WorkID] = true
		}
		w.Settled(t)
		want := keysIn(r, r.Levels[:2])
		h := heldOf(t, w, many, tin)
		if len(works) != 1 || !works[h.id] || !slices.Equal(h.monitored, want) || !queued(t, w, h.id) {
			t.Errorf("the approvals answered Works %v, and the library holds %s monitoring %v, want one Work monitoring %v and searched", works, h.id, h.monitored, want)
		}
		kinds, _ := kindsBy(historySince(t, w, before), "")
		if want := []string{"request_approved", "request_approved", "works_added"}; !slices.Equal(kinds, want) {
			t.Errorf("History recorded %v, want %v", kinds, want)
		}
	})
}

// outcomesOf is each outcome a batch answered, failing t when an answer
// isn't for the id asked in its place.
func outcomesOf(t *testing.T, a requeststest.Answer, ids []string) []string {
	t.Helper()
	got := requeststest.Decode[struct {
		Results []struct {
			ID      string `json:"id"`
			Outcome string `json:"outcome"`
		} `json:"results"`
	}](t, a, http.StatusOK)
	out := make([]string, len(got.Results))
	for i, r := range got.Results {
		if i >= len(ids) || r.ID != ids[i] {
			t.Errorf("a batch answered %s at %d, want %v in order", r.ID, i, ids)
		}
		out[i] = r.Outcome
	}
	return out
}

// unreachableDetail fails t unless the detail of Request id, whose
// catalog fails, answers catalog_unreachable.
func unreachableDetail(t *testing.T, w *requeststest.World, ada requeststest.Person, id string) {
	t.Helper()
	if a := w.Call(t, ada, http.MethodGet, "/api/v1/requests/"+id, nil); !refused(t, a, http.StatusBadGateway, "catalog_unreachable", "") {
		t.Errorf("the detail of a Request whose catalog fails = %d %s, want 502 catalog_unreachable", a.Status, a.Body)
	}
}

// A batch answers one outcome per id, in the order asked, and a catalog
// that fails for one Work costs only that Work's Requests.
func TestBatchesAnswerAnOutcomePerID(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := requeststest.New(t, quiet)
		ada := w.Admin(t, "Ada Okafor")
		one, _ := typeIDs(t, w, ada)
		sam := w.Member(t, "Sam Reed", nil)
		uncached(t, w)
		asked := func(k string) requeststest.Asked {
			return requeststest.Asked{By: sam, ContentType: one, Key: k, Label: "Feature " + k}
		}
		const failing = "9000102"
		ids := w.Seed(t, asked("9000101"), asked(failing), asked(failing), asked("9000001"), asked("9000103"), asked("9000104"), asked("9000105"))
		lands, fails, failsToo, approvedFirst, denies, approvedToo, deletes := ids[0], ids[1], ids[2], ids[3], ids[4], ids[5], ids[6]
		const unknown = "0199f3c0-1111-7000-8000-00000000abcd"
		for _, id := range []string{approvedFirst, approvedToo} {
			if a := w.Call(t, ada, http.MethodPost, "/api/v1/requests/"+id+"/approve", map[string]any{}); a.Status != http.StatusOK {
				t.Fatalf("approving %s = %d %s", id, a.Status, a.Body)
			}
		}
		if _, err := w.Faults().Set(fault.Rule{ID: "down", Target: "tmdb", Params: map[string]string{"id": failing}, Fault: fault.Status{Code: http.StatusServiceUnavailable}}); err != nil {
			t.Fatal(err)
		}
		unreachableDetail(t, w, ada, fails)
		cases := []struct {
			path string
			ids  []string
			want []string
		}{
			{"/approve", []string{lands, fails, approvedFirst, unknown, failsToo}, []string{"approved", "catalog_unreachable", "not_pending", "not_found", "catalog_unreachable"}},
			{"/deny", []string{denies, approvedToo, unknown, denies}, []string{"denied", "not_pending", "not_found", "not_pending"}},
			{"/delete", []string{denies, deletes, unknown}, []string{"deleted", "deleted", "not_found"}},
		}
		for _, c := range cases {
			body := map[string]any{"ids": c.ids}
			if c.path == "/deny" {
				body["reason"] = "Already on disc"
			}
			if got := outcomesOf(t, w.Call(t, ada, http.MethodPost, "/api/v1/requests"+c.path, body), c.ids); !slices.Equal(got, c.want) {
				t.Errorf("%s answered %v, want %v", c.path, got, c.want)
			}
		}
		w.Faults().Clear("down")
		w.Settled(t)
		reads := map[string]string{lands: "searching", fails: "pending", failsToo: "pending", denies: "not_found", deletes: "not_found"}
		for id, want := range reads {
			if got := stageOf(t, w, id); got != want {
				t.Errorf("Request %s reads %s, want %s", id, got, want)
			}
		}
	})
}
