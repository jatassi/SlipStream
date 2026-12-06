package requests

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"strconv"
	"time"

	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/library"
	"github.com/jatassi/slipstream/internal/metadata/artwork"
	"github.com/jatassi/slipstream/internal/release"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/targets"
	"github.com/jatassi/slipstream/internal/works"
)

type MemberWork struct {
	Ref WorkRef
	// Tree is the Work as read; requestsapi words its label, year and
	// ratings through worksapi.
	Tree works.Tree
	// Fields are the Work's fields a Member reads: none placed only for
	// Admins, under Details or as an Item's code.
	Fields   []works.FieldValue
	Overview string
	// Poster is zero when the Work has none.
	Poster   artwork.Ref
	Standing Standing
	// Grows: the type's Works gain Items, so future means something.
	Grows  bool
	Levels []WorkLevel
	// Items are the Items in no level.
	Items []WorkItem
	// Requests is each active Request touching the Work, as the caller may see it.
	Requests []Seen
	OpenIn   []OpenIn
}

type WorkLevel struct {
	Key   works.Key
	Label string
	Aside bool
	Items []WorkItem
}

type WorkItem struct {
	Key   works.Key
	Label string
	// Code is the code the Admin's Work page leads it with, "S02E03", or
	// its position when its type places none.
	Code     string
	Playable bool
	Released bool
	// ReleaseDay is zero when unknown.
	ReleaseDay time.Time
	// Cuts are the names of the cuts beyond Standard it is ready to watch in.
	Cuts    []string
	Request *Brief
}

var errNotHeld = errors.New("the library doesn't hold the Work")

// Work is ref as by sees it. A Work the library holds is read from its
// rows and never counts against by's searches a minute; one it doesn't
// counts once and is read through a rolled-back add, so its Items have
// release days.
//
// Work errors: ErrNotRequestable, *TooOftenError (only outside the library),
// works.ErrNotFound and ErrNotOnSource, works.ErrUnavailable and ErrRefused.
func (s *Requests) Work(ctx context.Context, by identity.Account, ref WorkRef) (MemberWork, error) {
	snap, err := s.wait(ctx)
	if err != nil {
		return MemberWork{}, err
	}
	if err := s.askable(ctx, ref.Type); err != nil {
		return MemberWork{}, err
	}
	w, err := s.heldWork(ctx, snap, by, ref)
	if errors.Is(err, errNotHeld) {
		w, err = s.previewWork(ctx, snap, by, ref)
	}
	if err != nil {
		return MemberWork{}, err
	}
	d, _ := s.cfg.Works.Describe(ref.Type)
	w.Grows = d.Items == works.ItemsMany
	return w, nil
}

// heldWork is ref from the library's rows, then its Open in for by after
// the Read; errNotHeld when the library doesn't hold it.
func (s *Requests) heldWork(ctx context.Context, snap *snapshot, by identity.Account, ref WorkRef) (MemberWork, error) {
	var w MemberWork
	err := s.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[storage.Library]) error {
		sum, ok, err := works.SummaryByKeyIn(ctx, r, ref.Type, ref.Key)
		switch {
		case err != nil:
			return err
		case !ok:
			return errNotHeld
		}
		tree, err := s.cfg.Works.TreeIn(ctx, r, sum.ID)
		if err != nil {
			return err
		}
		ready, err := s.cfg.Files.Readiness(ctx, r, works.Only([]works.WorkID{sum.ID}))
		if err != nil {
			return err
		}
		cuts, err := s.cfg.Targets.CutsIn(ctx, r)
		if err != nil {
			return err
		}
		rd := ready[sum.ID]
		w = s.workOf(snap, by, ref, tree, rd, cuts, snap.standingOf(ref, sum.ID, &rd, Release{}, by.Profile().ID))
		return nil
	})
	if err != nil {
		return MemberWork{}, err
	}
	w.OpenIn, err = s.cfg.OpenIn(ctx, by.Profile().ID, w.Standing.Work)
	return w, err
}

// previewWork counts once against by's searches a minute and reads ref
// through a rolled-back add: nothing is Playable, and it comes out by the
// type's own release rules.
func (s *Requests) previewWork(ctx context.Context, snap *snapshot, by identity.Account, ref WorkRef) (MemberWork, error) {
	if err := s.searches.take(by, snap.settings.SearchesAMinute); err != nil {
		return MemberWork{}, err
	}
	prev, err := s.cfg.Composer.PreviewForMember(ctx, by, ref.Type, ref.Key)
	if err != nil {
		return MemberWork{}, err
	}
	ready := previewReadiness(prev, s.cfg.Clock())
	var out Release
	out.Unreleased, out.Day = heldRelease(ready)
	return s.workOf(snap, by, ref, prev.Tree, ready, targets.Cuts{}, snap.standingOf(ref, works.WorkID{}, nil, out, by.Profile().ID)), nil
}

