package trash_test

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/jatassi/slipstream/fakes/scenario"
	faketrash "github.com/jatassi/slipstream/fakes/trash"
	"github.com/jatassi/slipstream/internal/setting"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/tasks"
	"github.com/jatassi/slipstream/internal/trash"
)

// fetching is l reading snapshots from a store that f's fetcher fills,
// in place of l.snap.
func (l *lib) fetching(t *testing.T, f served) {
	t.Helper()
	l.cfg.Current = nil
	l.cfg.Store = trash.OpenStore(t.TempDir())
	l.cfg.Fetcher = f.fetcher
	l.cfg.Zone = func() *time.Location { return time.UTC }
	l.trash = trash.New(l.cfg)
}

func (l *lib) units(t *testing.T) []tasks.UnitKey {
	t.Helper()
	var us []tasks.Unit
	err := l.db.Read(t.Context(), func(ctx context.Context, r storage.Reader[storage.Library]) error {
		var err error
		us, err = l.trash.Task().Units(ctx, r)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	out := make([]tasks.UnitKey, len(us))
	for i, u := range us {
		out[i] = u.Key
	}
	return out
}

func (l *lib) run(t *testing.T, unit tasks.UnitKey) error {
	t.Helper()
	return l.trash.Task().Run(t.Context(), tasks.Unit{Key: unit}, &tasks.Progress{})
}

func (l *lib) status(t *testing.T) trash.Status {
	t.Helper()
	return must(l.trash.Status(t.Context()))(t)
}

func (l *lib) take(t *testing.T, take trash.Take) {
	t.Helper()
	if err := l.trash.Settings().Apply(t.Context(), setting.Patch{"trash.take": must(json.Marshal(take))(t)}); err != nil {
		t.Fatal(err)
	}
}

// TestACheckDownloadsThenFollowsWhatItDownloaded: the check is listed
// once something follows TRaSH Guides, and its download reads snapshot B.
// Under Don't check it lists only the compare while a held snapshot is
// newer than the library's, which follows it, and nothing after. A failed
// download says why in words.
func TestACheckDownloadsThenFollowsWhatItDownloaded(t *testing.T) {
	f := serveTrash(t, scenario.Scenario{})
	l := newLib(t)
	l.fetching(t, f)
	if got := l.units(t); len(got) != 0 {
		t.Fatalf("with nothing from TRaSH Guides the check lists %v", got)
	}
	l.add(t, trash.Recommended(trash.Radarr))
	if got := l.units(t); !slices.Equal(got, []tasks.UnitKey{"download", "compare"}) {
		t.Fatalf("the check lists %v, want the download then the compare", got)
	}
	b := next(t, f)
	if err := l.run(t, "download"); err != nil {
		t.Fatal(err)
	}
	if st := l.status(t); st.CheckedAt.IsZero() || st.Failure != "" || st.Commit == b {
		t.Fatalf("after the download the status is %+v, want it checked and still following the bundle", st)
	}
	l.take(t, trash.TakeOff)
	if got := l.units(t); !slices.Equal(got, []tasks.UnitKey{"compare"}) {
		t.Fatalf("under Don't check with a newer snapshot held the check lists %v, want the compare alone", got)
	}
	if err := l.run(t, "compare"); err != nil {
		t.Fatal(err)
	}
	if st := l.status(t); st.Commit != b {
		t.Fatalf("after the compare the library follows %s, want %s", st.Commit, b)
	}
	l.format(t, "WEB Tier 02 (Streaming)")
	if got := l.units(t); len(got) != 0 {
		t.Fatalf("under Don't check, following the newest snapshot, the check lists %v", got)
	}
	l.take(t, trash.TakeApply)
	f.Cue(t, faketrash.Down.Name, nil)
	if err := l.run(t, "download"); err == nil || err.Error() != "GitHub isn't responding." {
		t.Fatalf("a download while GitHub is down = %v, want GitHub isn't responding.", err)
	}
	if st := l.status(t); st.Failure != "GitHub isn't responding." {
		t.Fatalf("after a failed download the status says %q", st.Failure)
	}
}

// TestALibraryBehindEverySnapshotHeldComparesNothing: restored onto a
// machine whose store lacks the snapshot it follows, the library reads as
// behind, its marks still read, and the check's compare changes nothing
// until a download reads that snapshot again.
func TestALibraryBehindEverySnapshotHeldComparesNothing(t *testing.T) {
	f := serveTrash(t, scenario.Scenario{})
	l := newLib(t)
	l.fetching(t, f)
	l.add(t, trash.Recommended(trash.Radarr))
	b := next(t, f)
	if err := errors.Join(l.run(t, "download"), l.run(t, "compare")); err != nil {
		t.Fatal(err)
	}
	l.fetching(t, f)
	if st := l.status(t); !st.Behind || st.Commit != b {
		t.Fatalf("on a store without %s the status is %+v, want it behind", b, st)
	}
	marks := must(l.trash.Marks(t.Context()))(t)
	if err := l.run(t, "compare"); err != nil || l.status(t).Commit != b || len(must(l.trash.Marks(t.Context()))(t)) != len(marks) {
		t.Fatalf("a compare while behind = %v, want nothing compared", err)
	}
	if err := l.run(t, "download"); err != nil {
		t.Fatal(err)
	}
	if st := l.status(t); st.Behind {
		t.Fatalf("after a download the status is %+v, want it no longer behind", st)
	}
}
