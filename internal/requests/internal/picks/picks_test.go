package picks_test

import (
	"maps"
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"

	"github.com/jatassi/slipstream/internal/requests/internal/picks"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/works"
)

func set(keys ...works.Key) map[works.Key]bool {
	out := map[works.Key]bool{}
	for _, k := range keys {
		out[k] = true
	}
	return out
}

func TestSubtract(t *testing.T) {
	sam, noor := storage.NewUUID(), storage.NewUUID()
	usage2 := works.KeyTree{Levels: []works.KeyLevel{{Key: "s2", Label: "Season 2"}, {Key: "s3", Label: "Season 3"}}, Items: []works.KeyItem{
		{Key: "e201", Level: "s2"}, {Key: "e202", Level: "s2"},
		{Key: "e301", Level: "s3"}, {Key: "e302", Level: "s3"},
	}}
	three := works.KeyTree{Levels: []works.KeyLevel{{Key: "s1"}, {Key: "s2"}, {Key: "s3"}, {Key: "s4"}}, Items: []works.KeyItem{
		{Key: "e101", Level: "s1"}, {Key: "e102", Level: "s1"},
		{Key: "e201", Level: "s2"}, {Key: "e202", Level: "s2"},
		{Key: "e301", Level: "s3"}, {Key: "e302", Level: "s3"}, {Key: "e303", Level: "s3", Withdrawn: true},
	}}
	nested := works.KeyTree{Levels: []works.KeyLevel{{Key: "v1"}, {Key: "a1", Parent: "v1"}, {Key: "a2", Parent: "v1"}}, Items: []works.KeyItem{
		{Key: "c1", Level: "a1"}, {Key: "c2", Level: "a2"}, {Key: "c3", Level: "v1"},
	}}
	single := works.KeyTree{Items: []works.KeyItem{{Key: "m"}}}
	samS1S2 := []picks.Named{{Request: sam, Levels: set("s1", "s2")}}

	cases := []struct {
		name    string
		tree    works.KeyTree
		ask     picks.Ask
		have    picks.Have
		want    picks.Result
		refused picks.Refusal
	}{
		{name: "design usage 2: a level that lost an Item becomes its remaining Items", tree: usage2,
			ask:  picks.Ask{Levels: []works.Key{"s2", "s3"}},
			have: picks.Have{Playable: set("e301"), Monitored: set("e302"), Active: []picks.Named{{Request: sam, Levels: set("s2")}}},
			want: picks.Result{Picks: picks.Ask{Items: []works.Key{"e302"}}, Items: []works.Key{"e302"},
				Covered: map[storage.UUID][]works.Key{sam: {"e201", "e202"}}, Playable: []works.Key{"e301"}, AllMonitored: true}},
		{name: "season 3 beside someone's seasons 1 and 2", tree: three,
			ask:  picks.Ask{Levels: []works.Key{"s3"}},
			have: picks.Have{Active: samS1S2},
			want: picks.Result{Picks: picks.Ask{Levels: []works.Key{"s3"}}, Items: []works.Key{"e301", "e302"}}},
		{name: "seasons 1 to 3 beside someone's seasons 1 and 2", tree: three,
			ask:  picks.Ask{Levels: []works.Key{"s1", "s2", "s3"}},
			have: picks.Have{Active: samS1S2},
			want: picks.Result{Picks: picks.Ask{Levels: []works.Key{"s3"}}, Items: []works.Key{"e301", "e302"},
				Covered: map[storage.UUID][]works.Key{sam: {"e101", "e102", "e201", "e202"}}}},
		{name: "an episode another Request names, beside a free one", tree: three,
			ask:  picks.Ask{Items: []works.Key{"e102", "e301"}},
			have: picks.Have{Active: []picks.Named{{Request: sam, Levels: set("s2")}, {Request: noor, Items: set("e102")}}},
			want: picks.Result{Picks: picks.Ask{Items: []works.Key{"e301"}}, Items: []works.Key{"e301"},
				Covered: map[storage.UUID][]works.Key{noor: {"e102"}}}},
		{name: "a season with no episodes yet stays a level", tree: three,
			ask:  picks.Ask{Levels: []works.Key{"s4"}},
			want: picks.Result{Picks: picks.Ask{Levels: []works.Key{"s4"}}}},
		{name: "an episode under a kept level is held by the level", tree: nested,
			ask:  picks.Ask{Levels: []works.Key{"v1", "a1"}, Items: []works.Key{"c2"}},
			want: picks.Result{Picks: picks.Ask{Levels: []works.Key{"v1"}}, Items: []works.Key{"c1", "c2", "c3"}}},
		{name: "a level counts its Items at any depth", tree: nested,
			ask:  picks.Ask{Levels: []works.Key{"v1"}},
			have: picks.Have{Playable: set("c1")},
			want: picks.Result{Picks: picks.Ask{Items: []works.Key{"c2", "c3"}}, Items: []works.Key{"c2", "c3"}, Playable: []works.Key{"c1"}}},
		{name: "the whole Work", tree: single,
			have: picks.Have{Monitored: set("m")},
			want: picks.Result{Items: []works.Key{"m"}, AllMonitored: true}},
		{name: "everything covered", tree: three,
			ask:     picks.Ask{Levels: []works.Key{"s2"}},
			have:    picks.Have{Playable: set("e201"), Active: samS1S2},
			want:    picks.Result{Covered: map[storage.UUID][]works.Key{sam: {"e202"}}, Playable: []works.Key{"e201"}},
			refused: picks.AlreadyRequested},
		{name: "everything Playable", tree: single,
			have:    picks.Have{Playable: set("m"), Active: []picks.Named{{Request: sam}}},
			want:    picks.Result{Playable: []works.Key{"m"}},
			refused: picks.AlreadyAvailable},
		{name: "a level the Work doesn't have", tree: three, ask: picks.Ask{Levels: []works.Key{"s9"}}, refused: picks.NotInWork},
		{name: "a withdrawn episode", tree: three, ask: picks.Ask{Items: []works.Key{"e303"}}, refused: picks.NotInWork},
		{name: "an episode named as a level", tree: three, ask: picks.Ask{Levels: []works.Key{"e101"}}, refused: picks.NotInWork},
	}
	for _, c := range cases {
		got, refused := picks.Subtract(c.tree, c.ask, c.have)
		if refused != c.refused || !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s:\n got %+v %d\nwant %+v %d", c.name, got, refused, c.want, c.refused)
		}
		check(t, c.tree, c.ask, c.have)
	}
}

