package subtitles_test

import (
	"context"
	"os"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/housekeeping"
	"github.com/jatassi/slipstream/internal/media/speech"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/storing"
	"github.com/jatassi/slipstream/internal/subtitles"
	"github.com/jatassi/slipstream/internal/subtitles/subtitlestest"
	"github.com/jatassi/slipstream/internal/targets"
	"github.com/jatassi/slipstream/internal/tasks"
	"github.com/jatassi/slipstream/internal/works"
)

// maps is each file's map state as "path state fault".
func maps(t *testing.T, w *subtitlestest.World) []string {
	t.Helper()
	return query(t, w, `SELECT f.path || ' ' || s.map_state || coalesce(' ' || s.map_fault, '') FROM subtitles_file s
		JOIN files_file f ON f.id = s.file_id ORDER BY f.path`)
}

func english(t *testing.T) targets.WantedLanguage {
	t.Helper()
	return subtitlestest.Wanted(t, "en", false, targets.Allow, targets.Always)
}

func TestMapsBuildInRankOrderNewestFirstOneAtATime(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := world(t, nil)
		p := w.Profile("Films", english(t))
		w.Maps.Hold()
		w.Place(w.Work("a", p), "A/A.mkv", audio("fr"))
		w.Sweep()
		var fresh files.ID
		for _, name := range []string{"D", "B", "C"} {
			f := w.Place(w.Work(works.Key(name), p), name+"/"+name+".mkv", audio("fr"))
			if name == "B" {
				fresh = f
			}
		}
		w.Sweep()
		w.Write(func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
			return w.Subs.Landed(ctx, tx, files.File{ID: fresh})
		})
		time.Sleep(2 * storing.DefaultSidecarTimings().BuildWait)
		w.Settle()
		if got := w.Maps.Started(); !slices.Equal(got, []string{"A.mkv"}) {
			t.Fatalf("while A's build outlived its call bound, builds %v started, want A's alone in the one slot", got)
		}
		for range 3 {
			w.Maps.Release()
			w.Settle()
		}
		w.Maps.Unhold()
		w.Settle()
		if got, want := w.Maps.Started(), []string{"A.mkv", "B.mkv", "C.mkv", "D.mkv"}; !slices.Equal(got, want) {
			t.Fatalf("builds started %v, want %v: the fresh import, then the newest", got, want)
		}
		if got, want := maps(t, w), []string{"A/A.mkv built", "B/B.mkv built", "C/C.mkv built", "D/D.mkv built"}; !slices.Equal(got, want) {
			t.Fatalf("maps read %v, want %v", got, want)
		}
	})
}

func TestAMapIsDueOnlyWhileAWantIsUnmet(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := world(t, nil)
		p := w.Profile("Films", english(t))
		w.Put("Met/Met.en.srt", "english")
		w.Place(w.Work("met", p), "Met/Met.mkv", audio("fr"))
		w.Sweep()
		w.Place(w.Work("spoken", w.Profile("Spoken", subtitlestest.Wanted(t, "en", false, targets.Allow, targets.NoAudio))), "Spoken/Spoken.mkv", audio("en"))
		w.Sweep()
		if got, want := maps(t, w), []string{"Met/Met.mkv idle", "Spoken/Spoken.mkv idle"}; !slices.Equal(got, want) {
			t.Fatalf("maps read %v, want %v: a found subtitle and English audio leave nothing to time", got, want)
		}
	})
}

