package grabs_test

import (
	"context"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/jatassi/slipstream/internal/grabs/grabstest"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/searches"
	"github.com/jatassi/slipstream/internal/searching"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/works"
)

// waitingFor has w's Grabs read work as waiting for its first comparison
// after an Intake.
func waitingFor(w *grabstest.World, work works.WorkID) {
	w.Config.Waits = func(_ context.Context, _ storage.Reader[storage.Library], of works.WorkID) (bool, error) {
		return of == work, nil
	}
	w.Restart()
}

func TestAWorkWaitingForItsFirstComparisonIsSearchedOnlyWhenAnAdminAsks(t *testing.T) {
	for _, tt := range []struct {
		trigger  searches.Trigger
		searched bool
	}{
		{searches.Search, true},
		{searches.SearchAll, true},
		{searches.Add, false},
		{searches.Monitor, false},
		{searches.Profile, false},
		{searches.Editions, false},
		{searches.ReleaseDate, false},
		{searches.Refresh, false},
		{searches.Backlog, false},
		{searches.Request, false},
	} {
		t.Run(string(tt.trigger), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				w := queueWorld(t, grabstest.Options{Sites: []string{"Quick Site"}})
				// One run a pass: the row behind a dropped one starts in the
				// same pass only when the lane is read again past it.
				w.Config.Timings.StartsPerPass = 1
				w.Answer("Quick Site", time.Minute, searching.Answer{})
				waiting, behind := w.Work, w.AddWork()
				if behind.Compare(waiting.UUID) < 0 {
					waiting, behind = behind, waiting
				}
				waitingFor(w, waiting)
				w.Reconciling(true)
				ask(t, w, tt.trigger, waiting)
				ask(t, w, tt.trigger, behind)
				w.Run()
				w.Reconciling(false)
				w.Restart()
				want := map[works.WorkID]bool{waiting: tt.searched}
				if !tt.searched {
					want[behind] = true
				}
				searched(t, w, want, waiting)
				if q := w.Queue(t); !tt.searched && slices.ContainsFunc(q.Due, func(d grabstest.Due) bool { return d.Lane != 0 }) {
					t.Errorf("the queue holds %+v, want the dropped row and the one behind it out of their lane", q.Due)
				}
			})
		})
	}
}

// searched checks whether each Work of want was searched.
func searched(t *testing.T, w *grabstest.World, want map[works.WorkID]bool, waiting works.WorkID) {
	t.Helper()
	for work, want := range want {
		runs, err := w.Grabs.Searches(t.Context(), identity.Admin{}, work)
		if err != nil {
			t.Fatal(err)
		}
		if got := len(runs) > 0; got != want {
			t.Errorf("Work %s (waiting %t) searched %t, want %t", work, work == waiting, got, want)
		}
	}
}

func TestRSSSyncGrabsNothingForAWorkWaitingForItsFirstComparison(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := rssWorld(t)
		waitingFor(w, w.Work)
		feeds(w, uploaded("E01", "1080p.WEB-DL", 'a', time.Hour))
		syncFeed(t, w)
		if got := grabsOf(t, w); len(got) != 0 {
			t.Fatalf("the Grabs are %v, want none", got)
		}
		runs, err := w.Grabs.Searches(t.Context(), identity.Admin{}, w.Work)
		if err != nil || len(runs) != 0 {
			t.Fatalf("the Searches list is %+v (%v), want no RSS run", runs, err)
		}
	})
}
