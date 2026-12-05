package requestsapi_test

import (
	"net/http"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/jatassi/slipstream/internal/requests/requeststest"
)

// notice is one Health item under Notifications, as the Admin reads it.
type notice struct {
	Level, Subject, Href string
}

// noticesOf is each Health item under Notifications.
func noticesOf(t *testing.T, w *requeststest.World) []notice {
	t.Helper()
	page := requeststest.Decode[struct {
		Categories []struct {
			ID    string `json:"id"`
			Items []struct {
				Level   string `json:"level"`
				Subject string `json:"subject"`
				Action  *struct {
					Href string `json:"href"`
				} `json:"action"`
			} `json:"items"`
		} `json:"categories"`
	}](t, w.Keyed(t, http.MethodGet, "/api/v1/system/health", nil), http.StatusOK)
	var out []notice
	for _, c := range page.Categories {
		if c.ID != "notifications" {
			continue
		}
		for _, it := range c.Items {
			n := notice{Level: it.Level, Subject: it.Subject}
			if it.Action != nil {
				n.Href = it.Action.Href
			}
			out = append(out, n)
		}
	}
	return out
}

// row is a Member connection's status as its owner reads it.
type row struct {
	Shown  string `json:"shown"`
	Reason string `json:"reason"`
}

// rowsOf is as's built-in Email and first connection, through
// listMyConnections.
func rowsOf(t *testing.T, w *requeststest.World, as requeststest.Person) (email, first row) {
	t.Helper()
	type status struct {
		Status row `json:"status"`
	}
	mine := requeststest.Decode[struct {
		Email       status   `json:"email"`
		Connections []status `json:"connections"`
	}](t, w.Call(t, as, http.MethodGet, "/api/v1/account/notifications/connections", nil), http.StatusOK)
	if len(mine.Connections) > 0 {
		first = mine.Connections[0].Status
	}
	return mine.Email.Status, first
}

// lettersTo is the subject of each letter to address since mark.
func lettersTo(box *requeststest.Mailbox, mark int, address string) []string {
	var out []string
	for _, l := range box.Letters()[mark:] {
		if l.To == address {
			out = append(out, l.Subject)
		}
	}
	return out
}

// pausing is one cause's World: Ada, a Content Type with one level, and
// what Ada's approvals send to.
type pausing struct {
	w   *requeststest.World
	ada requeststest.Person
	one requeststest.Type
}

// approved has as request title and Ada approve it.
func (p pausing) approved(t *testing.T, as requeststest.Person, title string) {
	t.Helper()
	approveAsMade(t, p.w, p.ada, memberAsks(t, p.w, as, p.one, title))
}

// noHealth fails the test for any Notifications item in Health.
func (p pausing) noHealth(t *testing.T, when string) {
	t.Helper()
	if got := noticesOf(t, p.w); len(got) != 0 {
		t.Errorf("%s, Health's Notifications items are %+v, want none", when, got)
	}
}

// A pause ends when its cause does, and Health follows. A refused sign-in
// pauses every Member's Email one at a time, after a Warning while they
// only failed; it is one Error opening Email, and saving the mail server
// clears it and sends what waited. Kim's Webhook to her home network
// pauses until Ada lets Member connections send there. A refused address
// pauses only that Email, never reaches Health, and the Member's new
// address gets what waited.
func TestAPauseEndsWhenItsCauseDoes(t *testing.T) {
	cases := []struct {
		name string
		run  func(t *testing.T, p pausing)
	}{
		{"a refused sign-in", signInRefused},
		{"a private address", privateAddress},
		{"a refused address", addressRefused},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				w := requeststest.New(t, quiet, hearingCatalog)
				ada := w.Admin(t, "Ada Okafor")
				one, _ := w.Types(t, ada)
				c.run(t, pausing{w: w, ada: ada, one: one})
			})
		})
	}
}

