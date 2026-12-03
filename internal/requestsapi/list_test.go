package requestsapi_test

import (
	"encoding/json"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/jatassi/slipstream/fakes/scenario"
	"github.com/jatassi/slipstream/internal/requests/requeststest"
)

// listed is a list row, as an Admin or a Member reads it.
type listed struct {
	ID      string `json:"id"`
	Stage   string `json:"stage"`
	Delayed bool   `json:"delayed"`
	Note    string `json:"note"`
	Reason  string `json:"reason"`
}

type adminListed struct {
	listed
	Requester *struct {
		Name string `json:"name"`
	} `json:"requester"`
	DecidedBy  *string  `json:"decidedBy"`
	DelayedWhy []string `json:"delayedWhy"`
}

type adminList struct {
	Rows   []adminListed `json:"rows"`
	Next   string        `json:"next"`
	Counts struct {
		Pending    int `json:"pending"`
		InProgress int `json:"inProgress"`
		Available  int `json:"available"`
		Denied     int `json:"denied"`
		Delayed    int `json:"delayed"`
	} `json:"counts"`
}

type memberListed struct {
	listed
	Requester *string `json:"requester"`
}

type memberCounts struct {
	Pending    int `json:"pending"`
	InProgress int `json:"inProgress"`
	Available  int `json:"available"`
	Denied     int `json:"denied"`
}

type memberList struct {
	Rows   []memberListed `json:"rows"`
	Next   string         `json:"next"`
	Counts *memberCounts  `json:"counts"`
}

func rowIDs[R interface{ id() string }](rows []R) []string {
	out := make([]string, len(rows))
	for i, r := range rows {
		out[i] = r.id()
	}
	return out
}

func (r adminListed) id() string  { return r.ID }
func (r memberListed) id() string { return r.ID }

// features adds a released feature to the catalog for each key, and one
// released in 2099 under unreleased.
func features(keys ...int64) requeststest.Option {
	return func(s *scenario.Scenario) {
		for _, k := range keys {
			s.TMDB.Movies = append(s.TMDB.Movies, scenario.Feature(k, "Feature "+key(k), "2020-06-01", 90*time.Minute))
		}
		s.TMDB.Movies = append(s.TMDB.Movies, scenario.Feature(unreleased, "Harbor Lights", "2099-01-01", 90*time.Minute))
	}
}

const unreleased = 9000199

func key(k int64) string { return strconv.FormatInt(k, 10) }

func adminListOf(t *testing.T, w *requeststest.World, as requeststest.Person, query string) adminList {
	t.Helper()
	return requeststest.Decode[adminList](t, w.Call(t, as, http.MethodGet, "/api/v1/requests?"+query, nil), http.StatusOK)
}

func memberListOf(t *testing.T, w *requeststest.World, as requeststest.Person, query string) memberList {
	t.Helper()
	return requeststest.Decode[memberList](t, w.Call(t, as, http.MethodGet, mine+"?"+query, nil), http.StatusOK)
}

// decided is one decision an Admin or the API key makes.
type decided struct {
	id   string
	by   *requeststest.Person
	path string
	body any
}

// decideEach makes each decision a minute apart, answering the Work the
// approval of watch made.
func decideEach(t *testing.T, w *requeststest.World, ds []decided, watch string) string {
	t.Helper()
	var work string
	for _, d := range ds {
		w.Advance(time.Minute)
		a := as{d.by}.call(t, w, http.MethodPost, "/api/v1/requests/"+d.id+d.path, d.body)
		if a.Status >= 300 {
			t.Fatalf("deciding %s = %d %s", d.id, a.Status, a.Body)
		}
		if d.id == watch {
			work = requeststest.Decode[struct {
				WorkID string `json:"workId"`
			}](t, a, http.StatusOK).WorkID
		}
	}
	return work
}

// check fails t unless r names the decider deciders gives it, when it
// gives one, and reads Delayed for unmonitored exactly when it is delayed.
func (r adminListed) check(t *testing.T, deciders map[string]*string, delayed string) {
	t.Helper()
	if want, ok := deciders[r.ID]; ok && !equalPtr(r.DecidedBy, want) {
		t.Errorf("%s reads decided by %s, want %s", r.ID, deref(r.DecidedBy), deref(want))
	}
	if r.Delayed != (r.ID == delayed) || (r.ID == delayed && !slices.Equal(r.DelayedWhy, []string{"unmonitored"})) {
		t.Errorf("%s reads Delayed %v for %v, want Delayed for unmonitored only on %s", r.ID, r.Delayed, r.DelayedWhy, delayed)
	}
}

