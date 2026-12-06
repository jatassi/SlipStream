package identityapi_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/identity/identitytest"
)

type broughtInRow struct {
	ID           string  `json:"id"`
	Email        *string `json:"email"`
	LastSignInAt *string `json:"lastSignInAt"`
	PIN          struct {
		State string `json:"state"`
	} `json:"pin"`
}

func (n *node) broughtInRows(admin string) map[string]broughtInRow {
	n.t.Helper()
	list := decode[struct {
		Accounts []broughtInRow `json:"accounts"`
	}](n.t, n.as(admin, http.MethodGet, "/api/v1/accounts", ""), http.StatusOK)
	out := map[string]broughtInRow{}
	for _, r := range list.Accounts {
		out[r.ID] = r
	}
	return out
}

func (n *node) signedIn(account identity.AccountID) bool {
	n.t.Helper()
	c, err := identity.Contact(n.t.Context(), n.lib, account)
	if err != nil {
		n.t.Fatal(err)
	}
	return c.SignedIn
}

// TestABroughtInAccountWaitsForAPINAndAnEmail brings in Lin, with an email,
// and Kit, without one. Neither has a PIN: signing in answers as a wrong
// PIN does, until a Reset link sets one. Kit gets no Reset link until an
// Admin adds an email.
func TestABroughtInAccountWaitsForAPINAndAnEmail(t *testing.T) {
	n := newNode(t)
	_, a := n.claimed()
	n.setAddress(a)
	lin := identitytest.BroughtIn(t, n.lib, identity.NewAccount{Email: "Lin@Example.com", DisplayName: "lin"})
	kit := identitytest.BroughtIn(t, n.lib, identity.NewAccount{DisplayName: "kit"})

	rows := n.broughtInRows(a)
	if r := rows[lin.String()]; r.Email == nil || *r.Email != "lin@example.com" || r.PIN.State != "unset" || r.LastSignInAt != nil {
		t.Fatalf("Lin's row = %+v", r)
	}
	if r := rows[kit.String()]; r.Email != nil || r.PIN.State != "unset" {
		t.Fatalf("Kit's row = %+v", r)
	}
	for _, pin := range []string{"0000", "1234"} {
		want(t, "Lin's PIN "+pin, n.signInFrom("192.0.2.1:1", "lin@example.com", pin, nil), wrongAnswer)
		want(t, "no Account's PIN "+pin, n.signInFrom("192.0.2.2:1", "nobody@example.com", pin, nil), wrongAnswer)
	}

	noEmail := problem(409, "account_no_email", "Add an email to send a Reset link")
	expect(t, n.as(a, http.MethodPost, "/api/v1/accounts/"+kit.String()+"/reset-link", `{}`), 409, noEmail)
	if w := n.as(a, http.MethodPatch, "/api/v1/accounts/"+kit.String(), `{"email":"kit@example.com"}`); w.Code != http.StatusOK ||
		!strings.Contains(w.Body.String(), `"email":"kit@example.com"`) {
		t.Fatalf("adding Kit's email = %d %s", w.Code, w.Body)
	}
	if w := n.as(a, http.MethodPost, "/api/v1/accounts/"+kit.String()+"/reset-link", `{}`); w.Code != http.StatusCreated {
		t.Fatalf("Kit's Reset link once an email is added = %d %s", w.Code, w.Body)
	}

	if n.signedIn(lin) {
		t.Fatal("Lin reads as signed in before she ever did")
	}
	issued := decode[struct {
		URL string `json:"url"`
	}](t, n.as(a, http.MethodPost, "/api/v1/accounts/"+lin.String()+"/reset-link", `{}`), http.StatusCreated)
	w := n.do(call{method: http.MethodPost, target: "/api/v1/reset-links/by-token/" + tokenOf(t, issued.URL) + "/pin", body: `{"pin":"8642"}`})
	if w.Code != http.StatusOK {
		t.Fatalf("Lin sets her PIN = %d %s", w.Code, w.Body)
	}
	if w := n.signIn("lin@example.com", "8642"); w.Code != http.StatusOK {
		t.Fatalf("Lin's new PIN = %d %s", w.Code, w.Body)
	}
	if !n.signedIn(lin) || n.broughtInRows(a)[lin.String()].PIN.State != "fine" {
		t.Fatalf("after setting her PIN Lin reads %+v, signed in %v", n.broughtInRows(a)[lin.String()], n.signedIn(lin))
	}
	for _, m := range n.mail.Sent() {
		if m.Subject == "Your SlipStream email was changed" {
			t.Fatalf("adding Kit's first email told an address: %+v", m)
		}
	}
}
