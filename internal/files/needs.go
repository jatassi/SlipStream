package files

import (
	"cmp"
	"iter"
	"slices"

	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/targets"
	"github.com/jatassi/slipstream/internal/works"
)

// Need is one entry of a Work's Needs you.
type Need struct {
	Kind NeedKind
	// Items is a run of the Work's Items, consecutive in tree order, whose
	// entries are the same; none for NeedNoRoot.
	Items   []works.ItemID
	Edition targets.Edition
	// Target is the first failed Target of a NeedFailed, in Profile order,
	// or a NeedConversionFailed's Target, and Waiting the Targets of its
	// Items and Edition still missing that are made from it.
	Target  targets.TargetID
	Waiting []targets.TargetID
	// Upgrades is every upgradable Target of a NeedUpgrade's Items and
	// Edition.
	Upgrades []targets.TargetID
	// Grab is the Grab that failed, the first of a run's, or the one that
	// waits; Code is what it waits on, ClientError the error of a
	// client_error wait and Hold the root of a no_space or root_not_ready
	// wait. FailedAt is the stage a NeedFailed's Grab failed
	// at: a run's Grabs all failed at one stage.
	Grab        storage.UUID
	Code        string
	ClientError *ClientError
	Hold        *ImportHold
	FailedAt    string
	// Group is the key of the search group whose latest search found a
	// NeedNotFound's Items nothing.
	Group string
	// Conversion is a NeedConversionFailed's Conversion, with its fault
	// in Code, the fault's Class and its sentence in Words.
	Conversion storage.UUID
	Class      string
	Words      string
}

// Flags reports whether n counts toward the Library's Needs you flag. A
// NeedNotFound shows on its Work's page only.
func (n Need) Flags() bool { return n.Kind != NeedNotFound }

// NeedKind is a Need's kind, in the order Needs you lists them.
type NeedKind uint8

const (
	NeedFailed NeedKind = iota + 1
	// NeedConversionFailed is a made-from cell whose Conversion failed.
	NeedConversionFailed
	NeedUpgrade
	// NeedNotFound is missing Items whose latest search found no Release,
	// or none acceptable.
	NeedNotFound
	NeedWaiting
	NeedNoRoot
)

// needs is a Work's Needs you from its cells, in tree order, and the Grab
// of each. Each counted Item and Edition gives one entry from its wanted
// cells: a failure, which its still missing made-from Targets wait on,
// else its upgrades and, when its latest search found nothing, its missing
// cells. Each of its cells whose Conversion failed gives one more.
// Each Grab that waits on an Admin for a counted Item gives one,
// and a rootless Work with a wanted cell one more. An Item that doesn't
// count gives none. Entries sort by kind, then Edition, then tree order,
// so the entries of consecutive Items sit side by side, and an entry the
// same as the one before it, for the Item before, joins its run.
func needs(items []works.Item, cells []Cell, grabs map[CellKey]GrabCell, rooted bool) []Need {
	var out []Need
	waits := map[storage.UUID]bool{}
	wanted := false
	for group := range groupsOf(cells) {
		head := group[0]
		if !head.Item.Counts() {
			continue
		}
		for _, c := range group {
			g := grabs[c.key()]
			if g.Waiting != "" && !waits[g.Grab] {
				waits[g.Grab] = true
				out = append(out, Need{Kind: NeedWaiting, Items: []works.ItemID{c.Item.ID}, Edition: c.Edition, Grab: g.Grab, Code: g.Waiting, ClientError: g.ClientError, Hold: g.Hold})
			}
			wanted = wanted || c.Wanted()
		}
		out = append(out, wantedNeeds(group, grabs)...)
		out = append(out, conversionNeeds(group)...)
	}
	if !rooted && wanted {
		out = append(out, Need{Kind: NeedNoRoot})
	}
	editions := ranksOf(cells)
	slices.SortStableFunc(out, func(a, b Need) int {
		return cmp.Or(cmp.Compare(a.Kind, b.Kind), cmp.Compare(editions[a.Edition], editions[b.Edition]))
	})
	return runs(items, out)
}

