package files

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"maps"
	"slices"

	"github.com/jatassi/slipstream/internal/files/internal/db"
	"github.com/jatassi/slipstream/internal/roots"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/storing"
	"github.com/jatassi/slipstream/internal/works"
)

type PageSort uint8

const (
	// PageAdded is added_at DESC, id DESC.
	PageAdded PageSort = iota
	// PageTitle is sort_label, id.
	PageTitle
)

type PageKey struct {
	AddedAt storage.Time
	Title   string
	Work    works.WorkID
}

type PageAsk struct {
	Types []works.TypeID
	// Only is nil for every Work; MatchIn's ids for a query.
	Only  []works.WorkID
	Sort  PageSort
	After *PageKey
	Limit int
}

type Shelf struct {
	Work    works.WorkID
	Type    works.TypeID
	Catalog works.Key
	// At is the cursor's key.
	At PageKey
}

// holdingPrefix is the prefix of every path in the holding folder, as isHeld
// reads it.
const holdingPrefix = storing.HoldingDir + "/"

// ReadyPage is a keyset page of Works with a live file: not gone, not in
// the holding folder, no probe error, in a root that isn't lost, holding
// a live Item. The predicate is playable()'s over live Items, pinned by
// TestTheReadyPredicateIsPlayable.
func (f *Files) ReadyPage(ctx context.Context, r storage.Reader[file], ask PageAsk) ([]Shelf, error) {
	lost, err := lostIn(ctx, r)
	if err != nil {
		return nil, err
	}
	types, err := jsonList(ask.Types)
	if err != nil {
		return nil, err
	}
	only, err := onlyOf(ask.Only)
	if err != nil {
		return nil, err
	}
	after := PageKey{}
	if ask.After != nil {
		after = *ask.After
	}
	q := db.New(r)
	var rows []db.ReadyPageAddedRow
	switch ask.Sort {
	case PageAdded:
		rows, err = q.ReadyPageAdded(ctx, db.ReadyPageAddedParams{
			Types: types, Only: only, AfterAt: after.AddedAt, AfterID: after.Work, Held: holdingPrefix, Lost: lost, N: int64(ask.Limit),
		})
	case PageTitle:
		var titled []db.ReadyPageTitleRow
		titled, err = q.ReadyPageTitle(ctx, db.ReadyPageTitleParams{
			Types: types, Only: only, AfterTitle: after.Title, AfterID: after.Work, Held: holdingPrefix, Lost: lost, N: int64(ask.Limit),
		})
		for _, row := range titled {
			rows = append(rows, db.ReadyPageAddedRow(row))
		}
	}
	if err != nil {
		return nil, err
	}
	out := make([]Shelf, len(rows))
	for i, row := range rows {
		out[i] = Shelf{Work: row.ID, Type: row.ContentType, Catalog: row.Key, At: PageKey{AddedAt: row.AddedAt, Title: row.SortLabel, Work: row.ID}}
	}
	return out, nil
}

// ReadyCount is how many Works of each type ReadyPage would walk.
func (f *Files) ReadyCount(ctx context.Context, r storage.Reader[file], types []works.TypeID) (map[works.TypeID]int, error) {
	lost, err := lostIn(ctx, r)
	if err != nil {
		return nil, err
	}
	listed, err := jsonList(types)
	if err != nil {
		return nil, err
	}
	rows, err := db.New(r).ReadyCount(ctx, db.ReadyCountParams{Types: listed, Held: holdingPrefix, Lost: lost})
	if err != nil {
		return nil, err
	}
	out := make(map[works.TypeID]int, len(rows))
	for _, row := range rows {
		out[row.ContentType] = int(row.Works)
	}
	return out, nil
}

// playableItemsIn is each Work's playable Item ids under the same predicate,
// for only's Works, or every Work when only is nil. The ready loop's view.
func playableItemsIn(ctx context.Context, r storage.Reader[file], only []works.WorkID, lost map[roots.ID]bool) (map[works.WorkID][]works.ItemID, error) {
	listedLost, err := jsonList(slices.Collect(maps.Keys(lost)))
	if err != nil {
		return nil, err
	}
	listedOnly, err := onlyOf(only)
	if err != nil {
		return nil, err
	}
	rows, err := db.New(r).PlayableItems(ctx, db.PlayableItemsParams{Only: listedOnly, Held: holdingPrefix, Lost: listedLost})
	if err != nil {
		return nil, err
	}
	out := map[works.WorkID][]works.ItemID{}
	for _, row := range rows {
		out[row.WorkID] = append(out[row.WorkID], row.ItemID)
	}
	return out, nil
}

// lostIn is roots.LostIn's roots as the JSON array the ready queries read.
func lostIn(ctx context.Context, r storage.Reader[file]) (string, error) {
	lost, err := roots.LostIn(ctx, r)
	if err != nil {
		return "", err
	}
	return jsonList(slices.Collect(maps.Keys(lost)))
}

// onlyOf is only as the ready queries read it: NULL for every Work.
func onlyOf(only []works.WorkID) (sql.NullString, error) {
	if only == nil {
		return sql.NullString{}, nil
	}
	listed, err := jsonList(only)
	return sql.NullString{String: listed, Valid: true}, err
}

// jsonList is vs as a JSON array, [] when empty: SQLite reads JSON null
// as one NULL row, which would match nothing in an IN and everything out
// of a NOT IN.
func jsonList[T any](vs []T) (string, error) {
	b, err := json.Marshal(append(make([]T, 0, len(vs)), vs...))
	if err != nil {
		return "", fmt.Errorf("listing %T: %w", vs, err)
	}
	return string(b), nil
}
