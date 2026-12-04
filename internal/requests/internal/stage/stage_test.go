package stage_test

import (
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/jatassi/slipstream/internal/requests/internal/stage"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/works"
)

func TestRead(t *testing.T) {
	cases := []struct {
		name        string
		it          stage.Item
		reconciling bool
		want        stage.Reading
	}{
		{"a Playable file", stage.Item{Playable: true, Released: true}, false, stage.Playable},
		{"Playable before its release", stage.Item{Playable: true}, false, stage.Playable},
		{"not out yet, though a Grab fetches", stage.Item{Grab: stage.GrabDownloading, Monitored: true}, false, stage.NotReleased},
		{"a Grab importing", stage.Item{Released: true, Grab: stage.GrabImporting}, false, stage.Processing},
		{"a Conversion running", stage.Item{Released: true, Converting: true, Monitored: true}, false, stage.Processing},
		{"converting while a Grab downloads", stage.Item{Released: true, Converting: true, Grab: stage.GrabDownloading}, false, stage.Processing},
		{"a Grab fetching", stage.Item{Released: true, Grab: stage.GrabFetching, Monitored: true}, false, stage.Downloading},
		{"a Grab downloading while Reconciling", stage.Item{Released: true, Grab: stage.GrabDownloading}, true, stage.Downloading},
		{"monitored with nothing in flight", stage.Item{Released: true, Monitored: true}, false, stage.Searching},
		{"monitored while Reconciling", stage.Item{Released: true, Monitored: true}, true, stage.Idle},
		{"not monitored", stage.Item{Released: true}, false, stage.Idle},
	}
	for _, c := range cases {
		if got := stage.Read(c.it, c.reconciling); got != c.want {
			t.Errorf("%s: read %d, want %d", c.name, got, c.want)
		}
	}
}