// wantedNeeds is the entries of group, the cells of one counted Item and
// Edition, from its wanted cells.
func wantedNeeds(group []Cell, grabs map[CellKey]GrabCell) []Need {
	var failed, upgrades []targets.TargetID
	var notFound *SearchFact
	for _, c := range group {
		if !c.Wanted() {
			continue
		}
		switch c.State {
		case Failed:
			failed = append(failed, c.Target.ID)
		case Missing:
			if c.Search.NotFound && notFound == nil {
				notFound = &c.Search
			}
		case Upgradable:
			upgrades = append(upgrades, c.Target.ID)
		case Unreleased, Downloading, Converting, Met:
		}
	}
	head := group[0]
	at := []works.ItemID{head.Item.ID}
	if len(failed) > 0 {
		g := grabs[CellKey{Item: head.Item.ID, Edition: head.Edition, Target: failed[0]}]
		return []Need{{Kind: NeedFailed, Items: at, Edition: head.Edition, Target: failed[0], Waiting: madeFrom(group, failed[0]), Grab: g.Grab, FailedAt: g.FailedAt}}
	}
	var out []Need
	if len(upgrades) > 0 {
		out = append(out, Need{Kind: NeedUpgrade, Items: at, Edition: head.Edition, Upgrades: upgrades})
	}
	if notFound != nil {
		out = append(out, Need{Kind: NeedNotFound, Items: at, Edition: head.Edition, Group: notFound.Group})
	}
	return out
}

// madeFrom is the missing Targets of group whose row is made from t.
func madeFrom(group []Cell, t targets.TargetID) []targets.TargetID {
	var out []targets.TargetID
	for _, c := range group {
		if c.State == Missing && c.From != nil && *c.From == t {
			out = append(out, c.Target.ID)
		}
	}
	return out
}

// conversionNeeds is an entry for each cell of group whose Conversion
// failed.
func conversionNeeds(group []Cell) []Need {
	var out []Need
	for _, c := range group {
		if c.State == Failed && c.Conversion != nil {
			out = append(out, Need{
				Kind: NeedConversionFailed, Items: []works.ItemID{c.Item.ID}, Edition: c.Edition, Target: c.Target.ID,
				Conversion: c.Conversion.ID, Code: c.Conversion.Code, Class: c.Conversion.Class, Words: c.Conversion.Words,
			})
		}
	}
	return out
}

// ranksOf ranks each Edition of cells by where it first appears.
func ranksOf(cells []Cell) map[targets.Edition]int {
	out := map[targets.Edition]int{}
	for _, c := range cells {
		if _, seen := out[c.Edition]; !seen {
			out[c.Edition] = len(out)
		}
	}
	return out
}

// groupsOf yields each run of cells of one Item and Edition.
func groupsOf(cells []Cell) iter.Seq[[]Cell] {
	return func(yield func([]Cell) bool) {
		for len(cells) > 0 {
			n := 1 + slices.IndexFunc(cells[1:], func(c Cell) bool { return c.Item.ID != cells[0].Item.ID || c.Edition != cells[0].Edition })
			if n == 0 {
				n = len(cells)
			}
			if !yield(cells[:n]) {
				return
			}
			cells = cells[n:]
		}
	}
}

// runs joins each one-Item entry of ns to the entry before it when that
// one is the same and its run ends at the Item before.
func runs(items []works.Item, ns []Need) []Need {
	index := make(map[works.ItemID]int, len(items))
	for i, it := range items {
		index[it.ID] = i
	}
	var out []Need
	for _, n := range ns {
		if len(out) > 0 && len(n.Items) == 1 {
			last := &out[len(out)-1]
			if index[last.Items[len(last.Items)-1]]+1 == index[n.Items[0]] && same(*last, n) {
				last.Items = append(last.Items, n.Items[0])
				continue
			}
		}
		out = append(out, n)
	}
	return out
}

func same(a, b Need) bool {
	failuresOfAnyGrabJoin := a.Kind == NeedFailed
	return a.Kind == b.Kind && a.Edition == b.Edition && a.Target == b.Target && (failuresOfAnyGrabJoin || a.Grab == b.Grab) &&
		a.Code == b.Code && a.Conversion == b.Conversion && a.FailedAt == b.FailedAt && a.Group == b.Group && slices.Equal(a.Waiting, b.Waiting) && slices.Equal(a.Upgrades, b.Upgrades)
}

func (c Cell) key() CellKey { return CellKey{Item: c.Item.ID, Edition: c.Edition, Target: c.Target.ID} }
