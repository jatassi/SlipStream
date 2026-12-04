package trash

import (
	"context"
	"errors"
	"maps"
	"slices"
	"time"

	"github.com/jatassi/slipstream/internal/firstrun"
	"github.com/jatassi/slipstream/internal/live"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/targets"
	"github.com/jatassi/slipstream/internal/trash/internal/db"
	"github.com/jatassi/slipstream/internal/works"
)

// Status is where the library stands against TRaSH Guides.
type Status struct {
	// Commit and Date are the snapshot the library follows, "" before
	// anything came from TRaSH Guides.
	Commit string
	Date   time.Time
	// CheckedAt is when the last download from GitHub succeeded, zero
	// before one, and Failure why the latest one failed, "" when it
	// worked.
	CheckedAt time.Time
	Failure   string
	// Behind is a library following a snapshot neither the bundle nor the
	// store holds, as after a restore onto a new machine: nothing is
	// compared until a download reads it.
	Behind bool
	// Tracked counts the tracked things of each kind.
	Tracked map[Kind]int
	// Reviews counts the waiting Reviews, and ChangedHere the tracked
	// fields the Admin changed.
	Reviews, ChangedHere int
	// Missing are the enabled Content Types reading TRaSH Guides' data
	// with no Target from TRaSH Guides for their app, and Apps the app
	// each enabled one reads.
	Missing []works.TypeID
	Apps    map[works.TypeID]App
	// NewChoices counts the formats the Targets' picked groups newly offer.
	NewChoices int
}

// Status reads where the library stands against TRaSH Guides.
func (t *Trash) Status(ctx context.Context) (Status, error) {
	marks, err := t.Marks(ctx)
	if err != nil {
		return Status{}, err
	}
	out := Status{Tracked: map[Kind]int{}, Apps: map[works.TypeID]App{}}
	apps := map[App]bool{}
	for _, m := range marks {
		out.Tracked[m.Tracking.Key.Kind]++
		out.Reviews += len(m.Waiting)
		out.ChangedHere += len(m.ChangedHere)
		out.NewChoices += len(m.NewChoices)
		if m.Tracking.Key.Kind == TargetKind {
			apps[m.Tracking.Key.App] = true
		}
	}
	err = t.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[storage.Library]) error {
		if err := t.stateIn(ctx, r, &out); err != nil {
			return err
		}
		for _, ct := range slices.Sorted(maps.Keys(t.cfg.Types)) {
			on, err := works.Enabled(ctx, r, ct)
			if err != nil {
				return err
			}
			if !on {
				continue
			}
			app, _ := t.AppOf(ct)
			out.Apps[ct] = app
			if !apps[app] {
				out.Missing = append(out.Missing, ct)
			}
		}
		return nil
	})
	return out, err
}

