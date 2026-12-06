package subtitlesapi_test

import (
	"context"
	"net/http"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/jatassi/slipstream/fakes/fault"
	"github.com/jatassi/slipstream/internal/requests/requeststest"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/subtitles"
)

// searchLibrary is a World with the Subtitled library set up, Ada and
// Sam signed in.
func searchLibrary(t *testing.T) (w *requeststest.World, subs requeststest.Subtitles, ada, sam requeststest.Person) {
	t.Helper()
	w = requeststest.New(t, requeststest.Subtitled())
	subs = w.SubtitleLibrary(t)
	ada = w.Admin(t, "Ada Okafor")
	sam = w.Member(t, "Sam Reyes", nil)
	return w, subs, ada, sam
}

func reportAs(t *testing.T, w *requeststest.World, as requeststest.Person, sw requeststest.SubtitledWork, problem string) {
	t.Helper()
	if a := w.Report(t, as, sw.Ask(problem)); a.Status != http.StatusOK {
		t.Fatalf("%s reporting %s on %s = %d %s, want 200", as.Name, problem, sw.Label, a.Status, a.Body)
	}
}

// libraryRow is one row the Controller's library answers to q.
func libraryRow(t *testing.T, w *requeststest.World, q string, args []any, into ...any) {
	t.Helper()
	err := w.Lib().Read(t.Context(), func(ctx context.Context, r storage.Reader[storage.Library]) error {
		return r.QueryRowContext(ctx, q, args...).Scan(into...)
	})
	if err != nil {
		t.Fatal(err)
	}
}

// searchedAt is when f's English want last searched, its last result and
// how long after that search it is due, with its priority.
type searchedAt struct {
	at       time.Time
	result   string
	due      time.Duration
	priority string
}

func searchedOf(t *testing.T, w *requeststest.World, f requeststest.SubtitledFile) searchedAt {
	t.Helper()
	var at, due *int64
	var s searchedAt
	libraryRow(t, w, `SELECT last_searched_at, coalesce(last_result, ''), due_at, coalesce(priority, '') FROM subtitles_want WHERE file_id = ? AND language = 'en'`,
		[]any{fileID(t, f)}, &at, &s.result, &due, &s.priority)
	if at != nil {
		s.at = time.UnixMicro(*at)
	}
	if due != nil {
		s.due = time.UnixMicro(*due).Sub(s.at)
	}
	return s
}

