package subtitlesapi_test

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/jatassi/slipstream/internal/contenttype/contenttypetest"
	"github.com/jatassi/slipstream/internal/media"
	"github.com/jatassi/slipstream/internal/requests/requeststest"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/subtitles/subtitlestest"
	"github.com/jatassi/slipstream/internal/targets"
)

// subtitled is a World with the Subtitled library set up and Ada signed
// in.
func subtitled(t *testing.T) (*requeststest.World, requeststest.Subtitles, requeststest.Person) {
	t.Helper()
	w := requeststest.New(t, requeststest.Subtitled())
	subs := w.SubtitleLibrary(t)
	ada := w.Admin(t, "Ada Okafor")
	return w, subs, ada
}

func filed(t *testing.T, w *requeststest.World, as requeststest.Person, ask requeststest.ReportAsk) {
	t.Helper()
	if a := w.Report(t, as, ask); a.Status != http.StatusOK {
		t.Fatalf("%s reporting %s on %s = %d %s, want 200", as.Name, ask.Problem, ask.WorkKey, a.Status, a.Body)
	}
}

// refused checks that the answer is a problem with code.
func refused(t *testing.T, a requeststest.Answer, status int, code string) {
	t.Helper()
	if a.Status != status || !strings.Contains(a.Body, `"code":"`+code+`"`) {
		t.Fatalf("answered %d %s, want %d %s", a.Status, a.Body, status, code)
	}
}

func count(kinds []string, kind string) int {
	n := 0
	for _, k := range kinds {
		if k == kind {
			n++
		}
	}
	return n
}

// markedBad checks that History holds n subtitles marked bad.
func markedBad(t *testing.T, w *requeststest.World, ada requeststest.Person, n int, when string) {
	t.Helper()
	if got := count(w.Kinds(t, ada), "subtitle_marked_bad"); got != n {
		t.Errorf("%s History holds %d subtitles marked bad, want %d", when, got, n)
	}
}

// exec runs a statement on the Controller's library, standing in for a
// Write a later step makes.
func exec(t *testing.T, w *requeststest.World, query string, args ...any) {
	t.Helper()
	err := w.Lib().Write(t.Context(), func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		_, err := tx.ExecContext(ctx, query, args...)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

func uuidOf(t *testing.T, id string) storage.UUID {
	t.Helper()
	u, err := storage.ParseUUID(id)
	if err != nil {
		t.Fatal(err)
	}
	return u
}

// rowsOf is each of the Work's files' report rows, joined, in file order.
func rowsOf(t *testing.T, w *requeststest.World, sw requeststest.SubtitledWork) []string {
	t.Helper()
	var out []string
	for _, f := range sw.Files {
		out = append(out, strings.Join(w.ReportRows(t, f), ","))
	}
	return out
}

// closeFixed closes the open report on the Work as fixed, as the Write
// that places its last new subtitle does.
func closeFixed(t *testing.T, w *requeststest.World, sw requeststest.SubtitledWork) {
	t.Helper()
	exec(t, w, `UPDATE subtitles_report SET closed_at = ?, closed = 'fixed' WHERE work_id = ? AND closed_at IS NULL`, storage.FromTime(time.Now()), uuidOf(t, sw.ID))
}

// TestFilingActsOnEachFileByItsState files a report on each Work, whose
// English is met by a provider's subtitle (Heat's two files), an upload
// (Ronin), a text track (Thief) or nothing (Severance), once with a
// problem other than no subtitles and once with no subtitles. Only a
// provider's subtitle is marked bad, so the upload stays on disk after
// every report, and a report within a week of new subtitles marks nothing.
func TestFilingActsOnEachFileByItsState(t *testing.T) {
	for _, tc := range []struct {
		name     string
		problems map[string]string
		// rows are each file's report row, by Work, in file order.
		rows   map[string][]string
		marked int
		// heat is each of Heat's files' English after the reports'
		// searches. Severance's search finds nothing and Ronin's upload
		// stays on disk.
		heat []string
	}{
		{
			name:     "a problem other than no subtitles",
			problems: map[string]string{requeststest.Heat: "bad_text", requeststest.Ronin: "wrong_language", requeststest.Thief: "wrong_item", requeststest.Severance: "out_of_sync"},
			rows:     map[string][]string{requeststest.Heat: {"searching", "searching"}, requeststest.Ronin: {"stuck"}, requeststest.Thief: {"stuck"}, requeststest.Severance: {"searching"}},
			marked:   2,
			heat:     []string{"met provider subsource", "met provider subdl"},
		},
		{
			name:     "no subtitles",
			problems: map[string]string{requeststest.Heat: "missing", requeststest.Ronin: "missing", requeststest.Thief: "missing", requeststest.Severance: "missing"},
			rows:     map[string][]string{requeststest.Heat: {"stuck has_subtitle", "stuck has_subtitle"}, requeststest.Ronin: {"stuck has_subtitle"}, requeststest.Thief: {"stuck"}, requeststest.Severance: {"searching"}},
			heat:     []string{"met provider subdl", "met provider subsource"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				w, subs, ada := subtitled(t)
				upload := w.Sidecars(t, subs.Ronin.Files[0])
				for _, sw := range []requeststest.SubtitledWork{subs.Heat, subs.Ronin, subs.Thief, subs.Severance} {
					filed(t, w, ada, sw.Ask(tc.problems[sw.Label]))
					if rows := rowsOf(t, w, sw); !slices.Equal(rows, tc.rows[sw.Label]) {
						t.Errorf("%s's files' report rows are %q, want %q", sw.Label, rowsOf(t, w, sw), tc.rows[sw.Label])
					}
				}
				markedBad(t, w, ada, tc.marked, "after the reports")
				w.RunSubtitleSearch(t)
				var after []string
				for _, f := range subs.Heat.Files {
					after = append(after, w.English(t, subs.Heat, f))
				}
				after = append(after, w.English(t, subs.Severance, subs.Severance.Files[0]), strings.Join(w.Sidecars(t, subs.Ronin.Files[0]), ","))
				if want := append(slices.Clone(tc.heat), "missing nothing_found", strings.Join(upload, ",")); !slices.Equal(after, want) {
					t.Errorf("after the reports' searches Heat's files, Severance and Ronin's subtitle files read %q, want %q", after, want)
				}

				reportAgain(t, w, subs.Heat, ada, tc.marked)
			})
		})
	}
}

