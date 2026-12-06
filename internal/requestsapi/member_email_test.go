package requestsapi_test

import (
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/jatassi/slipstream/internal/mediaservers"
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

// Sam requests The Quiet Orchard and Lin follows it, each watching on a
// server of their own. Once it is ready to watch, each one's email opens
// it on their server, and the Work each reads names that link.
func TestReadyToWatchOpensInEachReadersServer(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := requeststest.New(t, quiet)
		box := w.ServeMail(t)
		ada, sam, lin := w.Admin(t, "Ada Okafor"), w.Member(t, "Sam Reed", nil), w.Member(t, "Lin Park", nil)
		one, _ := w.Types(t, ada)
		readyWait(t, w, ada, 0)
		links := map[string]mediaservers.OpenIn{
			sam.Email: {Label: "Jellyfin", Name: "Den", URL: "https://den.example.test/web/#/details?id=orchard"},
			lin.Email: {Label: "Plex", Name: "Attic", URL: "https://app.plex.tv/desktop#!/server/attic/details?key=orchard"},
		}
		w.OpenIn(sam, links[sam.Email])
		w.OpenIn(lin, links[lin.Email])

		id := memberAsks(t, w, sam, one, "The Quiet Orchard")
		w.FollowAs(t, lin, id)
		approveAsMade(t, w, ada, id)
		w.Until(t, "The Quiet Orchard is ready to watch", 3*time.Minute, func() bool {
			return requeststest.Decode[staged](t, w.Call(t, ada, http.MethodGet, "/api/v1/requests/"+id, nil), http.StatusOK).AvailableAt != nil
		})
		w.Settled(t)

		heard := map[string]bool{}
		for _, l := range box.Letters() {
			if !strings.Contains(l.Subject, "ready to watch") {
				continue
			}
			heard[l.To] = true
			if want := links[l.To]; !strings.Contains(l.Text, "Open in "+want.Label) || !strings.Contains(l.Text, want.URL) {
				t.Errorf("the email to %s doesn't open it in %s at %s:\n%s", l.To, want.Label, want.URL, l.Text)
			}
		}
		if len(heard) != 2 {
			t.Errorf("ready to watch was emailed to %v, want Sam and Lin", heard)
		}
		key := w.Key(t, one, "The Quiet Orchard")
		for _, p := range []requeststest.Person{sam, lin} {
			read := requeststest.Decode[struct {
				OpenIn []struct {
					Server string `json:"server"`
					App    string `json:"app"`
					URL    string `json:"url"`
				} `json:"openIn"`
			}](t, w.Call(t, p, http.MethodGet, "/api/v1/account/works/"+one.ID+"/"+url.PathEscape(key), nil), http.StatusOK)
			want := links[p.Email]
			if len(read.OpenIn) != 1 || read.OpenIn[0].Server != want.Name || read.OpenIn[0].App != want.Label || read.OpenIn[0].URL != want.URL {
				t.Errorf("%s reads Open in %+v, want one %s link to %s on %s", p.Name, read.OpenIn, want.Label, want.URL, want.Name)
			}
		}
	})
}