// Each view lists its rows in its order, In progress with the Delayed
// first and then by stage before the time of the decision, Available
// newest first, with every view's count, each filter and who decided. A
// Member's own views count their rows, by type when filtered, and all
// Members' views count none.
func TestViewsListTheirRowsInOrderWithCountsAndFilters(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := requeststest.New(t, quiet, requeststest.ShelvesInRoots(), features(9000191, 9000192, 9000193, 9000194, 9000195, 9000196))
		ada := w.Admin(t, "Ada Okafor")
		one, many := typeIDs(t, w, ada)
		sam, lin := w.Member(t, "Sam Reed", nil), w.Member(t, "Lin Park", nil)
		feature := func(by requeststest.Person, k int64) requeststest.Asked {
			return requeststest.Asked{By: by, ContentType: one, Key: key(k), Label: "Feature"}
		}
		const brass = "9100202"
		r := w.Record(t, many, brass)
		first := w.Seed(t, feature(sam, 9000191))[0]
		w.Advance(time.Minute)
		ids := w.Seed(t,
			requeststest.Asked{By: lin, ContentType: many, Key: brass, Label: r.Label, Levels: r.Levels[:1]},
			feature(sam, 9000192), feature(sam, 9000193), feature(lin, 9000194), feature(sam, unreleased),
			requeststest.Asked{By: sam, ContentType: one, Key: "9000101", Label: "Lanterns at Low Tide"},
			feature(lin, 9000195), feature(sam, 9000196),
			requeststest.Asked{By: lin, ContentType: one, Key: "9000102", Label: "Saltmarsh Radio"},
		)
		secondPending, adas, keyed, delayed, notOut, ready, deniedFirst, deniedLast, readyLater := ids[0], ids[1], ids[2], ids[3], ids[4], ids[5], ids[6], ids[7], ids[8]
		decide := []decided{
			{adas, &ada, "/approve", map[string]any{}},
			{keyed, nil, "/approve", map[string]any{}},
			{delayed, &ada, "/approve", map[string]any{}},
			{notOut, &ada, "/approve", map[string]any{}},
			{ready, &ada, "/approve", map[string]any{}},
			{readyLater, nil, "/approve", map[string]any{}},
			{deniedFirst, &ada, "/deny", map[string]any{"reason": "Already on disc"}},
			{deniedLast, nil, "/deny", map[string]any{"reason": "Already on disc"}},
		}
		delayedWork := decideEach(t, w, decide, delayed)
		set := map[string]any{"workIds": []string{delayedWork}, "preset": "none", "monitorNew": false, "includeAsides": false, "preview": false}
		if a := w.Call(t, ada, http.MethodPut, "/api/v1/works/monitoring", set); a.Status != http.StatusOK {
			t.Fatalf("unmonitoring %s = %d %s", delayedWork, a.Status, a.Body)
		}
		w.Settled(t)

		adaName := ada.Name
		for _, c := range []struct {
			query string
			want  []string
		}{
			{"view=pending", []string{first, secondPending}},
			{"view=in-progress", []string{delayed, notOut, adas, keyed}},
			{"view=available", []string{readyLater, ready}},
			{"view=denied", []string{deniedLast, deniedFirst}},
			{"view=pending&contentType=" + many, []string{secondPending}},
			{"view=in-progress&account=" + lin.Account, []string{delayed}},
			{"view=denied&contentType=" + many, []string{}},
		} {
			got := adminListOf(t, w, ada, c.query)
			if ids := rowIDs(got.Rows); !slices.Equal(ids, c.want) || got.Next != "" {
				t.Errorf("%s lists %v next %q, want %v on one page", c.query, ids, got.Next, c.want)
			}
			if got.Counts.Pending != 2 || got.Counts.InProgress != 4 || got.Counts.Available != 2 || got.Counts.Denied != 2 || got.Counts.Delayed != 1 {
				t.Errorf("%s counts %+v, want 2 Pending, 4 In progress, 2 Available, 2 Denied and 1 Delayed", c.query, got.Counts)
			}
		}
		deciders := map[string]*string{adas: &adaName, keyed: nil, deniedFirst: &adaName, deniedLast: nil}
		for _, view := range []string{"in-progress", "denied"} {
			for _, row := range adminListOf(t, w, ada, "view="+view).Rows {
				row.check(t, deciders, delayed)
			}
		}
		if a := w.Call(t, ada, http.MethodGet, "/api/v1/requests/"+adas, nil); !strings.Contains(a.Body, `"decidedBy":"`+adaName+`"`) {
			t.Errorf("the detail of %s = %s, want decidedBy %s", adas, a.Body, adaName)
		}

		mineCounts(t, w, sam, lin, one, many)
	})
}

