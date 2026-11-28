package requests

import (
	"slices"

	"github.com/jatassi/slipstream/internal/library"
	"github.com/jatassi/slipstream/internal/requests/internal/picks"
	"github.com/jatassi/slipstream/internal/works"
)

// Pick is one stored pick with the catalog's words at create, so a
// Request for a Work not in the library still reads "Seasons 1 and 2" and
// "3 episodes of season 4", and History keeps them after the rows go.
type Pick struct {
	Key   works.Key `json:"key"`
	Label string    `json:"label"`
	// In is an Item pick's level, nil for a level pick or a type with no
	// levels.
	In *Parent `json:"in,omitempty"`
}

type Parent struct {
	Key   works.Key `json:"key"`
	Label string    `json:"label"`
}

// Picks are a Request's stored picks. No Levels and no Items means the
// whole Work, only for a type whose Works have one Item.
type Picks struct {
	Levels []Pick
	Items  []Pick
}

func (p Picks) Whole() bool { return len(p.Levels) == 0 && len(p.Items) == 0 }

// NotAPickError is a trim naming a key the Request doesn't pick.
type NotAPickError struct{ Key works.Key }

func (e *NotAPickError) Error() string { return string(e.Key) + " isn't one of the Request's picks" }

// Trim keeps the picks keep names, which must be a subset; removed is the
// rest. nil keep keeps every pick.
func (p Picks) Trim(keep *library.Picks) (kept, removed Picks, err error) {
	if keep == nil {
		return p, Picks{}, nil
	}
	levels, err := keptOf(p.Levels, keep.Levels)
	if err != nil {
		return Picks{}, Picks{}, err
	}
	items, err := keptOf(p.Items, keep.Items)
	if err != nil {
		return Picks{}, Picks{}, err
	}
	kept.Levels, removed.Levels = split(p.Levels, levels)
	kept.Items, removed.Items = split(p.Items, items)
	return kept, removed, nil
}

func keptOf(from []Pick, keep []works.Key) (map[works.Key]bool, error) {
	out := make(map[works.Key]bool, len(keep))
	for _, k := range keep {
		if !slices.ContainsFunc(from, func(p Pick) bool { return p.Key == k }) {
			return nil, &NotAPickError{Key: k}
		}
		out[k] = true
	}
	return out, nil
}

func split(from []Pick, keep map[works.Key]bool) (kept, removed []Pick) {
	for _, p := range from {
		if keep[p.Key] {
			kept = append(kept, p)
		} else {
			removed = append(removed, p)
		}
	}
	return kept, removed
}

// Within is p as library.Approval's key form.
func (p Picks) Within() library.Picks {
	var out library.Picks
	for _, l := range p.Levels {
		out.Levels = append(out.Levels, l.Key)
	}
	for _, it := range p.Items {
		out.Items = append(out.Items, it.Key)
	}
	return out
}

// picksOf words a subtraction's kept keys from the tree they were cut
// from: each key's label, and each Item key's direct level.
func picksOf(kept picks.Ask, tree works.KeyTree) Picks {
	levels := make(map[works.Key]works.KeyLevel, len(tree.Levels))
	for _, l := range tree.Levels {
		levels[l.Key] = l
	}
	items := make(map[works.Key]works.KeyItem, len(tree.Items))
	for _, it := range tree.Items {
		items[it.Key] = it
	}
	var out Picks
	for _, k := range kept.Levels {
		out.Levels = append(out.Levels, Pick{Key: k, Label: levels[k].Label})
	}
	for _, k := range kept.Items {
		it := items[k]
		p := Pick{Key: k, Label: it.Label}
		if it.Level != "" {
			p.In = &Parent{Key: it.Level, Label: levels[it.Level].Label}
		}
		out.Items = append(out.Items, p)
	}
	return out
}