// reportAgain closes the Work's report fixed and has ada report it again:
// each file is stuck as reported again and nothing is marked bad, so
// History still holds marked subtitles marked bad.
func reportAgain(t *testing.T, w *requeststest.World, sw requeststest.SubtitledWork, ada requeststest.Person, marked int) {
	t.Helper()
	closeFixed(t, w, sw)
	before := map[requeststest.SubtitledFile][]string{}
	for _, f := range sw.Files {
		before[f] = w.Sidecars(t, f)
	}
	filed(t, w, ada, sw.Ask("out_of_sync"))
	w.RunSubtitleSearch(t)
	for _, f := range sw.Files {
		if got := w.ReportRows(t, f); !slices.Equal(got, []string{"stuck reported_again"}) {
			t.Errorf("reported again, %s's report rows are %q, want stuck reported_again", f.Path, got)
		}
		if got := w.Sidecars(t, f); !slices.Equal(got, before[f]) {
			t.Errorf("reported again, beside %s sit %q, want %q as before", f.Path, got, before[f])
		}
	}
	markedBad(t, w, ada, marked, "reported again")
}

// TestJoiningAReport has Noor join Sam's Out of sync report on the 1080p
// with Wrong language: only the 2160p, which the report doesn't hold, is
// marked bad. Sam can't report it twice, and Alex joining once the 1080p
// is fixed sends it straight to the Admin without marking it bad.
func TestJoiningAReport(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w, subs, ada := subtitled(t)
		sam, noor, alex := w.Member(t, "Sam", nil), w.Member(t, "Noor", nil), w.Member(t, "Alex", nil)
		hd, uhd := subs.Heat.Files[0], subs.Heat.Files[1]
		w.Played(t, sam, hd, time.Now().Add(-time.Hour))

		filed(t, w, sam, subs.Heat.Ask("out_of_sync"))
		refused(t, w.Report(t, sam, subs.Heat.Ask("bad_text")), http.StatusConflict, "already_reported")
		filed(t, w, noor, subs.Heat.Ask("wrong_language"))
		for _, tc := range []struct {
			f    requeststest.SubtitledFile
			rows []string
		}{{hd, []string{"searching"}}, {uhd, []string{"searching"}}} {
			if got := w.ReportRows(t, tc.f); !slices.Equal(got, tc.rows) {
				t.Errorf("after Noor joined, %s's report rows are %q, want %q", tc.f.Path, got, tc.rows)
			}
		}
		markedBad(t, w, ada, 2, "after Noor joined")

		w.RunSubtitleSearch(t)
		exec(t, w, `UPDATE subtitles_report_file SET state = 'fixed', earlier_attempt = NULL WHERE file_id = ?`, uuidOf(t, hd.ID))
		sidecars := w.Sidecars(t, hd)
		filed(t, w, alex, subs.Heat.Ask("bad_text"))
		if got := w.ReportRows(t, hd); !slices.Equal(got, []string{"stuck reported_again"}) {
			t.Errorf("after Alex joined, the fixed 1080p's report rows are %q, want stuck reported_again", got)
		}
		if got := w.Sidecars(t, hd); !slices.Equal(got, sidecars) {
			t.Errorf("after Alex joined, beside the 1080p sit %q, want %q as before", got, sidecars)
		}
		markedBad(t, w, ada, 2, "after Alex joined")
		if got := count(w.Kinds(t, ada), "subtitle_report"); got != 3 {
			t.Errorf("History holds %d subtitle reports, want Sam's, Noor's and Alex's", got)
		}
	})
}

