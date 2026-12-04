package files

import (
	"context"
	"errors"
	"maps"
	"runtime"
	"slices"
	"sync"

	"github.com/jatassi/slipstream/internal/files/internal/db"
	"github.com/jatassi/slipstream/internal/formats"
	"github.com/jatassi/slipstream/internal/release"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/targets"
	"github.com/jatassi/slipstream/internal/works"
)

// moves is how far a Change moves each file's score at each Target, for
// the files whose score moves.
type moves map[ID]map[targets.TargetID]int

// flips runs edits over the files of ws and answers the Works holding a
// file whose score at some Target moves, and those files' moves. It reads
// the files a batch of Works at a time and hands each batch to GOMAXPROCS
// goroutines as the next one reads, so matching overlaps the read. It
// reads and decodes a file's Title only when an edit tests more than the
// name.
func (f *Files) flips(ctx context.Context, r storage.Reader[file], ws []works.WorkID, edits *targets.Narrow) ([]works.WorkID, moves, error) {
	nameOnly := edits.Match.NameOnly()
	var originals map[works.WorkID]release.Fact[release.Language]
	if !nameOnly {
		var err error
		if originals, err = f.originals(ctx, r, ws); err != nil {
			return nil, nil, err
		}
	}
	batches := make(chan []db.ListFileReadsOfWorksRow, runtime.GOMAXPROCS(0))
	outs := make([]flipped, runtime.GOMAXPROCS(0))
	var wg sync.WaitGroup
	for i := range outs {
		wg.Go(func() {
			outs[i] = flipped{moved: moves{}, works: map[works.WorkID]bool{}}
			for batch := range batches {
				if outs[i].err == nil {
					outs[i].err = outs[i].flip(batch, edits, nameOnly, originals)
				}
			}
		})
	}
	err := readNamed(ctx, db.New(r), ws, nameOnly, func(rows []db.ListFileReadsOfWorksRow) {
		for batch := range slices.Chunk(rows, flipBatch) {
			batches <- batch
		}
	})
	close(batches)
	wg.Wait()
	moved, kept := moves{}, map[works.WorkID]bool{}
	for _, out := range outs {
		err = errors.Join(err, out.err)
		maps.Copy(moved, out.moved)
		maps.Copy(kept, out.works)
	}
	if err != nil {
		return nil, nil, err
	}
	return slices.DeleteFunc(slices.Clone(ws), func(w works.WorkID) bool { return !kept[w] }), moved, nil
}

// flipped is what one goroutine of the flip pass found: the files whose
// score moves and their Works.
type flipped struct {
	moved moves
	works map[works.WorkID]bool
	err   error
}

// flip runs edits over rows, decoding a file's Title only when an edit
// tests more than the name.
func (out *flipped) flip(rows []db.ListFileReadsOfWorksRow, edits *targets.Narrow, nameOnly bool, originals map[works.WorkID]release.Fact[release.Language]) error {
	for _, row := range rows {
		var title db.Reading
		if !nameOnly {
			if err := title.Scan(row.TitleJson); err != nil {
				return err
			}
		}
		if m := edits.Moves(asNamed(title.Read, row.ReleaseName, originals[row.WorkID])); len(m) > 0 {
			out.moved[row.ID], out.works[row.WorkID] = m, true
		}
	}
	return nil
}

