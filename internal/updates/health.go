package updates

import (
	"context"

	"github.com/jatassi/slipstream/internal/health"
	"github.com/jatassi/slipstream/internal/live"
)

// Changed is any change GET /updates or the Update settings may answer.
type Changed struct{}

var ChangedEvent = live.AdminEvent[Changed]("updates.changed")

// HealthAbout declares the Updates category, between Backups and
// Notifications.
var HealthAbout = health.About{ID: health.UpdatesID, Label: "Updates", Phrase: "updates", Events: []live.Event{ChangedEvent}}

func (u *Updates) HealthSource() health.Source {
	return health.Source{Answer: func(context.Context) (health.Answer, error) { return health.Answer{}, nil }}
}