type memberSubtitles struct {
	Items []struct {
		Key       string `json:"key"`
		Languages []struct {
			Language string `json:"language"`
			Forced   bool   `json:"forced"`
			Reported bool   `json:"reported"`
		} `json:"languages"`
	} `json:"items"`
	Left   *int64     `json:"left"`
	Resets *time.Time `json:"resets"`
	Off    bool       `json:"off"`
}

func memberRead(t *testing.T, w *requeststest.World, as requeststest.Person, sw requeststest.SubtitledWork) memberSubtitles {
	t.Helper()
	return requeststest.Decode[memberSubtitles](t, w.MemberSubtitles(t, as, sw), http.StatusOK)
}

func reportsPerDay(t *testing.T, w *requeststest.World, n int) {
	t.Helper()
	if a := w.Keyed(t, http.MethodPatch, "/api/v1/subtitles/settings", map[string]any{"values": map[string]int{"subtitles.reportsPerDay": n}}); a.Status != http.StatusOK {
		t.Fatalf("setting subtitle reports per day to %d = %d %s, want 200", n, a.Status, a.Body)
	}
}

// TestTheDailyLimit gives each Member two reports a day: Sam's third is
// refused until the Controller's next midnight, while his join and Ada's
// reports cost nothing. With None, no Member files or joins, and Ada
// still does.
func TestTheDailyLimit(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w, subs, ada := subtitled(t)
		sam, noor := w.Member(t, "Sam", nil), w.Member(t, "Noor", nil)
		reportsPerDay(t, w, 2)

		filed(t, w, noor, subs.Heat.Ask("bad_text"))
		filed(t, w, sam, subs.Ronin.Ask("wrong_language"))
		filed(t, w, sam, subs.Heat.Ask("out_of_sync"))
		filed(t, w, sam, subs.Thief.Ask("bad_text"))
		a := w.Report(t, sam, subs.Severance.Ask("missing"))
		refused(t, a, http.StatusTooManyRequests, "report_limit")
		limit := requeststest.Decode[struct {
			Limit  int64     `json:"limit"`
			Resets time.Time `json:"resets"`
		}](t, requeststest.Answer{Status: http.StatusOK, Body: a.Body}, http.StatusOK)
		read := memberRead(t, w, sam, subs.Severance)
		if limit.Limit != 2 || read.Left == nil || *read.Left != 0 || read.Resets == nil || !read.Resets.Equal(limit.Resets) {
			t.Fatalf("at his limit Sam reads %d left until %v, refused at %d until %v, want 0 left, a limit of 2 and one reset", deref(read.Left), read.Resets, limit.Limit, limit.Resets)
		}
		if until := time.Until(limit.Resets); until <= 0 || until > 24*time.Hour || limit.Resets.Hour() != 0 || limit.Resets.Minute() != 0 {
			t.Fatalf("Sam's reports reset at %v, %v from now, want the next midnight in the Controller's time zone", limit.Resets, until)
		}
		filed(t, w, ada, subs.Severance.Ask("missing"))
		if read := memberRead(t, w, ada, subs.Severance); read.Left != nil || read.Resets != nil {
			t.Errorf("Ada reads %v left until %v, want null for an Admin", read.Left, read.Resets)
		}

		reportsPerDay(t, w, 0)
		refused(t, w.Report(t, noor, subs.Severance.Ask("bad_text")), http.StatusConflict, "reports_off")
		if read := memberRead(t, w, noor, subs.Severance); !read.Off {
			t.Error("with None Noor reads reports on, want off")
		}
		closeFixed(t, w, subs.Ronin)
		filed(t, w, ada, subs.Ronin.Ask("missing"))
	})
}