// reprinted is, by Work, the files whose {Custom Formats} prints another
// list once edits apply, of each Content Type whose names print it: a
// file matching a version of an edit its names print, before or after,
// whose other version they don't print, it doesn't match, or names
// otherwise.
func (f *Files) reprinted(ctx context.Context, r storage.Reader[file], edits []formats.Versions) (map[works.WorkID]map[ID]bool, error) {
	if len(edits) == 0 {
		return nil, nil
	}
	printing, err := f.printing(ctx, r, edits)
	if err != nil || len(printing) == 0 {
		return nil, err
	}
	sums, err := works.Summaries(ctx, r)
	if err != nil {
		return nil, err
	}
	byType := map[works.TypeID][]works.WorkID{}
	for _, s := range sums {
		if printing[s.ContentType] != nil {
			byType[s.ContentType] = append(byType[s.ContentType], s.ID)
		}
	}
	out := map[works.WorkID]map[ID]bool{}
	for _, typ := range slices.Sorted(maps.Keys(byType)) {
		if err := f.reprints(ctx, r, printing[typ], byType[typ], out); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// printing is, by each Content Type a Work holds whose names print
// {Custom Formats}, the versions of edits its names print.
func (f *Files) printing(ctx context.Context, r storage.Reader[file], edits []formats.Versions) (map[works.TypeID][]formats.Versions, error) {
	held, err := works.Held(ctx, r)
	if err != nil {
		return nil, err
	}
	out := map[works.TypeID][]formats.Versions{}
	for _, typ := range held {
		app := f.cfg.TRaSH[typ]
		var vs []formats.Versions
		for _, e := range edits {
			if v := (formats.Versions{Before: printedFor(e.Before, app), After: printedFor(e.After, app)}); v.Before != nil || v.After != nil {
				vs = append(vs, v)
			}
		}
		if vs == nil {
			continue
		}
		scheme, err := f.cfg.Naming.SchemeIn(ctx, r, typ)
		if err != nil {
			return nil, err
		}
		if scheme.Reads().Formats {
			out[typ] = vs
		}
	}
	return out, nil
}

// reprints marks in out each file of ws whose match of vs prints another
// list after than before.
func (f *Files) reprints(ctx context.Context, r storage.Reader[file], vs []formats.Versions, ws []works.WorkID, out map[works.WorkID]map[ID]bool) error {
	diff := formats.Diff(vs, formats.Timings{Match: f.cfg.Targets.MatchLimit()})
	nameOnly := diff.NameOnly()
	var originals map[works.WorkID]release.Fact[release.Language]
	if !nameOnly {
		var err error
		if originals, err = f.originals(ctx, r, ws); err != nil {
			return err
		}
	}
	var unread error
	err := readNamed(ctx, db.New(r), ws, nameOnly, func(rows []db.ListFileReadsOfWorksRow) {
		for _, row := range rows {
			var title db.Reading
			if !nameOnly && unread == nil {
				unread = title.Scan(row.TitleJson)
			}
			if unread != nil || !printsAnother(vs, diff.Match(asNamed(title.Read, row.ReleaseName, originals[row.WorkID]))) {
				continue
			}
			if out[row.WorkID] == nil {
				out[row.WorkID] = map[ID]bool{}
			}
			out[row.WorkID][row.ID] = true
		}
	})
	return errors.Join(err, unread)
}

// printedFor is v when names of a Content Type reading app's formats
// print it, else nil.
func printedFor(v *formats.Format, app formats.Dialect) *formats.Format {
	if v == nil || !v.PrintedFor(app) {
		return nil
	}
	return v
}

// printsAnother reports whether flips, a name's match of vs, print another
// list of formats after than before.
func printsAnother(vs []formats.Versions, flips []formats.Flip) bool {
	for i, flip := range flips {
		if flip.Before != flip.After || flip.Before && vs[i].Before.Name != vs[i].After.Name {
			return true
		}
	}
	return false
}

// flipBatch is how many files one goroutine of the flip pass takes at a
// time.
const flipBatch = 512

// readNamed reads the files of ws a batch of Works at a time and hands
// each batch's files to each, without their Titles when nameOnly.
func readNamed(ctx context.Context, q *db.Queries, ws []works.WorkID, nameOnly bool, each func([]db.ListFileReadsOfWorksRow)) error {
	for chunk := range slices.Chunk(ws, works.Batch) {
		if !nameOnly {
			rows, err := q.ListFileReadsOfWorks(ctx, chunk)
			if err != nil {
				return err
			}
			each(rows)
			continue
		}
		rows, err := q.ListFileNamesOfWorks(ctx, chunk)
		if err != nil {
			return err
		}
		named := make([]db.ListFileReadsOfWorksRow, len(rows))
		for i, row := range rows {
			named[i] = db.ListFileReadsOfWorksRow{ID: row.ID, WorkID: row.WorkID, ReleaseName: row.ReleaseName}
		}
		each(named)
	}
	return nil
}

// inParallel calls do for each index below n, split in contiguous runs
// across GOMAXPROCS goroutines.
func inParallel(n int, do func(i int)) {
	size := max(1, (n+runtime.GOMAXPROCS(0)-1)/runtime.GOMAXPROCS(0))
	var wg sync.WaitGroup
	for lo := 0; lo < n; lo += size {
		wg.Go(func() {
			for i := lo; i < min(lo+size, n); i++ {
				do(i)
			}
		})
	}
	wg.Wait()
}

// originals is the original language of each of ws its Content Type
// knows.
func (f *Files) originals(ctx context.Context, r storage.Reader[file], ws []works.WorkID) (map[works.WorkID]release.Fact[release.Language], error) {
	byType := map[works.TypeID][]works.WorkID{}
	for chunk := range slices.Chunk(ws, works.Batch) {
		sums, err := works.SummariesOf(ctx, r, chunk)
		if err != nil {
			return nil, err
		}
		for _, s := range sums {
			byType[s.ContentType] = append(byType[s.ContentType], s.ID)
		}
	}
	out := map[works.WorkID]release.Fact[release.Language]{}
	for _, typ := range slices.Sorted(maps.Keys(byType)) {
		of, err := f.cfg.Targets.OriginalsIn(ctx, r, typ, works.Only(byType[typ]))
		if err != nil {
			return nil, err
		}
		maps.Copy(out, of)
	}
	return out, nil
}

// asNamed is a file's Title as a Custom Format reads it: a Release title
// condition tests its release name, and an unknown language reads as the
// Work's original.
func asNamed(title release.Read, name string, original release.Fact[release.Language]) release.Read {
	title.Release = name
	title.Facts.Coverage.Original = original
	return title
}

// onto is the score at its Target of each file filling a cell of fills,
// moved by m, none for a Change with no format edits.
func (m moves) onto(fills map[CellKey]Fill) map[ID]map[targets.TargetID]int {
	if m == nil {
		return nil
	}
	out := map[ID]map[targets.TargetID]int{}
	for key, fill := range fills {
		if out[fill.File] == nil {
			out[fill.File] = map[targets.TargetID]int{}
		}
		out[fill.File][key.Target] = fill.Score + m[fill.File][key.Target]
	}
	return out
}

// after is each of trees' world once a Change applied, given before,
// their world before it. A Change narrowed by format edits moves scores
// alone: it changes only the Goals and the formats they score, so the
// rest of before's world stands.
func (f *Files) after(ctx context.Context, tx *storage.Tx[file], trees []works.Bare, ids []works.WorkID, before []world, moved moves) ([]world, error) {
	if moved == nil {
		return f.worlds(ctx, tx, trees, works.Only(ids), wholeFiles)
	}
	goals, err := targets.GoalsOf(ctx, tx, works.Only(ids))
	if err != nil {
		return nil, err
	}
	catalog, err := f.cfg.Targets.FormatsIn(ctx, tx)
	if err != nil {
		return nil, err
	}
	out := slices.Clone(before)
	for i := range out {
		g := goals[out[i].tree.ID]
		out[i].goals, out[i].scoring = g, newScoring(catalog, g, before[i].scoring.original)
	}
	return out, nil
}
