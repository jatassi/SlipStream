// Package picks subtracts what is Playable or already asked for from a
// Request's picks. It is pure.
package picks

import (
	"slices"

	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/works"
)

type Ask struct{ Levels, Items []works.Key }

// Named is one active Request's picks; empty is the whole Work.
type Named struct {
	Request storage.UUID
	Levels  map[works.Key]bool
	Items   map[works.Key]bool
}

type Have struct {
	// Playable is Item keys.
	Playable  map[works.Key]bool
	Monitored map[works.Key]bool
	Active    []Named
}

type Result struct {
	// Picks is what the new Request stores.
	Picks Ask
	// Items are its Items now.
	Items []works.Key
	// Covered is the Items dropped because that Request names them.
	Covered map[storage.UUID][]works.Key
	// Playable is the Items dropped because they are Playable.
	Playable     []works.Key
	AllMonitored bool
}

type Refusal uint8

const (
	None Refusal = iota
	// NotInWork is a key the tree doesn't have.
	NotInWork
	// AlreadyRequested: nothing left, and some Item was covered.
	AlreadyRequested
	// AlreadyAvailable: nothing left, all dropped as Playable.
	AlreadyAvailable
)

// Subtract resolves ask to the live Items of tree (a level is every live
// Item under it at any depth; an Item is itself), drops each Item Playable
// or named by an active Request, keeps a level pick only when it dropped
// none of its live Items, and replaces it with its remaining Items
// otherwise. An empty ask is the whole Work.
func Subtract(tree works.KeyTree, ask Ask, have Have) (Result, Refusal) {
	t := indexOf(tree)
	if !t.has(ask) {
		return Result{}, NotInWork
	}
	res := t.split(t.resolve(ask), have)
	switch {
	case len(ask.Levels) > 0 || len(ask.Items) > 0:
		res.Picks = t.kept(ask, res.Items)
	case len(res.Playable) > 0 || len(res.Covered) > 0:
		res.Picks.Items = res.Items
	}
	res.AllMonitored = len(res.Items) > 0
	for _, k := range res.Items {
		res.AllMonitored = res.AllMonitored && have.Monitored[k]
	}
	switch {
	case len(res.Items) > 0 || len(res.Picks.Levels) > 0:
		return res, None
	case len(res.Covered) > 0:
		return res, AlreadyRequested
	case len(res.Playable) > 0:
		return res, AlreadyAvailable
	default:
		return Result{}, NotInWork
	}
}

// Covering is the picks of ask that keys, the Items one Request covered,
// name: each asked level whose live Items all are among keys, and the
// rest of keys.
func Covering(tree works.KeyTree, ask Ask, keys []works.Key) Ask {
	return indexOf(tree).kept(ask, keys)
}

type index struct {
	levels []works.KeyLevel
	level  map[works.Key]bool
	parent map[works.Key]works.Key
	// items are the live Item keys in tree order.
	items []works.Key
	live  map[works.Key]bool
	// under is each level's live Items at any depth, in tree order.
	under map[works.Key][]works.Key
}

func indexOf(tree works.KeyTree) index {
	t := index{
		levels: tree.Levels,
		level:  make(map[works.Key]bool, len(tree.Levels)),
		parent: make(map[works.Key]works.Key, len(tree.Levels)),
		live:   make(map[works.Key]bool, len(tree.Items)),
		under:  make(map[works.Key][]works.Key, len(tree.Levels)),
	}
	for _, l := range tree.Levels {
		t.level[l.Key] = true
		t.parent[l.Key] = l.Parent
	}
	for _, it := range tree.Items {
		if it.Withdrawn {
			continue
		}
		t.items = append(t.items, it.Key)
		t.live[it.Key] = true
		for l := it.Level; l != ""; l = t.parent[l] {
			t.under[l] = append(t.under[l], it.Key)
		}
	}
	return t
}

func (t index) has(ask Ask) bool {
	for _, k := range ask.Levels {
		if !t.level[k] {
			return false
		}
	}
	for _, k := range ask.Items {
		if !t.live[k] {
			return false
		}
	}
	return true
}

// resolve is the live Items ask names, in tree order. An empty ask is the
// whole Work.
func (t index) resolve(ask Ask) []works.Key {
	if len(ask.Levels) == 0 && len(ask.Items) == 0 {
		return t.items
	}
	asked := map[works.Key]bool{}
	for _, l := range ask.Levels {
		for _, k := range t.under[l] {
			asked[k] = true
		}
	}
	for _, k := range ask.Items {
		asked[k] = true
	}
	return slices.DeleteFunc(slices.Clone(t.items), func(k works.Key) bool { return !asked[k] })
}

// split sorts asked into the Items kept, the Playable ones and the ones
// the first active Request naming them covers.
func (t index) split(asked []works.Key, have Have) Result {
	namer := map[works.Key]storage.UUID{}
	for _, n := range have.Active {
		for _, k := range t.named(n) {
			if _, ok := namer[k]; !ok {
				namer[k] = n.Request
			}
		}
	}
	var res Result
	for _, k := range asked {
		r, covered := namer[k]
		switch {
		case have.Playable[k]:
			res.Playable = append(res.Playable, k)
		case covered:
			if res.Covered == nil {
				res.Covered = map[storage.UUID][]works.Key{}
			}
			res.Covered[r] = append(res.Covered[r], k)
		default:
			res.Items = append(res.Items, k)
		}
	}
	return res
}

func (t index) named(n Named) []works.Key {
	if len(n.Levels) == 0 && len(n.Items) == 0 {
		return t.items
	}
	var out []works.Key
	for l := range n.Levels {
		out = append(out, t.under[l]...)
	}
	for k := range n.Items {
		if t.live[k] {
			out = append(out, k)
		}
	}
	return out
}

// kept is what a new Request stores: each asked level that kept all of
// its live Items and sits under no other such level, and the remaining
// Items no stored level holds.
func (t index) kept(ask Ask, remaining []works.Key) Ask {
	left := make(map[works.Key]bool, len(remaining))
	for _, k := range remaining {
		left[k] = true
	}
	whole := map[works.Key]bool{}
	for _, l := range ask.Levels {
		whole[l] = !slices.ContainsFunc(t.under[l], func(k works.Key) bool { return !left[k] })
	}
	held := map[works.Key]bool{}
	var out Ask
	for _, l := range t.levels {
		if !whole[l.Key] || t.underWhole(l.Key, whole) {
			continue
		}
		out.Levels = append(out.Levels, l.Key)
		for _, k := range t.under[l.Key] {
			held[k] = true
		}
	}
	for _, k := range remaining {
		if !held[k] {
			out.Items = append(out.Items, k)
		}
	}
	return out
}

func (t index) underWhole(l works.Key, whole map[works.Key]bool) bool {
	for p := t.parent[l]; p != ""; p = t.parent[p] {
		if whole[p] {
			return true
		}
	}
	return false
}
