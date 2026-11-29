package requestsapi_test

import (
	"net/http"
	"slices"
	"testing"
	"testing/synctest"

	"github.com/jatassi/slipstream/internal/requests/requeststest"
)

// When a requester's Account goes, deleted or dropped by a restore, each
// of their Requests passes to its earliest Watcher, a Pending one with
// none is deleted, and the rest stay with a Former Member, whom the next
// follower replaces.
func TestPassOnWhenTheRequesterLeaves(t *testing.T) {
	for _, how := range []struct {
		name  string
		leave func(t *testing.T, w *requeststest.World, p requeststest.Person)
	}{
		{"deleted", func(t *testing.T, w *requeststest.World, p requeststest.Person) {
			w.DeleteAccount(t, p)
			w.Settled(t)
		}},
		{"dropped by a restore", func(t *testing.T, w *requeststest.World, p requeststest.Person) { w.RestoreWithout(t, p) }},
	} {
		t.Run(how.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) { passOnWalk(t, how.leave) })
		})
	}
}

func passOnWalk(t *testing.T, leave func(t *testing.T, w *requeststest.World, p requeststest.Person)) {
	w := requeststest.New(t, quiet)
	ada := w.Admin(t, "Ada Okafor")
	one, many := w.Types(t, ada)
	sam, lin, noor := w.Member(t, "Sam Reed", nil), w.Member(t, "Lin Park", nil), w.Member(t, "Noor Haddad", nil)
	firstLevel := func(title string) asked {
		key := w.Key(t, many, title)
		return asked{ContentType: many.ID, Key: key, Levels: []string{w.Record(t, many.ID, key).Levels[0].Key}}
	}
	const (
		gone   = "gone"
		former = "Former Member"
	)
	cases := []struct {
		name    string
		ask     asked
		decide  string
		watched bool
		// after is who holds it after Sam leaves: Lin, gone or former.
		after string
	}{
		{"Pending", asked{ContentType: one.ID, Key: w.Key(t, one, "Copper Kettle")}, "", false, gone},
		{"Pending and followed", asked{ContentType: one.ID, Key: w.Key(t, one, "Lanterns at Low Tide")}, "", true, lin.Name},
		{"approved", asked{ContentType: one.ID, Key: w.Key(t, one, "Saltmarsh Radio")}, "approve", false, former},
		{"approved and followed", firstLevel("The Tin Signal"), "approve", true, lin.Name},
		{"denied", firstLevel("Brass Meridian"), "deny", false, former},
	}
	ids := make([]string, len(cases))
	for i, c := range cases {
		ids[i] = askAs(t, w, sam, ada, lin, c.ask, c.decide, c.watched)
	}
	before := w.Kinds(t, ada)
	leave(t, w, sam)
	if got, want := requestKinds(newKinds(t, w, ada, before)), []string{"request_deleted", "request_passed_on", "request_passed_on"}; !slices.Equal(got, want) {
		t.Errorf("Sam leaving recorded %v, want %v", got, want)
	}
	for i, c := range cases {
		switch c.after {
		case gone:
			holds(t, w, ada, ids[i], nil, 0)
		case former:
			if r := formerOf(t, w, ada, ids[i]); r != nil {
				t.Errorf("%s: requester %s, want a Former Member", c.name, *r)
			}
		default:
			holds(t, w, ada, ids[i], &lin, 0)
		}
	}
	before = w.Kinds(t, ada)
	if a := w.Call(t, noor, http.MethodPut, mine+"/"+ids[2]+"/following", nil); a.Status != http.StatusNoContent {
		t.Fatalf("Noor following the Former Member's Request answered %d %s, want 204", a.Status, a.Body)
	}
	holds(t, w, ada, ids[2], &noor, 0)
	if got := requestKinds(newKinds(t, w, ada, before)); !slices.Equal(got, []string{"request_passed_on"}) {
		t.Errorf("Noor following recorded %v, want [request_passed_on]", got)
	}
}

// formerOf is the requester's id as the Admin reads Request id, nil for a
// Former Member.
func formerOf(t *testing.T, w *requeststest.World, ada requeststest.Person, id string) *string {
	t.Helper()
	r := requeststest.Decode[struct {
		Requester *struct {
			ID string `json:"id"`
		} `json:"requester"`
	}](t, w.Call(t, ada, http.MethodGet, "/api/v1/requests/"+id, nil), http.StatusOK)
	if r.Requester == nil {
		return nil
	}
	return &r.Requester.ID
}

// askAs is the id of a Request p made for ask, decide made by ada unless
// empty, and followed by lin when watched.
func askAs(t *testing.T, w *requeststest.World, p, ada, lin requeststest.Person, ask asked, decide string, watched bool) string {
	t.Helper()
	id := requeststest.Decode[struct {
		Request memberRequest `json:"request"`
	}](t, w.Call(t, p, http.MethodPost, mine, ask), http.StatusCreated).Request.ID
	if decide != "" {
		body := map[string]any{}
		if decide == "deny" {
			body["reason"] = "Not this week"
		}
		if a := w.Call(t, ada, http.MethodPost, "/api/v1/requests/"+id+"/"+decide, body); a.Status >= http.StatusMultipleChoices {
			t.Fatalf("%s %s answered %d %s", decide, ask.Key, a.Status, a.Body)
		}
	}
	if watched {
		if a := w.Call(t, lin, http.MethodPut, mine+"/"+id+"/following", nil); a.Status != http.StatusNoContent {
			t.Fatalf("Lin following %s answered %d %s", ask.Key, a.Status, a.Body)
		}
	}
	return id
}
