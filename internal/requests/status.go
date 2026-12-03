package requests

import (
	"context"
	"time"

	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/mail"
	"github.com/jatassi/slipstream/internal/requests/internal/db"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/works"
)

// Status is what a Member may request this week.
type Status struct {
	Open           bool
	AutoApprove    bool
	Zone           *time.Location
	Types          []TypeUse
	EmailWhenReady bool
	MailSetUp      bool
}

// TypeUse is one requestable type's limit and this week's use of it.
type TypeUse struct {
	Type   works.TypeID
	Noun   works.Noun
	Used   int
	Limit  Limit
	Renews time.Time
}

// Status is by's auto-approve and, for each requestable type that is on,
// their limit and how much of this week's they used.
func (s *Requests) Status(ctx context.Context, by identity.Account) (Status, error) {
	snap, err := s.wait(ctx)
	if err != nil {
		return Status{}, err
	}
	zone := s.cfg.Zone()
	start, renews := WeekOf(s.cfg.Clock(), zone)
	out := Status{Open: snap.settings.Open, Zone: zone, Types: []TypeUse{}}
	err = s.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[storage.Library]) error {
		m, err := memberIn(ctx, r, by.Profile().ID)
		if err != nil {
			return err
		}
		out.AutoApprove = m.AutoApprove
		emails, err := emailWhenReadyIn(ctx, r, []identity.AccountID{by.Profile().ID})
		if err != nil {
			return err
		}
		out.EmailWhenReady = emails[by.Profile().ID]
		ms, err := mail.ReadSettings(ctx, r)
		if err != nil {
			return err
		}
		out.MailSetUp = ms.Host != ""
		q := db.New(r)
		for _, t := range s.cfg.Requestable {
			on, err := works.Enabled(ctx, r, t)
			if err != nil {
				return err
			}
			if !on {
				continue
			}
			desc, _ := s.cfg.Works.Describe(t)
			used, err := q.CountAutoSince(ctx, db.CountAutoSinceParams{AccountID: by.Profile().ID, ContentType: t, Since: storage.FromTime(start)})
			if err != nil {
				return err
			}
			out.Types = append(out.Types, TypeUse{Type: t, Noun: desc.Work, Used: int(used), Limit: m.LimitOf(t, snap.settings.Defaults), Renews: renews})
		}
		return nil
	})
	return out, err
}
