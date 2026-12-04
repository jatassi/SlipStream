package requestsapi_test

import (
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/jatassi/slipstream/fakes/fault"
	"github.com/jatassi/slipstream/fakes/scenario"
	"github.com/jatassi/slipstream/fakes/world/sim"
	"github.com/jatassi/slipstream/internal/requests/requeststest"
)

type found struct {
	ContentType string  `json:"contentType"`
	Key         string  `json:"key"`
	Poster      *string `json:"poster"`
	Standing    struct {
		WorkID       *string `json:"workId"`
		Availability string  `json:"availability"`
		Ready        struct {
			Levels []struct {
				Number int `json:"number"`
			} `json:"levels"`
			Items int `json:"items"`
		} `json:"ready"`
		Unreleased bool    `json:"unreleased"`
		ReleaseDay *string `json:"releaseDay"`
		Request    *struct {
			ID         string    `json:"id"`
			Stage      string    `json:"stage"`
			Delayed    bool      `json:"delayed"`
			ReleaseDay *string   `json:"releaseDay"`
			Progress   *struct{} `json:"progress"`
			Gone       bool      `json:"gone"`
			Mine       bool      `json:"mine"`
			Following  bool      `json:"following"`
			Requester  *string   `json:"requester"`
		} `json:"request"`
	} `json:"standing"`
}

type searched struct {
	Results []found  `json:"results"`
	Missing []string `json:"missing"`
}

// stands is what a search result says of where its Work stands: levels
// are the ready levels' numbers, out the day it comes out when it isn't
// out yet, and request is zero when no Request names it.
type stands struct {
	availability string
	held         bool
	levels       string
	items        int
	out          string
	request      brief
}

type brief struct {
	stage                   string
	delayed, progress, gone bool
	mine, following         bool
	releaseDay, requester   string
}

func (f found) stands() stands {
	st := f.Standing
	s := stands{availability: st.Availability, held: st.WorkID != nil, items: st.Ready.Items}
	var levels []string
	for _, l := range st.Ready.Levels {
		levels = append(levels, strconv.Itoa(l.Number))
	}
	s.levels = strings.Join(levels, ",")
	if st.Unreleased {
		s.out = deref(st.ReleaseDay)
	}
	if q := st.Request; q != nil {
		s.request = brief{stage: q.Stage, delayed: q.Delayed, progress: q.Progress != nil, gone: q.Gone, mine: q.Mine, following: q.Following, requester: deref(q.Requester)}
		if q.ReleaseDay != nil {
			s.request.releaseDay = *q.ReleaseDay
		}
	}
	return s
}

func search(t *testing.T, w *requeststest.World, as requeststest.Person, contentType, query string) requeststest.Answer {
	t.Helper()
	q := url.Values{"query": {query}}
	if contentType != "" {
		q.Set("contentType", contentType)
	}
	return w.Call(t, as, http.MethodGet, "/api/v1/account/requests/search?"+q.Encode(), nil)
}

func down(target fault.Target, route string) fault.Rule {
	return fault.Rule{ID: string(target) + "-" + route, Target: target, Route: route, Fault: fault.Status{Code: http.StatusServiceUnavailable}}
}

// The catalogs down: the one-Item type's, TMDB's, and the many-Item
// type's, TVDB's search and the TMDB search it falls back on.
var (
	oneDown  = []fault.Rule{down("tmdb", "search")}
	manyDown = []fault.Rule{down("tvdb", "search"), down("tmdb", "search-tv")}
)

// faulted sets fault rules on the World's fakes.
type faulted struct{ *requeststest.World }

// set sets rules, answering the func that clears them.
func (w faulted) set(t *testing.T, rules []fault.Rule) func() {
	t.Helper()
	for _, r := range rules {
		if _, err := w.Faults().Set(r); err != nil {
			t.Fatal(err)
		}
	}
	return func() {
		for _, r := range rules {
			w.Faults().Clear(r.ID)
		}
	}
}

// Search's catalog additions: two out in 2099, an undated one, and one
// each Member requests.
const comet, farHarbor, undated, mothHollow, emberLane, glassPier, ironBell int64 = 9000301, 9000302, 9000303, 9000304, 9000305, 9000306, 9000307

