package requestsapi_test

import (
	"encoding/json"
	"math/rand/v2"
	"net/http"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/jatassi/slipstream/internal/requests/requeststest"
)

type asked struct {
	ContentType string   `json:"contentType"`
	Key         string   `json:"key"`
	Levels      []string `json:"levels,omitempty"`
	Items       []string `json:"items,omitempty"`
	Future      bool     `json:"future,omitempty"`
	Note        string   `json:"note,omitempty"`
}

type memberRequest struct {
	ID        string  `json:"id"`
	WorkID    *string `json:"workId"`
	Requester *string `json:"requester"`
	Mine      bool    `json:"mine"`
	Following bool    `json:"following"`
	Watchers  int     `json:"watchers"`
	Note      string  `json:"note"`
	Stage     string  `json:"stage"`
	Picks     struct {
		Levels []struct {
			Key string `json:"key"`
		} `json:"levels"`
		Items []struct {
			Key string `json:"key"`
		} `json:"items"`
	} `json:"picks"`
}

func (r memberRequest) levels() []string {
	var out []string
	for _, l := range r.Picks.Levels {
		out = append(out, l.Key)
	}
	return out
}

func (r memberRequest) items() []string {
	var out []string
	for _, it := range r.Picks.Items {
		out = append(out, it.Key)
	}
	return out
}

type problem struct {
	Code     string `json:"code"`
	Requests []struct {
		ID        string  `json:"id"`
		Requester *string `json:"requester"`
		Following bool    `json:"following"`
	} `json:"requests"`
}

func problemOf(t *testing.T, a requeststest.Answer) problem {
	t.Helper()
	var p problem
	if err := json.Unmarshal([]byte(a.Body), &p); err != nil {
		t.Fatalf("answered %s: %v", a.Body, err)
	}
	return p
}

const mine = "/api/v1/account/requests"

// newKinds is the History kinds recorded since before held kinds, sorted.
func newKinds(t *testing.T, w *requeststest.World, as requeststest.Person, before []string) []string {
	t.Helper()
	now := w.Kinds(t, as)
	added := slices.Clone(now[:len(now)-len(before)])
	slices.Sort(added)
	return added
}

// Each create in turn, over Works the library has and hasn't: what it
// answers, what it stored, who it says already asked, the History it
// records and what it did to the Work.
func TestCreateWalk(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := requeststest.New(t)
		ada := w.Admin(t, "Ada Okafor")
		one, many := w.Types(t, ada)
		orchard, lanterns := w.Key(t, one, "The Quiet Orchard"), w.Key(t, one, "Lanterns at Low Tide")
		tin, brass := w.Key(t, many, "The Tin Signal"), w.Key(t, many, "Brass Meridian")
		brassRec := w.Record(t, ada, many, brass)
		b1, b2 := brassRec.Levels[0].Key, brassRec.Levels[1].Key
		t1 := w.Record(t, ada, many, tin).Levels[0].Key
		sam, lin, noor := w.Member(t, "Sam Reed", nil), w.Member(t, "Lin Park", nil), w.Member(t, "Noor Haddad", nil)
		setOn := func(on bool) func() {
			return func() {
				if a := w.Keyed(t, http.MethodPut, "/api/v1/content-types/"+one.ID+"/enabled", map[string]bool{"enabled": on}); a.Status != http.StatusOK {
					t.Fatalf("turning %s on = %v answered %d %s", one.ID, on, a.Status, a.Body)
				}
			}
		}
		made := map[string]string{}
		for _, s := range []createStep{
			{name: "a type turned off", before: setOn(false), as: sam, ask: asked{ContentType: one.ID, Key: orchard}, status: http.StatusUnprocessableEntity, code: "not_requestable"},
			{name: "a Member's", before: setOn(true), as: sam, ask: asked{ContentType: one.ID, Key: orchard, Note: "For the weekend"}, status: http.StatusCreated, kinds: []string{"request_made"}, pending: true},
			{name: "an Admin's own", as: ada, ask: asked{ContentType: one.ID, Key: lanterns}, status: http.StatusCreated, kinds: []string{"request_approved", "works_added"}, added: true},
			{name: "already monitored", before: func() { w.MonitorAll(t, ada, w.Add(t, many, tin), true) }, as: sam, ask: asked{ContentType: many.ID, Key: tin, Levels: []string{t1}, Future: true}, status: http.StatusCreated, kinds: []string{"request_auto_approved"}, levels: []string{t1}},
			{name: "future on a Work that doesn't monitor new Items", before: func() { w.MonitorAll(t, ada, w.Add(t, many, brass), false) }, as: lin, ask: asked{ContentType: many.ID, Key: brass, Levels: []string{b1}, Future: true}, status: http.StatusCreated, kinds: []string{"request_made"}, levels: []string{b1}, pending: true},
			{name: "partly covered", as: noor, ask: asked{ContentType: many.ID, Key: brass, Levels: []string{b1, b2}, Future: true}, status: http.StatusCreated, kinds: []string{"request_made"}, levels: []string{b2}, pending: true, covers: []string{"future on a Work that doesn't monitor new Items"}},
			{name: "wholly covered", as: sam, ask: asked{ContentType: many.ID, Key: brass, Levels: []string{b2}}, status: http.StatusConflict, code: "already_requested", covers: []string{"partly covered"}},
			{name: "a type that can't be asked for", as: sam, ask: asked{ContentType: "shelf", Key: orchard}, status: http.StatusUnprocessableEntity, code: "not_requestable"},
			{name: "a key the catalog lacks", as: sam, ask: asked{ContentType: one.ID, Key: orchard + "9"}, status: http.StatusUnprocessableEntity, code: "not_requestable"},
			{name: "a level the Work lacks", as: sam, ask: asked{ContentType: many.ID, Key: tin, Levels: []string{"no-such-level"}}, status: http.StatusUnprocessableEntity, code: "not_requestable"},
			{name: "no picks on a type of many Items", as: sam, ask: asked{ContentType: many.ID, Key: tin}, status: http.StatusUnprocessableEntity, code: "invalid"},
		} {
			if s.before != nil {
				s.before()
			}
			s.run(t, w, ada, made)
		}
	})
}