// mineCounts checks Sam's and Lin's own views, each counting the rows of
// every view as the test made them, and that all Members' views count
// none.
func mineCounts(t *testing.T, w *requeststest.World, sam, lin requeststest.Person, one, many string) {
	t.Helper()
	for _, c := range []struct {
		who    requeststest.Person
		filter string
		want   memberCounts
	}{
		{sam, "", memberCounts{Pending: 1, InProgress: 3, Available: 1, Denied: 1}},
		{sam, "&contentType=" + many, memberCounts{}},
		{lin, "", memberCounts{Pending: 1, InProgress: 1, Available: 1, Denied: 1}},
		{lin, "&contentType=" + many, memberCounts{Pending: 1}},
		{lin, "&contentType=" + one, memberCounts{InProgress: 1, Available: 1, Denied: 1}},
	} {
		lens := map[string]int{"pending": c.want.Pending, "in-progress": c.want.InProgress, "available": c.want.Available, "denied": c.want.Denied}
		for view, n := range lens {
			got := memberListOf(t, w, c.who, "view="+view+c.filter)
			if len(got.Rows) != n || got.Counts == nil || *got.Counts != c.want {
				t.Errorf("%s's %s%s lists %d counting %+v, want %d counting %+v", c.who.Name, view, c.filter, len(got.Rows), got.Counts, n, c.want)
			}
		}
	}
	if got := memberListOf(t, w, sam, "scope=all&view=pending"); got.Counts != nil {
		t.Errorf("all Members' Pending counts %+v, want null", *got.Counts)
	}
}

// A page ends at a cursor that holds where it was while a new row sorts
// ahead of it, so the next page repeats nothing; a cursor of another view
// is refused.
func TestPagesFollowTheirCursorAcrossANewRow(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := requeststest.New(t, quiet)
		ada := w.Admin(t, "Ada Okafor")
		one, _ := typeIDs(t, w, ada)
		sam, lin := w.Member(t, "Sam Reed", nil), w.Member(t, "Lin Park", nil)
		asks := make([]requeststest.Asked, 51)
		for i := range asks {
			asks[i] = requeststest.Asked{By: sam, ContentType: one, Key: "9000105", Label: "Copper Kettle"}
		}
		all := w.Seed(t, asks...)
		page := memberListOf(t, w, lin, "scope=all&view=pending&sort=newest")
		admin := adminListOf(t, w, ada, "view=pending")
		if len(page.Rows) != 50 || page.Next == "" || len(admin.Rows) != 50 || admin.Next == "" {
			t.Fatalf("the first pages hold %d and %d rows, next %q and %q, want 50 and a cursor each", len(page.Rows), len(admin.Rows), page.Next, admin.Next)
		}
		w.Advance(time.Minute)
		newer := w.Seed(t, requeststest.Asked{By: sam, ContentType: one, Key: "9000105", Label: "Copper Kettle"})[0]
		rest := memberListOf(t, w, lin, "scope=all&view=pending&sort=newest&cursor="+url.QueryEscape(page.Next))
		adminRest := adminListOf(t, w, ada, "view=pending&cursor="+url.QueryEscape(admin.Next))
		for name, pages := range map[string][]string{
			"newest": append(rowIDs(page.Rows), rowIDs(rest.Rows)...),
			"oldest": append(rowIDs(admin.Rows), rowIDs(adminRest.Rows)...),
		} {
			seen := slices.Clone(pages)
			slices.Sort(seen)
			want := slices.Clone(all)
			if name == "oldest" {
				want = append(want, newer)
			}
			slices.Sort(want)
			if !slices.Equal(seen, want) {
				t.Errorf("the %s pages list %d rows, want each of the %d once", name, len(pages), len(want))
			}
		}
		if rest.Next != "" || adminRest.Next != "" {
			t.Errorf("the last pages carry cursors %q and %q, want none", rest.Next, adminRest.Next)
		}
		if a := w.Call(t, lin, http.MethodGet, mine+"?scope=all&view=denied&cursor="+url.QueryEscape(page.Next), nil); !refused(t, a, 422, "invalid", "query.cursor") {
			t.Errorf("another view's cursor = %d %s, want 422 invalid at query.cursor", a.Status, a.Body)
		}
	})
}