// stateIn fills out's snapshot, check and Behind from trash_state, which
// holds no row before anything came from TRaSH Guides.
func (t *Trash) stateIn(ctx context.Context, r storage.Reader[storage.Library], out *Status) error {
	st, err := db.New(r).GetState(ctx)
	if errors.Is(err, storage.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	out.Commit, out.Date, out.CheckedAt = st.Commit, st.CommittedAt.Time(), st.CheckedAt.Time()
	if st.Failure != nil {
		out.Failure = *st.Failure
	}
	if t.cfg.Store == nil {
		return nil
	}
	_, err = t.cfg.Store.Newest(Compared{Commit: st.Commit, Date: out.Date})
	if out.Behind = errors.Is(err, ErrBehindLibrary); out.Behind {
		return nil
	}
	return err
}

// Mark is a tracked thing as the formats list, the Target editor and the
// review sheet show it.
type Mark struct {
	Tracking Tracking
	// Name is the format's or Target's name, or the naming field.
	Name string
	// ChangedHere are the fields whose live value differs from Base.
	ChangedHere []Field
	// Waiting are its Reviews, and Yours each one's live value.
	Waiting []Review
	Yours   Fields
	// ConflictSets are, for a Target, each set of formats TRaSH Guides
	// says to score only one of that it scores two or more of, by name.
	ConflictSets [][]string
	// ScoreSet is, for a Target, the score set its quality profile reads
	// formats' scores from, and NewChoices the formats its picked groups
	// newly offer that TRaSH Guides doesn't tick. Both are empty while
	// the library is behind every snapshot held.
	ScoreSet   string
	NewChoices []Format
}

// Marks reads every tracked thing's mark, against the current snapshot.
// A library behind every snapshot held reads its marks without the
// snapshot's conflict sets.
func (t *Trash) Marks(ctx context.Context) ([]Mark, error) {
	w, err := t.read(ctx)
	if err != nil {
		return nil, err
	}
	snap, err := t.Current(ctx)
	if err != nil && !errors.Is(err, ErrBehindLibrary) {
		return nil, err
	}
	p := newPlanner(w, snap)
	out := make([]Mark, 0, len(w.all))
	for _, tr := range w.all {
		m := Mark{Tracking: tr, Waiting: w.reviews[tr.ID], Yours: Fields{}}
		var l Fields
		switch tr.Key.Kind {
		case FormatKind:
			f, _ := w.format(tr.Local.Format)
			m.Name, l = f.Name, FormatFields(f.Format)
		case TargetKind:
			target, _ := w.target(tr.Local.Target)
			m.Name, l = target.Name, p.liveTarget(tr.Key.App, target, neededIn(tr.Base))
			m.ConflictSets = p.conflictSets(tr.Key.App, target)
			m.ScoreSet, m.NewChoices = p.offering(tr)
		case NamingKind:
			text, ok := w.templates[tr.Local.Naming.ContentType][tr.Local.Naming.Field]
			m.Name, l = tr.Local.Naming.Field, templateFields(text, ok)
		}
		for _, f := range slices.Sorted(maps.Keys(union(tr.Base, l))) {
			id, scored := fieldFormat(f)
			if !jsonEqual(tr.Base[f], l[f]) && (!scored || !p.own(tr.Key.App, tr.Base, id)) {
				m.ChangedHere = append(m.ChangedHere, f)
			}
		}
		for _, r := range m.Waiting {
			if v, ok := l[r.Field]; ok {
				m.Yours[r.Field] = v
			}
		}
		out = append(out, m)
	}
	return out, nil
}

func union(fss ...Fields) Fields {
	out := Fields{}
	for _, fs := range fss {
		maps.Copy(out, fs)
	}
	return out
}

// offering is the score set Target tr's quality profile reads, and the
// formats its pick has never seen that TRaSH Guides doesn't tick.
func (p *planner) offering(tr Tracking) (string, []Format) {
	if p.snap == nil {
		return "", nil
	}
	g := p.snap.Guide(tr.Key.App)
	var fresh []Format
	if tr.Pick != nil {
		for _, id := range g.NewChoices(tr.Key.Upstream, *tr.Pick) {
			fresh = append(fresh, g.Formats[id])
		}
	}
	return g.QualityProfiles[tr.Key.Upstream].ScoreSet, fresh
}

func (p *planner) conflictSets(app App, t targets.Target) [][]string {
	if p.snap == nil {
		return nil
	}
	g := p.snap.Guide(app)
	var out [][]string
	for _, set := range g.Conflicts {
		var names []string
		for _, id := range set {
			if local, ok := p.ids[app][id]; ok && t.Scores.Formats[local] != 0 {
				names = append(names, g.Formats[id].Format.Name)
			}
		}
		if len(names) > 1 {
			out = append(out, names)
		}
	}
	return out
}

// Offered is a quality profile as the add sheet offers it: its Target
// under TRaSH Guides' default pick, the name it takes, and the Target it
// already is, if any.
type Offered struct {
	Target      Target
	Name        string
	Recommended bool
	Groups      []Group
	Tracked     *targets.TargetRef
}

// OfferedGroup is one display group of Offered.
type OfferedGroup struct {
	Group           string
	QualityProfiles []Offered
}

// Offer is app's offered quality profiles by display group, read from the
// current snapshot, with its Guide for the formats they name.
func (t *Trash) Offer(ctx context.Context, app App) ([]OfferedGroup, *Guide, error) {
	w, err := t.read(ctx)
	if err != nil {
		return nil, nil, err
	}
	snap, err := t.Current(ctx)
	if err != nil {
		return nil, nil, err
	}
	g := snap.Guide(app)
	var out []OfferedGroup
	for _, o := range g.Offered() {
		group := OfferedGroup{Group: o.Group}
		for _, qp := range o.QualityProfiles {
			target, err := g.Target(qp.TrashID, g.DefaultPick(qp.TrashID))
			if err != nil {
				return nil, nil, err
			}
			off := Offered{Target: target, Name: target.Name(w.names()), Recommended: Recommended(app) == qp.TrashID, Groups: g.GroupsFor(qp.TrashID)}
			key := Key{App: app, Kind: TargetKind, Upstream: qp.TrashID}
			if i := slices.IndexFunc(w.all, func(tr Tracking) bool { return tr.Key == key }); i >= 0 {
				held, _ := w.target(w.all[i].Local.Target)
				off.Tracked = &targets.TargetRef{ID: held.ID, Name: held.Name}
			}
			group.QualityProfiles = append(group.QualityProfiles, off)
		}
		out = append(out, group)
	}
	return out, g, nil
}

// Step is first-run setup's "Start from TRaSH Guides", shown while an
// enabled Content Type reads TRaSH Guides' data.
func (t *Trash) Step() firstrun.Step {
	return firstrun.Step{
		ID: firstrun.TrashID,
		Shows: func(ctx context.Context, r storage.Reader[storage.Library]) (bool, error) {
			for ct := range t.cfg.Types {
				if on, err := works.Enabled(ctx, r, ct); err != nil || on {
					return on, err
				}
			}
			return false, nil
		},
		Events: []live.Event{works.ContentTypesChangedEvent},
	}
}