type createStep struct {
	name   string
	before func()
	as     requeststest.Person
	ask    asked
	status int
	code   string
	// kinds are the History kinds the create records.
	kinds          []string
	levels, items  []string
	pending, added bool
	// covers names the earlier steps whose Requests it names to follow.
	covers []string
}

// run makes s's create and checks it, keeping its Request's id in made.
func (s createStep) run(t *testing.T, w *requeststest.World, ada requeststest.Person, made map[string]string) {
	t.Helper()
	history := w.Kinds(t, ada)
	heard := len(w.Events(t, s.as))
	a := w.Call(t, s.as, http.MethodPost, mine, s.ask)
	if a.Status != s.status {
		t.Fatalf("%s: answered %d %s, want %d", s.name, a.Status, a.Body, s.status)
	}
	if got := newKinds(t, w, ada, history); !slices.Equal(got, s.kinds) {
		t.Errorf("%s: recorded %v, want %v", s.name, got, s.kinds)
	}
	if s.code != "" {
		p := problemOf(t, a)
		var follow []string
		for _, r := range p.Requests {
			follow = append(follow, r.ID)
		}
		if p.Code != s.code || !slices.Equal(follow, idsOf(made, s.covers)) {
			t.Errorf("%s: answered %s naming %v to follow, want %s naming %v", s.name, p.Code, follow, s.code, idsOf(made, s.covers))
		}
		return
	}
	got := requeststest.Decode[struct {
		Request memberRequest `json:"request"`
		Covered []struct {
			ID string `json:"id"`
		} `json:"covered"`
	}](t, a, http.StatusCreated)
	made[s.name] = got.Request.ID
	r := got.Request
	var covered []string
	for _, c := range got.Covered {
		covered = append(covered, c.ID)
	}
	switch {
	case !r.Mine || r.Requester == nil || *r.Requester != s.as.Name:
		t.Errorf("%s: the Request is %v's, mine %v, want %s's and mine", s.name, r.Requester, r.Mine, s.as.Name)
	case (r.Stage == "pending") != s.pending:
		t.Errorf("%s: reads %s, want Pending %v", s.name, r.Stage, s.pending)
	case !slices.Equal(r.levels(), s.levels) || !slices.Equal(r.items(), s.items):
		t.Errorf("%s: stored levels %v and Items %v, want %v and %v", s.name, r.levels(), r.items(), s.levels, s.items)
	case !slices.Equal(covered, idsOf(made, s.covers)):
		t.Errorf("%s: covered %v, want %v", s.name, covered, idsOf(made, s.covers))
	case r.Note != s.ask.Note:
		t.Errorf("%s: the note reads %q to its requester, want %q", s.name, r.Note, s.ask.Note)
	case !slices.Contains(w.Events(t, s.as)[heard:], "requests.my-changed"):
		t.Errorf("%s: %s's stream heard no requests.my-changed", s.name, s.as.Name)
	}
	if s.added {
		s.wasAdded(t, w, ada, r)
	}
}

