package library

import (
	"context"
	"errors"
	"slices"

	"github.com/jatassi/slipstream/internal/history/entry"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/metadata/artwork"
	"github.com/jatassi/slipstream/internal/roots"
	"github.com/jatassi/slipstream/internal/searches"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/targets"
	"github.com/jatassi/slipstream/internal/works"
)

// Prepared is a Work an approval can add: works.Prepared with its tree as
// keys and the type's add defaults.
type Prepared struct {
	t     works.TypeID
	key   works.Key
	works works.Prepared
	// keys is the record's tree, or the outline's when the Work was in the
	// library.
	keys     works.KeyTree
	defaults works.AddDefaults
}

// Prepare is works.Prepare plus the type's add defaults, read in its own
// Read.
func (l *Library) Prepare(ctx context.Context, t works.TypeID, key works.Key) (Prepared, error) {
	wp, err := l.cfg.Works.Prepare(ctx, t, key, works.ForAdd)
	if err != nil {
		return Prepared{}, err
	}
	p := Prepared{t: t, key: key, works: wp}
	err = l.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[storage.Library]) error {
		if p.defaults, err = works.AddDefaultsIn(ctx, r, t); err != nil {
			return err
		}
		p.keys, _, err = l.TreeIn(ctx, r, p)
		return err
	})
	if err != nil {
		return Prepared{}, err
	}
	return p, nil
}

func (p Prepared) Label() string { return p.works.Label() }

// Poster is zero when the catalog had none.
func (p Prepared) Poster() artwork.Ref { return p.works.Poster() }

// TreeIn is p's tree as keys in r: the live outline and its Summary when
// the key is in the library, else the record and nil.
func (l *Library) TreeIn(ctx context.Context, r storage.Reader[storage.Library], p Prepared) (works.KeyTree, *works.Summary, error) {
	s, held, err := works.SummaryByKeyIn(ctx, r, p.t, p.key)
	switch {
	case err != nil:
		return works.KeyTree{}, nil, err
	case !held:
		keys, _ := p.works.Tree()
		return keys, nil, nil
	}
	trees, err := works.OutlinesIn(ctx, r, works.Only([]works.WorkID{s.ID}))
	if err != nil {
		return works.KeyTree{}, nil, err
	}
	return works.KeysOf(trees[0]), &s, nil
}

// Picks are an approval's picks as keys; none is the whole Work.
type Picks struct{ Levels, Items []works.Key }

// HasAside is whether p picks an aside level of t.
func (p Picks) HasAside(t works.KeyTree) bool {
	return slices.ContainsFunc(t.Levels, func(l works.KeyLevel) bool {
		return l.Aside && slices.Contains(p.Levels, l.Key)
	})
}

// Resolve is p as live ids in t, and the keys t no longer has. No picks
// is every live Item of t.
func (p Picks) Resolve(t works.Tree) (within works.Within, gone []works.Key) {
	if len(p.Levels) == 0 && len(p.Items) == 0 {
		for _, it := range t.Items {
			if it.Live() {
				within.Items = append(within.Items, it.ID)
			}
		}
		return within, nil
	}
	levels := make(map[works.Key]works.LevelID, len(t.Levels))
	for _, l := range t.Levels {
		levels[l.Key] = l.ID
	}
	items := make(map[works.Key]works.ItemID, len(t.Items))
	for _, it := range t.Items {
		items[it.Key] = it.ID
	}
	for _, k := range p.Levels {
		if id, ok := levels[k]; ok {
			within.Levels = append(within.Levels, id)
		} else {
			gone = append(gone, k)
		}
	}
	for _, k := range p.Items {
		if id, ok := items[k]; ok {
			within.Items = append(within.Items, id)
		} else {
			gone = append(gone, k)
		}
	}
	return within, gone
}

type Approval struct {
	Picks  Picks
	Future bool
	// Profile is for a new Work only; nil is the type's default.
	Profile *targets.ProfileID
	// Root is for a new Work only; nil is the type's default root.
	Root *roots.ID
	// Search queues searches.Request.
	Search bool
}

// Actor is who approved: an Admin or the API key, or an automatic
// approval for a named Member. The zero Actor is invalid and panics.
type Actor struct {
	admin identity.Admin
	auto  string
	set   bool
}

func ByAdmin(a identity.Admin) Actor { return Actor{admin: a, set: true} }

func Automatic(member string) Actor { return Actor{auto: member, set: true} }

// Account is the Admin's Account, nil for the API key and automatic.
func (a Actor) Account() *identity.AccountID {
	a.must()
	if a.auto != "" {
		return nil
	}
	acc, ok := a.admin.Account()
	if !ok {
		return nil
	}
	id := acc.Profile().ID
	return &id
}

func (a Actor) entry() entry.Actor {
	a.must()
	if a.auto != "" {
		return entry.Actor{For: a.auto}
	}
	return actorOf(a.admin)
}

func (a Actor) must() {
	if !a.set {
		panic("library: a zero Actor")
	}
}

type Approved struct {
	Work     works.Summary
	Created  bool
	Items    []works.ItemID
	Gone     []works.Key
	prepared Prepared
}

type Refusal uint8

const (
	RefusedTypeOff Refusal = iota + 1
	RefusedNoRoot
	RefusedNoProfile
)

// RefusedError is an approval refused before it wrote anything.
type RefusedError struct{ Why Refusal }

