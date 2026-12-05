package notificationsapi_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/jatassi/slipstream/internal/api/ownertest"
	"github.com/jatassi/slipstream/internal/history/entry"
	"github.com/jatassi/slipstream/internal/notifications/notificationstest"
	"github.com/jatassi/slipstream/internal/storage"
)

const mine = "/api/v1/account/notifications"

type said struct{}

func (said) About() entry.About { return entry.About{} }

func heardRow(k entry.Kind, h entry.Hearing) entry.Row[said] {
	render := func(said, entry.Context) entry.Message { return entry.Message{Title: string(k)} }
	return entry.Row[said]{
		Spec: entry.Spec{Kind: k, Label: string(k), Group: entry.Requests}, Render: render,
		Member: &entry.Member[said]{Hearing: h, Render: render},
	}
}

// requests registers kinds Members hear: a switch that starts on with a
// kind that shares it, a switch that starts off, and a kind only the list
// gets.
var requests = notificationstest.Owner{Name: "requests", Rows: []entry.Entry{
	heardRow("ready", entry.Hearing{Label: "Ready to watch", On: true}),
	heardRow("ready_season", entry.Hearing{Shares: "ready"}),
	heardRow("approved", entry.Hearing{Label: "Approved"}),
	heardRow("delayed", entry.Hearing{BellOnly: true}),
}}

const (
	samsHook = `{"name":"Family","provider":"hook","on":true,"values":{"url":"https://hook.example/Sam"},"secrets":{"token":"token-of-Sam"}}`
	switches = `"switches":[{"kind":"ready","label":"Ready to watch","on":true},{"kind":"approved","label":"Approved","on":false}]`
	okStatus = `"status":{"shown":"ok","since":null,"until":null,"reason":"","waiting":0,"givenUp":0,"lastSent":null}`
	notFound = `{"status":404,"code":"notification_connection_not_found","title":"No notification connection has this id"}`
)

// emailID is the id of the one built-in Email s holds.
func (s served) emailID(t *testing.T) string {
	t.Helper()
	var id storage.UUID
	if err := s.w.Lib.QueryRowContext(context.Background(), "SELECT id FROM notifications_connection WHERE provider = 'email'").Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id.String()
}

type caller func(t *testing.T, method, path, body string) (int, string)

// wantNotFound calls each method on the connection at path, a POST as its
// Test, and wants each answered notification_connection_not_found.
func wantNotFound(t *testing.T, who string, call caller, path string, methods []string) {
	t.Helper()
	bodies := map[string]string{http.MethodPatch: `{"name":"Mine now"}`, http.MethodPost: "{}"}
	for _, method := range methods {
		target := path
		if method == http.MethodPost {
			target += "/test"
		}
		if code, got := call(t, method, target, bodies[method]); code != http.StatusNotFound || ownertest.Masked(got) != notFound+"\n" {
			t.Errorf("%s %s %s = %d %s, want %s", who, method, target, code, got, notFound)
		}
	}
}

func TestMembersReadOnlyTheirOwn(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := serve(t, requests)
		sam, lin := s.member(t, "sam@example.test"), s.member(t, "lin@example.test")
		_, got := sam.call(t, http.MethodPost, mine+"/connections", samsHook)
		samsConn := ownertest.FirstID(got)
		if code, got := sam.call(t, http.MethodPatch, mine+"/email", `{"events":["approved"]}`); code != http.StatusOK {
			t.Fatalf("editMyEmail = %d %s", code, got)
		}
		samsEmail := s.emailID(t)

		writes := []string{http.MethodPatch, http.MethodPost, http.MethodDelete}
		for _, c := range []struct {
			who     string
			call    caller
			base    string
			ids     []string
			methods []string
		}{
			{"Lin", lin.call, mine + "/connections/", []string{samsConn, samsEmail}, writes},
			{"Sam", sam.call, mine + "/connections/", []string{samsEmail}, writes},
			{"Ada", s.call, "/api/v1/notifications/connections/", []string{samsConn, samsEmail}, append([]string{http.MethodGet}, writes...)},
		} {
			for _, id := range c.ids {
				wantNotFound(t, c.who, c.call, c.base+id, c.methods)
			}
		}

		lin.want(t, http.MethodGet, mine+"/connections", "", http.StatusOK,
			`{"mailSetUp":false,`+switches+`,"email":{"events":["ready"],`+okStatus+`},"connections":[]}`)
		s.want(t, http.MethodGet, "/api/v1/notifications/connections", "", http.StatusOK, `{"connections":[]}`)
		if got := s.w.Health(); len(got.Items) != 0 {
			t.Errorf("Health = %+v, want no item for a Member's connection", got.Items)
		}
		sam.want(t, http.MethodGet, mine+"/connections", "", http.StatusOK,
			`{"mailSetUp":false,`+switches+`,"email":{"events":["approved"],`+okStatus+`},"connections":[`+
				`{"id":"id1","name":"Family","provider":"hook","on":true,"events":["ready"],"values":{"url":"https://hook.example/Sam"},"sealed":["token"],"shown":{},`+okStatus+`}]}`)
	})
}