// previewReadiness is prev's Items as released by today, none Playable.
func previewReadiness(prev library.Previewed, today time.Time) files.WorkReadiness {
	w := files.WorkReadiness{Tree: prev.Tree, Items: make(map[works.ItemID]files.ItemReadiness, len(prev.Tree.Items))}
	for _, it := range prev.Tree.Items {
		t := prev.Timings[it.ID]
		w.Items[it.ID] = files.ItemReadiness{Timing: t, Released: t.ReleasedBy(today)}
	}
	return w
}

// workOf is tree, standing st, with ready's facts of each Item as by
// sees it.
func (s *Requests) workOf(snap *snapshot, by identity.Account, ref WorkRef, tree works.Tree, ready files.WorkReadiness, cuts targets.Cuts, st Standing) MemberWork {
	d, _ := s.cfg.Works.Describe(ref.Type)
	w := MemberWork{Ref: ref, Tree: tree, Standing: st, Poster: tree.Artwork[d.Art.Poster]}
	w.Fields, w.Overview = memberFields(d, tree.Fields)
	active := snap.activeOn(ref)
	for _, r := range active {
		w.Requests = append(w.Requests, seenBy(by, r))
	}
	facts := make(map[works.ItemID]WorkItem, len(tree.Items))
	for _, it := range tree.Items {
		f := ready.Items[it.ID]
		item := WorkItem{Key: it.Key, Label: it.Label, Code: cmp.Or(works.CodeOf(d, it), strconv.Itoa(it.Position)), Playable: f.Playable, Released: f.Released, Cuts: cutNames(cuts, f.Cuts)}
		if day, ok := f.Timing.From(); ok {
			item.ReleaseDay = day
		}
		facts[it.ID] = item
	}
	w.Levels, w.Items = levelsOf(tree, facts, snap.named(tree, active, by.Profile().ID))
	return w
}

// memberFields is fields without the ones d places only for Admins, and
// the text of the one placed as the overview.
func memberFields(d works.Description, fields []works.FieldValue) (shown []works.FieldValue, overview string) {
	places := map[string][]works.Place{}
	for _, f := range d.Fields {
		if f.Tier == works.TierWork {
			places[f.Key] = f.In
		}
	}
	for _, f := range fields {
		in := places[f.Key]
		if slices.Contains(in, works.PlaceDetails) || slices.Contains(in, works.PlaceCode) {
			continue
		}
		if slices.Contains(in, works.PlaceOverview) {
			overview = f.Text
		}
		shown = append(shown, f)
	}
	return shown, overview
}

// cutNames is the names of keys beyond Standard, in keys' order.
func cutNames(cuts targets.Cuts, keys []release.CutKey) []string {
	var out []string
	for _, k := range keys {
		if c, ok := cuts.Get(k); ok && k != release.Standard {
			out = append(out, c.Name)
		}
	}
	return out
}

// named is the active Request of rows naming each live Item of tree: the
// one the caller made or follows, else the earliest.
func (s *snapshot) named(tree works.Tree, rows []*Row, caller identity.AccountID) map[works.ItemID]*Brief {
	out := map[works.ItemID]*Brief{}
	for _, r := range rows {
		b := briefFrom(r, caller)
		items, _ := resolve(tree, r.Picks)
		for _, it := range items {
			if had, ok := out[it.ID]; !ok || (b.Mine || b.Following) && !had.Mine && !had.Following {
				out[it.ID] = b
			}
		}
	}
	return out
}

// levelsOf is tree's live levels, each with its own live Items, and the
// live Items in no level.
func levelsOf(tree works.Tree, facts map[works.ItemID]WorkItem, named map[works.ItemID]*Brief) ([]WorkLevel, []WorkItem) {
	levels, items := []WorkLevel{}, []WorkItem{}
	at := map[works.LevelID]int{}
	for _, l := range tree.Levels {
		if l.WithdrawnAt.IsZero() {
			at[l.ID] = len(levels)
			levels = append(levels, WorkLevel{Key: l.Key, Label: l.Label, Aside: l.Aside, Items: []WorkItem{}})
		}
	}
	for _, it := range tree.Items {
		if !it.Live() {
			continue
		}
		item := facts[it.ID]
		item.Request = named[it.ID]
		if i, ok := at[it.LevelID]; ok {
			levels[i].Items = append(levels[i].Items, item)
		} else if it.LevelID.IsZero() {
			items = append(items, item)
		}
	}
	return levels, items
}
