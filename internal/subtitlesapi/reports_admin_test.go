package subtitlesapi_test

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/jatassi/slipstream/internal/requests/requeststest"
)

type adminReport struct {
	ID                   string  `json:"id"`
	Code                 string  `json:"code"`
	Language             string  `json:"language"`
	Stage                string  `json:"stage"`
	StuckFile            *string `json:"stuckFile"`
	Reason               *string `json:"reason"`
	ReplacedAfterSeconds *int64  `json:"replacedAfterSeconds"`
	Files                int     `json:"files"`
	Reporters            []struct {
		Name    *string   `json:"name"`
		Problem string    `json:"problem"`
		Note    *string   `json:"note"`
		At      time.Time `json:"at"`
		Opened  bool      `json:"opened"`
	} `json:"reporters"`
}

type adminWork struct {
	Files []struct {
		FileID string `json:"fileId"`
		Wants  []struct {
			Want   string `json:"want"`
			Report *struct {
				ID     string  `json:"id"`
				State  string  `json:"state"`
				Reason *string `json:"reason"`
			} `json:"report"`
		} `json:"wants"`
	} `json:"files"`
	Reports []adminReport `json:"reports"`
}

func or(s *string) string {
	if s == nil {
		return "-"
	}
	return *s
}

// reportsOf is each open report on sw as Ada reads it, one line each, and
// each of its files' English want's report.
func reportsOf(t *testing.T, w *requeststest.World, ada requeststest.Person, sw requeststest.SubtitledWork) (reports, wants []string, read adminWork) {
	t.Helper()
	read = requeststest.Decode[adminWork](t, w.Call(t, ada, http.MethodGet, "/api/v1/works/"+sw.ID+"/subtitles", nil), http.StatusOK)
	for _, r := range read.Reports {
		var line strings.Builder
		fmt.Fprintf(&line, "%s %s %q stuck=%s reason=%s files=%d", r.Language, r.Stage, r.Code, or(r.StuckFile), or(r.Reason), r.Files)
		for _, p := range r.Reporters {
			fmt.Fprintf(&line, " | %s %s %s opened=%t", or(p.Name), p.Problem, or(p.Note), p.Opened)
		}
		reports = append(reports, line.String())
	}
	for _, f := range read.Files {
		for _, x := range f.Wants {
			if x.Want != "en" || x.Report == nil {
				continue
			}
			i := slices.IndexFunc(read.Reports, func(r adminReport) bool { return r.ID == x.Report.ID })
			wants = append(wants, fmt.Sprintf("%s report=%d %s %s", f.FileID, i, x.Report.State, or(x.Report.Reason)))
		}
	}
	return reports, wants, read
}

type shellReports struct {
	SubtitleReports struct {
		Waiting int     `json:"waiting"`
		Work    *string `json:"work"`
	} `json:"subtitleReports"`
}

func waitingOf(t *testing.T, w *requeststest.World, ada requeststest.Person) string {
	t.Helper()
	c := requeststest.Decode[shellReports](t, w.Call(t, ada, http.MethodGet, "/api/v1/counts", nil), http.StatusOK).SubtitleReports
	return fmt.Sprintf("%d %s", c.Waiting, or(c.Work))
}

type libraryMarks struct {
	Rows []struct {
		ID             string `json:"id"`
		NeedsYou       int    `json:"needsYou"`
		SubtitleReport bool   `json:"subtitleReport"`
	} `json:"rows"`
}

// libraryOf is each Work's Library row as "reported needsYou", by id.
func libraryOf(t *testing.T, w *requeststest.World, ada requeststest.Person) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, r := range requeststest.Decode[libraryMarks](t, w.Call(t, ada, http.MethodGet, "/api/v1/library", nil), http.StatusOK).Rows {
		out[r.ID] = fmt.Sprintf("%t %d", r.SubtitleReport, r.NeedsYou)
	}
	return out
}