func TestOf(t *testing.T) {
	approvedAt := time.Date(2026, time.March, 2, 10, 0, 0, 0, time.UTC)
	delayed := 3 * 24 * time.Hour
	grab := storage.NewUUID()
	searching := stage.Item{Key: "e1", Released: true, Monitored: true}
	playable := stage.Item{Key: "e2", Released: true, Playable: true, Monitored: true}
	downloading := stage.Item{Key: "e3", Released: true, Monitored: true, Grab: stage.GrabDownloading, Grabs: []storage.UUID{grab}}
	processing := stage.Item{Key: "e4", Released: true, Monitored: true, Grab: stage.GrabImporting}
	unreleased := func(key works.Key, day time.Time) stage.Item {
		return stage.Item{Key: key, ReleaseDay: day, Monitored: true}
	}
	in := func(level works.Key, it stage.Item) stage.Item {
		it.Level = level
		return it
	}
	twenty := []stage.Item{in("s1", searching)}
	for i := range 19 {
		it := in("s2", playable)
		it.Key = works.Key(rune('a' + i))
		twenty = append(twenty, it)
	}

	cases := []struct {
		name  string
		edit  func(r *stage.Request)
		items []stage.Item
		want  stage.Out
	}{
		{name: "Pending comes from the decision", edit: func(r *stage.Request) { r.Decision = stage.Pending }, items: []stage.Item{playable},
			want: stage.Out{Stage: stage.StagePending}},
		{name: "Denied comes from the decision", edit: func(r *stage.Request) { r.Decision = stage.Denied }, items: []stage.Item{searching},
			want: stage.Out{Stage: stage.StageDenied}},
		{name: "Pending carries a downloading Item's Grabs", edit: func(r *stage.Request) { r.Decision = stage.Pending }, items: []stage.Item{searching, downloading},
			want: stage.Out{Stage: stage.StagePending, Downloads: []storage.UUID{grab}}},
		{name: "Pending with nothing out yet carries the earliest release", edit: func(r *stage.Request) { r.Decision = stage.Pending },
			items: []stage.Item{unreleased("e8", approvedAt.AddDate(0, 0, 20)), unreleased("e9", approvedAt.AddDate(0, 0, 10))},
			want:  stage.Out{Stage: stage.StagePending, Unreleased: true, ReleaseDay: approvedAt.AddDate(0, 0, 10), Deadline: approvedAt.AddDate(0, 0, 10)}},
		{name: "Pending with nothing out yet and no date", edit: func(r *stage.Request) { r.Decision = stage.Pending }, items: []stage.Item{unreleased("e9", time.Time{})},
			want: stage.Out{Stage: stage.StagePending, Unreleased: true}},
		{name: "Pending with something out isn't unreleased", edit: func(r *stage.Request) { r.Decision = stage.Pending },
			items: []stage.Item{searching, unreleased("e9", approvedAt.AddDate(0, 0, 10))},
			want:  stage.Out{Stage: stage.StagePending}},
		{name: "Pending on a Work not held has no release facts", edit: func(r *stage.Request) { r.Decision = stage.Pending; r.InLibrary = false },
			want: stage.Out{Stage: stage.StagePending}},
		{name: "every released Item Playable is ready", items: []stage.Item{playable},
			want: stage.Out{Stage: stage.StageAvailable, Ready: true}},
		{name: "an Item released later doesn't hold it back", items: []stage.Item{playable, unreleased("e9", approvedAt.AddDate(0, 1, 0))},
			want: stage.Out{Stage: stage.StageAvailable, Ready: true}},
		{name: "once Available, an upgrade or a deleted file never reverts it", edit: func(r *stage.Request) { r.AvailableAt = approvedAt.Add(time.Hour) },
			items: []stage.Item{in("s1", searching), in("s1", processing), unreleased("e9", time.Time{})},
			want:  stage.Out{Stage: stage.StageAvailable, Levels: []stage.Level{{Key: "s1", Stage: stage.StageAvailable}}}},
		{name: "nothing released reads Approved with the earliest release", items: []stage.Item{unreleased("e8", approvedAt.AddDate(0, 0, 20)), unreleased("e9", approvedAt.AddDate(0, 0, 10)), unreleased("e10", time.Time{})},
			want: stage.Out{Stage: stage.StageApproved, Unreleased: true, ReleaseDay: approvedAt.AddDate(0, 0, 10), Deadline: approvedAt.AddDate(0, 0, 10)}},
		{name: "nothing released and no date reads Approved and unreleased", items: []stage.Item{unreleased("e9", time.Time{})},
			want: stage.Out{Stage: stage.StageApproved, Unreleased: true}},
		{name: "the least advanced Item sets the stage", items: []stage.Item{processing, downloading, searching, playable},
			want: stage.Out{Stage: stage.StageSearching, Deadline: approvedAt.Add(delayed), Downloads: []storage.UUID{grab}}},
		{name: "Downloading carries its Grabs", items: []stage.Item{processing, downloading, playable},
			want: stage.Out{Stage: stage.StageDownloading, Deadline: approvedAt.Add(delayed), Downloads: []storage.UUID{grab}}},
		{name: "Processing", items: []stage.Item{processing},
			want: stage.Out{Stage: stage.StageProcessing, Deadline: approvedAt.Add(delayed)}},
		{name: "Idle through Reconciling reads Approved", edit: func(r *stage.Request) { r.Reconciling = true }, items: []stage.Item{searching, downloading},
			want: stage.Out{Stage: stage.StageApproved, Deadline: approvedAt.Add(delayed), Downloads: []storage.UUID{grab}}},
		{name: "an unmonitored Item reads Approved and Delayed", items: []stage.Item{{Key: "e1", Released: true}},
			want: stage.Out{Stage: stage.StageApproved, Delayed: stage.DelayedUnmonitored, Deadline: approvedAt.Add(delayed)}},
		{name: "a Failed cell is Delayed at once", items: []stage.Item{{Key: "e1", Released: true, Monitored: true, Failed: true}},
			want: stage.Out{Stage: stage.StageSearching, Delayed: stage.DelayedFailed, Deadline: approvedAt.Add(delayed)}},
		{name: "one stuck episode of 20 past the Delayed time", edit: func(r *stage.Request) { r.Now = approvedAt.Add(delayed) }, items: twenty,
			want: stage.Out{Stage: stage.StageSearching, Delayed: stage.DelayedNoFile, Levels: []stage.Level{{Key: "s1", Stage: stage.StageSearching}, {Key: "s2", Stage: stage.StageAvailable}}}},
		{name: "just before the Delayed time", edit: func(r *stage.Request) { r.Now = approvedAt.Add(delayed - time.Second) }, items: []stage.Item{searching},
			want: stage.Out{Stage: stage.StageSearching, Deadline: approvedAt.Add(delayed)}},
		{name: "a release after approval starts the clock", edit: func(r *stage.Request) { r.Now = approvedAt.Add(delayed + time.Hour) },
			items: []stage.Item{{Key: "e1", Released: true, Monitored: true, ReleaseDay: approvedAt.Add(2 * time.Hour)}},
			want:  stage.Out{Stage: stage.StageSearching, Deadline: approvedAt.Add(delayed + 2*time.Hour)}},
		{name: "a release before approval leaves the clock at approval", edit: func(r *stage.Request) { r.Now = approvedAt.Add(delayed) },
			items: []stage.Item{{Key: "e1", Released: true, Monitored: true, ReleaseDay: approvedAt.AddDate(-1, 0, 0)}},
			want:  stage.Out{Stage: stage.StageSearching, Delayed: stage.DelayedNoFile}},
		{name: "the next release is a deadline beside the Delayed time", items: []stage.Item{searching, unreleased("e9", approvedAt.Add(time.Hour))},
			want: stage.Out{Stage: stage.StageSearching, Deadline: approvedAt.Add(time.Hour)}},
		{name: "gone from the library reads Approved", edit: func(r *stage.Request) { r.InLibrary = false; r.Now = approvedAt.Add(delayed) },
			want: stage.Out{Stage: stage.StageApproved, Gone: true}},
		{name: "season 1 ready while season 3 downloads", items: []stage.Item{in("s1", playable), in("s3", downloading), in("s3", playable)},
			want: stage.Out{Stage: stage.StageDownloading, Deadline: approvedAt.Add(delayed), Downloads: []storage.UUID{grab},
				Levels: []stage.Level{{Key: "s1", Stage: stage.StageAvailable}, {Key: "s3", Stage: stage.StageDownloading, Downloads: []storage.UUID{grab}}}}},
		{name: "each level carries its own Grabs at Searching and Processing", items: []stage.Item{in("s1", searching), in("s1", downloading), in("s2", processing)},
			want: stage.Out{Stage: stage.StageSearching, Deadline: approvedAt.Add(delayed), Downloads: []storage.UUID{grab},
				Levels: []stage.Level{{Key: "s1", Stage: stage.StageSearching, Downloads: []storage.UUID{grab}}, {Key: "s2", Stage: stage.StageProcessing}}}},
		{name: "Available carries a re-download's Grabs", edit: func(r *stage.Request) { r.AvailableAt = approvedAt.Add(time.Hour) }, items: []stage.Item{playable, downloading},
			want: stage.Out{Stage: stage.StageAvailable, Downloads: []storage.UUID{grab}}},
	}
	for _, c := range cases {
		r := stage.Request{Decision: stage.Approved, DecidedAt: approvedAt, InLibrary: true, Items: c.items, Now: approvedAt, DelayedAfter: delayed}
		if c.edit != nil {
			c.edit(&r)
		}
		if got := stage.Of(r); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s:\n got %+v\nwant %+v", c.name, got, c.want)
		}
	}
}