// seeing is what the privacy rules let a list show: each Request's note
// by its id.
type seeing struct {
	notes  map[string]string
	reason string
	names  map[string]*string
	emails []string
}

// check fails t unless viewer's list of view carries no email, and the
// note, and the reason of denied, on exactly the rows of sees, and its own
// list holds only rows of sees.
func (s seeing) check(t *testing.T, w *requeststest.World, viewer requeststest.Person, view string, sees []string, denied string) {
	t.Helper()
	a := w.Call(t, viewer, http.MethodGet, mine+"?scope=all&view="+view, nil)
	if i := slices.IndexFunc(s.emails, func(e string) bool { return strings.Contains(a.Body, e) }); i >= 0 {
		t.Errorf("%s's %s list carries the email %s", viewer.Name, view, s.emails[i])
	}
	for _, row := range requeststest.Decode[memberList](t, a, http.StatusOK).Rows {
		shown := slices.Contains(sees, row.ID)
		if (row.Note == s.notes[row.ID]) != shown || (row.ID == denied && (row.Reason == s.reason) != shown) || !equalPtr(row.Requester, s.names[row.ID]) {
			t.Errorf("to %s, %s reads note %q, reason %q, requester %s; want the note and reason %v and requester %s", viewer.Name, row.ID, row.Note, row.Reason, deref(row.Requester), shown, deref(s.names[row.ID]))
		}
	}
	for _, row := range requeststest.Decode[memberList](t, w.Call(t, viewer, http.MethodGet, mine+"?view="+view, nil), http.StatusOK).Rows {
		if !slices.Contains(sees, row.ID) {
			t.Errorf("%s's own %s list holds %s, which they neither made nor follow", viewer.Name, view, row.ID)
		}
	}
}

// checkAdmin fails t unless the Admin's queue of view carries the note on
// every row, each requester's name or none, and no email.
func (s seeing) checkAdmin(t *testing.T, w *requeststest.World, ada requeststest.Person, view string) {
	t.Helper()
	a := w.Call(t, ada, http.MethodGet, "/api/v1/requests?view="+view, nil)
	if i := slices.IndexFunc(s.emails, func(e string) bool { return strings.Contains(a.Body, e) }); i >= 0 {
		t.Errorf("the Admin's %s queue carries the email %s", view, s.emails[i])
	}
	for _, row := range requeststest.Decode[adminList](t, a, http.StatusOK).Rows {
		var name *string
		if row.Requester != nil {
			name = &row.Requester.Name
		}
		if row.Note != s.notes[row.ID] || !equalPtr(name, s.names[row.ID]) {
			t.Errorf("the Admin's %s row %s reads note %q, requester %s, want the note and %s", view, row.ID, row.Note, deref(name), deref(s.names[row.ID]))
		}
	}
}

// stringsIn is every string value of the JSON body, at any depth.
func stringsIn(t *testing.T, body string) []string {
	t.Helper()
	if body == "" {
		return nil
	}
	var v any
	if err := json.Unmarshal([]byte(body), &v); err != nil {
		t.Fatalf("%s: %v", body, err)
	}
	var out []string
	var visit func(any)
	visit = func(v any) {
		switch v := v.(type) {
		case string:
			out = append(out, v)
		case []any:
			for _, e := range v {
				visit(e)
			}
		case map[string]any:
			for _, e := range v {
				visit(e)
			}
		}
	}
	visit(v)
	return out
}

// namesIn is the value of field of each row of the Admin's list at path.
func namesIn(t *testing.T, w *requeststest.World, path, list, field string) []string {
	t.Helper()
	var out []string
	for _, row := range requeststest.Decode[map[string][]map[string]json.RawMessage](t, w.Keyed(t, http.MethodGet, path, nil), http.StatusOK)[list] {
		var name string
		if err := json.Unmarshal(row[field], &name); err != nil {
			t.Fatalf("%s's %s: %v", path, field, err)
		}
		out = append(out, name)
	}
	return out
}

// shelfFiles are file names the World's shelves hold.
var shelfFiles = []string{"Lanterns at Low Tide (2016).mkv", "Saltmarsh Radio (2018).mkv", "The Tin Signal - S02E05.mkv", "Brass Meridian - 2x05.mkv"}