func deref(n *int64) int64 {
	if n == nil {
		return -1
	}
	return *n
}

// TestOutOfSyncTakesThePlayedFile has Sam play Heat's 1080p: his Out of
// sync report takes it alone, and Alex's, who played nothing, takes both
// files.
func TestOutOfSyncTakesThePlayedFile(t *testing.T) {
	for _, tc := range []struct {
		name  string
		filer string
		rows  []string
	}{
		{"the filer played the 1080p", "Sam", []string{"searching", ""}},
		{"only another Member played", "Alex", []string{"searching", "searching"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				w, subs, _ := subtitled(t)
				sam := w.Member(t, "Sam", nil)
				filer := sam
				if tc.filer != sam.Name {
					filer = w.Member(t, tc.filer, nil)
				}
				w.Played(t, sam, subs.Heat.Files[0], time.Now().Add(-time.Hour))
				filed(t, w, filer, subs.Heat.Ask("out_of_sync"))
				var rows []string
				for _, f := range subs.Heat.Files {
					rows = append(rows, strings.Join(w.ReportRows(t, f), ","))
				}
				if !slices.Equal(rows, tc.rows) {
					t.Fatalf("Heat's 1080p and 2160p report rows are %q, want %q", rows, tc.rows)
				}
			})
		})
	}
}

// TestASiblingOfAMarkedBadSubtitleIsSkipped copies Heat's 1080p subtitle
// to its 2160p, then has Sam report the 1080p: its search skips the copy
// of the subtitle Sam reported and takes SubSource's instead.
func TestASiblingOfAMarkedBadSubtitleIsSkipped(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w, subs, _ := subtitled(t)
		hd, uhd := subs.Heat.Files[0], subs.Heat.Files[1]
		if a := w.Keyed(t, http.MethodPost, "/api/v1/files/"+uhd.ID+"/subtitles/en/mark-bad", nil); a.Status != http.StatusAccepted {
			t.Fatalf("marking the 2160p's subtitle bad = %d %s, want 202", a.Status, a.Body)
		}
		w.RunSubtitleSearch(t)
		if got := w.English(t, subs.Heat, uhd); got != "met sibling" {
			t.Fatalf("the 2160p's English reads %s, want met by the 1080p's copy", got)
		}
		sam := w.Member(t, "Sam", nil)
		w.Played(t, sam, hd, time.Now().Add(-time.Hour))
		filed(t, w, sam, subs.Heat.Ask("out_of_sync"))
		w.RunSubtitleSearch(t)
		if got := w.English(t, subs.Heat, hd); got != "met provider subsource" {
			t.Fatalf("after Sam's report the 1080p's English reads %s, want SubSource's, not the copy of the subtitle he reported", got)
		}
	})
}

var uuid = regexp.MustCompile(`[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`)

// TestNoMemberAnswerLeaks has Sam and Noor report Heat with notes and read
// it, refused and answered: no Member answer or event carries the other's
// name or note, or any id.
func TestNoMemberAnswerLeaks(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w, subs, _ := subtitled(t)
		sam, noor := w.Member(t, "Sam Okoro", nil), w.Member(t, "Noor Haddad", nil)
		heard := map[string]func() []string{sam.Name: w.MyReportsChanged(t, sam), noor.Name: w.MyReportsChanged(t, noor)}
		notes := map[string]string{sam.Name: "drifts after the first hour", noor.Name: "the lines are French"}
		answers := map[string][]string{}
		for _, p := range []requeststest.Person{sam, noor, sam} {
			ask := subs.Heat.Ask("out_of_sync")
			ask.Note = notes[p.Name]
			answers[p.Name] = append(answers[p.Name], w.Report(t, p, ask).Body, w.MemberSubtitles(t, p, subs.Heat).Body)
		}
		reportsPerDay(t, w, 1)
		answers[noor.Name] = append(answers[noor.Name], w.Report(t, noor, subs.Ronin.Ask("bad_text")).Body, w.Report(t, noor, subs.Thief.Ask("bad_text")).Body)
		leaks(t, sam.Name, append(answers[sam.Name], heard[sam.Name]()...), noor.Name, notes[noor.Name])
		leaks(t, noor.Name, append(answers[noor.Name], heard[noor.Name]()...), sam.Name, notes[sam.Name])
	})
}

