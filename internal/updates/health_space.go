package updates

import (
	"github.com/jatassi/slipstream/internal/backups"
	"github.com/jatassi/slipstream/internal/health"
	"github.com/jatassi/slipstream/internal/updates/internal/db"
)

// spaceItem is the last preflight's shortfall, which stands until a
// preflight fits.
func spaceItem(s db.UpdatesState) (health.Item, bool) {
	if s.SpaceVersion == nil {
		return health.Item{}, false
	}
	return health.Item{
		Key:   health.KeyOf("space"),
		Level: health.Warn,
		Says: health.Says{
			Subject: "SlipStream " + *s.SpaceVersion,
			Text: "There isn't enough space to install " + *s.SpaceVersion + ". Free " + backups.Size(*s.SpaceShort) +
				" on the disk that holds " + *s.SpaceFolder + ". SlipStream tries again in the next Maintenance window.",
			Detail: []health.Fact{{Label: "Checked", At: s.SpaceAt.Time()}},
		},
	}, true
}