// secrets is what no Member read may carry to a viewer: a string holding
// one of within, or one of whole.
type secrets struct{ within, whole []string }

// secretsFor is what s keeps from viewer, who sees the notes of sees and
// the reason of denied only among them.
func (s seeing) secretsFor(t *testing.T, w *requeststest.World, viewer requeststest.Person, sees []string, denied string) secrets {
	t.Helper()
	within := slices.Concat(s.emails, namesIn(t, w, "/api/v1/roots", "roots", "path"), shelfFiles)
	for id, note := range s.notes {
		if !slices.Contains(sees, id) {
			within = append(within, note)
		}
	}
	if !slices.Contains(sees, denied) {
		within = append(within, s.reason)
	}
	public := stringsIn(t, w.Call(t, viewer, http.MethodGet, "/api/v1/content-types", nil).Body)
	whole := slices.DeleteFunc(slices.Concat(namesIn(t, w, "/api/v1/profiles", "profiles", "name"), namesIn(t, w, "/api/v1/targets", "targets", "name"), []string{"home", "seedbox"}), func(n string) bool {
		return slices.Contains(public, n)
	})
	return secrets{within: within, whole: whole}
}

// memberRead is one Member op's call, with body for a write.
type memberRead struct {
	method, path string
	body         any
}

// check fails t when an answer of reads to viewer carries one of x.
func (x secrets) check(t *testing.T, w *requeststest.World, viewer requeststest.Person, reads []memberRead) {
	t.Helper()
	for _, read := range reads {
		for _, s := range stringsIn(t, w.Call(t, viewer, read.method, read.path, read.body).Body) {
			if slices.ContainsFunc(x.within, func(f string) bool { return strings.Contains(s, f) }) || slices.Contains(x.whole, s) {
				t.Errorf("to %s, %s %s carries %q", viewer.Name, read.method, read.path, s)
			}
		}
	}
}

// Each viewer of each list reads the note and the reason only on the
// Requests they made or follow, an Admin on every one, the requester's
// name or Former Member, and never an email. No string of any Member
// read's answer holds an email, a root's path, a file's name, another's
// note or reason, or is a Profile's, a Target's or a Node's name that no
// Content Type shares.
func TestPrivacyOfTheLists(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := requeststest.New(t, quiet, requeststest.ShelvesInRoots())
		ada := w.Admin(t, "Ada Okafor")
		one, _ := typeIDs(t, w, ada)
		sam, lin, noor, kim := w.Member(t, "Sam Reed", nil), w.Member(t, "Lin Park", nil), w.Member(t, "Noor Haddad", nil), w.Member(t, "Kim Lee", nil)
		const reason = "Already on disc"
		notes := map[string]string{}
		made := func(p requeststest.Person, key string) string {
			note := "For the weekend, " + p.Name
			id := requeststest.Decode[struct {
				Request memberRequest `json:"request"`
			}](t, w.Call(t, p, http.MethodPost, mine, asked{ContentType: one, Key: key, Note: note}), http.StatusCreated).Request.ID
			notes[id] = note
			return id
		}
		sams, noors, kims := made(sam, "9000001"), made(noor, "9000103"), made(kim, "9000104")
		if a := w.Call(t, lin, http.MethodPut, mine+"/"+sams+"/following", nil); a.Status != http.StatusNoContent {
			t.Fatalf("Lin following = %d %s", a.Status, a.Body)
		}
		if a := w.Call(t, ada, http.MethodPost, "/api/v1/requests/"+noors+"/deny", map[string]string{"reason": reason}); a.Status != http.StatusNoContent {
			t.Fatalf("denying = %d %s", a.Status, a.Body)
		}
		w.DeleteAccount(t, kim)
		w.Settled(t)
		s := seeing{
			notes: notes, reason: reason,
			names:  map[string]*string{sams: &sam.Name, noors: &noor.Name, kims: nil},
			emails: []string{sam.Email, lin.Email, noor.Email, kim.Email, ada.Email},
		}
		reads := []memberRead{
			{method: http.MethodGet, path: mine + "/status"},
			{method: http.MethodGet, path: mine + "/search?query=Orchard"},
			{method: http.MethodGet, path: mine + "/search?query=Lanterns"},
			{method: http.MethodGet, path: "/api/v1/account/library"},
			{method: http.MethodGet, path: "/api/v1/account/works/" + one + "/9000001"},
			{method: http.MethodGet, path: "/api/v1/account/works/" + one + "/9000101"},
			{method: http.MethodGet, path: mine + "?scope=all&view=pending"},
			{method: http.MethodGet, path: mine + "?scope=all&view=denied"},
			{method: http.MethodGet, path: mine + "/" + sams},
			{method: http.MethodGet, path: mine + "/" + noors},
			{method: http.MethodPost, path: mine, body: asked{ContentType: one, Key: "9000001"}},
		}
		for _, c := range []struct {
			viewer requeststest.Person
			sees   []string
		}{
			{sam, []string{sams}},
			{lin, []string{sams}},
			{noor, []string{noors}},
			{ada, []string{sams, noors, kims}},
		} {
			for _, view := range []string{"pending", "denied"} {
				s.check(t, w, c.viewer, view, c.sees, noors)
			}
			if c.viewer.Admin {
				continue
			}
			s.secretsFor(t, w, c.viewer, c.sees, noors).check(t, w, c.viewer, reads)
		}
		for _, view := range []string{"pending", "denied"} {
			s.checkAdmin(t, w, ada, view)
		}
	})
}