// leaks fails for each body who read that holds a word of others or an id.
func leaks(t *testing.T, who string, bodies []string, others ...string) {
	t.Helper()
	for _, body := range bodies {
		for _, leak := range others {
			if strings.Contains(body, leak) {
				t.Errorf("%s read %q, which names %q", who, body, leak)
			}
		}
		if id := uuid.FindString(body); id != "" {
			t.Errorf("%s read %q, which holds the id %s", who, body, id)
		}
	}
}

// TestTheMemberReadAnswersWhatAFileWants wants English and forced
// English: each Work lists English, which a provider's subtitle, an
// upload, a text track or nothing meets, and never forced English, which
// English covers. A report shows only to the Member on it.
func TestTheMemberReadAnswersWhatAFileWants(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w, subs, ada := subtitled(t)
		w.WantSubtitles(t, "en", "en-forced")
		sam, noor := w.Member(t, "Sam", nil), w.Member(t, "Noor", nil)
		filed(t, w, sam, subs.Ronin.Ask("bad_text"))
		for _, tc := range []struct {
			who      requeststest.Person
			work     requeststest.SubtitledWork
			reported bool
		}{
			{sam, subs.Heat, false},
			{sam, subs.Ronin, true},
			{noor, subs.Ronin, false},
			{sam, subs.Thief, false},
			{sam, subs.Severance, false},
			{ada, subs.Ronin, false},
		} {
			read := memberRead(t, w, tc.who, tc.work)
			var got []string
			for _, it := range read.Items {
				for _, l := range it.Languages {
					got = append(got, it.Key+" "+l.Language+" forced="+word(l.Forced)+" reported="+word(l.Reported))
				}
			}
			want := []string{tc.work.Item + " en forced=false reported=" + word(tc.reported)}
			if !slices.Equal(got, want) {
				t.Errorf("%s reads %s as %q, want %q", tc.who.Name, tc.work.Label, got, want)
			}
			if admin := tc.who == ada; admin != (read.Left == nil) {
				t.Errorf("%s reads %v reports left, want null only for an Admin", tc.who.Name, read.Left)
			}
		}
		gone := subs.Ronin
		gone.Key = "1"
		refused(t, w.MemberSubtitles(t, sam, gone), http.StatusNotFound, "not_found")
	})
}

func word(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

// TestAReportThatOpensStuckReadsOneClock files a report that goes straight
// to Needs you, a text track meeting the want, under a clock that moves on
// at every read: the Write reads the time once, so it needs you no earlier
// than it opened.
func TestAReportThatOpensStuckReadsOneClock(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w, o := serve(t)
		var ticks atomic.Int64
		w.Clock = func() time.Time { return time.Now().Add(time.Duration(ticks.Add(1)) * time.Microsecond) }
		w.Restart()
		p := w.Profile("Films", subtitlestest.Wanted(t, "en", false, targets.Allow, targets.Always))
		m := media.Record{Video: media.Video{Width: 1920, Height: 1080}, Audio: []media.Audio{{Codec: "eac3", Channels: 6, Language: "fr"}}}
		m.Subtitles = []media.Subtitle{{Codec: "subrip", Language: "en"}}
		tree := w.Work("film", p)
		w.Place(tree, "Film/Film.mkv", m)
		w.Settle()
		ask := fmt.Sprintf(`{"contentType":%q,"workKey":%q,"itemKey":%q,"language":"en","forced":false,"problem":"out_of_sync"}`, contenttypetest.ID, tree.Key, tree.Items[0].Key)
		if code, got := o.CallSignedIn(t, http.MethodPost, "/api/v1/account/subtitles/reports", ask); code != http.StatusOK {
			t.Fatalf("Ada reporting a text track = %d %s, want 200", code, got)
		}
	})
}
