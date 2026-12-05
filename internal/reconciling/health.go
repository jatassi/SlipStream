package reconciling

import (
	"context"
	"fmt"

	"github.com/jatassi/slipstream/internal/health"
	"github.com/jatassi/slipstream/internal/storage"
)

var notHeldKey = health.KeyOf("not-held")

// HealthSource answers Torrents no Node holds: a Warning while the review
// list holds torrents no Node holds whose files no Node found.
func (s *Service) HealthSource() health.Source {
	return health.Source{Answer: func(ctx context.Context) (health.Answer, error) {
		var groups []Group
		err := s.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[file]) error {
			var err error
			groups, err = Groups(ctx, r)
			return err
		})
		if err != nil {
			return health.Answer{}, err
		}
		var a health.Answer
		for _, g := range groups {
			if g.Reason == NotHeld && g.Found == NoFiles && g.Count > 0 {
				a.Items = append(a.Items, health.Item{Key: notHeldKey, Level: health.Warn, Says: health.Says{
					Subject: "Torrents no Node holds",
					Text:    noFilesWords(g.Count),
					Action:  health.LinkAction("/reconciling/torrents", "Open the review list"),
				}})
			}
		}
		return a, nil
	}}
}

func noFilesWords(n int) string {
	if n == 1 {
		return "1 torrent has no files on any Node. Forget it, or re-add one to download it again."
	}
	return fmt.Sprintf("%d torrents have no files on any Node. Forget them, or re-add one to download it again.", n)
}