func searchCatalog(s *scenario.Scenario) {
	for k, title := range map[int64]string{mothHollow: "Moth Hollow", emberLane: "Ember Lane", glassPier: "Glass Pier", ironBell: "Iron Bell"} {
		s.TMDB.Movies = append(s.TMDB.Movies, scenario.Feature(k, title, "2020-06-01", 90*time.Minute))
	}
	s.TMDB.Movies = append(s.TMDB.Movies,
		scenario.Feature(comet, "Paper Comet", "2099-03-14", 95*time.Minute),
		scenario.Feature(farHarbor, "Far Harbor", "2099-03-14", 95*time.Minute),
		scenario.Feature(undated, "Unnamed Lighthouse", "", 90*time.Minute),
	)
}

// searchRow searches query as as, in of alone or with every across every
// type, for the result keyed key, of's first by default, with faults set
// on the catalogs. A status other than 200 answers catalog_unreachable.
type searchRow struct {
	name       string
	as         requeststest.Person
	of         requeststest.Type
	every      bool
	query, key string
	faults     []fault.Rule
	status     int
	missing    []string
	want       stands
}

func (r searchRow) search(t *testing.T, w *requeststest.World) requeststest.Answer {
	t.Helper()
	ct := r.of.ID
	if r.every {
		ct = ""
	}
	return search(t, w, r.as, ct, r.query)
}

func (r searchRow) check(t *testing.T, w *requeststest.World) {
	t.Helper()
	undo := faulted{w}.set(t, r.faults)
	defer undo()
	if r.status != http.StatusOK {
		a := r.search(t, w)
		if got := refusalOf(t, a); a.Status != r.status || got.Code != "catalog_unreachable" {
			t.Errorf("%s: searching %q = %d %s, want %d catalog_unreachable", r.name, r.query, a.Status, got.Code, r.status)
		}
		return
	}
	got := requeststest.Decode[searched](t, r.search(t, w), http.StatusOK)
	if !slices.Equal(got.Missing, r.missing) {
		t.Errorf("%s: searching %q misses %v, want %v", r.name, r.query, got.Missing, r.missing)
	}
	i := slices.IndexFunc(got.Results, func(f found) bool { return f.Key == r.key })
	switch {
	case i < 0:
		t.Errorf("%s: searching %q found %+v, want %s among them", r.name, r.query, got.Results, r.key)
	case got.Results[i].stands() != r.want || got.Results[i].Poster == nil:
		t.Errorf("%s: %s reads %+v with poster %v, want %+v and a poster", r.name, r.key, got.Results[i].stands(), got.Results[i].Poster != nil, r.want)
	}
}

// requester makes Requests of the one-Item type as a Member, and has
// ada decide them.
type requester struct {
	t   *testing.T
	w   *requeststest.World
	ada requeststest.Person
	one requeststest.Type
}

func (q requester) made(p requeststest.Person, k int64) string {
	q.t.Helper()
	return requeststest.Decode[struct {
		Request memberRequest `json:"request"`
	}](q.t, q.w.Call(q.t, p, http.MethodPost, mine, asked{ContentType: q.one.ID, Key: key(k)}), http.StatusCreated).Request.ID
}

// approved is the Work the approval of id put in the library.
func (q requester) approved(id string) string {
	q.t.Helper()
	return deref(requeststest.Decode[struct {
		WorkID *string `json:"workId"`
	}](q.t, q.w.Call(q.t, q.ada, http.MethodPost, "/api/v1/requests/"+id+"/approve", map[string]any{}), http.StatusOK).WorkID)
}

func (q requester) ok(what string, a requeststest.Answer, status int) {
	q.t.Helper()
	if a.Status != status {
		q.t.Fatalf("%s = %d %s, want %d", what, a.Status, a.Body, status)
	}
}

// downloading has sam request The Quiet Orchard, which Ada approves and
// which downloads slowly.
func (q requester) downloading(sam requeststest.Person) {
	q.t.Helper()
	q.w.Pace(q.t, orchard, sim.PayloadSize/600)
	id := q.made(sam, 9000001)
	q.approved(id)
	q.w.Until(q.t, "The Quiet Orchard downloads", 2*time.Minute, func() bool {
		return requeststest.Decode[staged](q.t, q.w.Call(q.t, q.ada, http.MethodGet, "/api/v1/requests/"+id, nil), http.StatusOK).Progress != nil
	})
}