// A requested Item's due row keeps a gap of at most the longest gap from
// the first Backlog run after approval, a restart between them included,
// and an Item no Request names keeps Backlog search's own gap.
func TestGapCapHoldsForRequestedItemsOnly(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := requeststest.New(t)
		ada := w.Admin(t, "Ada Okafor")
		_, many := typeIDs(t, w, ada)
		sam := w.Member(t, "Sam Reed", nil)
		const hour = 3600
		if a := w.Call(t, ada, http.MethodPut, "/api/v1/requests/settings", map[string]any{"values": map[string]any{"requests.longestGap": hour}}); a.Status != http.StatusOK {
			t.Fatalf("setting the longest gap = %d %s", a.Status, a.Body)
		}
		const tin = "9100201"
		r := w.Record(t, many, tin)
		ids := w.Seed(t, requeststest.Asked{By: sam, ContentType: many, Key: tin, Label: r.Label, Levels: r.Levels[:1]})
		work := requeststest.Decode[struct {
			WorkID string `json:"workId"`
		}](t, w.Call(t, ada, http.MethodPost, "/api/v1/requests/"+ids[0]+"/approve", map[string]any{}), http.StatusOK).WorkID
		w.MonitorAll(t, ada, work, false)
		w.Restart(t)
		var ungapped time.Duration
		for run := range 2 {
			w.Advance(8 * time.Hour)
			groups := requeststest.Decode[struct {
				Groups []struct{ Key, Label string }
			}](t, w.Keyed(t, http.MethodGet, "/api/v1/works/"+work+"/searching", nil), http.StatusOK).Groups
			if len(groups) != 2 {
				t.Fatalf("Work %s searches in %v, want a group per season", work, groups)
			}
			asked, other := w.Gap(t, work, groups[0].Key), w.Gap(t, work, groups[1].Key)
			if run == 0 {
				ungapped = other
			}
			if asked > time.Hour || other <= time.Hour || other != ungapped {
				t.Errorf("after Backlog run %d the requested season's gap is %v and the other's %v, want at most 1h and the uncapped %v", run+1, asked, other, ungapped)
			}
		}
	})
}

// The Work tree names whoever made the earliest Request naming the Work,
// and nobody for a Work no Request names or one whose requester is gone.
func TestRequestedByOnTheWorkTree(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := requeststest.New(t, quiet)
		ada := w.Admin(t, "Ada Okafor")
		one, _ := typeIDs(t, w, ada)
		sam, lin, kim := w.Member(t, "Sam Reed", nil), w.Member(t, "Lin Park", nil), w.Member(t, "Kim Lee", nil)
		ids := w.Seed(t,
			requeststest.Asked{By: sam, ContentType: one, Key: "9000001", Label: "The Quiet Orchard"},
			requeststest.Asked{By: kim, ContentType: one, Key: "9000102", Label: "Saltmarsh Radio"},
		)
		approve := func(id string) string {
			return requeststest.Decode[struct {
				WorkID string `json:"workId"`
			}](t, w.Call(t, ada, http.MethodPost, "/api/v1/requests/"+id+"/approve", map[string]any{}), http.StatusOK).WorkID
		}
		sams, kims := approve(ids[0]), approve(ids[1])
		w.Advance(time.Minute)
		later := w.Seed(t, requeststest.Asked{By: lin, ContentType: one, Key: "9000001", Label: "The Quiet Orchard"})
		if a := w.Call(t, ada, http.MethodPost, "/api/v1/requests/"+later[0]+"/approve", map[string]any{}); a.Status != http.StatusOK {
			t.Fatalf("approving Lin's = %d %s", a.Status, a.Body)
		}
		none := w.Add(t, requeststest.Type{ID: one}, "9000103")
		w.DeleteAccount(t, kim)
		w.Settled(t)
		for _, c := range []struct {
			work string
			want *string
		}{
			{sams, &sam.Name},
			{kims, nil},
			{none, nil},
		} {
			got := requeststest.Decode[struct {
				RequestedBy *string `json:"requestedBy"`
			}](t, w.Keyed(t, http.MethodGet, "/api/v1/works/"+c.work, nil), http.StatusOK)
			if !equalPtr(got.RequestedBy, c.want) {
				t.Errorf("Work %s reads requested by %s, want %s", c.work, deref(got.RequestedBy), deref(c.want))
			}
		}
	})
}