// FuzzSubtract holds Subtract's properties over generated trees, asks and
// active Requests.
func FuzzSubtract(f *testing.F) {
	for seed := range uint64(300) {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, seed uint64) {
		g := rand.New(rand.NewPCG(seed, 3)) //nolint:gosec // seeded on purpose so each seed replays
		tree := treeOf(g)
		check(t, tree, askOf(g, tree), haveOf(g, tree))
	})
}

// check holds Subtract's properties for one input.
func check(t *testing.T, tree works.KeyTree, ask picks.Ask, have picks.Have) {
	t.Helper()
	res, refused := picks.Subtract(tree, ask, have)
	if !knows(tree, ask) {
		if refused != picks.NotInWork {
			t.Fatalf("ask %+v names a key the tree lacks, refused %d", ask, refused)
		}
		return
	}
	asked := resolve(tree, ask)
	checkSplit(t, tree, have, asked, res)
	left := len(res.Items) > 0 || len(res.Picks.Levels) > 0
	switch {
	case left && refused != picks.None,
		!left && len(res.Covered) > 0 && refused != picks.AlreadyRequested,
		!left && len(res.Covered) == 0 && len(res.Playable) > 0 && refused != picks.AlreadyAvailable,
		!left && len(asked) == 0 && refused != picks.NotInWork:
		t.Fatalf("refused %d with %+v", refused, res)
	}
	if refused == picks.None {
		checkStored(t, tree, have, res)
	}
}

// checkSplit holds that the kept Items, the covered ones and the Playable
// ones split the ask.
func checkSplit(t *testing.T, tree works.KeyTree, have picks.Have, asked map[works.Key]bool, res picks.Result) {
	t.Helper()
	split := map[works.Key]int{}
	for _, k := range res.Items {
		split[k]++
	}
	for _, k := range res.Playable {
		split[k]++
		if !have.Playable[k] {
			t.Fatalf("%s dropped as Playable, which it isn't", k)
		}
	}
	for r, keys := range res.Covered {
		named := namedBy(tree, have, r)
		for _, k := range keys {
			split[k]++
			if !named[k] {
				t.Fatalf("%s covered by %v, which doesn't name it", k, r)
			}
		}
	}
	if len(split) != len(asked) {
		t.Fatalf("kept, covered and Playable hold %d Items, the ask %d", len(split), len(asked))
	}
	for k, n := range split {
		if n != 1 || !asked[k] {
			t.Fatalf("%s is in %d of kept, covered and Playable, asked %v", k, n, asked[k])
		}
	}
	checkKept(t, tree, have, res.Items)
}

// checkKept holds that nothing kept is Playable or named by an active
// Request.
func checkKept(t *testing.T, tree works.KeyTree, have picks.Have, kept []works.Key) {
	t.Helper()
	named := map[works.Key]bool{}
	for _, n := range have.Active {
		maps.Copy(named, namedBy(tree, have, n.Request))
	}
	for _, k := range kept {
		if have.Playable[k] || named[k] {
			t.Fatalf("kept %s, which is Playable or an active Request names", k)
		}
	}
}

