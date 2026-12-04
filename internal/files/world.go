package files

import (
	"cmp"
	"context"
	"maps"
	"slices"
	"time"

	"github.com/jatassi/slipstream/internal/files/internal/db"
	"github.com/jatassi/slipstream/internal/formats"
	"github.com/jatassi/slipstream/internal/naming"
	"github.com/jatassi/slipstream/internal/release"
	"github.com/jatassi/slipstream/internal/roots"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/targets"
	"github.com/jatassi/slipstream/internal/works"
)

// world is everything cells, refill and names read about one Work, loaded
// in one Read or Write. The pure functions take it, so nothing in it is
// read twice.
type world struct {
	tree  works.Bare
	goals targets.Goals
	// root is the root the Work lives in, zero while it has none.
	root  roots.ID
	files []File // oldest first: ids are UUIDv7
	fills map[CellKey]Fill
	// scoring is what the files match of the formats goals score.
	scoring *scoring
	grabs   map[CellKey]GrabCell
	// converting is the Conversion behind each made-from cell.
	converting map[CellKey]ConversionCell
	search     map[CellKey]SearchFact
	lost       map[roots.ID]bool
	timing     map[works.ItemID]targets.Timing
	// seen is each Item's sighted cuts and its files' cuts; cuts is every
	// cut, which names files.
	seen  map[works.ItemID][]release.CutKey
	cuts  targets.Cuts
	today time.Time
	// fresh are the files an import judges, which take their folders and
	// names from the templates. Until names gives one a name, its Path is
	// where its bytes are held.
	fresh map[ID]bool
	// importing is the Import the fresh files are of, zero for none.
	importing storage.UUID
	// force is each cell a fresh file takes by Force, whatever it ranks,
	// and forcedAt the time such a fill records.
	force    map[CellKey]ID
	forcedAt storage.Time
	// replacing is, for each file a fresh adjusted file replaces, that
	// fresh file.
	replacing map[ID]ID
	// beside are the Work's files from before the fresh files came, the
	// ones they doom included. The fresh files land beside them.
	beside []File
	// found are a scan's new files, inserted where the scan found them.
	found map[ID]bool
	// mode is which files names gives a path from the templates.
	mode renaming
	// retagged is each cut whose name changes, so its files take new names.
	retagged map[release.CutKey]bool
	// reprinted are the files whose {Custom Formats} a Change changes, so
	// they take new names.
	reprinted map[ID]bool
	// scheme, values, budgets and printing are loaded by withNaming, for
	// names alone. budgets is each root's path budget, and printing the
	// formats {Custom Formats} prints, nil when the scheme prints none.
	scheme   *naming.Scheme
	values   naming.Values
	budgets  map[roots.ID]int
	printing *formats.Catalog
	// moving are the files the disk queue still moves, which a plan leaves
	// where they go.
	moving map[ID]bool
}

func (f *Files) load(ctx context.Context, r storage.Reader[file], work works.WorkID) (world, error) {
	tree, err := works.BareIn(ctx, r, work)
	if err != nil {
		return world{}, err
	}
	ws, err := f.worlds(ctx, r, []works.Bare{tree}, works.Only([]works.WorkID{work}), wholeFiles)
	if err != nil {
		return world{}, err
	}
	return ws[0], nil
}

