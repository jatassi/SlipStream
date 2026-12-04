package conversions

import (
	"context"
	"errors"
	"fmt"

	"github.com/jatassi/slipstream/internal/conversions/internal/db"
	"github.com/jatassi/slipstream/internal/conversions/internal/order"
	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/works"
)

var ErrNotAdjustable = errors.New("the file isn't adjustable")

// AdjustNow is an Admin's pick of downloaded file f, in one Write: it
// retries f's failed adjustment, or clears its decline and queues it at
// the head of Backfill by the choices of the highest Target it fills. A
// made file, one whose Targets have no choices, and one already adjusting
// aren't adjustable.
func (c *Conversions) AdjustNow(ctx context.Context, f files.ID) (ID, error) {
	var id ID
	var work works.WorkID
	err := c.cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		played, err := files.PlayedOf(ctx, tx, f)
		if err != nil {
			return err
		}
		work = played.WorkID
		id, err = c.adjustNow(ctx, tx, f, work)
		return err
	})
	if err != nil {
		return ID{}, err
	}
	c.acted(ctx, []ID{id}, []works.WorkID{work})
	return id, nil
}

func (c *Conversions) adjustNow(ctx context.Context, tx *storage.Tx[storage.Library], f files.ID, work works.WorkID) (ID, error) {
	q := db.New(tx)
	open, err := q.GetOpenAdjustOf(ctx, f)
	switch {
	case err == nil && Stage(open.Stage) == StageFailed:
		return open.ID, c.advance(ctx, tx, open.ID, Event{On: Retry})
	case err == nil:
		return ID{}, ErrNotAdjustable
	case !errors.Is(err, storage.ErrNoRows):
		return ID{}, fmt.Errorf("read the Conversion adjusting the file: %w", err)
	}
	ds, err := c.cfg.Files.Downloaded(ctx, tx, works.Only([]works.WorkID{work}))
	if err != nil {
		return ID{}, fmt.Errorf("read the Work's downloaded files: %w", err)
	}
	goals, err := goalsOf(ctx, tx)
	if err != nil {
		return ID{}, err
	}
	for _, d := range ds[work] {
		if d.File.ID != f {
			continue
		}
		t, ok := highest(d.Fills, goals)
		if !ok {
			return ID{}, ErrNotAdjustable
		}
		if err := q.DeleteDecline(ctx, db.DeleteDeclineParams{SourceFileID: f, TargetID: t.ID}); err != nil {
			return ID{}, fmt.Errorf("clear a decline: %w", err)
		}
		backfill, err := newBackfill(ctx, q, "adjust", t.ID, files.Ask{Since: c.cfg.Clock()})
		if err != nil {
			return ID{}, err
		}
		summaries, err := works.SummariesOf(ctx, tx, []works.WorkID{work})
		if err != nil {
			return ID{}, fmt.Errorf("read the Work: %w", err)
		}
		a := ask{Work: work, Why: files.ArrivalAdjust, Since: c.cfg.Clock(), Files: map[files.ID]bool{f: true}, Adjusts: backfill}
		id, err := c.enqueue(ctx, q, a, adjusts([]files.Downloaded{d}, goals, nil, nil, a)[0], summaries[work], t.Name)
		if err != nil {
			return ID{}, err
		}
		head, err := q.HeadOfLane(ctx, string(LaneBackfill))
		if err != nil {
			return ID{}, fmt.Errorf("read the lane's head: %w", err)
		}
		return id, q.MoveConversion(ctx, db.MoveConversionParams{ID: id, Lane: string(LaneBackfill), Position: string(order.Before(order.Key(head)))})
	}
	return ID{}, ErrNotAdjustable
}