// wasAdded checks r's Work is in the library with a root and every Item
// monitored.
func (s createStep) wasAdded(t *testing.T, w *requeststest.World, ada requeststest.Person, r memberRequest) {
	t.Helper()
	if r.WorkID == nil {
		t.Fatalf("%s: names no Work", s.name)
	}
	work := w.Work(t, ada, *r.WorkID)
	if work.Root == nil || slices.ContainsFunc(work.Items, func(it requeststest.Item) bool { return !it.Monitored }) {
		t.Errorf("%s: the Work has root %v and Items %+v, want a root and every Item monitored", s.name, work.Root, work.Items)
	}
}

func idsOf(made map[string]string, names []string) []string {
	var out []string
	for _, n := range names {
		out = append(out, made[n])
	}
	return out
}

// Members asking at once for overlapping picks of one series end with no
// Item named by two Requests.
func TestParallelCreatesNameEachItemOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := requeststest.New(t)
		ada := w.Admin(t, "Ada Okafor")
		_, many := w.Types(t, ada)
		tin := w.Key(t, many, "The Tin Signal")
		rec := w.Record(t, ada, many, tin)
		under := map[string][]string{}
		for _, l := range rec.Levels {
			under[l.Key] = rec.Under(l.Key)
		}
		people := []requeststest.Person{w.Member(t, "Sam Reed", nil), w.Member(t, "Lin Park", nil), w.Member(t, "Noor Haddad", nil), w.Member(t, "Ivo Brandt", nil)}
		rng := rand.New(rand.NewPCG(165, 40)) //nolint:gosec // a fixed draw the test replays
		asks := make([][]asked, len(people))
		for i := range people {
			for range 3 {
				asks[i] = append(asks[i], randomAsk(rng, many.ID, tin, rec))
			}
		}
		ids := createAll(t, w, people, asks)
		if len(ids) == 0 {
			t.Fatal("no create was made")
		}
		namer := map[string]string{}
		for _, id := range ids {
			r := requeststest.Decode[memberRequest](t, w.Call(t, people[0], http.MethodGet, mine+"/"+id, nil), http.StatusOK)
			for _, it := range r.named(under) {
				if other, ok := namer[it]; ok {
					t.Errorf("Item %s is named by %s and %s", it, other, id)
				}
				namer[it] = id
			}
		}
	})
}

// named is the Items r picks, each level standing for the Items under
// lists under it.
func (r memberRequest) named(under map[string][]string) []string {
	out := r.items()
	for _, l := range r.levels() {
		out = append(out, under[l]...)
	}
	return out
}

// randomAsk picks about a third of rec's levels and Items, at least one.
func randomAsk(rng *rand.Rand, contentType, key string, rec requeststest.Tree) asked {
	a := asked{ContentType: contentType, Key: key}
	for _, l := range rec.Levels {
		if rng.IntN(3) == 0 {
			a.Levels = append(a.Levels, l.Key)
		}
	}
	for _, it := range rec.Items {
		if rng.IntN(3) == 0 {
			a.Items = append(a.Items, it.Key)
		}
	}
	if len(a.Levels)+len(a.Items) == 0 {
		a.Items = []string{rec.Items[rng.IntN(len(rec.Items))].Key}
	}
	return a
}