// worlds loads the world of each Work of trees in r, in trees' order,
// reading each kind of row once for them all, and their files with read.
// among names trees' Works.
func (f *Files) worlds(ctx context.Context, r storage.Reader[file], trees []works.Bare, among works.Among[works.WorkID], read fileRead) ([]world, error) {
	byType := map[works.TypeID][]works.WorkID{}
	for _, t := range trees {
		byType[t.ContentType] = append(byType[t.ContentType], t.ID)
	}
	goals, err := targets.GoalsOf(ctx, r, among)
	if err != nil {
		return nil, err
	}
	known, err := f.cfg.Targets.CutsIn(ctx, r)
	if err != nil {
		return nil, err
	}
	timing := map[works.ItemID]targets.Timing{}
	originals := map[works.WorkID]release.Fact[release.Language]{}
	for _, typ := range slices.Sorted(maps.Keys(byType)) {
		of, err := f.cfg.Targets.TimingsIn(ctx, r, typ, works.Like(among, byType[typ]))
		if err != nil {
			return nil, err
		}
		maps.Copy(timing, of)
		langs, err := f.cfg.Targets.OriginalsIn(ctx, r, typ, works.Like(among, byType[typ]))
		if err != nil {
			return nil, err
		}
		maps.Copy(originals, langs)
	}
	catalog, err := f.cfg.Targets.FormatsIn(ctx, r)
	if err != nil {
		return nil, err
	}
	var items []works.ItemID
	for _, t := range trees {
		for _, it := range t.Items {
			items = append(items, it.ID)
		}
	}
	seen, err := targets.SeenIn(ctx, r, works.Like(among, items))
	if err != nil {
		return nil, err
	}
	grabs, err := f.cfg.Grabs.GrabCells(ctx, r, among)
	if err != nil {
		return nil, err
	}
	search, err := f.cfg.Grabs.Searching(ctx, r, among)
	if err != nil {
		return nil, err
	}
	converting, err := f.cfg.Conversions.Cells(ctx, r, among)
	if err != nil {
		return nil, err
	}
	lost, err := roots.LostIn(ctx, r)
	if err != nil {
		return nil, err
	}
	homes, err := roots.HomesOf(ctx, r, among)
	if err != nil {
		return nil, err
	}
	out := make([]world, len(trees))
	today := f.cfg.Today()
	for i, t := range trees {
		out[i] = world{
			tree: t, goals: goals[t.ID], root: homes[t.ID], scoring: newScoring(catalog, goals[t.ID], originals[t.ID]),
			grabs: grabs, converting: converting, search: search, lost: lost, timing: timing, seen: seen, cuts: known, today: today,
		}
	}
	if err := shelve(ctx, db.New(r), out, among, read, seen); err != nil {
		return nil, err
	}
	return out, nil
}

// shelve puts each file of ws's Works on its Work's world, oldest first,
// with its fills, and adds the file's cut to seen. among names ws's Works.
func shelve(ctx context.Context, q *db.Queries, ws []world, among works.Among[works.WorkID], read fileRead, seen map[works.ItemID][]release.CutKey) error {
	at := make(map[works.WorkID]*world, len(ws))
	for i := range ws {
		at[ws[i].tree.ID] = &ws[i]
	}
	rows, err := read(ctx, q, among)
	if err != nil {
		return err
	}
	items, err := works.Read(among, func() ([]db.ListEveryFileItemRow, error) { return q.ListEveryFileItem(ctx) }, func(ids []works.WorkID) ([]db.ListEveryFileItemRow, error) {
		rows, err := q.ListFileItemsOfWorks(ctx, ids)
		out := make([]db.ListEveryFileItemRow, len(rows))
		for i, row := range rows {
			out[i] = db.ListEveryFileItemRow(row)
		}
		return out, err
	})
	if err != nil {
		return err
	}
	held := map[ID][]works.ItemID{}
	for _, it := range items {
		held[it.FileID] = append(held[it.FileID], it.ItemID)
	}
	of := make(map[ID]*world, len(rows))
	for _, row := range rows {
		row.Items = held[row.ID]
		w := at[row.WorkID]
		w.files = append(w.files, row)
		of[row.ID] = w
		for _, it := range row.Items {
			if !slices.Contains(seen[it], row.Cut) {
				seen[it] = append(seen[it], row.Cut)
			}
		}
	}
	for i := range ws {
		slices.SortFunc(ws[i].files, func(a, b File) int { return a.ID.Compare(b.ID.UUID) })
	}
	fills, err := works.Read(among, func() ([]db.FilesFill, error) { return q.ListEveryFill(ctx) }, func(ids []works.WorkID) ([]db.FilesFill, error) {
		return q.ListFillsOfWorks(ctx, ids)
	})
	if err != nil {
		return err
	}
	for _, fill := range fills {
		w := of[fill.FileID]
		if w.fills == nil {
			w.fills = map[CellKey]Fill{}
		}
		w.fills[CellKey{Item: fill.ItemID, Edition: fill.Edition, Target: fill.TargetID}] = Fill{File: fill.FileID, Score: int(fill.Score), Forced: fill.ForcedAt, ForcedBy: fill.ForcedImportID}
	}
	return nil
}