func TestTheAdminSeesEachReport(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w, subs, ada, sam := searchLibrary(t)
		noor := w.Member(t, "Noor Haddad", nil)
		upload, episode := subs.Ronin.Files[0], subs.Severance.Files[0]
		before := libraryOf(t, w, ada)

		late := subs.Ronin.Ask("out_of_sync")
		late.Note = "Lines come late"
		if a := w.Report(t, sam, late); a.Status != http.StatusOK {
			t.Fatalf("Sam reporting Ronin = %d %s", a.Status, a.Body)
		}
		w.Settled(t)
		if got, want := waitingOf(t, w, ada), "1 "+subs.Ronin.ID; got != want {
			t.Fatalf("with Ronin's report in Needs you the shell counts %s, want %s", got, want)
		}
		reportAs(t, w, noor, subs.Ronin, "wrong_language")
		reportAs(t, w, sam, subs.Heat, "out_of_sync")
		reportAs(t, w, sam, subs.Severance, "missing")
		w.Settled(t)
		searching := "en searching \"\" stuck=- reason=- files=2 | Sam Reyes out_of_sync - opened=true"
		if got, wants, _ := reportsOf(t, w, ada, subs.Heat); !slices.Equal(got, []string{searching}) || len(wants) != 2 {
			t.Fatalf("Heat's reports read %q with wants %q, want %q held on both files", got, wants, searching)
		}

		w.RunSubtitleSearch(t)
		w.Settled(t)
		seesReports(t, w, ada, []adminCase{
			{subs.Ronin, []string{"en needs_you \"\" stuck=" + upload.ID + " reason=- files=1 | Sam Reyes out_of_sync Lines come late opened=true | Noor Haddad wrong_language - opened=false"},
				[]string{upload.ID + " report=0 stuck -"}},
			{subs.Severance, []string{"en needs_you \"S02E03\" stuck=" + episode.ID + " reason=- files=1 | Sam Reyes missing - opened=true"},
				[]string{episode.ID + " report=0 stuck -"}},
			{subs.Heat, nil, nil},
		})
		if got := waitingOf(t, w, ada); got != "2 -" {
			t.Errorf("with two reports in Needs you the shell counts %s, want 2 and no Work", got)
		}
		seesLibrary(t, before, libraryOf(t, w, ada), []libraryCase{{subs.Ronin, true}, {subs.Severance, true}, {subs.Heat, false}})
		if triedBy := triedBefore(t, w, ada, subs.Heat.Files[1]); !slices.Contains(triedBy, "marked_bad Sam Reyes") {
			t.Errorf("Heat's candidates were tried %q, want one marked bad by Sam Reyes", triedBy)
		}

		seesReportedAgain(t, w, ada, noor, subs.Heat)
		closeEvery(t, w, ada, subs.Ronin, subs.Severance, subs.Heat)
		if got := waitingOf(t, w, ada); got != "0 -" {
			t.Errorf("with every report closed the shell counts %s, want 0", got)
		}
		if got := libraryOf(t, w, ada)[subs.Ronin.ID]; strings.HasPrefix(got, "true") {
			t.Errorf("with Ronin's report closed its Library row reads %q, want no report", got)
		}
	})
}

func closeEvery(t *testing.T, w *requeststest.World, ada requeststest.Person, sws ...requeststest.SubtitledWork) {
	t.Helper()
	for _, sw := range sws {
		_, _, read := reportsOf(t, w, ada, sw)
		for _, r := range read.Reports {
			if a := w.CloseReport(t, ada, r.ID, ""); a.Status != http.StatusNoContent {
				t.Fatalf("Ada closing %s's report = %d %s, want 204", sw.Label, a.Status, a.Body)
			}
		}
	}
	w.Settled(t)
}

type adminCase struct {
	work    requeststest.SubtitledWork
	reports []string
	wants   []string
}