// around has lin request Moth Hollow, which sam follows, and has sam
// request Ember Lane, which Ada denies, Glass Pier, which she approves and
// removes, Iron Bell, which she approves and unmonitors, and Paper Comet,
// which she approves.
func (q requester) around(sam, lin requeststest.Person) {
	q.t.Helper()
	q.ok("Sam following Moth Hollow", q.w.Call(q.t, sam, http.MethodPut, mine+"/"+q.made(lin, mothHollow)+"/following", nil), http.StatusNoContent)
	q.ok("denying Ember Lane", q.w.Call(q.t, q.ada, http.MethodPost, "/api/v1/requests/"+q.made(sam, emberLane)+"/deny", map[string]any{"reason": "Not this week"}), http.StatusNoContent)
	q.w.Remove(q.t, q.approved(q.made(sam, glassPier)))
	unmonitor := map[string]any{"workIds": []string{q.approved(q.made(sam, ironBell))}, "preset": "none", "monitorNew": false, "includeAsides": false, "preview": false}
	q.ok("unmonitoring Iron Bell", q.w.Call(q.t, q.ada, http.MethodPut, "/api/v1/works/monitoring", unmonitor), http.StatusOK)
	q.approved(q.made(sam, comet))
	q.w.Settled(q.t)
}

// A search result says where its Work stands for the caller: playable,
// partly with its ready levels, requested, or none; whether it's out yet
// by the catalog's date or the library's; and the Request that names it,
// the caller's own or followed one first, else the earliest active one,
// else the caller's own Denied or gone one. Every result reads through
// the cache the first searches filled, so the cache holds none of that.
// Across every type, a catalog that fails is missing while another
// answers, and catalog_unreachable when none does.
func TestSearchAvailability(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := requeststest.New(t, requeststest.ShelvesInRoots(), searchCatalog)
		ada := w.Admin(t, "Ada Okafor")
		sam, lin, noor := w.Member(t, "Sam Reed", nil), w.Member(t, "Lin Park", nil), w.Member(t, "Noor Haddad", nil)
		one, many := w.Types(t, sam)
		q := requester{t: t, w: w, ada: ada, one: one}
		q.downloading(sam)
		brass, tin := w.Key(t, many, "Brass Meridian"), w.Key(t, many, "The Tin Signal")
		noon := w.Record(t, many.ID, brass).Levels[:1]
		w.Seed(t, requeststest.Asked{By: lin, ContentType: many.ID, Key: brass, Label: "Brass Meridian", Levels: noon})
		w.Advance(time.Minute)
		w.Seed(t, requeststest.Asked{By: sam, ContentType: many.ID, Key: brass, Label: "Brass Meridian", Levels: noon})
		const day = "2099-03-14"
		rows := []searchRow{
			{name: "its one released Item has a file", as: sam, of: one, query: "Lanterns at Low Tide", want: stands{availability: "playable", held: true, items: 1}},
			{name: "three of four released Items have files", as: sam, of: many, query: "The Tin Signal", want: stands{availability: "partly", held: true, levels: "2", items: 1}},
			{name: "the same across every type", as: sam, of: many, every: true, query: "The Tin Signal", want: stands{availability: "partly", held: true, levels: "2", items: 1}},
			{name: "Lin's Pending Request Sam follows", as: sam, of: one, query: "Moth Hollow", want: stands{availability: "requested", request: brief{stage: "pending", following: true, requester: "Lin Park"}}},
			{name: "Lin's Pending Request as Noor reads it", as: noor, of: one, query: "Moth Hollow", want: stands{availability: "requested", request: brief{stage: "pending", requester: "Lin Park"}}},
			{name: "Sam's own Request after Lin's earlier one", as: sam, of: many, query: "Brass Meridian", want: stands{availability: "partly", held: true, levels: "2", request: brief{stage: "pending", mine: true, requester: "Sam Reed"}}},
			{name: "the earliest of the two as Noor reads it", as: noor, of: many, query: "Brass Meridian", want: stands{availability: "partly", held: true, levels: "2", request: brief{stage: "pending", requester: "Lin Park"}}},
			{name: "Sam's Request downloading", as: sam, of: one, query: "The Quiet Orchard", want: stands{availability: "requested", held: true, request: brief{stage: "downloading", progress: true, mine: true, requester: "Sam Reed"}}},
			{name: "the same across every type as Lin reads it", as: lin, of: one, every: true, query: "The Quiet Orchard", want: stands{availability: "requested", held: true, request: brief{stage: "downloading", progress: true, requester: "Sam Reed"}}},
			{name: "Sam's Request Delayed", as: sam, of: one, query: "Iron Bell", want: stands{availability: "requested", held: true, request: brief{stage: "approved", delayed: true, mine: true, requester: "Sam Reed"}}},
			{name: "Sam's approved Request out in 2099", as: sam, of: one, query: "Paper Comet", want: stands{availability: "requested", held: true, out: day, request: brief{stage: "approved", releaseDay: day, mine: true, requester: "Sam Reed"}}},
			{name: "not in the library and out in 2099", as: sam, of: one, query: "Far Harbor", want: stands{availability: "none", out: day}},
			{name: "not in the library and undated", as: sam, of: one, query: "Unnamed Lighthouse", want: stands{availability: "none"}},
			{name: "not in the library", as: sam, of: one, query: "Nightfall", want: stands{availability: "none"}},
			{name: "Sam's own denied Request", as: sam, of: one, query: "Ember Lane", want: stands{availability: "none", request: brief{stage: "denied", mine: true, requester: "Sam Reed"}}},
			{name: "Sam's denied Request as Lin reads it", as: lin, of: one, query: "Ember Lane", want: stands{availability: "none"}},
			{name: "Sam's own Request whose Work left the library", as: sam, of: one, query: "Glass Pier", want: stands{availability: "none", request: brief{stage: "approved", gone: true, mine: true, requester: "Sam Reed"}}},
			{name: "Sam's gone Request as Lin reads it", as: lin, of: one, query: "Glass Pier", want: stands{availability: "none"}},
			{name: "the movie catalog down", as: sam, of: many, every: true, query: "Tin", key: tin, faults: oneDown, missing: []string{one.ID}, want: stands{availability: "partly", held: true, levels: "2", items: 1}},
			{name: "every catalog down", as: sam, of: one, every: true, query: "Copper Kettle", faults: append(slices.Clone(oneDown), manyDown...), status: http.StatusBadGateway},
		}
		for i := range rows {
			r := &rows[i]
			if r.status == 0 {
				r.status = http.StatusOK
			}
			if r.key == "" && r.status == http.StatusOK {
				r.key = w.Key(t, r.of, r.query)
			}
			if r.faults == nil {
				if a := r.search(t, w); a.Status != http.StatusOK {
					t.Fatalf("%s: the first search = %d %s", r.name, a.Status, a.Body)
				}
			}
		}
		q.around(sam, lin)
		for _, r := range rows {
			r.check(t, w)
		}
	})
}

