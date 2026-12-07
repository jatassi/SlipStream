package files

import (
	"context"
	"slices"

	"github.com/jatassi/slipstream/internal/release"
	"github.com/jatassi/slipstream/internal/roots"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/targets"
	"github.com/jatassi/slipstream/internal/works"
)

// WorkReadiness is a Work's outline and the readiness of each of its
// Items, withdrawn and unmonitored ones included.
type WorkReadiness struct {
	Tree  works.Tree
	Items map[works.ItemID]ItemReadiness
}

// ItemReadiness is what a Request reads of one Item.
type ItemReadiness struct {
	// Playable: a library file holding the Item that isn't gone, isn't in
	// the import holding folder, has no probe error and sits in a root
	// that isn't lost. Kept files count.
	Playable bool
	// Scanned: Playable, and no file holding it came from a Grab or was
	// derived by a Conversion, so Library scans alone brought them.
	Scanned  bool
	Timing   targets.Timing
	Released bool
	// Step is the furthest step of a Grab in flight for it, "" for none,
	// and Grabs every Grab in flight for it.
	Step       Step
	Grabs      []storage.UUID
	Converting bool
	Failed     bool
	// Cuts are the cuts of the playable files holding the Item.
	Cuts []release.CutKey
}

// Readiness is each requested-shaped fact of every Item of ws's Works, in
// r, from one worlds pass with full file rows, as ItemStates loads them.
func (f *Files) Readiness(ctx context.Context, r storage.Reader[file], ws works.Among[works.WorkID]) (map[works.WorkID]WorkReadiness, error) {
	trees, err := works.OutlinesIn(ctx, r, ws)
	if err != nil {
		return nil, err
	}
	bares := make([]works.Bare, len(trees))
	ids := make([]works.WorkID, len(trees))
	for i, t := range trees {
		bares[i], ids[i] = works.BareOf(t), t.ID
	}
	worlds, err := f.worlds(ctx, r, bares, works.Like(ws, ids), wholeFiles)
	if err != nil {
		return nil, err
	}
	out := make(map[works.WorkID]WorkReadiness, len(worlds))
	var cs []Cell
	for i, w := range worlds {
		cs = appendCells(cs[:0], w)
		out[w.tree.ID] = WorkReadiness{Tree: trees[i], Items: readinessOf(w, cs)}
	}
	return out, nil
}

// readinessOf is the readiness of each Item of w, whose cells are cs.
func readinessOf(w world, cs []Cell) map[works.ItemID]ItemReadiness {
	items := make(map[works.ItemID]ItemReadiness, len(w.tree.Items))
	for _, it := range w.tree.Items {
		timing := w.timing[it.ID]
		items[it.ID] = ItemReadiness{Timing: timing, Released: timing.ReleasedBy(w.today)}
	}
	for _, file := range w.files {
		if playable(file, w.lost) {
			markFilled(items, file)
		}
	}
	for _, c := range cs {
		ready := items[c.Item.ID]
		ready.Converting = ready.Converting || c.State == Converting
		ready.Failed = ready.Failed || c.State == Failed
		if g := w.grabs[CellKey{Item: c.Item.ID, Edition: c.Edition, Target: c.Target.ID}]; g.InFlight() {
			if slices.Index(furthest, g.Doing.Step) > slices.Index(furthest, ready.Step) {
				ready.Step = g.Doing.Step
			}
			if !slices.Contains(ready.Grabs, g.Grab) {
				ready.Grabs = append(ready.Grabs, g.Grab)
			}
		}
		items[c.Item.ID] = ready
	}
	return items
}

// markFilled marks each Item playable file holds as filled by it.
func markFilled(items map[works.ItemID]ItemReadiness, file File) {
	for _, it := range file.Items {
		ready := items[it]
		ready.Scanned = file.GrabID.IsZero() && file.Derived == nil && (ready.Scanned || !ready.Playable)
		ready.Playable = true
		if !slices.Contains(ready.Cuts, file.Cut) {
			ready.Cuts = append(ready.Cuts, file.Cut)
		}
		items[it] = ready
	}
}

// furthest orders the steps of a Grab in flight from the one furthest
// from the library, as an Import orders its files' steps.
var furthest = []Step{"", StepFetching, StepDownloading, StepReading, StepWaiting, StepSending, StepPlacing}

func playable(f File, lost map[roots.ID]bool) bool {
	return !f.Gone() && !isHeld(f.Path) && f.ProbeError == "" && !lost[f.RootID]
}