// Usage counts each Member's Requests approved automatically this week by
// Content Type, and nothing else.
func TestUsageCountsThisWeeksAutomaticApprovals(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := requeststest.New(t, quiet)
		ada := w.Admin(t, "Ada Okafor")
		one, many := typeIDs(t, w, ada)
		sam, lin, noor := w.Member(t, "Sam Reed", nil), w.Member(t, "Lin Park", nil), w.Member(t, "Noor Haddad", nil)
		auto := func(p requeststest.Person, ct, k string, isAuto bool) requeststest.Asked {
			return requeststest.Asked{By: p, ContentType: ct, Key: k, Label: "Asked", Auto: isAuto}
		}
		w.Seed(t, auto(sam, one, "9000001", true), auto(sam, one, "9000102", true), auto(sam, many, "9100201", true),
			auto(lin, one, "9000103", true), auto(noor, one, "9000104", false))
		got := requeststest.Decode[struct {
			Accounts []struct {
				AccountID string `json:"accountId"`
				Total     int    `json:"total"`
				Types     []struct {
					ContentType string `json:"contentType"`
					Used        int    `json:"used"`
				} `json:"types"`
			} `json:"accounts"`
		}](t, w.Call(t, ada, http.MethodGet, "/api/v1/requests/usage", nil), http.StatusOK)
		want := map[string]map[string]int{sam.Account: {one: 2, many: 1}, lin.Account: {one: 1}}
		if len(got.Accounts) != len(want) {
			t.Fatalf("usage lists %+v, want Sam's and Lin's", got.Accounts)
		}
		for _, a := range got.Accounts {
			types, total := map[string]int{}, 0
			for _, ty := range a.Types {
				types[ty.ContentType] = ty.Used
				total += ty.Used
			}
			if wanted, ok := want[a.AccountID]; !ok || a.Total != total || !maps.Equal(types, wanted) {
				t.Errorf("usage of %s reads %+v, want %v", a.AccountID, a, wanted)
			}
		}
	})
}

