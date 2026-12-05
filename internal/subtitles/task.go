package subtitles

import (
	"context"
	"fmt"
	"time"

	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/health"
	"github.com/jatassi/slipstream/internal/housekeeping"
	"github.com/jatassi/slipstream/internal/jobs"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/setting"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/subtitles/internal/db"
	"github.com/jatassi/slipstream/internal/tasks"
)

const taskName = "Subtitle search"

// Task is Subtitle search: one unit on the Controller that reconciles the
// wants, queues every due one and ends. The drain works the queue within
// each provider's allowance, so a long drain never fails a run.
func (s *Subtitles) Task() tasks.Task {
	return tasks.Task{
		ID:               TaskID,
		Name:             "Subtitle search",
		About:            "Searches for the wanted subtitles that are due and keeps each one only when its timing matches the file.",
		Group:            tasks.GroupOf(role.Subtitles.Group()),
		Cadence:          tasks.Every{Interval: Every},
		WhileReconciling: tasks.Pauses,
		Noun:             setting.Noun{One: "step", Many: "steps"},
		Units: func(context.Context, storage.Reader[storage.Library]) ([]tasks.Unit, error) {
			return []tasks.Unit{{Key: "due", Label: "Due subtitles", Place: tasks.OnController()}}, nil
		},
		Run:    s.search,
		Health: string(health.SubtitlesID),
		Shown: func(ctx context.Context, r storage.Reader[storage.Library]) (bool, error) {
			wanted, err := db.New(r).ListWantedTypes(ctx)
			return len(wanted) > 0, err
		},
		Off: func(ctx context.Context, r storage.Reader[storage.Library]) (bool, error) {
			row, err := db.New(r).GetSettings(ctx)
			return !SearchOn.Value(row.SearchOn), err
		},
	}
}

func (s *Subtitles) search(ctx context.Context, _ tasks.Unit, p *tasks.Progress) error {
	if _, err := s.Reconcile(ctx); err != nil {
		return err
	}
	var on bool
	var gate jobs.Reason
	var n int
	err := s.cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		var err error
		gate, err = s.cfg.Gate.Start(ctx, tx)
		if err != nil || gate != jobs.Open {
			return err
		}
		q := db.New(tx)
		row, err := q.GetSettings(ctx)
		if err != nil {
			return err
		}
		if on = SearchOn.Value(row.SearchOn); !on {
			return nil
		}
		n, err = s.queue(ctx, q, everyDue, SearchUpgrades.Value(row.SearchUpgrades))
		return err
	})
	switch {
	case err != nil:
		return err
	case gate == jobs.Reconciling:
		return tasks.PausedWhileReconciling(taskName)
	case gate == jobs.Updating:
		return tasks.PausedWhileUpdating(taskName)
	}
	if !on {
		return tasks.SkipOwned("Subtitle search is off in Settings.")
	}
	s.drain.soon()
	p.Note(queuedWords(n))
	return nil
}

func queuedWords(n int) string {
	if n == 1 {
		return "Queued 1 subtitle."
	}
	return "Queued " + setting.Grouped(n) + " subtitles."
}

// Retention is the Housekeeping step "Subtitle tries": Tried before rows
// older than Keep history for, oldest first. A Mark bad stays, so no
// search takes that subtitle again.
func (s *Subtitles) Retention() housekeeping.Step {
	return housekeeping.Aged("subtitle-tries", "Subtitle tries", tasks.Runs, setting.Noun{One: "try", Many: "tries"}, "that are marked bad",
		func(ctx context.Context, before time.Time, _ struct{}, limit int) (housekeeping.Swept[struct{}], error) {
			var n int64
			err := s.cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
				var err error
				n, err = db.New(tx).PruneTried(ctx, db.PruneTriedParams{Before: storage.FromTime(before), N: int64(limit)})
				return err
			})
			return housekeeping.Swept[struct{}]{Seen: int(n), Deleted: int(n)}, err
		})
}

// MapPrune is the Housekeeping step that deletes, on each Storage Node in
// step, the Speech Maps of the files whose map it doesn't hold as built:
// replaced, deleted or moved to another Node. A Node out of step keeps its
// maps until the next run.
func (s *Subtitles) MapPrune() housekeeping.Step {
	return housekeeping.Paged("audio-scans", "Audio scans", tasks.Runs, func(ctx context.Context, batch int) error {
		for _, node := range s.cfg.Roster.Holding(role.Storage) {
			if !s.cfg.Roster.InStep(node) {
				continue
			}
			if err := s.pruneMaps(ctx, node, batch); err != nil {
				return fmt.Errorf("delete %s's old audio scans: %w", s.cfg.Roster.Name(node), err)
			}
		}
		return nil
	})
}

// pruneMaps pages node's built maps by file id. Each page keeps its files
// across the ids from its first up to the next page's first, and the last
// page's range has no end.
func (s *Subtitles) pruneMaps(ctx context.Context, node role.NodeID, batch int) error {
	var from files.ID
	for {
		var page []files.ID
		err := s.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[storage.Library]) error {
			var err error
			page, err = db.New(r).ListBuiltMaps(ctx, db.ListBuiltMapsParams{NodeID: node, After: from, N: int64(batch) + 1})
			return err
		})
		if err != nil {
			return err
		}
		var until files.ID
		if len(page) > batch {
			until, page = page[batch], page[:batch]
		}
		keep := make([]storage.UUID, len(page))
		for i, f := range page {
			keep[i] = f.UUID
		}
		if _, err := s.cfg.Storage(node).PruneMaps(ctx, from.UUID, until.UUID, keep); err != nil {
			return err
		}
		if until.IsZero() {
			return nil
		}
		from = until
	}
}
