package requestsapi_test

import (
	"net/http"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/jatassi/slipstream/fakes/scenario"
	"github.com/jatassi/slipstream/internal/requests/requeststest"
)

// copperKettle gives Copper Kettle a release, so a Request for it lands.
func copperKettle(s *scenario.Scenario) {
	s.Releases = append(s.Releases, scenario.Release{
		Name: "Copper.Kettle.2012.1080p.WEB-DL.H264-FKW", TMDBID: 9000105,
		Video: &scenario.Video{Width: 1920, Height: 1080, Seconds: 6}, Seeders: 12, Seeded: true, AdvertisedSize: 2 << 30,
	})
}

type sentTo struct{ to, subject string }

// mailWalk is Sam requesting movies that land, Kim following from an
// Account the Admin disables, and the World's mail server once it serves.
type mailWalk struct {
	w             *requeststest.World
	ada, sam, kim requeststest.Person
	movie         requeststest.Type
	box           *requeststest.Mailbox
	id            string
	before        int
}

// lands has Sam request title, each of followers follow it, and waits
// until it is ready to watch.
func (e *mailWalk) lands(t *testing.T, title string, followers ...requeststest.Person) {
	t.Helper()
	w := e.w
	e.id = requeststest.Decode[struct {
		Request memberRequest `json:"request"`
	}](t, w.Call(t, e.sam, http.MethodPost, mine, asked{ContentType: e.movie.ID, Key: w.Key(t, e.movie, title)}), http.StatusCreated).Request.ID
	for _, f := range followers {
		if a := w.Call(t, f, http.MethodPut, mine+"/"+e.id+"/following", nil); a.Status != http.StatusNoContent {
			t.Fatalf("%s following = %d %s, want 204", f.Name, a.Status, a.Body)
		}
	}
	if slices.Contains(followers, e.kim) {
		if a := w.Keyed(t, http.MethodPatch, "/api/v1/accounts/"+e.kim.Account, map[string]bool{"disabled": true}); a.Status != http.StatusOK {
			t.Fatalf("disabling Kim = %d %s, want 200", a.Status, a.Body)
		}
	}
	w.Until(t, title+" is ready to watch", 3*time.Minute, func() bool {
		return requeststest.Decode[staged](t, w.Call(t, e.ada, http.MethodGet, "/api/v1/requests/"+e.id, nil), http.StatusOK).AvailableAt != nil
	})
}

// received is each message the mail server received since the last call,
// failing the test for one that doesn't link the latest Request.
func (e *mailWalk) received(t *testing.T) []sentTo {
	t.Helper()
	if e.box == nil {
		return nil
	}
	letters := e.box.Letters()
	var got []sentTo
	for _, l := range letters[e.before:] {
		got = append(got, sentTo{l.To, l.Subject})
		if link := "https://home.example.test/portal/requests/" + e.id; !strings.Contains(l.Text, link) {
			t.Errorf("the email to %s doesn't link %s:\n%s", l.To, link, l.Text)
		}
	}
	e.before = len(letters)
	slices.SortFunc(got, func(a, b sentTo) int { return strings.Compare(a.to, b.to) })
	return got
}

// Sam's two Requests land: the first while mail isn't set up, the second
// once it is, with Lin following and her email on, Noor following with
// hers off, and Kim following from a disabled Account. Each step checks
// every message the mail server received during it.
func TestReadyToWatchEmail(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := requeststest.New(t, quiet, copperKettle)
		e := &mailWalk{w: w, ada: w.Admin(t, "Ada Okafor"), sam: w.Member(t, "Sam Reed", nil), kim: w.Member(t, "Kim Sato", nil)}
		lin, noor := w.Member(t, "Lin Park", nil), w.Member(t, "Noor Haddad", nil)
		e.movie, _ = w.Types(t, e.ada)
		w.AutoApprove(t, e.ada, e.sam, map[string]int{e.movie.ID: 5})
		if a := w.Call(t, noor, http.MethodPut, mine+"/emails", map[string]bool{"on": false}); a.Status != http.StatusNoContent {
			t.Fatalf("Noor turning the ready email off = %d %s, want 204", a.Status, a.Body)
		}
		orchard := "The Quiet Orchard is ready to watch"
		for _, s := range []struct {
			name string
			do   func(t *testing.T)
			want []sentTo
		}{
			{"a stamp while mail isn't set up", func(t *testing.T) { e.lands(t, "Copper Kettle") }, nil},
			{"a stamp with mail set up", func(t *testing.T) {
				e.box = w.ServeMail(t)
				e.lands(t, "The Quiet Orchard", lin, noor, e.kim)
			}, []sentTo{{lin.Email, orchard}, {e.sam.Email, orchard}}},
			{"a second pass over the stamped Requests", func(t *testing.T) { w.Restart(t) }, nil},
		} {
			s.do(t)
			w.Settled(t)
			if got := e.received(t); !slices.Equal(got, s.want) {
				t.Errorf("%s: the mail server received %+v, want %+v", s.name, got, s.want)
			}
		}
	})
}