func (e *RefusedError) Error() string {
	switch e.Why {
	case RefusedTypeOff:
		return "the Content Type is turned off"
	case RefusedNoRoot:
		return "the Content Type has no root"
	case RefusedNoProfile:
	}
	return "the Profile isn't one this Content Type can use"
}

// ApproveIn adds or finds p's Work in tx, monitors a's picks and, with
// a.Search, queues their search. A *RefusedError leaves tx untouched.
// A new Work takes a's Profile and root and monitors nothing but the
// picks; an existing Work keeps its own and only gains monitoring.
func (l *Library) ApproveIn(ctx context.Context, tx *storage.Tx[storage.Library], by Actor, p Prepared, a Approval) (Approved, error) {
	if err := l.refusalIn(ctx, tx, p, a); err != nil {
		return Approved{}, err
	}
	w, created, err := l.cfg.Works.AddIn(ctx, tx, p.works, works.Adding{
		MonitorAsides: a.Picks.HasAside(p.keys), LevelFolders: p.defaults.LevelFolders,
	})
	if err != nil {
		return Approved{}, err
	}
	if created {
		if err := homeIn(ctx, tx, w, a); err != nil {
			return Approved{}, err
		}
		if err := l.announceAdded(ctx, tx, by.entry(), w.ID); err != nil {
			return Approved{}, err
		}
	}
	ids, gone, err := monitorIn(ctx, tx, w.ID, a)
	if err != nil {
		return Approved{}, err
	}
	if a.Search && len(ids) > 0 {
		if err := l.cfg.Queue.Queue(ctx, tx, searches.Request, searches.Ask{Work: w.ID, Items: ids}); err != nil {
			return Approved{}, err
		}
	}
	return Approved{Work: w, Created: created, Items: ids, Gone: gone, prepared: p}, nil
}

// homeIn gives w, a Work the approval created, a's Profile and root.
func homeIn(ctx context.Context, tx *storage.Tx[storage.Library], w works.Summary, a Approval) error {
	if err := targets.Assign(ctx, tx, w, a.Profile); err != nil {
		return err
	}
	return roots.Assign(ctx, tx, w, a.Root)
}

// monitorIn turns on Work id's monitor_new when a.Future and monitors a's
// picks, answering them as Items and the keys the Work no longer has.
func monitorIn(ctx context.Context, tx *storage.Tx[storage.Library], id works.WorkID, a Approval) (ids []works.ItemID, gone []works.Key, err error) {
	if a.Future {
		if err := works.SetMonitorNewIn(ctx, tx, id, true); err != nil {
			return nil, nil, err
		}
	}
	trees, err := works.OutlinesIn(ctx, tx, works.Only([]works.WorkID{id}))
	if err != nil {
		return nil, nil, err
	}
	within, gone := a.Picks.Resolve(trees[0])
	items, err := trees[0].ItemsWithin(within)
	if err != nil {
		return nil, nil, err
	}
	ids = make([]works.ItemID, len(items))
	for i, it := range items {
		ids[i] = it.ID
	}
	_, err = works.SetMonitoredIn(ctx, tx, id, works.Within{Items: ids}, true)
	return ids, gone, err
}

// refusalIn is why tx can't take a, read before anything is written: the
// type turned off, then, for a Work not in the library, no usable root,
// then no usable Profile.
func (l *Library) refusalIn(ctx context.Context, tx *storage.Tx[storage.Library], p Prepared, a Approval) error {
	on, err := works.Enabled(ctx, tx, p.t)
	switch {
	case err != nil:
		return err
	case !on:
		return &RefusedError{Why: RefusedTypeOff}
	}
	_, held, err := works.SummaryByKeyIn(ctx, tx, p.t, p.key)
	if err != nil || held {
		return err
	}
	if err := rootIn(ctx, tx, p.t, a.Root); err != nil {
		return err
	}
	_, err = targets.ProfileIn(ctx, tx, p.t, a.Profile)
	if errors.Is(err, targets.ErrNoProfile) || errors.Is(err, targets.ErrProfileWrongType) {
		return &RefusedError{Why: RefusedNoProfile}
	}
	return err
}

// rootIn refuses a root a new Work of t can't go into: none set and no
// default, or a set one that is gone or of another type.
func rootIn(ctx context.Context, r storage.Reader[storage.Library], t works.TypeID, root *roots.ID) error {
	if root == nil {
		_, ok, err := roots.DefaultIn(ctx, r, t)
		if err == nil && !ok {
			return &RefusedError{Why: RefusedNoRoot}
		}
		return err
	}
	got, err := roots.Get(ctx, r, *root)
	switch {
	case errors.Is(err, roots.ErrNotFound):
		return &RefusedError{Why: RefusedNoRoot}
	case err != nil:
		return err
	case got.ContentType != t:
		return &RefusedError{Why: RefusedNoRoot}
	}
	return nil
}

// Settled publishes what each of ap changed, after commit: a created
// Work as works.Added does, the rest as one works.changed.
func (l *Library) Settled(ctx context.Context, ap ...Approved) {
	var touched []works.WorkID
	for _, a := range ap {
		if a.Created {
			l.cfg.Works.Added(ctx, a.prepared.works, a.Work)
		} else {
			touched = append(touched, a.Work.ID)
		}
	}
	l.cfg.Works.Touched(ctx, touched)
}