// createAll makes each person's asks in turn, every person at once, and
// answers the id of each Request made.
func createAll(t *testing.T, w *requeststest.World, people []requeststest.Person, asks [][]asked) []string {
	var (
		mu  sync.Mutex
		ids []string
		wg  sync.WaitGroup
	)
	for i, p := range people {
		wg.Go(func() {
			for _, a := range asks[i] {
				got := w.Call(t, p, http.MethodPost, mine, a)
				var m struct {
					Request memberRequest `json:"request"`
				}
				if got.Status != http.StatusCreated || json.Unmarshal([]byte(got.Body), &m) != nil {
					continue
				}
				mu.Lock()
				ids = append(ids, m.Request.ID)
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	return ids
}

// Cancel and follow in turn on Pending and approved Requests: each answer,
// and who holds the Request after, with the History each records.
func TestCancelAndFollowWalk(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := requeststest.New(t)
		ada := w.Admin(t, "Ada Okafor")
		one, _ := w.Types(t, ada)
		orchard, lanterns, kettle := w.Key(t, one, "The Quiet Orchard"), w.Key(t, one, "Lanterns at Low Tide"), w.Key(t, one, "Copper Kettle")
		sam, lin, noor := w.Member(t, "Sam Reed", nil), w.Member(t, "Lin Park", nil), w.Member(t, "Noor Haddad", nil)
		id := map[string]string{}
		for _, m := range []struct {
			name string
			as   requeststest.Person
			key  string
		}{{"orchard", sam, orchard}, {"lanterns", ada, lanterns}, {"kettle", noor, kettle}} {
			id[m.name] = requeststest.Decode[struct {
				Request memberRequest `json:"request"`
			}](t, w.Call(t, m.as, http.MethodPost, mine, asked{ContentType: one.ID, Key: m.key}), http.StatusCreated).Request.ID
		}
		const (
			follow   = "follow"
			unfollow = "unfollow"
			cancel   = "cancel"
		)
		calls := map[string]string{follow: http.MethodPut, unfollow: http.MethodDelete, cancel: http.MethodDelete}
		steps := []struct {
			as      requeststest.Person
			do, req string
			status  int
			code    string
			kinds   []string
			// holder is who holds req after, "" when it is gone.
			holder   *requeststest.Person
			watchers int
		}{
			{as: lin, do: follow, req: "orchard", status: http.StatusNoContent, holder: &sam, watchers: 1},
			{as: noor, do: follow, req: "orchard", status: http.StatusNoContent, holder: &sam, watchers: 2},
			{as: lin, do: follow, req: "orchard", status: http.StatusNoContent, holder: &sam, watchers: 2},
			{as: sam, do: follow, req: "orchard", status: http.StatusConflict, code: "own_request"},
			{as: lin, do: cancel, req: "orchard", status: http.StatusForbidden, code: "not_yours"},
			{as: sam, do: cancel, req: "orchard", status: http.StatusNoContent, kinds: []string{"request_passed_on"}, holder: &lin, watchers: 1},
			{as: lin, do: cancel, req: "orchard", status: http.StatusNoContent, kinds: []string{"request_passed_on"}, holder: &noor, watchers: 0},
			{as: noor, do: cancel, req: "orchard", status: http.StatusNoContent, kinds: []string{"request_deleted"}},
			{as: ada, do: cancel, req: "lanterns", status: http.StatusConflict, code: "not_pending"},
			{as: sam, do: follow, req: "kettle", status: http.StatusNoContent, holder: &noor, watchers: 1},
			{as: sam, do: unfollow, req: "kettle", status: http.StatusNoContent, holder: &noor, watchers: 0},
			{as: noor, do: cancel, req: "kettle", status: http.StatusNoContent, kinds: []string{"request_deleted"}},
			{as: sam, do: follow, req: "kettle", status: http.StatusNotFound, code: "not_found"},
		}
		for i, s := range steps {
			path := mine + "/" + id[s.req]
			if s.do != cancel {
				path += "/following"
			}
			history := w.Kinds(t, ada)
			a := w.Call(t, s.as, calls[s.do], path, nil)
			if a.Status != s.status {
				t.Fatalf("step %d, %s %s %s: answered %d %s, want %d", i, s.as.Name, s.do, s.req, a.Status, a.Body, s.status)
			}
			if got := newKinds(t, w, ada, history); !slices.Equal(got, s.kinds) || s.code != "" && problemOf(t, a).Code != s.code {
				t.Errorf("step %d: answered %s and recorded %v, want %s and %v", i, a.Body, got, s.code, s.kinds)
			}
			if s.code == "" {
				holds(t, w, ada, id[s.req], s.holder, s.watchers)
			}
		}
	})
}

// holds checks holder holds Request id with watchers Watchers, or with
// no holder that id is gone.
func holds(t *testing.T, w *requeststest.World, ada requeststest.Person, id string, holder *requeststest.Person, watchers int) {
	t.Helper()
	if holder == nil {
		if read := w.Call(t, ada, http.MethodGet, mine+"/"+id, nil); read.Status != http.StatusNotFound {
			t.Errorf("%s reads %d %s, want gone", id, read.Status, read.Body)
		}
		return
	}
	r := requeststest.Decode[memberRequest](t, w.Call(t, *holder, http.MethodGet, mine+"/"+id, nil), http.StatusOK)
	if !r.Mine || r.Following || r.Watchers != watchers {
		t.Errorf("to %s, %s reads mine %v, following %v, %d Watchers, want mine, not following, %d", holder.Name, id, r.Mine, r.Following, r.Watchers, watchers)
	}
}

// A Request's note reaches its requester, its Watchers and Admins only.
func TestPrivacyOfOneRequest(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := requeststest.New(t)
		ada := w.Admin(t, "Ada Okafor")
		one, _ := w.Types(t, ada)
		sam, lin, noor := w.Member(t, "Sam Reed", nil), w.Member(t, "Lin Park", nil), w.Member(t, "Noor Haddad", nil)
		const note = "For the weekend"
		id := requeststest.Decode[struct {
			Request memberRequest `json:"request"`
		}](t, w.Call(t, sam, http.MethodPost, mine, asked{ContentType: one.ID, Key: w.Key(t, one, "The Quiet Orchard"), Note: note}), http.StatusCreated).Request.ID
		if a := w.Call(t, lin, http.MethodPut, mine+"/"+id+"/following", nil); a.Status != http.StatusNoContent {
			t.Fatalf("Lin following = %d %s", a.Status, a.Body)
		}
		for _, c := range []struct {
			viewer               requeststest.Person
			note                 bool
			mineWant, followWant bool
		}{
			{sam, true, true, false},
			{lin, true, false, true},
			{ada, true, false, false},
			{noor, false, false, false},
		} {
			r := requeststest.Decode[memberRequest](t, w.Call(t, c.viewer, http.MethodGet, mine+"/"+id, nil), http.StatusOK)
			if (r.Note == note) != c.note || r.Mine != c.mineWant || r.Following != c.followWant {
				t.Errorf("to %s: note %q, mine %v, following %v; want the note %v, mine %v, following %v", c.viewer.Name, r.Note, r.Mine, r.Following, c.note, c.mineWant, c.followWant)
			}
			if r.Requester == nil || *r.Requester != sam.Name {
				t.Errorf("to %s: the requester reads %v, want %s", c.viewer.Name, r.Requester, sam.Name)
			}
		}
		if a := w.Call(t, noor, http.MethodGet, mine+"/0199f3c0-1111-7000-8000-0000000000ff", nil); a.Status != http.StatusNotFound {
			t.Errorf("an unknown id answered %d %s, want 404", a.Status, a.Body)
		}
	})
}