// The conversion backfill marks the made rows of a Work an approved
// Request names, and no other.
func TestBackfillMarksRequestedWorks(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := requeststest.New(t, quiet, requeststest.ShelvesInRoots())
		ada := w.Admin(t, "Ada Okafor")
		one, _ := typeIDs(t, w, ada)
		sam := w.Member(t, "Sam Reed", nil)
		ids := w.Seed(t, requeststest.Asked{By: sam, ContentType: one, Key: "9000101", Label: "Lanterns at Low Tide"})
		asked := requeststest.Decode[struct {
			WorkID string `json:"workId"`
		}](t, w.Call(t, ada, http.MethodPost, "/api/v1/requests/"+ids[0]+"/approve", map[string]any{}), http.StatusOK).WorkID
		mobile := requeststest.Decode[struct {
			ID string `json:"id"`
		}](t, w.Keyed(t, http.MethodPost, "/api/v1/targets", `{"name":"720p mobile","tiers":[["bluray-720p","webdl-720p"]],"cutoff":"webdl-720p","conversion":{`+
			`"codec":"h264","maxHeight":720,"kbps":2000,"depth":8,"range":"sdr","keepDolbyVision":false,"curve":"bt2390",`+
			`"audio":"stereo_aac","dropCommentary":true,"container":"mkv","runOnNodeId":null}}`), http.StatusCreated).ID
		var profile struct {
			ID      string `json:"id"`
			Targets []struct {
				TargetID string `json:"targetId"`
			} `json:"targets"`
		}
		for _, p := range requeststest.Decode[struct {
			Profiles []struct {
				ID          string `json:"id"`
				ContentType string `json:"contentType"`
				Targets     []struct {
					TargetID string `json:"targetId"`
				} `json:"targets"`
			} `json:"profiles"`
		}](t, w.Keyed(t, http.MethodGet, "/api/v1/profiles", nil), http.StatusOK).Profiles {
			if p.ContentType == one {
				profile.ID, profile.Targets = p.ID, p.Targets
			}
		}
		source := profile.Targets[0].TargetID
		body := map[string]any{
			"name": "Movies", "contentType": one, "editions": map[string]string{"kind": "any"}, "languages": []string{},
			"targets": []map[string]any{{"targetId": source, "sourcing": "download"}, {"targetId": mobile, "sourcing": "derive", "fromTargetId": source}},
		}
		preview := requeststest.Decode[struct {
			Impact struct {
				Made struct {
					Rows []struct {
						WorkID    string `json:"workId"`
						Requested bool   `json:"requested"`
					} `json:"rows"`
				} `json:"made"`
			} `json:"impact"`
		}](t, w.Keyed(t, http.MethodPut, "/api/v1/profiles/"+profile.ID+"?preview=true", body), http.StatusOK)
		rows := preview.Impact.Made.Rows
		if len(rows) < 2 {
			t.Fatalf("the backfill lists %+v, want the requested Work and another", rows)
		}
		for _, r := range rows {
			if r.Requested != (r.WorkID == asked) {
				t.Errorf("the backfill row of %s reads requested %v, want %v", r.WorkID, r.Requested, r.WorkID == asked)
			}
		}
	})
}

// unseeded lists a 1080p release of each feature that nobody seeds, so a
// Grab of it stays downloading.
func unseeded(keys ...int64) requeststest.Option {
	return func(s *scenario.Scenario) {
		for _, k := range keys {
			s.Releases = append(s.Releases, scenario.Release{
				Name: "Feature." + key(k) + ".2020.1080p.WEB-DL.H264-FKW", TMDBID: k,
				Video: &scenario.Video{Width: 1920, Height: 1080, Seconds: 6}, Seeders: 3, AdvertisedSize: 8 << 30,
			})
		}
	}
}

// Within a stop, Home's Jobs list the Grab of an Item a Member's approved
// Request names ahead of one that entered the stop earlier.
func TestJobsListRequestedGrabsFirst(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const askedFor, other = 9000191, 9000192
		w := requeststest.New(t, quiet, features(askedFor, other), unseeded(askedFor, other))
		ada := w.Admin(t, "Ada Okafor")
		one, _ := typeIDs(t, w, ada)
		sam := w.Member(t, "Sam Reed", nil)
		id := requeststest.Decode[struct {
			Request memberRequest `json:"request"`
		}](t, w.Call(t, sam, http.MethodPost, mine, asked{ContentType: one, Key: key(askedFor)}), http.StatusCreated).Request.ID
		unasked := requeststest.Decode[struct {
			Work struct {
				ID string `json:"id"`
			} `json:"work"`
		}](t, w.Keyed(t, http.MethodPost, "/api/v1/works", map[string]string{"contentType": one, "key": key(other), "preset": "all", "search": "monitored"}), http.StatusOK).Work.ID
		w.Advance(time.Minute)
		requested := requeststest.Decode[struct {
			WorkID string `json:"workId"`
		}](t, w.Call(t, ada, http.MethodPost, "/api/v1/requests/"+id+"/approve", map[string]any{}), http.StatusOK).WorkID
		var order []string
		w.Until(t, "both Grabs download", 5*time.Minute, func() bool {
			jobs := requeststest.Decode[struct {
				Jobs struct {
					Rows []struct {
						Grab struct {
							WorkID string `json:"workId"`
							Stage  string `json:"stage"`
						} `json:"grab"`
					} `json:"rows"`
				} `json:"jobs"`
			}](t, w.Call(t, ada, http.MethodGet, "/api/v1/home?since=2000-01-01T00:00:00Z", nil), http.StatusOK).Jobs.Rows
			order = order[:0]
			for _, j := range jobs {
				if j.Grab.Stage == "downloading" {
					order = append(order, j.Grab.WorkID)
				}
			}
			return len(order) == 2
		})
		if want := []string{requested, unasked}; !slices.Equal(order, want) {
			t.Errorf("Jobs list %v, want the requested Work's Grab first: %v", order, want)
		}
	})
}