// searchCall is one search a Member makes, after advancing the World by
// after; lin makes it as Lin rather than as the row's Member, and down
// fails the series catalogs for it. With work it reads that Work's page
// instead, and with library the library with query.
type searchCall struct {
	ct, query, work    string
	lin, down, library bool
	after              time.Duration
}

func (c searchCall) run(t *testing.T, w *requeststest.World, p, lin requeststest.Person) {
	t.Helper()
	w.Advance(c.after)
	if c.lin {
		p = lin
	}
	if c.down {
		undo := faulted{w}.set(t, manyDown)
		defer undo()
	}
	var a requeststest.Answer
	switch {
	case c.work != "":
		a = w.Call(t, p, http.MethodGet, c.work, nil)
	case c.library:
		a = library(t, w, p, url.Values{"q": {c.query}})
	default:
		a = search(t, w, p, c.ct, c.query)
	}
	if a.Status != http.StatusOK {
		t.Fatalf("searching %q or reading %q = %d %s", c.query, c.work, a.Status, a.Body)
	}
}

// tooOften is a searching_too_often answer.
type tooOften struct {
	Code    string `json:"code"`
	Seconds int    `json:"seconds"`
}

// probe searches new queries of ct as p until searching_too_often, at
// most limit times, answering how many answered and the refusal.
func probe(t *testing.T, w *requeststest.World, p requeststest.Person, ct string, limit int) (int, tooOften) {
	t.Helper()
	for n := range limit + 1 {
		a := search(t, w, p, ct, fmt.Sprintf("probe %s %d", p.Name, n))
		if a.Status == http.StatusTooManyRequests {
			return n, requeststest.Decode[tooOften](t, a, http.StatusTooManyRequests)
		}
	}
	return limit + 1, tooOften{}
}

