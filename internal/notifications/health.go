package notifications

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/jatassi/slipstream/internal/health"
	"github.com/jatassi/slipstream/internal/live"
	"github.com/jatassi/slipstream/internal/nodes"
	"github.com/jatassi/slipstream/internal/notifications/internal/db"
	"github.com/jatassi/slipstream/internal/notifications/providers"
	"github.com/jatassi/slipstream/internal/setting"
	"github.com/jatassi/slipstream/internal/storage"
)

// HealthAbout is the Notifications category: one item per Admin
// connection that is on and isn't sending, and one for the Members'
// Emails.
var HealthAbout = health.About{
	ID: health.NotificationsID, Label: "Notifications", Phrase: "notification connections",
	Events: []live.Event{ChangedEvent, nodes.ChangedEvent},
}

// HealthSource builds method values only, so a Node can bind it before the
// service runs.
func (s *Service) HealthSource() health.Source {
	return health.Source{Answer: s.answer}
}

// answer words each Admin connection that is paused, or has failed or
// waited for at least Warn when a connection has failed for, and the one
// item for the Members' built-in Emails. Next is when the next one
// crosses that time.
func (s *Service) answer(ctx context.Context) (health.Answer, error) {
	var a health.Answer
	var admins, emails statusRead
	err := s.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[file]) error {
		var err error
		if admins, err = s.statusesIn(ctx, r, adminRows); err != nil {
			return err
		}
		emails, err = s.statusesIn(ctx, r, memberMailRows)
		return err
	})
	if err != nil {
		return a, err
	}
	now, warn := time.Now(), admins.warn
	for _, v := range slices.Concat(admins.views, emails.views) {
		if st := v.Status; (st.Shown == ShownFailing || st.Shown == ShownWaiting) && st.Level == health.None {
			if next := st.Since.Add(warn); a.Next.IsZero() || next.Before(a.Next) {
				a.Next = next
			}
		}
	}
	w := s.wording(now, 0)
	for _, v := range admins.views {
		st := v.Status
		if st.Level == health.None {
			continue
		}
		label, reason := s.label(v.Connection), w.reason(s.provider(v.Provider), st.Reason)
		it := health.Item{Key: health.KeyOf(v.ID.String()), Level: st.Level}
		it.Action = health.LinkAction("/settings/notifications", "Open Notifications")
		switch st.Shown {
		case ShownPaused:
			it.Subject = label + " is paused"
			it.Text = reason + " Edit the connection to fix it, then test it."
		case ShownWaiting:
			it.Subject = "Messages to " + label + " are waiting"
			it.Text = fmt.Sprintf("Messages have waited since %s. %s %s", s.clock(st.Since), reason, waitingWords(st.Waiting))
		case ShownFailing:
			it.Subject = "Messages to " + label + " are failing"
			it.Text = fmt.Sprintf("Messages have failed since %s. %s %s", s.clock(st.Since), reason, waitingWords(st.Waiting))
		case ShownOff, ShownOK, ShownHolding:
		}
		a.Items = append(a.Items, it)
	}
	if it, ok := s.memberMailItem(emails.views, emails.world, now, warn); ok {
		a.Items = append(a.Items, it)
	}
	return a, nil
}

func waitingWords(n int) string {
	if n == 1 {
		return "1 message is waiting."
	}
	return setting.Grouped(n) + " messages are waiting."
}

// memberMailKey is the one item for every Member's built-in Email.
const memberMailKey = "member-email"

// memberMailRows are the built-in Emails Health reads: those with a
// message due, and those paused because the mail server refused
// SlipStream's sign-in.
func memberMailRows(ctx context.Context, q *db.Queries) ([]db.NotificationsConnection, error) {
	paused, err := q.ListPausedOwned(ctx, *jsonText([]providers.ReasonCode{providers.MailAuth}))
	if err != nil {
		return nil, err
	}
	out := make([]db.NotificationsConnection, 0, len(paused))
	for _, p := range paused {
		out = append(out, p.NotificationsConnection)
	}
	due, err := q.ListDueEmails(ctx)
	if err != nil {
		return nil, err
	}
	for _, id := range due {
		if slices.ContainsFunc(out, func(c db.NotificationsConnection) bool { return c.ID == id }) {
			continue
		}
		row, err := q.GetConnection(ctx, id)
		if err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, nil
}

// memberMailItem is an Error while a built-in Email is paused because the
// mail server refused SlipStream's sign-in, and a Warning while one has
// failed for at least warn for a reason other than its own address. It
// answers none while mail isn't set up.
func (s *Service) memberMailItem(views []View, w world, now time.Time, warn time.Duration) (health.Item, bool) {
	if !w.mailSetUp {
		return health.Item{}, false
	}
	var paused, failing *Status
	waiting := 0
	for _, v := range views {
		st := v.Status
		waiting += st.Waiting
		switch {
		case st.Shown == ShownPaused && st.Reason.Code == providers.MailAuth:
			paused = &st
		case (st.Shown == ShownFailing || st.Shown == ShownWaiting) && st.Reason.Code != providers.MailRecipient && now.Sub(st.Since) >= warn:
			if failing == nil || st.Since.Before(failing.Since) {
				failing = &st
			}
		}
	}
	it := health.Item{Key: health.KeyOf(memberMailKey)}
	it.Action = health.LinkAction("/settings/email", "Open Email")
	email := s.provider(emailProvider)
	switch {
	case paused != nil:
		it.Level, it.Subject = health.Fail, "Emails to Members are paused"
		it.Text = s.wording(now, 0).reason(email, paused.Reason) + " Fix the mail server in Email settings, then send a test email."
	case failing != nil:
		it.Level, it.Subject = health.Warn, "Emails to Members are failing"
		it.Text = fmt.Sprintf("Emails to Members have failed since %s. %s SlipStream retries automatically, and %s",
			s.clock(failing.Since), s.wording(now, 0).reason(email, failing.Reason), waitingWords(waiting))
	default:
		return health.Item{}, false
	}
	return it, true
}

func (s *Service) clock(t time.Time) string { return t.In(s.cfg.Zone()).Format("15:04") }