func fileID(t *testing.T, f requeststest.SubtitledFile) storage.UUID {
	t.Helper()
	id, err := storage.ParseUUID(f.ID)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// stranded is how many open reports have no stuck file and a searching
// file whose want isn't at the report's priority with a due time.
func stranded(t *testing.T, w *requeststest.World) int {
	t.Helper()
	var n int
	libraryRow(t, w, `SELECT count(*) FROM subtitles_report r WHERE r.closed_at IS NULL
		AND NOT EXISTS (SELECT 1 FROM subtitles_report_file rf WHERE rf.report_id = r.id AND rf.state = 'stuck')
		AND EXISTS (SELECT 1 FROM subtitles_report_file rf
			LEFT JOIN subtitles_want w ON w.file_id = rf.file_id AND w.language = r.language AND w.forced = r.forced
			WHERE rf.report_id = r.id AND rf.state = 'searching' AND (w.priority IS NOT 'report' OR w.due_at IS NULL))`, nil, &n)
	return n
}

func entries(kinds []string, kind string) int {
	return len(slices.DeleteFunc(slices.Clone(kinds), func(k string) bool { return k != kind }))
}

func providersOff(t *testing.T, w *requeststest.World, but ...string) {
	t.Helper()
	for _, p := range []string{"subdl", "subsource", "gestdown"} {
		if slices.Contains(but, p) {
			continue
		}
		if a := w.Keyed(t, http.MethodPatch, "/api/v1/subtitles/providers/"+p, map[string]bool{"on": false}); a.Status != http.StatusOK {
			t.Fatalf("turning %s off = %d %s, want 200", p, a.Status, a.Body)
		}
	}
}

func failing(t *testing.T, w *requeststest.World, code int, providers ...string) {
	t.Helper()
	for _, p := range providers {
		if _, err := w.Faults().Set(fault.Rule{ID: p, Target: fault.Target(p), Fault: fault.Status{Code: code}}); err != nil {
			t.Fatal(err)
		}
	}
}

func TestAReportKeepsSearching(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w, subs, _, sam := searchLibrary(t)
		if a := w.Keyed(t, http.MethodPatch, "/api/v1/subtitles/settings", map[string]any{"values": map[string]any{"subtitles.searchOn": false}}); a.Status != http.StatusOK {
			t.Fatalf("turning Subtitle search off = %d %s", a.Status, a.Body)
		}
		providers := []string{"subdl", "subsource", "gestdown"}
		failing(t, w, http.StatusServiceUnavailable, providers...)
		episode := subs.Severance.Files[0]
		reportAs(t, w, sam, subs.Severance, "missing")
		w.RunSubtitleSearch(t)
		first := searchedOf(t, w, episode)
		gap := subtitles.ReportGap.Default
		if first.at.IsZero() || first.result != "unreachable" || first.priority != "report" || first.due <= 0 || first.due > gap {
			t.Fatalf("with search off and every provider failing the report's search reads %+v, want unreachable and due again within %s", first, gap)
		}
		if got := w.ReportRows(t, episode); !slices.Equal(got, []string{"searching"}) {
			t.Fatalf("a search no provider answered left the report %v, want searching", got)
		}
		for _, p := range providers {
			w.Faults().Clear(p)
		}
		w.Advance(first.due)
		w.RunSubtitleSearch(t)
		second := searchedOf(t, w, episode)
		if !second.at.After(first.at) || second.at.Sub(first.at) > gap || second.result != "nothing_found" {
			t.Fatalf("the report's next search reads %+v after %+v, want nothing found within %s", second, first, gap)
		}
		if got := w.ReportRows(t, episode); !slices.Equal(got, []string{"stuck"}) {
			t.Fatalf("a search that found nothing left the report %v, want stuck", got)
		}
		if second.priority != "report" || second.due <= 0 || second.due > gap {
			t.Fatalf("the stuck report's want reads %+v, want due again within %s", second, gap)
		}
	})
}

func TestStuckReportsReachTheAdmin(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w, subs, ada, sam := searchLibrary(t)
		upload := subs.Ronin.Files[0]
		reportAs(t, w, sam, subs.Ronin, "out_of_sync")
		w.Settled(t)
		if got := w.ReportRows(t, upload); !slices.Equal(got, []string{"stuck"}) {
			t.Fatalf("a report on an uploaded subtitle reads %v, want stuck", got)
		}
		if a := w.Call(t, ada, http.MethodPost, "/api/v1/files/"+upload.ID+"/subtitles/en/mark-bad", nil); a.Status != http.StatusAccepted {
			t.Fatalf("Ada marking the upload bad = %d %s", a.Status, a.Body)
		}
		if got := w.ReportRows(t, upload); !slices.Equal(got, []string{"searching"}) {
			t.Fatalf("after Ada marked the upload bad the report reads %v, want searching", got)
		}
		w.RunSubtitleSearch(t)
		if got := w.ReportRows(t, upload); !slices.Equal(got, []string{"stuck"}) {
			t.Fatalf("after its search found nothing the report reads %v, want stuck", got)
		}
		if n := entries(w.History(t), string(subtitles.SubtitleReportNeedsYou)); n != 1 {
			t.Fatalf("History holds %d Subtitle report needs you, want 1 across stuck, searching and stuck", n)
		}
		w.Settled(t)
		if n := entries(w.Events(t, ada), subtitles.ReportsChangedEvent.Name()); n != 3 {
			t.Fatalf("Ada heard %d subtitles.reports-changed, want one at each of the three moves", n)
		}
	})
}

func TestEveryClosedReportTellsItsMembersOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w, subs, _, sam := searchLibrary(t)
		noor := w.Member(t, "Noor Haddad", nil)
		reportAs(t, w, sam, subs.Heat, "out_of_sync")
		reportAs(t, w, noor, subs.Heat, "wrong_language")
		w.RunSubtitleSearch(t)
		w.Settled(t)
		for _, f := range subs.Heat.Files {
			if got, open := w.Sidecars(t, f), w.ReportRows(t, f); len(got) != 1 || len(open) != 0 {
				t.Fatalf("%s has subtitle files %v and open report rows %v, want the new subtitle file and none", f.Path, got, open)
			}
		}
		if n := entries(w.History(t), string(subtitles.SubtitleReportResolved)); n != 1 {
			t.Fatalf("History holds %d Subtitle report resolved, want 1", n)
		}
		link := "/portal/works/" + subs.Heat.ContentType + "/" + subs.Heat.Key
		for _, p := range []requeststest.Person{sam, noor} {
			resolved := slices.DeleteFunc(w.Notices(t, p), func(n requeststest.Notification) bool { return n.Event != string(subtitles.SubtitleReportResolved) })
			if len(resolved) != 1 || resolved[0].Link == nil || *resolved[0].Link != link {
				t.Fatalf("%s's notices are %+v, want one Subtitle report resolved linking %s", p.Name, resolved, link)
			}
			if n := entries(w.Events(t, p), subtitles.MyReportsChangedEvent.Name()); n == 0 {
				t.Fatalf("%s heard no subtitles.my-reports-changed when the report closed", p.Name)
			}
		}
	})
}

func TestEveryReportEndsOrNeedsYou(t *testing.T) {
	type step func(t *testing.T, w *requeststest.World, subs requeststest.Subtitles, sam requeststest.Person)
	file := func(sw func(requeststest.Subtitles) requeststest.SubtitledWork, problem string) step {
		return func(t *testing.T, w *requeststest.World, subs requeststest.Subtitles, sam requeststest.Person) {
			reportAs(t, w, sam, sw(subs), problem)
		}
	}
	severance := func(s requeststest.Subtitles) requeststest.SubtitledWork { return s.Severance }
	heat := func(s requeststest.Subtitles) requeststest.SubtitledWork { return s.Heat }
	search := func(t *testing.T, w *requeststest.World, _ requeststest.Subtitles, _ requeststest.Person) {
		w.RunSubtitleSearch(t)
	}
	off := func(but ...string) step {
		return func(t *testing.T, w *requeststest.World, _ requeststest.Subtitles, _ requeststest.Person) {
			providersOff(t, w, but...)
		}
	}
	refuse := func(t *testing.T, w *requeststest.World, _ requeststest.Subtitles, _ requeststest.Person) {
		failing(t, w, http.StatusUnauthorized, "subdl")
	}
	for _, c := range []struct {
		name  string
		steps []step
		stuck func(requeststest.Subtitles) []requeststest.SubtitledFile
	}{
		{"a search that finds nothing", []step{file(severance, "missing"), search}, func(s requeststest.Subtitles) []requeststest.SubtitledFile { return s.Severance.Files }},
		{"every provider off before filing", []step{off(), file(severance, "missing"), search}, func(s requeststest.Subtitles) []requeststest.SubtitledFile { return s.Severance.Files }},
		{"every provider off after filing", []step{file(severance, "missing"), off(), search}, func(s requeststest.Subtitles) []requeststest.SubtitledFile { return s.Severance.Files }},
		{"a refused key", []step{off("subdl"), refuse, file(heat, "out_of_sync"), search}, func(s requeststest.Subtitles) []requeststest.SubtitledFile { return s.Heat.Files }},
	} {
		t.Run(c.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				w, subs, _, sam := searchLibrary(t)
				for i, s := range c.steps {
					s(t, w, subs, sam)
					if n := stranded(t, w); n != 0 {
						t.Fatalf("after step %d, %d open reports have nothing stuck and a file with no search due", i+1, n)
					}
				}
				for _, f := range c.stuck(subs) {
					if got := w.ReportRows(t, f); !slices.Equal(got, []string{"stuck"}) {
						t.Fatalf("%s reads %v, want stuck", f.Path, got)
					}
				}
			})
		})
	}
}
