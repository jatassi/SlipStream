package updates

import (
	"context"

	"github.com/jatassi/slipstream/internal/health"
	"github.com/jatassi/slipstream/internal/live"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/updates/internal/db"
)

// Changed is any change GET /updates or the Update settings may answer.
type Changed struct{}

var ChangedEvent = live.AdminEvent[Changed]("updates.changed")

// HealthAbout declares the Updates category, between Backups and
// Notifications.
var HealthAbout = health.About{ID: health.UpdatesID, Label: "Updates", Phrase: "updates", Events: []live.Event{ChangedEvent}}

// HealthSource answers the check's item from updates_state and one item
// per refused release from updates_refused, so each stands across a
// restart and a 304.
func (u *Updates) HealthSource() health.Source {
	return health.Source{Answer: u.healthAnswer}
}

func (u *Updates) healthAnswer(ctx context.Context) (health.Answer, error) {
	state, err := u.checkState(ctx)
	if err != nil {
		return health.Answer{}, err
	}
	var refused []db.UpdatesRefused
	if err := u.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[storage.Library]) error {
		refused, err = db.New(r).Refused(ctx)
		return err
	}); err != nil {
		return health.Answer{}, err
	}
	var a health.Answer
	if item, ok := u.checkItem(state); ok {
		a.Items = append(a.Items, item)
	}
	if item, ok := spaceItem(state); ok {
		a.Items = append(a.Items, item)
	}
	for _, row := range refused {
		a.Items = append(a.Items, refusedItem(row))
	}
	return a, nil
}

func (u *Updates) checkItem(s db.UpdatesState) (health.Item, bool) {
	item := health.Item{Key: health.KeyOf("check"), Level: health.Warn, Says: health.Says{Subject: "Update check"}}
	if !s.LastOkAt.IsZero() {
		item.Detail = append(item.Detail, health.Fact{Label: "Last check that worked", At: s.LastOkAt.Time()})
	}
	switch {
	case s.LimitedUntil.Time().After(u.cfg.Clock()):
		item.Text = "GitHub is limiting requests from this network. SlipStream tries again once the limit ends."
		item.Detail = append(item.Detail, health.Fact{Label: "Limit ends", At: s.LimitedUntil.Time()})
	case s.Failures >= int64(u.cfg.Timings.CheckFailures):
		item.Text = "SlipStream can't check for updates because GitHub isn't responding. It tries again at the next Update check."
		item.Detail = append(item.Detail, health.Fact{Label: "Failing since", At: s.FailingSince.Time()})
	default:
		return health.Item{}, false
	}
	return item, true
}

func refusedItem(row db.UpdatesRefused) health.Item {
	text := "The files published on GitHub for " + row.Version + " aren't signed with a key built into this version of SlipStream. SlipStream won't install them."
	if row.Fault != "unsigned" {
		text = "The files published on GitHub for " + row.Version + " don't match what this version of SlipStream can install. SlipStream won't install them."
	}
	return health.Item{
		Key:   health.KeyOf("signature", health.Opaque(row.Version)),
		Level: health.Warn,
		Says: health.Says{
			Subject: "SlipStream " + row.Version,
			Text:    text,
			Detail:  []health.Fact{{Label: "Checked", At: row.At.Time()}},
		},
	}
}
