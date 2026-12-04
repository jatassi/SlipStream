package library_test

import (
	"context"
	"fmt"
	"strconv"
	"testing"
	"time"

	"github.com/jatassi/slipstream/internal/contenttype/contenttypetest"
	"github.com/jatassi/slipstream/internal/downloadclients"
	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/grabs"
	"github.com/jatassi/slipstream/internal/history/entry/entrytest"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/imports"
	"github.com/jatassi/slipstream/internal/indexers"
	"github.com/jatassi/slipstream/internal/library"
	"github.com/jatassi/slipstream/internal/metadata/artwork"
	"github.com/jatassi/slipstream/internal/nodes"
	"github.com/jatassi/slipstream/internal/release"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/roots"
	"github.com/jatassi/slipstream/internal/roots/rootstest"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/storage/storagetest"
	"github.com/jatassi/slipstream/internal/targets"
	"github.com/jatassi/slipstream/internal/works"
)

type discard[T any] struct{}

func (discard[T]) Publish(context.Context, T) {}

// budget is the spec's: GET /library answers 20,000 Works within 500 ms.
const budget = 500 * time.Millisecond

// BenchmarkLibraryRows20k builds the whole Library's rows over 20,000
// one-Item Works wanting two Targets, half of them with a file filling
// each, every one with a poster, two ratings and two listed fields.
func BenchmarkLibraryRows20k(b *testing.B) {
	const count = 20_000
	l := seeded(b, count).library
	var slowest time.Duration
	for b.Loop() {
		start := time.Now()
		rows, err := l.Rows(b.Context(), identity.Admin{}, works.Scope{})
		slowest = max(slowest, time.Since(start))
		if err != nil {
			b.Fatal(err)
		}
		if len(rows) != count || rows[0].Work.Poster.IsZero() || rows[0].Work.Rating == nil || len(rows[0].Work.Values) != 2 ||
			rows[0].Rollup.Status != files.Met || rows[1].Rollup.Status != files.Missing || rows[0].Rollup.Files != 2 {
			b.Fatalf("Rows answered %d rows, the first %+v, want %d with the first met and the second missing", len(rows), rows[0], count)
		}
	}
	b.ReportMetric(float64(b.Elapsed().Milliseconds())/float64(b.N), "ms/rows")
	b.ReportMetric(float64(budget.Milliseconds()), "budget-ms")
	b.Logf("slowest of %d builds: %s, against a %s budget", b.N, slowest.Round(time.Millisecond), budget)
}

// stocked is a seeded Library and the owners it reads through.
type stocked struct {
	library *library.Library
	lib     *storage.DB[storage.Library]
	works   *works.Works
	files   *files.Files
}

// seeded is a Library of count Works added through the fixture, each
// even one with a file at each Target.
func seeded(b *testing.B, count int) stocked {
	ctx := b.Context()
	lib := storagetest.Library(b, nodes.Schema(), works.Schema(), targets.Schema(), roots.Schema(), indexers.Schema(), downloadclients.Schema(), grabs.Schema(), files.Schema())
	fx := contenttypetest.New()
	w, err := works.Open(ctx, works.Config{
		Library: lib, Catalogs: map[works.TypeID]works.Catalog{contenttypetest.ID: fx}, Source: fx.Source(), Artwork: fx,
		Changed: discard[works.Changed]{}, TypesChanged: discard[works.ContentTypesChanged]{},
	})
	if err != nil {
		b.Fatal(err)
	}
	goals, err := targets.Open(ctx, targets.Config{Library: lib, Works: w, Types: map[works.TypeID]targets.Facet{contenttypetest.ID: fx}, Changed: discard[targets.Changed]{}})
	if err != nil {
		b.Fatal(err)
	}
	wanted := wantBoth(b, goals)
	root := rootstest.Root(b, lib, role.NodeID{UUID: storage.NewUUID()}, contenttypetest.ID, b.TempDir())
	start := time.Now()
	for i := range count {
		key := works.Key(fmt.Sprintf("w%05d", i))
		label := fmt.Sprintf("Work %05d", i)
		fx.Put(key, contenttypetest.Record{
			Tree: works.Fetched{
				Label: label, Children: []works.Entry{{Key: "b1", Label: "Box", Children: []works.Entry{{Key: "c1", Label: label}}}},
				Ratings: []works.Rating{{Source: "imdb", Value: 7.1}, {Source: "tmdb", Value: 6.8}},
				Artwork: []works.Art{{Kind: "photo", Ref: artwork.Ref{Source: "fixture", Shape: artwork.ShapePoster, Path: "/" + string(key) + ".jpg"}}},
			},
			WorkFields: []works.FieldValue{works.TextField("origin", "Here"), works.TextsField("tags", []string{"One", "Two"})},
		})
		tree, _, err := w.Add(ctx, identity.Admin{}, contenttypetest.ID, key, works.Adding{
			Monitor: true,
			Also: func(ctx context.Context, tx *storage.Tx[storage.Library], s works.Summary) error {
				if err := targets.Assign(ctx, tx, s, nil); err != nil {
					return err
				}
				return roots.Assign(ctx, tx, s, nil)
			},
		})
		if err != nil {
			b.Fatal(err)
		}
		if i%2 == 0 {
			fill(b, lib, tree, root.ID, wanted)
		}
	}
	b.Logf("seeded %d Works in %s", count, time.Since(start).Round(time.Millisecond))
	owner, err := files.Open(b.Context(), files.Config{Library: lib, Targets: goals, Grabs: imports.Cells{Grabs: grabs.GrabCells{InStep: func(role.NodeID) bool { return true }}}, Today: time.Now})
	if err != nil {
		b.Fatal(err)
	}
	return stocked{
		library: library.New(library.Config{Subtitles: library.NoMarks{}, History: entrytest.Ignored("library", library.Entries()), Library: lib, Works: w, Targets: goals, Files: owner}),
		lib:     lib, works: w, files: owner,
	}
}

