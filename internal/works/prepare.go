package works

import (
	"context"
	"errors"
	"maps"
	"slices"

	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/metadata/artwork"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/works/internal/db"
)

var (
	ErrNotPrepared  = errors.New("the Work left the library after it was prepared")
	ErrNotInLibrary = errors.New("no Work in the library has that key")
)

// Prepared is a catalog record fetched outside any Write, or the Work
// already in the library under its key when Prepare ran.
type Prepared struct {
	t      TypeID
	key    Key
	reg    registered
	rec    *parsed
	label  string
	poster artwork.Ref
}

// Prepare reads t's Work under key, and fetches its record from the source
// for purpose only when the library has none.
func (w *Works) Prepare(ctx context.Context, t TypeID, key Key, purpose Purpose) (Prepared, error) {
	reg, err := w.open(ctx, t)
	if err != nil {
		return Prepared{}, err
	}
	p := Prepared{t: t, key: key, reg: reg}
	q := db.New(w.cfg.Library)
	row, err := q.GetWorkByKey(ctx, db.GetWorkByKeyParams{ContentType: t, Key: key})
	switch {
	case err == nil:
		p.label = row.Label
		if reg.desc.Art.Poster == "" {
			return p, nil
		}
		art, err := q.ListWorkArtOfWorks(ctx, db.ListWorkArtOfWorksParams{Kind: reg.desc.Art.Poster, WorkIds: []WorkID{row.ID}})
		if err != nil || len(art) == 0 {
			return p, err
		}
		p.poster = artwork.Ref{Source: artwork.SourceID(art[0].Source), Shape: posterShape(reg.desc), Path: art[0].Path}
		return p, nil
	case !errors.Is(err, storage.ErrNoRows):
		return Prepared{}, err
	}
	return w.record(ctx, t, reg, key, purpose)
}

// Record is t's record under key read from the source for purpose, even
// when the library holds the Work, for a caller that reads its tree and
// detail.
func (w *Works) Record(ctx context.Context, t TypeID, key Key, purpose Purpose) (Prepared, error) {
	reg, err := w.open(ctx, t)
	if err != nil {
		return Prepared{}, err
	}
	return w.record(ctx, t, reg, key, purpose)
}

func (w *Works) record(ctx context.Context, t TypeID, reg registered, key Key, purpose Purpose) (Prepared, error) {
	rec, err := w.fetch(ctx, t, reg, key, Fetching{Purpose: purpose})
	if err != nil {
		return Prepared{}, err
	}
	p := Prepared{t: t, key: key, reg: reg, rec: &rec, label: rec.Label}
	for _, a := range rec.Artwork {
		if a.Level == "" && a.Item == "" && a.Kind == reg.desc.Art.Poster {
			p.poster = a.Ref
		}
	}
	return p, nil
}

func (p Prepared) Type() TypeID { return p.t }

func (p Prepared) Label() string { return p.label }

// Poster is the record's poster, or the stored Work's; zero for none.
func (p Prepared) Poster() artwork.Ref { return p.poster }

// Tree is the record's tree as keys, false when the Work was in the
// library: the caller reads its live outline in the Write.
func (p Prepared) Tree() (KeyTree, bool) {
	if p.rec == nil {
		return KeyTree{}, false
	}
	return keysOfParsed(*p.rec), true
}

// Detail is the record's Fetched.Detail, false when the Work was in the
// library.
func (p Prepared) Detail() ([]byte, bool) {
	if p.rec == nil {
		return nil, false
	}
	return p.rec.Detail, true
}

// AddIn re-checks in tx that p's type is on and whether its key is in the
// library: the Work there, created false, or p's record inserted as a
// says. ErrNotPrepared when the key is gone and p holds no record.
func (w *Works) AddIn(ctx context.Context, tx *storage.Tx[file], p Prepared, a Adding) (s Summary, created bool, err error) {
	on, err := Enabled(ctx, tx, p.t)
	switch {
	case err != nil:
		return Summary{}, false, err
	case !on:
		return Summary{}, false, ErrTypeOff
	}
	s, held, err := SummaryByKeyIn(ctx, tx, p.t, p.key)
	switch {
	case err != nil:
		return Summary{}, false, err
	case held:
		return s, false, nil
	case p.rec == nil:
		return Summary{}, false, ErrNotPrepared
	}
	s = Summary{
		ID: WorkID{UUID: storage.NewUUID()}, ContentType: p.t, Key: p.key, Label: p.rec.Label, SortLabel: p.rec.SortLabel,
		MonitorNew: a.Monitor, MonitorAsides: a.MonitorAsides, LevelFolders: a.LevelFolders,
	}
	if s, err = insert(ctx, tx, p.reg, s, *p.rec, a); err != nil {
		return Summary{}, false, err
	}
	return s, true, nil
}

// Added publishes works.changed and asks artwork prefetch for s, a Work
// AddIn created from p, after its Write commits.
func (w *Works) Added(ctx context.Context, p Prepared, s Summary) {
	w.cfg.Changed.Publish(ctx, ChangedOf(s.ID))
	if wants := prefetches(p.reg.desc, *p.rec); len(wants) > 0 {
		w.cfg.Artwork.Prefetch(wants)
	}
}

// AddedMany publishes one works.type-changed per Content Type among ps,
// the Works AddIn created from them, and asks artwork prefetch for each,
// after their Write commits.
func (w *Works) AddedMany(ctx context.Context, ps []Prepared) {
	var wants []artwork.Want
	types := map[TypeID]bool{}
	for _, p := range ps {
		types[p.t] = true
		wants = append(wants, prefetches(p.reg.desc, *p.rec)...)
	}
	for _, t := range slices.Sorted(maps.Keys(types)) {
		w.cfg.TypeChanged.Publish(ctx, TypeChanged{ContentType: string(t)})
	}
	if len(wants) > 0 {
		w.cfg.Artwork.Prefetch(wants)
	}
}

// AnyIn reports whether r holds a Work of any Content Type.
func AnyIn(ctx context.Context, r storage.Reader[file]) (bool, error) {
	return db.New(r).HoldsAny(ctx)
}

// SummaryByKeyIn is the Work under (t, key) in r, false when none.
func SummaryByKeyIn(ctx context.Context, r storage.Reader[file], t TypeID, key Key) (Summary, bool, error) {
	row, err := db.New(r).GetWorkByKey(ctx, db.GetWorkByKeyParams{ContentType: t, Key: key})
	switch {
	case errors.Is(err, storage.ErrNoRows):
		return Summary{}, false, nil
	case err != nil:
		return Summary{}, false, err
	}
	return Summary(row), true, nil
}

// IDOf is the id of the Work under (t, key), ErrNotInLibrary when none.
func (w *Works) IDOf(ctx context.Context, t TypeID, key Key) (WorkID, error) {
	s, held, err := SummaryByKeyIn(ctx, w.cfg.Library, t, key)
	switch {
	case err != nil:
		return WorkID{}, err
	case !held:
		return WorkID{}, ErrNotInLibrary
	}
	return s.ID, nil
}

// SearchForMember is Search for a Member asking for a Work.
func (w *Works) SearchForMember(ctx context.Context, _ identity.Account, t TypeID, q string) ([]Candidate, error) {
	return w.search(ctx, t, q)
}

// PreviewForMember is Preview for a Member asking for a Work.
func (w *Works) PreviewForMember(ctx context.Context, _ identity.Account, t TypeID, key Key, within func(context.Context, storage.Reader[file], Tree) error) (Tree, bool, error) {
	return w.preview(ctx, t, key, within)
}
