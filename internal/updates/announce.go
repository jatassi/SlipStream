package updates

import (
	"context"
	"fmt"

	"github.com/jatassi/slipstream/internal/lifecycle"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/updates/internal/db"
)

// Announce records Update failed once per version and reason for each
// rolled back run not yet announced, after the catalog seals (R5). A run
// whose version and reason an announced run already holds records
// nothing, so a version that keeps failing the same way is one entry.
func (u *Updates) Announce(ctx context.Context) error {
	err := u.cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		q := db.New(tx)
		runs, err := q.Unannounced(ctx)
		if err != nil {
			return err
		}
		now := storage.FromTime(u.cfg.Clock())
		for _, r := range runs {
			if r.Reason == nil {
				continue
			}
			like, err := q.AnnouncedLike(ctx, db.AnnouncedLikeParams{ToVersion: r.ToVersion, Reason: r.Reason})
			if err != nil {
				return err
			}
			if err := q.SetAnnounced(ctx, db.SetAnnouncedParams{ID: r.ID, At: now}); err != nil {
				return err
			}
			if like > 0 {
				continue
			}
			if err := FailedRow.Record(ctx, tx, u.cfg.History, u.failedFacts(r)); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("record the failed updates in History: %w", err)
	}
	return nil
}

func (u *Updates) failedFacts(r db.UpdatesRun) FailedFacts {
	f := FailedFacts{
		From: r.FromVersion, To: r.ToVersion, Reason: lifecycle.RollbackReason(*r.Reason), TimedOut: r.TimedOut,
		Within: u.cfg.Timings.Trial, Attempts: u.cfg.Timings.TrialAttempts, At: r.EndedAt.Time(),
	}
	if r.SpaceFolder != nil {
		f.Folder, f.Short = *r.SpaceFolder, *r.SpaceShort
	}
	return f
}