// A Member search counts once against the searches a minute when any of
// its types misses the cache and never when every type hits, whoever
// filled it. A row's count is read back from the probes it leaves before
// searching_too_often, and from that answer's seconds, which name a row's
// call at least ten seconds older than the probes when it counted one.
func TestSearchCounts(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := requeststest.New(t)
		ada := w.Admin(t, "Ada Okafor")
		lin := w.Member(t, "Lin Park", nil)
		one, _ := w.Types(t, ada)
		lanterns := w.Key(t, one, "Lanterns at Low Tide")
		w.Add(t, one, lanterns)
		held, notHeld := workPath(one.ID, lanterns), workPath(one.ID, w.Key(t, one, "Nightfall"))
		const perMinute = 3
		if a := w.Call(t, ada, http.MethodPut, "/api/v1/requests/settings", map[string]any{"values": map[string]int{"requests.searches": perMinute}}); a.Status != http.StatusOK {
			t.Fatalf("setting 3 searches a minute = %d %s", a.Status, a.Body)
		}
		for i, c := range []struct {
			name   string
			calls  []searchCall
			spends int
		}{
			{"one type", []searchCall{{ct: one.ID, query: "Orchard"}}, 1},
			{"every type", []searchCall{{query: "Kettle"}}, 1},
			{"a repeat", []searchCall{{query: "Lanterns"}, {query: "Lanterns"}}, 1},
			{"a repeat in another case and spacing", []searchCall{{query: "Salt marsh"}, {query: "  SALT   marsh "}}, 1},
			{"one type, then every type", []searchCall{{ct: one.ID, query: "Tin"}, {query: "Tin"}}, 2},
			{"every type, then one", []searchCall{{query: "Brass"}, {ct: one.ID, query: "Brass"}}, 1},
			{"another Member's search first", []searchCall{{lin: true, query: "Nightfall"}, {query: "Nightfall"}}, 0},
			{"a repeat once the cache time passed", []searchCall{{query: "Copper"}, {query: "Copper", after: 10 * time.Minute}}, 1},
			{"the library, with and without a query", []searchCall{{library: true}, {library: true, query: "Lanterns"}}, 0},
			{"a repeat while the series catalog fails", []searchCall{{query: "Quiet", down: true}, {query: "Quiet", down: true}}, 2},
			{"a Work's page the library holds", []searchCall{{work: held}, {work: held}}, 0},
			{"a Work's page the library doesn't hold", []searchCall{{work: notHeld}}, 1},
		} {
			p := w.Member(t, fmt.Sprintf("Member %d", i+1), nil)
			for _, call := range c.calls {
				call.run(t, w, p, lin)
			}
			w.Advance(10 * time.Second)
			probes, refused := probe(t, w, p, one.ID, perMinute)
			if spent := perMinute - probes; spent != c.spends || refused.Code != "searching_too_often" || (refused.Seconds <= 50) != (c.spends > 0) {
				t.Errorf("%s spent %d searches and then %+v, want %d spent and searching_too_often in 50 seconds or fewer exactly when the row spent one", c.name, spent, refused, c.spends)
			}
		}
	})
}

// A Member's 61st new catalog search in a minute answers 429 with the
// seconds to wait and Retry-After, the next minute answers, and an Admin
// never waits.
func TestSearchingTooOften(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := requeststest.New(t)
		ada := w.Admin(t, "Ada Okafor")
		sam := w.Member(t, "Sam Reed", nil)
		one, _ := w.Types(t, sam)
		calls := 0
		path := func() string {
			calls++
			return "/api/v1/account/requests/search?contentType=" + one.ID + "&query=Nightfall+" + strconv.Itoa(calls)
		}
		for _, p := range []requeststest.Person{sam, ada} {
			for i := range 60 {
				if a := w.Call(t, p, http.MethodGet, path(), nil); a.Status != http.StatusOK {
					t.Fatalf("%s's search %d = %d %s, want 200", p.Name, i+1, a.Status, a.Body)
				}
			}
		}
		a, header := w.Raw(t, sam, http.MethodGet, path())
		got := requeststest.Decode[tooOften](t, a, http.StatusTooManyRequests)
		if got.Code != "searching_too_often" || got.Seconds < 1 || got.Seconds > 60 || header.Get("Retry-After") != strconv.Itoa(got.Seconds) {
			t.Fatalf("Sam's 61st search = %+v with Retry-After %q, want searching_too_often, 1 to 60 seconds and Retry-After the same", got, header.Get("Retry-After"))
		}
		if a := w.Call(t, ada, http.MethodGet, path(), nil); a.Status != http.StatusOK {
			t.Fatalf("Ada's 61st search = %d %s, want 200", a.Status, a.Body)
		}
		w.Advance(time.Minute)
		if a := w.Call(t, sam, http.MethodGet, path(), nil); a.Status != http.StatusOK {
			t.Fatalf("Sam's search a minute on = %d %s, want 200", a.Status, a.Body)
		}
	})
}
