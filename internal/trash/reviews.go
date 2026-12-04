package trash

import (
	"context"
	"errors"
	"maps"
	"slices"

	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/formats"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/targets"
)

// Choice is what the Admin chose for a Review or a tracked thing.
type Choice string

const (
	// Keep keeps the live value of a conflict and moves Base to TRaSH
	// Guides' value, so it asks again only once TRaSH Guides changes it.
	Keep Choice = "keep"
	// Use takes TRaSH Guides' value of a conflict.
	Use Choice = "use"
	// Apply takes TRaSH Guides' value of a held change.
	Apply Choice = "apply"
	// Skip does what Keep does, for a held change.
	Skip Choice = "skip"
	// Delete deletes a thing TRaSH Guides removed: a format and every
	// score for it, a Target out of every Profile, or a naming template
	// back to its default.
	Delete Choice = "delete"
	// Own stops tracking a thing and leaves it as it is.
	Own Choice = "own"
	// Reset sets every field of a thing, live value and Base, to TRaSH
	// Guides' value.
	Reset Choice = "reset"
)

// Chosen is one choice: of a Review's field, or of a whole thing for
// Delete, Own and Reset.
type Chosen struct {
	Tracking TrackingID
	Field    Field
	Choice   Choice
}

var (
	ErrNoTracking = errors.New("nothing tracked from TRaSH Guides has that id")
	// ErrChoice is a choice its Review or thing doesn't offer: Keep or
	// Use of a field with no conflict, Apply or Skip of one with no held
	// change, Delete of a thing TRaSH Guides still has, or Reset of one
	// it removed.
	ErrChoice = errors.New("that choice doesn't fit what is waiting")
)

// Choose saves the choices as one Guide with one Impact. Choices that
// change no live value change no Work. A format whose conflicts are all
// resolved applies its other held changes with them.
func (t *Trash) Choose(ctx context.Context, by identity.Admin, cs []Chosen, m files.Mode) (files.Impact, error) {
	w, err := t.read(ctx)
	if err != nil {
		return files.Impact{}, err
	}
	snap, err := t.Current(ctx)
	if err != nil {
		return files.Impact{}, err
	}
	p := newPlanner(w, snap)
	if err := p.choose(cs); err != nil {
		return files.Impact{}, err
	}
	return t.Save(ctx, by, p.plan, m, nil)
}

func (p *planner) choose(cs []Chosen) error {
	var order []TrackingID
	by := map[TrackingID][]Chosen{}
	for _, c := range cs {
		if _, ok := by[c.Tracking]; !ok {
			order = append(order, c.Tracking)
		}
		by[c.Tracking] = append(by[c.Tracking], c)
	}
	for _, id := range order {
		i := slices.IndexFunc(p.w.all, func(tr Tracking) bool { return tr.ID == id })
		if i < 0 {
			return ErrNoTracking
		}
		if err := p.chooseFor(p.w.all[i], by[id]); err != nil {
			return err
		}
	}
	return nil
}

// chooseFor plans cs, the choices of tr: Own or Delete of the whole
// thing, else a fold of each field's choice into its compare.
func (p *planner) chooseFor(tr Tracking, cs []Chosen) error {
	switch i := slices.IndexFunc(cs, func(c Chosen) bool { return c.Choice == Own || c.Choice == Delete }); {
	case i < 0:
	case cs[i].Choice == Own:
		p.add(Step{Keys: []Key{tr.Key}, applied: []row{{tracking: tr, drop: true}}})
		return nil
	case !tr.Removed:
		return ErrChoice
	default:
		p.deleted(tr)
		return nil
	}
	f, err := foldOf(tr, p.w.reviews[tr.ID], cs)
	if err != nil {
		return err
	}
	switch tr.Key.Kind {
	case FormatKind:
		err = p.format(tr, f)
	case TargetKind:
		err = p.target(tr, f)
	case NamingKind:
		err = p.naming(tr, f)
	}
	return err
}

// foldOf folds cs into tr's compare: Reset copies TRaSH Guides' values
// over Base and the live values, Keep and Skip move a field's Base to
// TRaSH Guides' value, and Use and Apply move its live value too. Keep
// and Use take a waiting conflict, and Apply and Skip a held change.
func foldOf(tr Tracking, waiting []Review, cs []Chosen) (fold, error) {
	folds := map[Field]Choice{}
	reset := false
	for _, c := range cs {
		switch c.Choice {
		case Reset:
			if tr.Removed {
				return nil, ErrChoice
			}
			reset = true
			continue
		case Keep, Use, Apply, Skip:
		case Own, Delete:
			return nil, ErrChoice
		default:
			return nil, ErrChoice
		}
		conflict := c.Choice == Keep || c.Choice == Use
		if !slices.ContainsFunc(waiting, func(r Review) bool { return r.Field == c.Field && r.Conflict == conflict }) {
			return nil, ErrChoice
		}
		folds[c.Field] = c.Choice
	}
	return func(b, l, t Fields) {
		if reset {
			clear(b)
			clear(l)
			maps.Copy(b, t)
			maps.Copy(l, t)
		}
		for field, c := range folds {
			set(b, field, t[field])
			if c == Use || c == Apply {
				set(l, field, t[field])
			}
		}
	}, nil
}

// deleted is the Step that deletes a thing TRaSH Guides removed. Deleting
// it stops tracking it.
func (p *planner) deleted(tr Tracking) {
	s := Step{Keys: []Key{tr.Key}}
	switch tr.Key.Kind {
	case FormatKind:
		s.Guide.DeleteFormats = []formats.ID{tr.Local.Format}
	case TargetKind:
		for _, pr := range p.w.profiles {
			if slices.ContainsFunc(pr.Entries, func(e targets.Entry) bool { return e.Target == tr.Local.Target }) {
				s.Guide.Leave = append(s.Guide.Leave, targets.Placement{Profile: pr.ID, Target: tr.Local.Target})
			}
		}
		s.Guide.DeleteTargets = []targets.TargetID{tr.Local.Target}
	case NamingKind:
		s.names = []namingSave{{contentType: tr.Local.Naming.ContentType, patch: patchOf(tr.Local.Naming, nil)}}
	}
	p.add(s)
}