// signInRefused: the mail server fails for now, then refuses sign-in,
// then Ada saves mail.
func signInRefused(t *testing.T, p pausing) {
	box := p.w.ServeMail(t)
	sam, lin := p.w.Member(t, "Sam Reed", nil), p.w.Member(t, "Lin Park", nil)
	mark := len(box.Letters())
	box.RefuseSignIn(451)
	p.approved(t, sam, "Juniper Station")
	p.approved(t, lin, "Wren Hollow")
	p.w.Settled(t)
	if email, _ := rowsOf(t, p.w, sam); email.Shown != "failing" && email.Shown != "waiting" {
		t.Errorf("while the mail server fails for now, Sam's Email reads %+v, want failing", email)
	}
	p.noHealth(t, "before the failure lasted Warn when a connection has failed for")
	p.w.Advance(16 * time.Minute)
	if got, want := noticesOf(t, p.w), []notice{{"warn", "Emails to Members are failing", "/settings/email"}}; !slices.Equal(got, want) {
		t.Errorf("after 16 minutes failing, Health's Notifications items are %+v, want %+v", got, want)
	}

	box.RefuseSignIn(535)
	p.w.Advance(time.Hour)
	for _, m := range []requeststest.Person{sam, lin} {
		if email, _ := rowsOf(t, p.w, m); email.Shown != "paused" {
			t.Errorf("once the mail server refuses sign-in, %s's Email reads %+v, want paused", m.Name, email)
		}
	}
	if got, want := noticesOf(t, p.w), []notice{{"fail", "Emails to Members are paused", "/settings/email"}}; !slices.Equal(got, want) {
		t.Errorf("while sign-in is refused, Health's Notifications items are %+v, want %+v", got, want)
	}
	if got := box.Letters()[mark:]; len(got) != 0 {
		t.Errorf("the mail server received %+v while it refused sign-in, want nothing", got)
	}

	box.RefuseSignIn(0)
	if a := p.w.Keyed(t, http.MethodPatch, "/api/v1/mail/settings", map[string]string{"fromName": "SlipStream Home"}); a.Status != http.StatusOK {
		t.Fatalf("saving mail = %d %s, want 200", a.Status, a.Body)
	}
	p.w.Settled(t)
	p.noHealth(t, "after Ada saved mail")
	for _, m := range []requeststest.Person{sam, lin} {
		if got := lettersTo(box, mark, m.Email); len(got) != 1 {
			t.Errorf("after Ada saved mail, %s received %v, want the approval that waited", m.Name, got)
		}
		if email, _ := rowsOf(t, p.w, m); email.Shown != "ok" {
			t.Errorf("after Ada saved mail, %s's Email reads %+v, want ok", m.Name, email)
		}
	}
	if n := box.Sessions(); n != 1 {
		t.Errorf("the mail server had %d sessions open at once, want 1", n)
	}
}

// privateAddress: Kim's Webhook reaches her home network, then Ada lets
// Member connections send there.
func privateAddress(t *testing.T, p pausing) {
	sink := p.w.ServeSink(t)
	kim := p.w.Member(t, "Kim Ota", nil)
	p.w.Connect(t, kim, map[string]any{"name": "Home", "provider": "webhook", "on": true, "secrets": map[string]string{"url": sink.PrivateURL("/kim")}})
	p.approved(t, kim, "Juniper Station")
	p.w.Settled(t)
	if _, hook := rowsOf(t, p.w, kim); hook.Shown != "paused" || !strings.Contains(hook.Reason, "192.168.1.20") {
		t.Errorf("Kim's Webhook to her home network reads %+v, want paused naming 192.168.1.20", hook)
	}
	p.noHealth(t, "while Kim's Webhook is paused")

	body := map[string]any{"values": map[string]bool{"notifications.memberLocal": true}}
	if a := p.w.Call(t, p.ada, http.MethodPatch, "/api/v1/notifications/settings", body); a.Status != http.StatusOK {
		t.Fatalf("letting Member connections send to the local network = %d %s, want 200", a.Status, a.Body)
	}
	p.w.Settled(t)
	if got := sink.Received(); len(got) != 1 || got[0].Path != "/kim" {
		t.Errorf("once the local network is allowed, the Sink received %+v, want the approval that waited at /kim", got)
	}
	if _, hook := rowsOf(t, p.w, kim); hook.Shown != "ok" {
		t.Errorf("once the local network is allowed, Kim's Webhook reads %+v, want ok", hook)
	}
}

// addressRefused: the mail server refuses Sam's address, then his
// address changes.
func addressRefused(t *testing.T, p pausing) {
	box := p.w.ServeMail(t)
	sam, lin := p.w.Member(t, "Sam Reed", nil), p.w.Member(t, "Lin Park", nil)
	mark := len(box.Letters())
	box.RefuseRecipient(sam.Email)
	p.approved(t, sam, "Juniper Station")
	p.approved(t, lin, "Wren Hollow")
	p.w.Settled(t)
	if email, _ := rowsOf(t, p.w, sam); email.Shown != "paused" || !strings.Contains(email.Reason, sam.Email) {
		t.Errorf("Sam's Email to a refused address reads %+v, want paused naming %s", email, sam.Email)
	}
	if got := lettersTo(box, mark, lin.Email); len(got) != 1 {
		t.Errorf("Lin received %v, want her approval", got)
	}
	p.noHealth(t, "while Sam's Email is paused")

	moved := "sam.reed@home.example.test"
	if a := p.w.Keyed(t, http.MethodPatch, "/api/v1/accounts/"+sam.Account, map[string]string{"email": moved}); a.Status != http.StatusOK {
		t.Fatalf("changing Sam's email = %d %s, want 200", a.Status, a.Body)
	}
	p.w.Settled(t)
	if got := lettersTo(box, mark, moved); len(got) != 1 {
		t.Errorf("at Sam's new address, the mail server received %v, want the approval that waited", got)
	}
	if email, _ := rowsOf(t, p.w, sam); email.Shown != "ok" {
		t.Errorf("after Sam's address changed, his Email reads %+v, want ok", email)
	}
	p.noHealth(t, "after Sam's address changed")
}
