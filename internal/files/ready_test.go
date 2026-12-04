package files_test

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"math/rand/v2"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/jatassi/slipstream/internal/contenttype/contenttypetest"
	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/media"
	"github.com/jatassi/slipstream/internal/release"
	"github.com/jatassi/slipstream/internal/roots"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/storing"
	"github.com/jatassi/slipstream/internal/works"
)

// laidWork is one Work of a generated library: its added time and sort
// label, and which of its two Items are withdrawn, as a bit each.
type laidWork struct {
	added     int64
	title     string
	withdrawn int
}

// laidFile is one generated file row: the Work it belongs to, the Items it
// holds as a bit each, and what keeps it from being ready.
type laidFile struct {
	work, items                  int
	gone, held, probeError, kept bool
	cut                          release.CutKey
}

type laid struct {
	works []laidWork
	files []laidFile
	lost  bool
}

// ready is whether p's bytes are playable, as the spec's ready predicate
// reads a file.
func (s laid) ready(p laidFile) bool { return !p.gone && !p.held && !p.probeError && !s.lost }

// TestTheReadyPredicateIsPlayable generates libraries of file rows and
// checks that ReadyPage's walks, ReadyCount and the ready loop's Item sets
// name exactly the Works and live Items Readiness calls Playable, that a
// keyset walk at any page size names each Work once in its sort's order,
// and that each Playable Item's cuts are its ready files' cuts.
func TestTheReadyPredicateIsPlayable(t *testing.T) {
	cases := []laid{
		{works: []laidWork{{added: 1, title: "A"}}, files: []laidFile{{items: 1, cut: release.Standard}}},
		{works: []laidWork{{added: 1, title: "A"}}, files: []laidFile{{items: 1, gone: true, cut: release.Standard}}},
		{works: []laidWork{{added: 1, title: "A"}}, files: []laidFile{{items: 1, held: true, cut: release.Standard}}},
		{works: []laidWork{{added: 1, title: "A"}}, files: []laidFile{{items: 1, probeError: true, cut: release.Standard}}},
		{works: []laidWork{{added: 1, title: "A"}}, files: []laidFile{{items: 1, cut: release.Standard}}, lost: true},
		{works: []laidWork{{added: 1, title: "A"}}, files: []laidFile{{items: 1, kept: true, cut: release.Standard}}},
		{works: []laidWork{{added: 1, title: "A", withdrawn: 1}}, files: []laidFile{{items: 1, cut: release.Standard}}},
		{works: []laidWork{{added: 1, title: "A", withdrawn: 1}}, files: []laidFile{{items: 3, cut: "extended"}}},
	}
	rng := rand.New(rand.NewPCG(7, 41)) //nolint:gosec // seeded on purpose so failures replay
	for range 30 {
		cases = append(cases, generated(rng))
	}
	for i, c := range cases {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			l := open(t)
			trees := lay(t, l, c)
			svc := l.files(files.NoGrabs{})
			err := l.lib.Read(t.Context(), func(ctx context.Context, r storage.Reader[storage.Library]) error {
				ready, err := svc.Readiness(ctx, r, works.Every[works.WorkID](nil))
				if err != nil {
					return err
				}
				want := playableOf(ready)
				checkCuts(t, c, trees, ready)
				if err := checkSets(ctx, t, svc, r, want); err != nil {
					return err
				}
				return checkWalks(ctx, t, svc, r, trees, want)
			})
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}

// checkSets checks that the ready loop's Items and ReadyCount agree with
// want.
func checkSets(ctx context.Context, t *testing.T, svc *files.Files, r storage.Reader[storage.Library], want map[works.WorkID][]works.ItemID) error {
	t.Helper()
	lost, err := roots.LostIn(ctx, r)
	if err != nil {
		return err
	}
	items, err := files.PlayableItemsIn(ctx, r, nil, lost)
	if err != nil {
		return err
	}
	if !maps.EqualFunc(items, want, slices.Equal) {
		t.Errorf("playable Items %v, want Readiness's %v", items, want)
	}
	counts, err := svc.ReadyCount(ctx, r, []works.TypeID{contenttypetest.ID})
	if err != nil {
		return err
	}
	if counts[contenttypetest.ID] != len(want) {
		t.Errorf("ReadyCount %v, want %d", counts, len(want))
	}
	return nil
}

// checkWalks walks ReadyPage in each sort at each page size, over every
// Work and over every other one, against want's Works in order.
func checkWalks(ctx context.Context, t *testing.T, svc *files.Files, r storage.Reader[storage.Library], trees []works.Tree, want map[works.WorkID][]works.ItemID) error {
	t.Helper()
	some := make([]works.WorkID, 0, len(trees))
	for i := 0; i < len(trees); i += 2 {
		some = append(some, trees[i].ID)
	}
	for _, only := range [][]works.WorkID{nil, some} {
		for _, sort := range []files.PageSort{files.PageAdded, files.PageTitle} {
			order := inOrder(trees, want, only, sort)
			for _, limit := range []int{1, 2, 50} {
				got, err := walk(ctx, svc, r, files.PageAsk{Types: []works.TypeID{contenttypetest.ID}, Only: only, Sort: sort, Limit: limit}, len(trees))
				if err != nil {
					return err
				}
				if !slices.Equal(got, order) {
					t.Errorf("a walk by %d in sort %d among %v named %v, want %v", limit, sort, only, got, order)
				}
			}
		}
	}
	return nil
}

func generated(rng *rand.Rand) laid {
	var s laid
	for range 1 + rng.IntN(6) {
		s.works = append(s.works, laidWork{added: 1 + rng.Int64N(3), title: []string{"A", "B", "C"}[rng.IntN(3)], withdrawn: rng.IntN(4) / 3 * (1 + rng.IntN(3))})
	}
	for range rng.IntN(2 * len(s.works)) {
		s.files = append(s.files, laidFile{
			work: rng.IntN(len(s.works)), items: 1 + rng.IntN(3),
			gone: rng.IntN(5) == 0, held: rng.IntN(5) == 0, probeError: rng.IntN(5) == 0, kept: rng.IntN(3) == 0,
			cut: []release.CutKey{release.Standard, "extended"}[rng.IntN(2)],
		})
	}
	s.lost = rng.IntN(6) == 0
	return s
}

// lay writes s into l and answers its Works' trees as stored.
func lay(t *testing.T, l *library, s laid) []works.Tree {
	t.Helper()
	trees := make([]works.Tree, len(s.works))
	for i, w := range s.works {
		tree := l.work(t, works.Key(fmt.Sprintf("w%d", i)), true, nil)
		l.exec(t, `UPDATE works_work SET added_at = ?, sort_label = ? WHERE id = ?`, w.added, w.title, tree.ID)
		tree.AddedAt, tree.SortLabel = storage.FromTime(time.UnixMicro(w.added)), w.title
		for bit, it := range tree.Items {
			if w.withdrawn&(1<<bit) != 0 {
				l.exec(t, `UPDATE works_item SET withdrawn_at = 1 WHERE id = ?`, it.ID)
			}
		}
		trees[i] = tree
	}
	err := l.lib.Write(t.Context(), func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		for i, p := range s.files {
			f := fileOf(p, i, trees[p.work], l.root.ID)
			added, err := files.Add(ctx, tx, f, nil)
			if err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, `UPDATE files_file SET gone_at = CASE WHEN ? THEN 1 END, probe_error = CASE WHEN ? THEN 'Invalid data' END WHERE id = ?`,
				p.gone, p.probeError, added.ID); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if s.lost {
		l.writeOff(t)
	}
	return trees
}

// fileOf is p, the ith file, as a row of tree in root.
func fileOf(p laidFile, i int, tree works.Tree, root roots.ID) files.File {
	f := files.File{
		WorkID: tree.ID, Cut: p.cut, RootID: root, Path: fmt.Sprintf("Shelf w%d/f%d.mkv", p.work, i),
		Size: 1024, Quality: release.WEBDL1080p, Media: media.Record{Video: media.Video{Width: 1920, Height: 1080}},
	}
	if p.held {
		f.Path = fmt.Sprintf("%s/f%d.mkv", storing.HoldingDir, i)
	}
	if p.kept {
		f.Extra = 1
	}
	for bit, it := range tree.Items {
		if p.items&(1<<bit) != 0 {
			f.Items = append(f.Items, it.ID)
		}
	}
	return f
}

// playableOf is each Work's live Items that ready calls Playable, in id
// order, leaving out Works with none.
func playableOf(ready map[works.WorkID]files.WorkReadiness) map[works.WorkID][]works.ItemID {
	out := map[works.WorkID][]works.ItemID{}
	for id, w := range ready {
		for _, it := range w.Tree.Items {
			if it.Live() && w.Items[it.ID].Playable {
				out[id] = append(out[id], it.ID)
			}
		}
		slices.SortFunc(out[id], func(a, b works.ItemID) int { return a.Compare(b.UUID) })
	}
	maps.DeleteFunc(out, func(_ works.WorkID, items []works.ItemID) bool { return len(items) == 0 })
	return out
}

// checkCuts checks that each Playable Item's cuts are the cuts of s's
// ready files that hold it.
func checkCuts(t *testing.T, s laid, trees []works.Tree, ready map[works.WorkID]files.WorkReadiness) {
	t.Helper()
	for i, tree := range trees {
		for bit, it := range tree.Items {
			var want []release.CutKey
			for _, p := range s.files {
				if p.work == i && p.items&(1<<bit) != 0 && s.ready(p) && !slices.Contains(want, p.cut) {
					want = append(want, p.cut)
				}
			}
			got := slices.Clone(ready[tree.ID].Items[it.ID].Cuts)
			slices.Sort(got)
			slices.Sort(want)
			if !slices.Equal(got, want) {
				t.Errorf("Work %d Item %d's cuts are %v, want %v", i, bit, got, want)
			}
		}
	}
}

// inOrder is the Works of want among only (every Work when nil) in sort's
// order, read from the trees.
func inOrder(trees []works.Tree, want map[works.WorkID][]works.ItemID, only []works.WorkID, sort files.PageSort) []works.WorkID {
	var kept []works.Tree
	for _, tree := range trees {
		if _, ok := want[tree.ID]; ok && (only == nil || slices.Contains(only, tree.ID)) {
			kept = append(kept, tree)
		}
	}
	slices.SortFunc(kept, func(a, b works.Tree) int {
		if sort == files.PageAdded {
			return cmp.Or(b.AddedAt.Compare(a.AddedAt), b.ID.Compare(a.ID.UUID))
		}
		return cmp.Or(cmp.Compare(a.SortLabel, b.SortLabel), a.ID.Compare(b.ID.UUID))
	})
	out := make([]works.WorkID, len(kept))
	for i, tree := range kept {
		out[i] = tree.ID
	}
	return out
}

// walk pages through ask from its first page, each page after the last
// row of the one before, until a page comes back short or the walk names
// more Works than there are.
func walk(ctx context.Context, svc *files.Files, r storage.Reader[storage.Library], ask files.PageAsk, count int) ([]works.WorkID, error) {
	var out []works.WorkID
	for len(out) <= count {
		page, err := svc.ReadyPage(ctx, r, ask)
		if err != nil {
			return nil, err
		}
		for _, sh := range page {
			out = append(out, sh.Work)
		}
		if len(page) < ask.Limit {
			return out, nil
		}
		ask.After = &page[len(page)-1].At
	}
	return out, nil
}