func TestMapFaults(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := world(t, func(tm *subtitles.Timings) {
			tm.MapRetryMin, tm.MapRetryMax, tm.NodeRetry = time.Hour, time.Hour, time.Hour
		})
		p := w.Profile("Films", english(t))
		w.Maps.Fail("Silent.mkv", speech.ErrNoAudio)
		w.Maps.Fail("Broken.mkv", &speech.DecodeError{First: "Invalid data found when processing input"})
		w.Place(w.Work("silent", p), "Silent/Silent.mkv", audio("fr"))
		w.Place(w.Work("broken", p), "Broken/Broken.mkv", audio("fr"))
		w.Sweep()
		if got, want := maps(t, w), []string{"Broken/Broken.mkv failed decode_failed", "Silent/Silent.mkv failed no_audio"}; !slices.Equal(got, want) {
			t.Fatalf("maps read %v, want %v", got, want)
		}
		w.Maps.Fail("Broken.mkv", nil)
		w.Maps.Fail("Silent.mkv", nil)
		time.Sleep(time.Hour)
		w.Sweep()
		if got, want := maps(t, w), []string{"Broken/Broken.mkv built", "Silent/Silent.mkv failed no_audio"}; !slices.Equal(got, want) {
			t.Fatalf("an hour on maps read %v, want %v: a decode failure retries, no audio holds", got, want)
		}

		w.Maps.Fail("Faulty.mkv", speech.ErrNodeFault)
		w.Place(w.Work("faulty", p), "Faulty/Faulty.mkv", audio("fr"))
		w.Sweep()
		if got := maps(t, w); !slices.Contains(got, "Faulty/Faulty.mkv due") {
			t.Fatalf("maps read %v, want the map of a Node that can't scan still due", got)
		}
		if got := query(t, w, `SELECT fault_words FROM subtitles_node WHERE fault_at IS NOT NULL`); len(got) != 1 {
			t.Fatalf("the Node's fault rows are %v, want one for Health", got)
		}
		w.Maps.Fail("Faulty.mkv", nil)
		time.Sleep(time.Hour)
		w.Sweep()
		if got := maps(t, w); !slices.Contains(got, "Faulty/Faulty.mkv built") {
			t.Fatalf("maps read %v, want Faulty built once the Node scans again", got)
		}
		if got := query(t, w, `SELECT node_id FROM subtitles_node WHERE fault_at IS NOT NULL`); len(got) != 0 {
			t.Fatalf("the Node's fault row stayed after a build passed")
		}
	})
}

// mapsOnDisk is the file id of each Speech Map the Storage Node keeps,
// sorted.
func mapsOnDisk(t *testing.T, w *subtitlestest.World) []string {
	t.Helper()
	entries, err := os.ReadDir(w.MapsDir)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range entries {
		id, _, _ := strings.Cut(e.Name(), ".")
		out = append(out, id)
	}
	slices.Sort(out)
	return out
}

// Three films' audio is scanned, then the middle one's file is deleted,
// as a Work delete or an upgrade that replaces it does. Housekeeping,
// paging one map at a time, deletes that map from the Node and keeps the
// other two.
func TestHousekeepingDeletesTheMapOfAGoneFile(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := world(t, nil)
		p := w.Profile("Films", english(t))
		var ids []string
		var trees []works.Tree
		for _, name := range []string{"A", "B", "C"} {
			tree := w.Work(works.Key(name), p)
			ids = append(ids, w.Place(tree, name+"/"+name+".mkv", audio("fr")).String())
			trees = append(trees, tree)
		}
		w.Sweep()
		all := slices.Sorted(slices.Values(ids))
		if got := mapsOnDisk(t, w); !slices.Equal(got, all) {
			t.Fatalf("the Node keeps maps %v, want one for each film %v", got, all)
		}
		gone := ids[1]
		w.Doom(trees[1])
		if got := mapsOnDisk(t, w); !slices.Contains(got, gone) {
			t.Fatalf("the Node keeps maps %v before Housekeeping, want the deleted file's %s among them", got, gone)
		}
		task := housekeeping.Task(housekeeping.Config{Reconciling: func(context.Context) (bool, error) { return false, nil }, Keep: keepDefault{}, Batch: 1, Steps: []housekeeping.Step{w.Subs.MapPrune()}})
		if err := task.Run(t.Context(), tasks.Unit{Key: "audio-scans"}, &tasks.Progress{}); err != nil {
			t.Fatal(err)
		}
		want := slices.DeleteFunc(slices.Clone(all), func(id string) bool { return id == gone })
		if got := mapsOnDisk(t, w); !slices.Equal(got, want) {
			t.Fatalf("after Housekeeping the Node keeps maps %v, want %v", got, want)
		}
	})
}
