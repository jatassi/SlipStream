package notifications

import (
	"context"
	"maps"
	"slices"
	"time"

	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/mail"
	"github.com/jatassi/slipstream/internal/notifications/internal/db"
	"github.com/jatassi/slipstream/internal/notifications/providers"
	"github.com/jatassi/slipstream/internal/storage"
)

// world is what ends a Member connection's pause, read once per pass and
// per status read.
type world struct {
	mailSetUp bool
	// mailSaved is zero for never.
	mailSaved   time.Time
	memberLocal bool
	// emails are the addresses of the owners of loaded Emails paused for
	// mail_recipient.
	emails map[identity.AccountID]string
}

// lifts is, per pause reason, what ends the pause.
var lifts = map[providers.ReasonCode]func(c Connection, l Line, w world) bool{
	providers.MailAuth:       func(_ Connection, l Line, w world) bool { return l.Since.Before(w.mailSaved) },
	providers.MailNotSetUp:   func(_ Connection, l Line, w world) bool { return w.mailSetUp && l.Since.Before(w.mailSaved) },
	providers.MailRecipient:  func(c Connection, l Line, w world) bool { return w.emails[*c.Owner] != l.Reason.To },
	providers.PrivateAddress: func(_ Connection, _ Line, w world) bool { return w.memberLocal },
}

// liftable is the codes lifts reads, as ListPausedOwned takes them.
var liftable = *jsonText(slices.Sorted(maps.Keys(lifts)))

// fresh is whether l starts afresh: it is behind c's revision, or c is a
// Member's connection, paused, and its reason lifts.
func fresh(c Connection, l Line, w world) bool {
	if l.Revision < c.Revision {
		return true
	}
	lift, ok := lifts[l.Reason.Code]
	return ok && c.Owner != nil && l.State == Paused && lift(c, l, w)
}

func (s *Service) worldIn(ctx context.Context, r storage.Reader[file], owners []identity.AccountID) (world, error) {
	m, err := mail.ReadSettings(ctx, r)
	if err != nil {
		return world{}, err
	}
	settings, err := db.New(r).GetSettings(ctx)
	if err != nil {
		return world{}, err
	}
	w := world{mailSetUp: m.Host != "", mailSaved: m.SavedAt, memberLocal: MemberLocal.Value(settings.MemberLocal), emails: map[identity.AccountID]string{}}
	return w, w.learn(ctx, r, owners)
}

// learn reads the address of each of owners.
func (w world) learn(ctx context.Context, r storage.Reader[file], owners []identity.AccountID) error {
	contacts, err := identity.Contacts(ctx, r, owners)
	for a, c := range contacts {
		w.emails[a] = c.Email
	}
	return err
}

// recipients are the owners of conns paused because the mail server
// refused their address.
func recipients(conns []Connection, lines map[ConnectionID]Line) []identity.AccountID {
	var out []identity.AccountID
	for _, c := range conns {
		if l := lineFor(lines, c); c.Owner != nil && l.State == Paused && l.Reason.Code == providers.MailRecipient {
			out = append(out, *c.Owner)
		}
	}
	return out
}

// Freshened is the one wake for a change elsewhere that may end a pause:
// mail saved, the local network allowed, an Account's address changed.
// It tells each owner whose pause ended, re-answers Health when a
// built-in Email is among them, and wakes the dispatcher to send what
// waited.
func (s *Service) Freshened(ctx context.Context) error {
	var freed []Connection
	err := s.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[file]) error {
		var err error
		freed, err = s.freedIn(ctx, r)
		return err
	})
	if err != nil {
		return err
	}
	owners := map[identity.AccountID]bool{}
	for _, c := range freed {
		owners[*c.Owner] = true
	}
	for a := range owners {
		s.cfg.Mine.Publish(ctx, a.UUID, MyChanged{Connections: true})
	}
	if slices.ContainsFunc(freed, Connection.Builtin) {
		s.cfg.Changed.Publish(ctx, Changed{})
	}
	s.ring()
	return nil
}

// freedIn is the Member connections paused for a reason the world now
// lifts.
func (s *Service) freedIn(ctx context.Context, r storage.Reader[file]) ([]Connection, error) {
	q := db.New(r)
	paused, err := q.ListPausedOwned(ctx, liftable)
	if err != nil || len(paused) == 0 {
		return nil, err
	}
	conns := make([]Connection, len(paused))
	ids := make([]ConnectionID, len(paused))
	for i, row := range paused {
		if conns[i], err = connectionOf(row.NotificationsConnection); err != nil {
			return nil, err
		}
		ids[i] = conns[i].ID
	}
	lines, err := linesOf(ctx, q, ids)
	if err != nil {
		return nil, err
	}
	w, err := s.worldIn(ctx, r, recipients(conns, lines))
	if err != nil {
		return nil, err
	}
	var freed []Connection
	for _, c := range conns {
		if fresh(c, lineFor(lines, c), w) {
			freed = append(freed, c)
		}
	}
	return freed, nil
}
