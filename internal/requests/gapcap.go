package requests

import (
	"context"
	"slices"
	"time"

	"github.com/jatassi/slipstream/internal/requests/internal/db"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/works"
)

// GapCap is the longest gap between searches for items of w while an
// approved Request that isn't Available yet names them, false for no cap.
// It reads r rather than the snapshot, so the cap holds from the first
// run after an approval.
func (s *Requests) GapCap(ctx context.Context, r storage.Reader[storage.Library], w works.WorkID, items []works.ItemID) (time.Duration, bool) {
	gap, ok, err := gapCapIn(ctx, r, w, items)
	if err != nil {
		s.cfg.Log.Warn("reading the Requests that cap a search gap", "work", w, "err", err)
	}
	return gap, ok
}

func gapCapIn(ctx context.Context, r storage.Reader[storage.Library], w works.WorkID, items []works.ItemID) (time.Duration, bool, error) {
	q := db.New(r)
	rows, err := q.ApprovedPicksOfWork(ctx, w)
	if err != nil || len(rows) == 0 {
		return 0, false, err
	}
	trees, err := works.OutlinesIn(ctx, r, works.Only([]works.WorkID{w}))
	if err != nil {
		return 0, false, err
	}
	for _, p := range picksByRequest(rows) {
		named, _ := resolve(trees[0], p)
		if slices.ContainsFunc(named, func(it works.Item) bool { return slices.Contains(items, it.ID) }) {
			settings, err := q.GetSettings(ctx)
			if err != nil {
				return 0, false, err
			}
			return LongestGap.Value(settings.LongestGapSeconds), true, nil
		}
	}
	return 0, false, nil
}

// picksByRequest gathers each Request's pick keys, rows in request order.
func picksByRequest(rows []db.ApprovedPicksOfWorkRow) []Picks {
	var out []Picks
	for i, row := range rows {
		if i == 0 || rows[i-1].ID != row.ID {
			out = append(out, Picks{})
		}
		p := &out[len(out)-1]
		switch {
		case row.LevelKey != nil:
			p.Levels = append(p.Levels, Pick{Key: *row.LevelKey})
		case row.ItemKey != nil:
			p.Items = append(p.Items, Pick{Key: *row.ItemKey})
		}
	}
	return out
}
