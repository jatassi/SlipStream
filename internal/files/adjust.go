package files

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/jatassi/slipstream/internal/files/internal/db"
	"github.com/jatassi/slipstream/internal/release"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/targets"
	"github.com/jatassi/slipstream/internal/works"
)

// Downloaded is a live, unmade file of a Work with the cells it fills.
// Items are the Work's Items it holds, in tree order. LandedAt is its first files_imported.at, Replaced whether that landing
// replaced files, and Original the Work's original language, "" when
// unknown. PlacedBy is how its import placed it, "" for a file a scan
// found.
type Downloaded struct {
	Work     works.WorkID
	Edition  targets.Edition
	File     File
	Items    []works.ItemID
	Fills    []targets.TargetID
	LandedAt time.Time
	Replaced bool
	Original release.Language
	PlacedBy string
}

// Downloaded is each live, unmade file of the Works that fills a cell,
// oldest first, with the Targets of the cells it fills.
func (f *Files) Downloaded(ctx context.Context, r storage.Reader[file], ws works.Among[works.WorkID]) (map[works.WorkID][]Downloaded, error) {
	q := db.New(r)
	shelved := make([]world, len(ws.IDs()))
	for i, id := range ws.IDs() {
		shelved[i].tree.ID = id
	}
	if err := shelve(ctx, q, shelved, ws, wholeFiles, map[works.ItemID][]release.CutKey{}); err != nil {
		return nil, err
	}
	originals, err := f.originals(ctx, r, ws.IDs())
	if err != nil {
		return nil, err
	}
	first, err := firstLandings(ctx, q, ws)
	if err != nil {
		return nil, err
	}
	out := map[works.WorkID][]Downloaded{}
	var ids []ID
	for _, w := range shelved {
		original, _ := originals[w.tree.ID].Get()
		if ds := downloadedOf(w, first, original); len(ds) > 0 {
			out[w.tree.ID] = ds
			for _, d := range ds {
				ids = append(ids, d.File.ID)
			}
		}
	}
	placed := map[ID]string{}
	for chunk := range slices.Chunk(ids, 500) {
		rows, err := q.ListPlacedByOfFiles(ctx, chunk)
		if err != nil {
			return nil, err
		}
		for _, row := range rows {
			placed[row.ID] = *row.PlacedBy
		}
	}
	for _, ds := range out {
		for i := range ds {
			ds[i].PlacedBy = placed[ds[i].File.ID]
		}
	}
	return out, nil
}

// downloadedOf is the live, unmade files of w that fill a cell, landed as
// first says.
func downloadedOf(w world, first map[ID]landing, original release.Language) []Downloaded {
	filled := map[ID][]CellKey{}
	for _, key := range slices.SortedFunc(maps.Keys(w.fills), byCell) {
		filled[w.fills[key].File] = append(filled[w.fills[key].File], key)
	}
	var out []Downloaded
	for _, g := range w.files {
		keys := filled[g.ID]
		if g.Gone() || g.Derived != nil || len(keys) == 0 {
			continue
		}
		l := first[g.ID]
		d := Downloaded{Work: w.tree.ID, Edition: keys[0].Edition, File: g, Items: g.Items, LandedAt: l.at, Replaced: l.replaced, Original: original}
		for _, k := range keys {
			if !slices.Contains(d.Fills, k.Target) {
				d.Fills = append(d.Fills, k.Target)
			}
		}
		out = append(out, d)
	}
	return out
}

// landing is a file's first landing: when, and whether it replaced files.
type landing struct {
	at       time.Time
	replaced bool
}

// firstLandings is the first landing of each file of ws's Works that has
// one.
func firstLandings(ctx context.Context, q *db.Queries, ws works.Among[works.WorkID]) (map[ID]landing, error) {
	rows, err := works.Read(ws, func() ([]db.ListEveryLandingRow, error) { return q.ListEveryLanding(ctx) }, func(ids []works.WorkID) ([]db.ListEveryLandingRow, error) {
		rows, err := q.ListLandingsOfWorks(ctx, ids)
		out := make([]db.ListEveryLandingRow, len(rows))
		for i, row := range rows {
			out[i] = db.ListEveryLandingRow(row)
		}
		return out, err
	})
	if err != nil {
		return nil, err
	}
	out := map[ID]landing{}
	for _, row := range rows {
		if _, ok := out[row.FileID]; ok {
			continue
		}
		var replaced []Replaced
		if err := json.Unmarshal([]byte(row.Replaced), &replaced); err != nil {
			return nil, fmt.Errorf("file %s: read what its landing replaced: %w", row.FileID, err)
		}
		out[row.FileID] = landing{at: row.At.Time(), replaced: len(replaced) > 0}
	}
	return out, nil
}

func byCell(a, b CellKey) int {
	return cmp.Or(a.Item.Compare(b.Item.UUID), cmp.Compare(a.Edition, b.Edition), a.Target.Compare(b.Target.UUID))
}

// RepointDerived moves every derived_from_file_id naming from to to, the
// swap's step 3.
func (f *Files) RepointDerived(ctx context.Context, tx *storage.Tx[file], from, to ID) error {
	return db.New(tx).RepointDerived(ctx, db.RepointDerivedParams{FromFile: from, ToFile: to})
}
