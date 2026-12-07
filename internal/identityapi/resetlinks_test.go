package identityapi_test

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/identity/identitytest"
	"github.com/jatassi/slipstream/internal/live"
	"github.com/jatassi/slipstream/internal/mail"
)

type batchLinks struct {
	Batch    string `json:"batch"`
	Mail     bool   `json:"mail"`
	Lifetime int64  `json:"lifetime"`
	Links    []struct {
		Account string `json:"account"`
		Name    string `json:"name"`
		Email   string `json:"email"`
		URL     string `json:"url"`
	} `json:"links"`
}

func (b batchLinks) emails() []string {
	out := make([]string, len(b.Links))
	for i, l := range b.Links {
		out[i] = l.Email
	}
	return out
}

// TestAccountsSendResetLinksToEveryoneWhoNeverSignedIn sends from Accounts
// to Lin, brought in with no PIN, and Grace, a Member who never signed in.
// The Admin signed in, Kit has no email and Ola is turned off. Without mail
// the links are only to copy; with it they are emailed, each settling as an
// event, and the links copied before are withdrawn.
func TestAccountsSendResetLinksToEveryoneWhoNeverSignedIn(t *testing.T) {
	n := newNode(t)
	_, a := n.claimed()
	lin := identitytest.BroughtIn(t, n.lib, identity.NewAccount{Email: "lin@example.com", DisplayName: "Lin"})
	identitytest.BroughtIn(t, n.lib, identity.NewAccount{DisplayName: "Kit"})
	identitytest.BroughtIn(t, n.lib, identity.NewAccount{Email: "ola@example.com", DisplayName: "Ola", Disabled: true})
	grace := identitytest.Member(t, n.lib, "grace@example.com")

	expect(t, n.as(a, http.MethodPost, "/api/v1/accounts/reset-links", ""), http.StatusConflict, addressUnset)
	n.setAddress(a)

	copied := decode[batchLinks](t, n.as(a, http.MethodPost, "/api/v1/accounts/reset-links", ""), http.StatusCreated)
	if copied.Mail || copied.Lifetime != 86_400 || !slices.Equal(copied.emails(), []string{"lin@example.com", "grace@example.com"}) {
		t.Fatalf("without mail the batch = %+v, want Lin's and Grace's links to copy, for a day", copied)
	}
	if got := view(n, "reset", tokenOf(t, copied.Links[0].URL)); !strings.Contains(got, `"setPin":true`) {
		t.Fatalf("Lin's link page = %s, want Set your PIN", got)
	}
	if got := view(n, "reset", tokenOf(t, copied.Links[1].URL)); strings.Contains(got, `"setPin"`) {
		t.Fatalf("Grace's link page = %s, want a Reset link's", got)
	}

	host := "smtp.example.com"
	if _, err := mail.New(mail.Config{Library: n.lib}).Update(t.Context(), mail.Patch{Host: &host}); err != nil {
		t.Fatal(err)
	}
	sub := n.hub.Subscribe(live.Viewer{Admin: true}, n.start)
	defer sub.Close()
	sent := decode[batchLinks](t, n.as(a, http.MethodPost, "/api/v1/accounts/reset-links", ""), http.StatusCreated)
	if !sent.Mail || len(sent.Links) != 2 {
		t.Fatalf("with mail the batch = %+v, want two links emailed", sent)
	}
	if got := view(n, "reset", tokenOf(t, copied.Links[0].URL)); !strings.HasPrefix(got, `{"state":"dead","reason":"withdrawn"`) {
		t.Fatalf("Lin's copied link = %s, want withdrawn by the emailed batch", got)
	}
	if m := n.mail.Wait(t, "lin@example.com"); m.Subject != "Set your PIN for slipstream.example.com" || !strings.Contains(m.Text, sent.Links[0].URL) {
		t.Fatalf("Lin's email = %q\n%s", m.Subject, m.Text)
	}
	if m := n.mail.Wait(t, "grace@example.com"); m.Subject != "Reset your PIN for slipstream.example.com" {
		t.Fatalf("Grace's email = %q", m.Subject)
	}
	var settled []identity.ResetLinkSent
	for len(settled) < 2 {
		msg, err := sub.Next(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if s, ok := msg.Data.(identity.ResetLinkSent); ok {
			settled = append(settled, s)
		}
	}
	want := []identity.ResetLinkSent{{Batch: sent.Batch, Account: lin.String(), Sent: true}, {Batch: sent.Batch, Account: grace.String(), Sent: true}}
	if !slices.Equal(settled, want) {
		t.Fatalf("settled %+v, want %+v", settled, want)
	}
	if n := len(n.mail.Sent()); n != 2 {
		t.Fatalf("%d emails went out, want 2: none for the batch issued with mail not set up", n)
	}
}