// checkStored holds that the stored picks resolve to exactly the kept
// Items, that a level stays a level only when it kept every live Item, and
// AllMonitored.
func checkStored(t *testing.T, tree works.KeyTree, have picks.Have, res picks.Result) {
	t.Helper()
	if stored := resolve(tree, res.Picks); !maps.Equal(stored, set(res.Items...)) {
		t.Fatalf("stored picks %+v resolve to %v, kept %v", res.Picks, slices.Sorted(maps.Keys(stored)), res.Items)
	}
	for _, l := range res.Picks.Levels {
		for k := range resolve(tree, picks.Ask{Levels: []works.Key{l}}) {
			if !slices.Contains(res.Items, k) {
				t.Fatalf("level %s stays a level though it lost %s", l, k)
			}
		}
	}
	all := len(res.Items) > 0
	for _, k := range res.Items {
		all = all && have.Monitored[k]
	}
	if res.AllMonitored != all {
		t.Fatalf("AllMonitored %v over %v monitored %v", res.AllMonitored, res.Items, have.Monitored)
	}
}

func live(tree works.KeyTree, k works.Key) bool {
	return slices.ContainsFunc(tree.Items, func(it works.KeyItem) bool { return it.Key == k && !it.Withdrawn })
}

// knows is whether the tree has every key ask names.
func knows(tree works.KeyTree, ask picks.Ask) bool {
	for _, l := range ask.Levels {
		if !slices.ContainsFunc(tree.Levels, func(tl works.KeyLevel) bool { return tl.Key == l }) {
			return false
		}
	}
	for _, k := range ask.Items {
		if !live(tree, k) {
			return false
		}
	}
	return true
}

// resolve is the live Items ask names.
func resolve(tree works.KeyTree, ask picks.Ask) map[works.Key]bool {
	parent := map[works.Key]works.Key{}
	for _, l := range tree.Levels {
		parent[l.Key] = l.Parent
	}
	under := func(it works.KeyItem) bool {
		for l := it.Level; l != ""; l = parent[l] {
			if slices.Contains(ask.Levels, l) {
				return true
			}
		}
		return false
	}
	whole := len(ask.Levels) == 0 && len(ask.Items) == 0
	out := map[works.Key]bool{}
	for _, it := range tree.Items {
		if !it.Withdrawn && (whole || slices.Contains(ask.Items, it.Key) || under(it)) {
			out[it.Key] = true
		}
	}
	return out
}

func namedBy(tree works.KeyTree, have picks.Have, r storage.UUID) map[works.Key]bool {
	out := map[works.Key]bool{}
	for _, n := range have.Active {
		if n.Request != r {
			continue
		}
		var ask picks.Ask
		for l := range n.Levels {
			ask.Levels = append(ask.Levels, l)
		}
		for k := range n.Items {
			if live(tree, k) {
				ask.Items = append(ask.Items, k)
			}
		}
		if len(ask.Levels) == 0 && len(ask.Items) == 0 && len(n.Items) > 0 {
			continue
		}
		maps.Copy(out, resolve(tree, ask))
	}
	return out
}

func treeOf(g *rand.Rand) works.KeyTree {
	var tree works.KeyTree
	levels := []works.Key{""}
	for i := range g.IntN(4) {
		top := works.Key(rune('A' + i))
		tree.Levels = append(tree.Levels, works.KeyLevel{Key: top})
		levels = append(levels, top)
		if g.IntN(3) == 0 {
			sub := top + "x"
			tree.Levels = append(tree.Levels, works.KeyLevel{Key: sub, Parent: top})
			levels = append(levels, sub)
		}
	}
	for i := range 1 + g.IntN(10) {
		tree.Items = append(tree.Items, works.KeyItem{Key: works.Key(rune('a' + i)), Level: levels[g.IntN(len(levels))], Withdrawn: g.IntN(8) == 0})
	}
	return tree
}

func keysOf(tree works.KeyTree) (levels, items []works.Key) {
	for _, l := range tree.Levels {
		levels = append(levels, l.Key)
	}
	for _, it := range tree.Items {
		items = append(items, it.Key)
	}
	return levels, items
}

func some(g *rand.Rand, keys []works.Key, odds int) []works.Key {
	var out []works.Key
	for _, k := range keys {
		if g.IntN(odds) == 0 {
			out = append(out, k)
		}
	}
	return out
}

func askOf(g *rand.Rand, tree works.KeyTree) picks.Ask {
	levels, items := keysOf(tree)
	ask := picks.Ask{Levels: some(g, levels, 2), Items: some(g, items, 3)}
	if g.IntN(20) == 0 {
		ask.Items = append(ask.Items, "zz")
	}
	return ask
}

func haveOf(g *rand.Rand, tree works.KeyTree) picks.Have {
	levels, items := keysOf(tree)
	have := picks.Have{Playable: set(some(g, items, 4)...), Monitored: set(some(g, items, 2)...)}
	for range g.IntN(3) {
		n := picks.Named{Request: storage.NewUUID(), Levels: set(some(g, levels, 3)...), Items: set(some(g, items, 4)...)}
		if g.IntN(10) > 0 && len(n.Levels) == 0 && len(n.Items) == 0 {
			continue
		}
		have.Active = append(have.Active, n)
	}
	return have
}