func seesReports(t *testing.T, w *requeststest.World, ada requeststest.Person, cases []adminCase) {
	t.Helper()
	for _, c := range cases {
		if got, wants, _ := reportsOf(t, w, ada, c.work); !slices.Equal(got, c.reports) || !slices.Equal(wants, c.wants) {
			t.Errorf("%s's reports read %q with wants %q, want %q with %q", c.work.Label, got, wants, c.reports, c.wants)
		}
	}
}

type libraryCase struct {
	work     requeststest.SubtitledWork
	reported bool
}

// seesLibrary checks each Work's Library row after against before: a
// reported Work is marked and counts once more in Needs you.
func seesLibrary(t *testing.T, before, after map[string]string, cases []libraryCase) {
	t.Helper()
	for _, c := range cases {
		sw, is := c.work, c.reported
		var needs int
		if _, err := fmt.Sscanf(before[sw.ID], "false %d", &needs); err != nil {
			t.Fatalf("before any report %s's Library row reads %q", sw.Label, before[sw.ID])
		}
		if is {
			needs++
		}
		if want := fmt.Sprintf("%t %d", is, needs); after[sw.ID] != want {
			t.Errorf("%s's Library row reads %q, want %q", sw.Label, after[sw.ID], want)
		}
	}
}

// seesReportedAgain has as report sw an hour after its report closed
// fixed, and checks the Admin reads how long after its new subtitles.
func seesReportedAgain(t *testing.T, w *requeststest.World, ada, as requeststest.Person, sw requeststest.SubtitledWork) {
	t.Helper()
	var fixedAt int64
	libraryRow(t, w, `SELECT closed_at FROM subtitles_report WHERE closed = 'fixed'`, nil, &fixedAt)
	w.Advance(time.Hour)
	reportAs(t, w, as, sw, "bad_text")
	w.Settled(t)
	got, _, read := reportsOf(t, w, ada, sw)
	if len(read.Reports) != 1 || read.Reports[0].ReplacedAfterSeconds == nil || len(read.Reports[0].Reporters) != 1 {
		t.Fatalf("%s reported again reads %q, want one report saying how long after its new subtitles", sw.Label, got)
	}
	r := read.Reports[0]
	if want := int64(r.Reporters[0].At.Sub(time.UnixMicro(fixedAt)).Seconds()); *r.ReplacedAfterSeconds != want || r.Stage != "needs_you" || or(r.Reason) != "reported_again" {
		t.Errorf("%s reported again reads %q after %d s, want reported_again in Needs you after %d s", sw.Label, got, *r.ReplacedAfterSeconds, want)
	}
}

// triedBefore is each of f's English candidates' earlier try, as its
// outcome and the Member whose report marked it bad.
func triedBefore(t *testing.T, w *requeststest.World, ada requeststest.Person, f requeststest.SubtitledFile) []string {
	t.Helper()
	want := "/api/v1/files/" + f.ID + "/subtitles/en/candidates"
	search := requeststest.Decode[struct {
		SearchID string `json:"searchId"`
	}](t, w.Call(t, ada, http.MethodPost, want, nil), http.StatusAccepted).SearchID
	type candidates struct {
		State      string `json:"state"`
		Candidates []struct {
			Tried *struct {
				Outcome  string  `json:"outcome"`
				Reporter *string `json:"reporter"`
			} `json:"tried"`
		} `json:"candidates"`
	}
	var c candidates
	w.Settled(t)
	c = requeststest.Decode[candidates](t, w.Call(t, ada, http.MethodGet, want+"/"+search, nil), http.StatusOK)
	if c.State != "done" {
		t.Fatalf("the Manual subtitle search of %s is %s, want done", f.Path, c.State)
	}
	var out []string
	for _, x := range c.Candidates {
		if x.Tried != nil {
			out = append(out, x.Tried.Outcome+" "+or(x.Tried.Reporter))
		}
	}
	return out
}