func TestAMemberAddsTestsAndDeletesAConnection(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := serve(t, requests)
		s.add(t)
		sam := s.member(t, "sam@example.test")

		notOffered := func(provider string) string {
			return `{"status":422,"code":"notification_provider_not_offered","title":"Members can't add this provider","detail":"Members can't add ` + provider + ` connections."}`
		}
		for _, path := range []string{mine + "/connections/test", mine + "/connections"} {
			for _, c := range []struct{ body, want string }{
				{`{"name":"Run","provider":"script","values":{"path":"/scripts/run"}}`, notOffered("Custom Script")},
				{`{"name":"Inbox","provider":"email","secrets":{"addresses":"sam@example.test"}}`, notOffered("Email")},
				{strings.Replace(samsHook, `"on":true`, `"on":true,"events":["delayed"]`, 1),
					`{"status":422,"code":"unknown_event","title":"One of the events isn't in the list"}`},
			} {
				sam.want(t, http.MethodPost, path, c.body, http.StatusUnprocessableEntity, c.want)
			}
		}

		sam.want(t, http.MethodPost, mine+"/connections/test", samsHook, http.StatusOK, `{"node":""}`)
		sam.want(t, http.MethodPost, mine+"/connections", samsHook, http.StatusCreated,
			`{"id":"id1","name":"Family","provider":"hook","on":true,"events":["ready"],"values":{"url":"https://hook.example/Sam"},"sealed":["token"],"shown":{},`+okStatus+`}`)
		_, got := sam.call(t, http.MethodGet, mine+"/connections", "")
		id := ownertest.FirstID(strings.SplitN(got, `"connections":`, 2)[1])
		sam.want(t, http.MethodPost, mine+"/connections", samsHook, http.StatusUnprocessableEntity,
			`{"status":422,"code":"notification_field_refused","title":"A field of the connection can't be saved","detail":"Another connection already uses this name.","field":"name"}`)
		sam.want(t, http.MethodPost, mine+"/connections/"+id+"/test", "{}", http.StatusOK, `{"node":""}`)
		if sent := s.w.Courier.Received(notificationstest.URL("Sam")); len(sent) != 2 || sent[0].Title != "Test from SlipStream" || sent[1].Title != "Test from SlipStream" {
			t.Fatalf("Sam's Tests sent %+v, want two Test messages", sent)
		}

		sam.want(t, http.MethodPatch, mine+"/connections/"+id, `{"name":"Den","events":["approved","ready"]}`, http.StatusOK,
			`{"id":"id1","name":"Den","provider":"hook","on":true,"events":["ready","approved"],"values":{"url":"https://hook.example/Sam"},"sealed":["token"],"shown":{},`+okStatus+`}`)
		if code, got := sam.call(t, http.MethodDelete, mine+"/connections/"+id, ""); code != http.StatusNoContent {
			t.Fatalf("deleteMyConnection = %d %s", code, got)
		}
		sam.want(t, http.MethodGet, mine+"/connections", "", http.StatusOK,
			`{"mailSetUp":false,`+switches+`,"email":{"events":["ready"],`+okStatus+`},"connections":[]}`)
		if _, got := s.call(t, http.MethodGet, "/api/v1/notifications/connections", ""); strings.Count(got, `"id":`) != 1 {
			t.Fatalf("the Admins' connections = %s, want their Family alone", got)
		}
	})
}