// fileRead reads the files of among's Works.
type fileRead func(context.Context, *db.Queries, works.Among[works.WorkID]) ([]File, error)

func wholeFiles(ctx context.Context, q *db.Queries, among works.Among[works.WorkID]) ([]File, error) {
	rows, err := works.Read(among, func() ([]db.FilesFile, error) { return q.ListEveryFile(ctx) }, func(ids []works.WorkID) ([]db.FilesFile, error) {
		return q.ListFilesOfWorks(ctx, ids)
	})
	if err != nil {
		return nil, err
	}
	out := make([]File, len(rows))
	for i, row := range rows {
		if out[i], err = fileOf(row); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// briefFiles reads only what cells and a Rollup read of each file, its
// provenance included: not its path, media record, stamps, Grab or label.
func briefFiles(ctx context.Context, q *db.Queries, among works.Among[works.WorkID]) ([]File, error) {
	rows, err := works.Read(among, func() ([]db.ListEveryBriefFileRow, error) { return q.ListEveryBriefFile(ctx) }, func(ids []works.WorkID) ([]db.ListEveryBriefFileRow, error) {
		rows, err := q.ListBriefFilesOfWorks(ctx, ids)
		out := make([]db.ListEveryBriefFileRow, len(rows))
		for i, row := range rows {
			out[i] = db.ListEveryBriefFileRow(row)
		}
		return out, err
	})
	out := make([]File, len(rows))
	for i, row := range rows {
		out[i] = File{ID: row.ID, WorkID: row.WorkID, Cut: row.Cut, RootID: row.RootID, Size: row.Size, Quality: row.Quality, Extra: row.Extra, GoneAt: row.GoneAt}
		if row.Derived {
			out[i].Derived = derivedOf(row.DerivedFromFileID, row.DerivedTargetID, row.ConversionVersion)
		}
	}
	return out, err
}

// named adds what names reads to w under fills, when a file of w takes a
// new path, under d for d's type.
func (f *Files) named(ctx context.Context, r storage.Reader[file], w *world, fills map[CellKey]Fill, d *drafted) error {
	if !slices.ContainsFunc(w.files, func(g File) bool { return w.fresh[g.ID] }) {
		next, err := labels(*w, fills)
		if err != nil {
			return err
		}
		if !slices.ContainsFunc(w.files, func(g File) bool { return renamed(*w, g, next[g.ID]) }) {
			return nil
		}
	}
	return f.withNaming(ctx, r, []*world{w}, works.Only([]works.WorkID{w.tree.ID}), d)
}

// see records cut as seen for each of items in w's own seen, leaving the
// slices it shares with the world it was cloned from untouched.
func (w world) see(items []works.ItemID, cut release.CutKey) {
	for _, it := range items {
		w.seen[it] = seenWith(w.seen[it], cut)
	}
}

// seenWith is seen and cut, a new slice when cut is new to seen.
func seenWith(seen []release.CutKey, cut release.CutKey) []release.CutKey {
	if slices.Contains(seen, cut) {
		return seen
	}
	return append(slices.Clone(seen), cut)
}

// withNaming adds what names reads to each of ws: its Content Type's
// scheme, or d's for d's type, its Work's values, read in one call per
// type, and each root's path budget. among names ws's Works.
func (f *Files) withNaming(ctx context.Context, r storage.Reader[file], ws []*world, among works.Among[works.WorkID], d *drafted) error {
	budgets, err := roots.BudgetsIn(ctx, r)
	if err != nil {
		return err
	}
	byType := map[works.TypeID][]works.WorkID{}
	for _, w := range ws {
		byType[w.tree.ContentType] = append(byType[w.tree.ContentType], w.tree.ID)
	}
	schemes := make(map[works.TypeID]*naming.Scheme, len(byType))
	values := make(map[works.WorkID]naming.Values, len(ws))
	for typ, ids := range byType {
		if d != nil && typ == d.typ {
			schemes[typ] = d.scheme
		} else if schemes[typ], err = f.cfg.Naming.SchemeIn(ctx, r, typ); err != nil {
			return err
		}
		of, err := f.cfg.Naming.ValuesIn(ctx, r, typ, works.Like(among, ids))
		if err != nil {
			return err
		}
		maps.Copy(values, of)
	}
	type printer struct {
		all *formats.Catalog
		typ works.TypeID
	}
	printing := map[printer]*formats.Catalog{}
	for _, w := range ws {
		w.scheme, w.values, w.budgets = schemes[w.tree.ContentType], values[w.tree.ID], budgets
		if !w.scheme.Reads().Formats {
			continue
		}
		at := printer{w.scoring.all, w.tree.ContentType}
		if printing[at] == nil {
			printing[at] = at.all.Printing(f.cfg.TRaSH[at.typ])
		}
		w.printing = printing[at]
	}
	return nil
}

// printed is what {Custom Formats} prints for f: the names of the formats
// w's names print that f's release matches, in catalog order.
func (w world) printed(f File) []string {
	if w.printing == nil {
		return nil
	}
	return w.printing.Names(w.printing.Match(asNamed(f.Title, f.ReleaseName, w.scoring.original)).Matched)
}

func (w world) byID() map[ID]*File {
	out := make(map[ID]*File, len(w.files))
	for i := range w.files {
		out[w.files[i].ID] = &w.files[i]
	}
	return out
}

// cells crosses each Item with each Edition it wants, in list order, and
// the Profile's Targets in order. A cell filled with a final file is met.
// Else a Grab in flight makes it downloading, a due Conversion converting
// and a failed Grab, or a "Made from" cell's failed Conversion, failed,
// keeping the file it would replace. Else a filled cell is upgradable, an
// empty one unreleased until the Item is out, else missing. A file in a
// lost root leaves its cell empty. A cut not seen for the Item makes no
// cell, so it never counts. An empty cell a gone file would fill is Gone.
func cells(w world) []Cell { return appendCells(nil, w) }

func appendCells(out []Cell, w world) []Cell {
	files := w.byID()
	goneOf := map[works.ItemID][]*File{}
	for i, f := range w.files {
		if f.Gone() {
			for _, it := range f.Items {
				goneOf[it] = append(goneOf[it], &w.files[i])
			}
		}
	}
	for _, it := range w.tree.Items {
		timing := w.timing[it.ID]
		released := timing.ReleasedBy(w.today)
		for _, e := range targets.Wanted(w.goals.Editions, w.seen[it.ID]) {
			for i, t := range w.goals.Targets {
				key := CellKey{Item: it.ID, Edition: e, Target: t.ID}
				row := w.goals.Profile.Entries[i]
				c := Cell{Item: it, Edition: e, Target: t, State: Missing, Timing: timing, Released: released, Sourcing: row.Sourcing, From: row.From}
				if fill, ok := w.fills[key]; ok && !w.lost[files[fill.File].RootID] {
					c.File, c.Score = files[fill.File], fill.Score
				}
				c.Gone = c.File == nil && slices.ContainsFunc(goneOf[it.ID], func(g *File) bool { return wouldFill(c, *g) })
				c.Search = w.searchOf(key)
				out = append(out, stated(c, w.grabs[key], w.converting[key]))
			}
		}
	}
	return out
}

// stated is c in the state its file, g, the Grab it reads from, and v,
// its Conversion, give it. A Met cell keeps the Grab in flight for it, if
// any. A Conversion still in its download wait leaves its cell as it is.
func stated(c Cell, g GrabCell, v ConversionCell) Cell {
	switch {
	case c.File != nil && final(c.Target, *c.File, c.Score) && !c.awaitsDownload():
		c.State = Met
		if g.InFlight() {
			c.Grab, c.Doing = g.Grab, g.Doing
		}
	case g.InFlight():
		c.State, c.Grab, c.Doing = Downloading, g.Grab, g.Doing
	case v.Converting():
		c.State, c.Conversion = Converting, &v
	case g.State == GrabFailed:
		c.State, c.Grab = Failed, g.Grab
	case v.Failed && c.Sourcing == targets.Derive:
		c.State, c.Conversion = Failed, &v
	case c.File != nil:
		c.State = Upgradable
	case !c.Released:
		c.State = Unreleased
	}
	return c
}

// wouldFill reports whether f is of a cut c's Edition takes and of a
// quality c's Target ranks.
func wouldFill(c Cell, f File) bool {
	_, ranked := c.Target.RankOf(f.Quality)
	return c.Edition.Takes(f.Cut) && ranked
}

// final reports whether f, scoring score, is final at t. A file whose
// quality t doesn't rank is not.
func final(t targets.Target, f File, score int) bool {
	r, ok := t.RankOf(f.Quality)
	return ok && t.Final(r, score)
}

// filling is the set of files fills holds.
func filling(fills map[CellKey]Fill) map[ID]bool {
	out := make(map[ID]bool, len(fills))
	for _, fill := range fills {
		out[fill.File] = true
	}
	return out
}

// scoring is how a world's files score at its Targets. A file is matched
// against the formats the Targets score only when refill first asks, and
// once for every Target.
type scoring struct {
	all      *formats.Catalog
	goals    targets.Goals
	original release.Fact[release.Language]
	scored   *formats.Catalog
	matched  map[ID]formats.Set
	// known is each file's score at each Target that a Change narrowed by
	// its format edits already knows: its stored fill score, moved.
	known map[ID]map[targets.TargetID]int
}

func newScoring(all *formats.Catalog, goals targets.Goals, original release.Fact[release.Language]) *scoring {
	return &scoring{all: all, goals: goals, original: original, matched: map[ID]formats.Set{}}
}

// facts is f's Facts, under the Work's original language.
func (s *scoring) facts(f File) release.Facts {
	facts := f.Facts()
	facts.Coverage.Original = s.original
	return facts
}

// of is f with the formats it matches of those the Targets score.
func (s *scoring) of(f File) targets.Scored {
	set, ok := s.matched[f.ID]
	if !ok {
		if s.scored == nil {
			s.scored = s.all.Only(targets.ScoredIn(s.goals))
		}
		if s.scored.Len() > 0 {
			set = s.scored.Match(asNamed(f.Title, f.ReleaseName, s.original)).Matched
		}
		s.matched[f.ID] = set
	}
	return targets.Scored{Facts: s.facts(f), Formats: set}
}

// score is f's score at t.
func (s *scoring) score(t targets.Target, f File) int {
	if n, ok := s.known[f.ID][t.ID]; ok {
		return n
	}
	scored := s.of(f)
	return t.Score(&scored)
}

// compare orders a and b at t by its steps, +1 when a is better. They are
// scored only once the two tie before the score.
func (s *scoring) compare(t targets.Target, a, b File) int {
	sa, sb := targets.Scored{Facts: s.facts(a)}, targets.Scored{Facts: s.facts(b)}
	for _, step := range t.Order() {
		if step == targets.ByScore {
			return cmp.Compare(s.score(t, a), s.score(t, b))
		}
		if c := t.CompareBy(step, &sa, &sb); c != 0 {
			return c
		}
	}
	return 0
}

// searchOf is key's search fact, with its Item's latest search.
func (w world) searchOf(key CellKey) SearchFact {
	f := w.search[key]
	if of, ok := w.search[ItemKey(key.Item)]; ok {
		f.NotFound, f.Group = of.NotFound, of.Group
	}
	return f
}
