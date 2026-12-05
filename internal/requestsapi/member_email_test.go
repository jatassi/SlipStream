package requestsapi_test

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/jatassi/slipstream/internal/requests/requeststest"
)

// memberAsks is as's Request for title, a Work of ct.
func memberAsks(t *testing.T, w *requeststest.World, as requeststest.Person, ct requeststest.Type, title string) string {
	t.Helper()
	return requeststest.Decode[struct {
		Request memberRequest `json:"request"`
	}](t, w.Call(t, as, http.MethodPost, mine, asked{ContentType: ct.ID, Key: w.Key(t, ct, title)}), http.StatusCreated).Request.ID
}

// approveAsMade has ada approve Request id as it was made.
func approveAsMade(t *testing.T, w *requeststest.World, ada requeststest.Person, id string) {
	t.Helper()
	if a := w.Call(t, ada, http.MethodPost, "/api/v1/requests/"+id+"/approve", map[string]any{}); a.Status != http.StatusOK {
		t.Fatalf("approving %s = %d %s, want 200", id, a.Status, a.Body)
	}
}

// notificationItems is the subject of each Health item under
// Notifications.
func notificationItems(t *testing.T, w *requeststest.World) []string {
	t.Helper()
	page := requeststest.Decode[struct {
		Categories []struct {
			ID    string `json:"id"`
			Items []struct {
				Subject string `json:"subject"`
			} `json:"items"`
		} `json:"categories"`
	}](t, w.Keyed(t, http.MethodGet, "/api/v1/system/health", nil), http.StatusOK)
	var out []string
	for _, c := range page.Categories {
		if c.ID != "notifications" {
			continue
		}
		for _, it := range c.Items {
			out = append(out, it.Subject)
		}
	}
	return out
}

// myEmail is a built-in Email's status as its owner reads it.
type myEmail struct {
	Shown   string `json:"shown"`
	Waiting int    `json:"waiting"`
}

func emailOf(t *testing.T, w *requeststest.World, as requeststest.Person) myEmail {
	t.Helper()
	return requeststest.Decode[struct {
		Email struct {
			Status myEmail `json:"status"`
		} `json:"email"`
	}](t, w.Call(t, as, http.MethodGet, "/api/v1/account/notifications/connections", nil), http.StatusOK).Email.Status
}

// mailedTo is the address of each of letters, sorted, failing the test
// for one that doesn't link Your Account's Notifications.
func mailedTo(t *testing.T, letters []requeststest.Letter) []string {
	t.Helper()
	var out []string
	for _, l := range letters {
		out = append(out, l.To)
		if link := "https://home.example.test/portal/account#notifications"; !strings.Contains(l.Text, link) {
			t.Errorf("the email to %s doesn't link %s:\n%s", l.To, link, l.Text)
		}
	}
	slices.Sort(out)
	return out
}

// Ada approves three of Sam's Requests: one while mail isn't set up, one
// while the mail server is out of reach and then turned off, and one Sam
// and 29 followers hear once it is set up. Sam owns a Webhook named
// "Email". Nothing waits for Sam's Email after the first two, and nothing
// reaches the mail server or Health for them. The third reaches each
// reader's address once, linking Your Account's Notifications, over one
// SMTP session at a time.
func TestMemberEmail(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := requeststest.New(t, quiet, hearingCatalog)
		sink := w.ServeSink(t)
		ada, sam := w.Admin(t, "Ada Okafor"), w.Member(t, "Sam Reed", nil)
		one, _ := w.Types(t, ada)
		named := hook(sink, "/sam", nil)
		named["name"] = "Email"
		w.Connect(t, sam, named)
		mailAt := func(t *testing.T, host string) {
			t.Helper()
			if a := w.Keyed(t, http.MethodPatch, "/api/v1/mail/settings", map[string]any{"host": host, "port": 2525, "fromAddress": "slipstream@home.test"}); a.Status != http.StatusOK {
				t.Fatalf("saving the mail host %q = %d %s, want 200", host, a.Status, a.Body)
			}
		}

		approveAsMade(t, w, ada, memberAsks(t, w, sam, one, "Juniper Station"))
		w.Settled(t)
		if got := emailOf(t, w, sam); got != (myEmail{Shown: "ok"}) {
			t.Errorf("while mail isn't set up, Sam's Email reads %+v, want ok with nothing waiting", got)
		}
		mailAt(t, "127.0.0.41")
		approveAsMade(t, w, ada, memberAsks(t, w, sam, one, "Wren Hollow"))
		w.Settled(t)
		mailAt(t, "")
		w.Advance(5 * time.Minute)
		box := w.ServeMail(t)
		w.Advance(5 * time.Minute)
		if got := box.Letters(); len(got) != 0 {
			t.Errorf("the mail server received %+v from before it was set up, want nothing", got)
		}
		if got := emailOf(t, w, sam); got.Waiting != 0 || got.Shown == "paused" {
			t.Errorf("after mail was turned off, Sam's Email reads %+v, want nothing waiting and not paused", got)
		}
		if got := notificationItems(t, w); len(got) != 0 {
			t.Errorf("Health's Notifications items are %v, want none", got)
		}

		id := memberAsks(t, w, sam, one, "Cobalt Ferry")
		want := []string{sam.Email}
		for i := range 29 {
			p := w.Member(t, fmt.Sprintf("Reader %d", i+1), nil)
			w.FollowAs(t, p, id)
			want = append(want, p.Email)
		}
		w.Settled(t)
		invited := len(box.Letters())
		approveAsMade(t, w, ada, id)
		w.Settled(t)
		slices.Sort(want)
		if got := mailedTo(t, box.Letters()[invited:]); !slices.Equal(got, want) {
			t.Errorf("the mail server received emails to %v, want one to each of %v", got, want)
		}
		if n := box.Sessions(); n != 1 {
			t.Errorf("the mail server had %d sessions open at once, want 1", n)
		}
	})
}