type wanted struct {
	quality release.Quality
	target  targets.TargetID
}

// wantBoth makes the default Profile want an HD and a 2160p Target, and
// answers the quality that meets each.
func wantBoth(b *testing.B, goals *targets.Targets) []wanted {
	ctx := b.Context()
	hd, err := goals.CreateTarget(ctx, identity.Admin{}, targets.Spec{Scores: targets.Scores{Increment: 1}, Name: "HD", Tiers: [][]release.Quality{{release.Bluray1080p}}, Cutoff: release.Bluray1080p})
	if err != nil {
		b.Fatal(err)
	}
	uhd, err := goals.CreateTarget(ctx, identity.Admin{}, targets.Spec{Scores: targets.Scores{Increment: 1}, Name: "2160p", Tiers: [][]release.Quality{{release.WEBDL2160p}}, Cutoff: release.WEBDL2160p})
	if err != nil {
		b.Fatal(err)
	}
	archive, err := goals.CreateProfile(ctx, identity.Admin{}, targets.ProfileSpec{Name: "Archive", ContentType: contenttypetest.ID, Entries: []targets.Entry{
		{Target: hd.ID, Sourcing: targets.Download}, {Target: uhd.ID, Sourcing: targets.Download},
	}})
	if err != nil {
		b.Fatal(err)
	}
	if _, err := goals.MakeDefault(ctx, identity.Admin{}, archive.ID); err != nil {
		b.Fatal(err)
	}
	return []wanted{{release.Bluray1080p, hd.ID}, {release.WEBDL2160p, uhd.ID}}
}

// fill places one file in root for each of ws on tree's Item.
func fill(b *testing.B, lib *storage.DB[storage.Library], tree works.Tree, root roots.ID, ws []wanted) {
	err := lib.Write(b.Context(), func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		for _, w := range ws {
			_, err := files.Add(ctx, tx, files.File{
				WorkID: tree.ID, Items: []works.ItemID{tree.Items[0].ID}, Cut: release.Standard, RootID: root,
				Path: tree.Label + "/" + tree.Label + " - " + w.quality.String() + ".mkv", Size: 1 << 30, Quality: w.quality,
			}, []targets.TargetID{w.target})
			if err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		b.Fatal(err)
	}
}

// BenchmarkMemberLibraryPage20k reads one 50-Work page of the Member's
// library over the same 20,000 Works, half of them with files, in each
// sort: the ready page after the first, its Works' readiness and rows.
func BenchmarkMemberLibraryPage20k(b *testing.B) {
	s := seeded(b, 20_000)
	for _, sort := range []files.PageSort{files.PageAdded, files.PageTitle} {
		b.Run(strconv.Itoa(int(sort)), func(b *testing.B) {
			var slowest time.Duration
			for b.Loop() {
				var took time.Duration
				err := s.lib.Read(b.Context(), func(ctx context.Context, r storage.Reader[storage.Library]) error {
					var err error
					took, err = s.secondPage(ctx, r, sort)
					return err
				})
				if err != nil {
					b.Fatal(err)
				}
				slowest = max(slowest, took)
			}
			b.Logf("slowest page in sort %d: %s, against a %s budget", sort, slowest.Round(time.Millisecond), budget)
		})
	}
}

// secondPage reads the second 50-Work page of the Member's library in
// sort, and answers how long it took.
func (s stocked) secondPage(ctx context.Context, r storage.Reader[storage.Library], sort files.PageSort) (time.Duration, error) {
	const limit = 50
	ask := files.PageAsk{Types: []works.TypeID{contenttypetest.ID}, Sort: sort, Limit: limit}
	first, err := s.files.ReadyPage(ctx, r, ask)
	if err != nil {
		return 0, err
	}
	start := time.Now()
	ask.After = &first[len(first)-1].At
	page, err := s.files.ReadyPage(ctx, r, ask)
	if err != nil {
		return 0, err
	}
	ids := make([]works.WorkID, len(page))
	for i, sh := range page {
		ids[i] = sh.Work
	}
	ready, err := s.files.Readiness(ctx, r, works.Only(ids))
	if err != nil {
		return 0, err
	}
	rows, err := s.works.RowsIn(ctx, r, works.Scope{Works: ids})
	if err != nil {
		return 0, err
	}
	if len(page) != limit || len(ready) != limit || len(rows) != limit {
		return 0, fmt.Errorf("a page of %d Works with %d readiness and %d rows, want %d of each", len(page), len(ready), len(rows), limit)
	}
	return time.Since(start), nil
}
