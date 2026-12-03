package requests

import (
	"context"
	"time"

	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/works"
)

// Sheet is the request sheet: a Work's tree with what the library has of
// each Item and the active Request naming it.
type Sheet struct {
	Type  works.TypeID
	Key   works.Key
	Label string
	// Work is nil when it isn't in the library.
	Work *works.WorkID
	// Grows: a Work of the type gains Items, so future means something.
	Grows  bool
	Levels []SheetLevel
	Items  []SheetItem
}

type SheetLevel struct {
	Key   works.Key
	Label string
	Aside bool
	Items []SheetItem
}

type SheetItem struct {
	Key       works.Key
	Label     string
	Playable  bool
	Monitored bool
	Released  bool
	// ReleaseDay is zero when unknown.
	ReleaseDay time.Time
	// Request is nil when no active Request names it.
	Request *Brief
}

// Sheet reads a Work in the library from its stored rows, and one that
// isn't through a rolled-back add, so its Items have release days.
func (s *Requests) Sheet(ctx context.Context, by identity.Account, t works.TypeID, key works.Key) (Sheet, error) {
	snap, err := s.asking(ctx, by, t)
	if err != nil {
		return Sheet{}, err
	}
	var (
		tree   works.Tree
		held   bool
		facts  map[works.ItemID]SheetItem
		active []stored
	)
	err = s.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[storage.Library]) error {
		sum, ok, err := works.SummaryByKeyIn(ctx, r, t, key)
		if err != nil || !ok {
			return err
		}
		held = true
		ready, err := s.cfg.Files.Readiness(ctx, r, works.Only([]works.WorkID{sum.ID}))
		if err != nil {
			return err
		}
		w := ready[sum.ID]
		tree, facts = w.Tree, map[works.ItemID]SheetItem{}
		for _, it := range tree.Items {
			f := w.Items[it.ID]
			facts[it.ID] = s.itemFacts(it, f.Timing.From, f.Released, f.Playable, it.Monitored)
		}
		active, err = activeIn(ctx, r, t, key)
		return err
	})
	if err != nil {
		return Sheet{}, err
	}
	if !held {
		if tree, facts, active, err = s.previewed(ctx, by, t, key); err != nil {
			return Sheet{}, err
		}
	}
	sh := sheetOf(tree, facts, snap.named(tree, active, by.Profile().ID))
	sh.Type, sh.Key = t, key
	if held {
		sh.Work = &tree.ID
	}
	d, _ := s.cfg.Works.Describe(t)
	sh.Grows = d.Items == works.ItemsMany
	return sh, nil
}

// previewed is the sheet's facts of a Work not in the library, from a
// rolled-back add: nothing Playable or monitored.
func (s *Requests) previewed(ctx context.Context, by identity.Account, t works.TypeID, key works.Key) (works.Tree, map[works.ItemID]SheetItem, []stored, error) {
	prev, err := s.cfg.Composer.PreviewForMember(ctx, by, t, key)
	if err != nil {
		return works.Tree{}, nil, nil, err
	}
	today := s.cfg.Clock()
	facts := map[works.ItemID]SheetItem{}
	for _, it := range prev.Tree.Items {
		timing := prev.Timings[it.ID]
		facts[it.ID] = s.itemFacts(it, timing.From, timing.ReleasedBy(today), false, false)
	}
	var active []stored
	err = s.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[storage.Library]) error {
		var err error
		active, err = activeIn(ctx, r, t, key)
		return err
	})
	return prev.Tree, facts, active, err
}

func (s *Requests) itemFacts(it works.Item, from func() (time.Time, bool), released, playable, monitored bool) SheetItem {
	f := SheetItem{Key: it.Key, Label: it.Label, Playable: playable, Monitored: monitored, Released: released}
	if day, ok := from(); ok {
		f.ReleaseDay = time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, s.cfg.Zone())
	}
	return f
}

// named is the active Request naming each live Item of tree: the one the
// caller made or follows, else the earliest.
func (s *snapshot) named(tree works.Tree, active []stored, caller identity.AccountID) map[works.ItemID]*Brief {
	out := map[works.ItemID]*Brief{}
	for _, a := range active {
		r, ok := s.rows[a.ID]
		if !ok {
			continue
		}
		b := briefFrom(r, caller)
		items, _ := resolve(tree, a.Picks)
		for _, it := range items {
			if had, ok := out[it.ID]; !ok || (b.Mine || b.Following) && !had.Mine && !had.Following {
				out[it.ID] = b
			}
		}
	}
	return out
}

// sheetOf is tree's live levels, each with its own live Items, and the
// live Items in no level.
func sheetOf(tree works.Tree, facts map[works.ItemID]SheetItem, named map[works.ItemID]*Brief) Sheet {
	sh := Sheet{Label: tree.Label, Levels: []SheetLevel{}, Items: []SheetItem{}}
	at := map[works.LevelID]int{}
	for _, l := range tree.Levels {
		if l.WithdrawnAt.IsZero() {
			at[l.ID] = len(sh.Levels)
			sh.Levels = append(sh.Levels, SheetLevel{Key: l.Key, Label: l.Label, Aside: l.Aside, Items: []SheetItem{}})
		}
	}
	for _, it := range tree.Items {
		if !it.Live() {
			continue
		}
		item := facts[it.ID]
		item.Request = named[it.ID]
		if i, ok := at[it.LevelID]; ok {
			sh.Levels[i].Items = append(sh.Levels[i].Items, item)
		} else if it.LevelID.IsZero() {
			sh.Items = append(sh.Items, item)
		}
	}
	return sh
}
