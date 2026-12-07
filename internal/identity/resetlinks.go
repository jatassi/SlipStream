package identity

import (
	"context"
	"errors"
	"time"

	"github.com/jatassi/slipstream/internal/identity/internal/db"
	"github.com/jatassi/slipstream/internal/mail"
	"github.com/jatassi/slipstream/internal/storage"
)

// ResetLinks is one batch of Reset links, the copy list. The links are
// never stored: issuing again replaces them.
type ResetLinks struct {
	// ID is the batch ResetLinkSent names.
	ID    storage.UUID
	Links []IssuedLink
	// Mail is whether mail was set up when they were issued. Without it
	// SendResetLinks sends nothing and the links are only to copy.
	Mail     bool
	Lifetime time.Duration
}

// IssuedLink is one Account's Reset link and the email that carries it.
type IssuedLink struct {
	Account   AccountID
	Name      string
	Email     string
	URL       string
	ExpiresAt time.Time
	message   mail.Message
}

// IssueResetLinks issues, in one Write, a Reset link for each of ids that
// has an email and isn't turned off, in the order given, and ends each one's
// sessions. An Account with no PIN gets the Set your PIN email. It refuses
// ErrAddressUnset when any link is due.
func (s *Service) IssueResetLinks(ctx context.Context, by Admin, ids []AccountID) (ResetLinks, error) {
	return s.issueResetLinks(ctx, by, func(context.Context, *db.Queries) ([]AccountID, error) { return ids, nil })
}

// IssueResetLinksToNew is IssueResetLinks for every Account that has never
// signed in.
func (s *Service) IssueResetLinksToNew(ctx context.Context, by Admin) (ResetLinks, error) {
	return s.issueResetLinks(ctx, by, func(ctx context.Context, q *db.Queries) ([]AccountID, error) { return q.ListNeverSignedIn(ctx) })
}

type resetDue struct {
	row db.IdentityAccount
	out issued
}

func (s *Service) issueResetLinks(ctx context.Context, by Admin, pick func(context.Context, *db.Queries) ([]AccountID, error)) (ResetLinks, error) {
	issuerID, name := issuer(by)
	batch := ResetLinks{ID: storage.NewUUID()}
	var host string
	var due []resetDue
	err := s.write(ctx, func(ctx context.Context, q *db.Queries, fx *effects) error {
		ids, err := pick(ctx, q)
		if err != nil {
			return err
		}
		set, err := readSettings(ctx, q)
		if err != nil {
			return err
		}
		host, batch.Lifetime = set.Address.Host(), set.ResetLinkLifetime
		m, err := mail.ReadSettings(ctx, fx.tx)
		if err != nil {
			return err
		}
		batch.Mail = m.Host != ""
		for _, id := range ids {
			d, ok, err := s.issueReset(ctx, q, fx, id, issuerID)
			if err != nil {
				return err
			}
			if ok {
				due = append(due, d)
			}
		}
		return nil
	})
	if err != nil {
		return ResetLinks{}, err
	}
	data := linkMailData{AdminName: orYourAdmin(name), ServerName: host}
	for _, d := range due {
		l, err := s.issuedLink(d, data)
		if err != nil {
			return ResetLinks{}, err
		}
		batch.Links = append(batch.Links, l)
	}
	return batch, nil
}

// issueReset issues id's Reset link and ends its sessions, or answers false
// for an Account that is gone, turned off or has no email.
func (s *Service) issueReset(ctx context.Context, q *db.Queries, fx *effects, id, by AccountID) (resetDue, bool, error) {
	row, err := q.GetAccount(ctx, id)
	if errors.Is(err, storage.ErrNoRows) {
		return resetDue{}, false, nil
	}
	if err != nil || !row.DisabledAt.IsZero() || row.Email == nil {
		return resetDue{}, false, err
	}
	out, err := s.issue(ctx, q, fx, resetKind, linkTarget{email: *row.Email, account: id}, by)
	if err != nil {
		return resetDue{}, false, err
	}
	return resetDue{row: row, out: out}, true, endAllSessions(ctx, q, fx, id)
}

func (s *Service) issuedLink(d resetDue, data linkMailData) (IssuedLink, error) {
	email := *d.row.Email
	data.Email, data.URL, data.Expires = email, d.out.url, s.when(d.out.expires)
	m, err := resetMailOf(d.row).Render(mail.Address{Name: d.row.DisplayName, Email: email}, data)
	return IssuedLink{Account: d.row.ID, Name: d.row.DisplayName, Email: email, URL: d.out.url, ExpiresAt: d.out.expires, message: m}, err
}

// SendResetLinks emails b's links in the background, one at a time, while
// the Outbox lives. As each settles it publishes ResetLinkSent and, unless
// sent is nil, calls sent. A send cut short by shutdown calls neither.
func (s *Service) SendResetLinks(b ResetLinks, sent func(context.Context, IssuedLink, mail.Outcome)) {
	if !b.Mail || len(b.Links) == 0 {
		return
	}
	s.outbox.Go(func(ctx context.Context) {
		for _, l := range b.Links {
			out, err := s.mail.Send(ctx, l.message)
			if ctx.Err() != nil {
				return
			}
			if err != nil {
				out = mail.Outcome{Kind: mail.Failed, Reply: err.Error()}
			}
			s.resetSent.Publish(ctx, ResetLinkSent{Batch: b.ID.String(), Account: l.Account.String(), Sent: out.Kind == mail.Sent})
			if sent != nil {
				sent(ctx, l, out)
			}
		}
	}, "reset links", len(b.Links))
}