// FuzzLevels holds that each level's stage and downloads are Of over that
// level's Items alone, and that the levels are the top levels the Items
// touch, in order.
func FuzzLevels(f *testing.F) {
	for seed := range uint64(300) {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, seed uint64) {
		g := rand.New(rand.NewPCG(seed, 2)) //nolint:gosec // seeded on purpose so each seed replays
		r := request(g)
		out := stage.Of(r)
		var want []works.Key
		for _, it := range r.Items {
			if it.Level != "" && !slices.Contains(want, it.Level) {
				want = append(want, it.Level)
			}
		}
		var got []works.Key
		for _, l := range out.Levels {
			got = append(got, l.Key)
			alone := r
			alone.Items = slices.DeleteFunc(slices.Clone(r.Items), func(it stage.Item) bool { return it.Level != l.Key })
			if o := stage.Of(alone); o.Stage != l.Stage || !slices.Equal(o.Downloads, l.Downloads) {
				t.Fatalf("level %s reads %d with %v, its Items alone %d with %v, in %+v", l.Key, l.Stage, l.Downloads, o.Stage, o.Downloads, r)
			}
		}
		if !slices.Equal(got, want) {
			t.Fatalf("levels %v, want %v", got, want)
		}
	})
}

func request(g *rand.Rand) stage.Request {
	decided := time.Date(2026, time.March, 2, 10, 0, 0, 0, time.UTC)
	day := func() time.Time {
		if g.IntN(3) == 0 {
			return time.Time{}
		}
		return decided.Add(time.Duration(g.IntN(240)-120) * time.Hour)
	}
	r := stage.Request{
		Decision:     []stage.Decision{stage.Pending, stage.Approved, stage.Denied}[g.IntN(3)],
		DecidedAt:    decided,
		InLibrary:    g.IntN(8) > 0,
		Reconciling:  g.IntN(4) == 0,
		Now:          decided.Add(time.Duration(g.IntN(200)) * time.Hour),
		DelayedAfter: 72 * time.Hour,
	}
	if g.IntN(6) == 0 {
		r.AvailableAt = decided.Add(time.Hour)
	}
	levels := []works.Key{"", "s1", "s2", "s3"}
	for i := range g.IntN(12) {
		r.Items = append(r.Items, stage.Item{
			Key:        works.Key(rune('a' + i)),
			Level:      levels[g.IntN(len(levels))],
			Playable:   g.IntN(3) == 0,
			Released:   g.IntN(4) > 0,
			ReleaseDay: day(),
			Monitored:  g.IntN(5) > 0,
			Grab:       []stage.Grab{stage.NoGrab, stage.GrabFetching, stage.GrabDownloading, stage.GrabImporting}[g.IntN(4)],
			Grabs:      []storage.UUID{storage.NewUUID()},
			Converting: g.IntN(8) == 0,
			Failed:     g.IntN(8) == 0,
		})
	}
	return r
}