// A Member's status lists each type they can ask for at the default limit
// with nothing used, renewing at a Monday midnight in the zone it names.
func TestStatusOfANewMember(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := requeststest.New(t)
		sam := w.Member(t, "Sam Reed", nil)
		st := requeststest.Decode[struct {
			Open        bool   `json:"open"`
			AutoApprove bool   `json:"autoApprove"`
			Zone        string `json:"zone"`
			Types       []struct {
				ContentType string    `json:"contentType"`
				Used        int       `json:"used"`
				Limit       *int      `json:"limit"`
				RenewsAt    time.Time `json:"renewsAt"`
			} `json:"types"`
		}](t, w.Call(t, sam, http.MethodGet, mine+"/status", nil), http.StatusOK)
		if !st.Open || st.AutoApprove || len(st.Types) != 2 {
			t.Fatalf("status = %+v, want open, no auto-approve and two types", st)
		}
		zone, err := time.LoadLocation(st.Zone)
		if err != nil {
			t.Fatal(err)
		}
		for _, ty := range st.Types {
			at := ty.RenewsAt.In(zone)
			if ty.Used != 0 || ty.Limit == nil || *ty.Limit != 5 || at.Weekday() != time.Monday || at.Hour() != 0 || at.Minute() != 0 {
				t.Errorf("%s: used %d, limit %v, renews %v; want 0 of 5, renewing at a Monday midnight", ty.ContentType, ty.Used, ty.Limit, at)
			}
		}
	})
}
