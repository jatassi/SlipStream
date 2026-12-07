package identity_test

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/identity/identitytest"
	"github.com/jatassi/slipstream/internal/mail"
	"github.com/jatassi/slipstream/internal/secret"
	"github.com/jatassi/slipstream/internal/storage/storagetest"
)

type settled struct {
	account identity.AccountID
	kind    mail.OutcomeKind
}

// TestABatchOfResetLinksSkipsWhoCantUseOneAndReplacesEarlierLinks issues
// to Lin and Kit, brought in with no PIN, Kit with no email; Ola, turned
// off; and Grace, who has a PIN. Lin and Grace get links, Lin's to set
// her PIN. Issuing to Lin again withdraws her first link.
func TestABatchOfResetLinksSkipsWhoCantUseOneAndReplacesEarlierLinks(t *testing.T) {
	ctx := t.Context()
	lib := storagetest.Library(t, secret.Schema(), identity.Schema(), mail.Schema())
	keys, err := secret.Open(ctx, lib, filepath.Join(t.TempDir(), secret.KeyFile))
	if err != nil {
		t.Fatal(err)
	}
	sender, outbox := identitytest.Mail(t)
	svc, err := identity.New(ctx, identity.Config{Library: lib, Pepper: keys.PINPepper(), Sealer: keys.Sealer(), Hub: identitytest.Hub(t), Mail: sender, Outbox: outbox})
	if err != nil {
		t.Fatal(err)
	}
	lin := identitytest.BroughtIn(t, lib, identity.NewAccount{Email: "lin@example.com", DisplayName: "Lin"})
	kit := identitytest.BroughtIn(t, lib, identity.NewAccount{DisplayName: "Kit"})
	ola := identitytest.BroughtIn(t, lib, identity.NewAccount{Email: "ola@example.com", DisplayName: "Ola", Disabled: true})
	grace := identitytest.Member(t, lib, "grace@example.com")
	everyone := []identity.AccountID{lin, kit, ola, grace}

	if _, err := svc.IssueResetLinks(ctx, identity.Admin{}, everyone); !errors.Is(err, identity.ErrAddressUnset) {
		t.Fatalf("with no address the batch = %v, want ErrAddressUnset", err)
	}
	address, err := identity.ParseAddress("https://slipstream.example.com")
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.SetAddress(ctx, identity.Admin{}, address); err != nil {
		t.Fatal(err)
	}

	unmailed, err := svc.IssueResetLinks(ctx, identity.Admin{}, []identity.AccountID{grace})
	if err != nil || unmailed.Mail || len(unmailed.Links) != 1 {
		t.Fatalf("with mail not set up the batch = %+v, %v; want one link to copy", unmailed, err)
	}
	host := "smtp.example.com"
	if _, err := mail.New(mail.Config{Library: lib, Sealer: keys.Sealer()}).Update(ctx, mail.Patch{Host: &host}); err != nil {
		t.Fatal(err)
	}

	first, err := svc.IssueResetLinks(ctx, identity.Admin{}, everyone)
	if err != nil {
		t.Fatal(err)
	}
	if got := accounts(first.Links); !slices.Equal(got, []identity.AccountID{lin, grace}) || !first.Mail {
		t.Fatalf("the batch links %v with mail %v, want Lin and Grace, emailed", got, first.Mail)
	}
	if lin, grace := link(t, svc, first.Links[0].URL), link(t, svc, first.Links[1].URL); !lin.SetPIN || grace.SetPIN {
		t.Fatalf("Set your PIN reads %v on Lin's page and %v on Grace's, want only on Lin's, who has no PIN", lin.SetPIN, grace.SetPIN)
	}
	if _, err := svc.Link(ctx, identity.ResetLink, token(unmailed.Links[0].URL)); !isDead(err, identity.Withdrawn) {
		t.Fatalf("Grace's earlier link = %v, want withdrawn", err)
	}

	again, err := svc.IssueResetLinks(ctx, identity.Admin{}, []identity.AccountID{lin})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Link(ctx, identity.ResetLink, token(first.Links[0].URL)); !isDead(err, identity.Withdrawn) {
		t.Fatalf("Lin's first link = %v, want withdrawn", err)
	}

	got := make(chan settled, 2)
	svc.SendResetLinks(again, func(_ context.Context, l identity.IssuedLink, o mail.Outcome) { got <- settled{l.Account, o.Kind} })
	m := sender.Wait(t, "lin@example.com")
	if m.Subject != "Set your PIN for slipstream.example.com" || !strings.Contains(m.Text, again.Links[0].URL) ||
		!strings.Contains(m.Text, "Your Admin moved SlipStream to a new version.") || strings.Contains(m.Text, "signed out") {
		t.Fatalf("Lin's email = %q\n%s", m.Subject, m.Text)
	}
	wantSettled(t, got, settled{lin, mail.Sent})

	svc.SendResetLinks(unmailed, nil)
	svc.SendResetLinks(first, func(_ context.Context, l identity.IssuedLink, o mail.Outcome) { got <- settled{l.Account, o.Kind} })
	sender.Wait(t, "lin@example.com")
	if m := sender.Wait(t, "grace@example.com"); m.Subject != "Reset your PIN for slipstream.example.com" {
		t.Fatalf("Grace's email = %q, want the Reset email", m.Subject)
	}
	wantSettled(t, got, settled{lin, mail.Sent}, settled{grace, mail.Sent})
	if n := len(sender.Sent()); n != 3 {
		t.Fatalf("%d emails went out, want 3: none for the links issued with mail not set up", n)
	}
}

func wantSettled(t *testing.T, got <-chan settled, want ...settled) {
	t.Helper()
	for _, w := range want {
		if s := <-got; s != w {
			t.Fatalf("settled %+v, want %+v", s, w)
		}
	}
}

func accounts(links []identity.IssuedLink) []identity.AccountID {
	out := make([]identity.AccountID, len(links))
	for i, l := range links {
		out[i] = l.Account
	}
	return out
}

func token(url string) identity.LinkToken {
	_, t, _ := strings.Cut(url, "#token=")
	return identity.ParseLinkToken(t)
}

func link(t *testing.T, svc *identity.Service, url string) identity.LiveLink {
	t.Helper()
	l, err := svc.Link(t.Context(), identity.ResetLink, token(url))
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func isDead(err error, why identity.DeadReason) bool {
	dead, ok := errors.AsType[*identity.DeadError](err)
	return ok && dead.Reason == why
}
