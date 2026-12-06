package subtitlesapi_test

import (
	"encoding/json"
	"net/http"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/jatassi/slipstream/internal/requests/requeststest"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/subtitles"
)

var everyProvider = []string{"subdl", "subsource", "gestdown"}

// resolved is as's Subtitle report resolved notices.
func resolved(t *testing.T, w *requeststest.World, as requeststest.Person) []requeststest.Notification {
	t.Helper()
	return slices.DeleteFunc(w.Notices(t, as), func(n requeststest.Notification) bool { return n.Event != string(subtitles.SubtitleReportResolved) })
}

// rowsBecome advances the clock until f's open report rows read want,
// failing after ten minutes.
func rowsBecome(t *testing.T, w *requeststest.World, f requeststest.SubtitledFile, want ...string) {
	t.Helper()
	var got []string
	for range 600 {
		if got = w.ReportRows(t, f); slices.Equal(got, want) {
			return
		}
		w.Advance(time.Second)
	}
	t.Fatalf("after ten minutes %s's report rows read %v, want %v", f.Path, got, want)
}

// seriesWant has the series Profile want only languages.
func seriesWant(t *testing.T, w *requeststest.World, languages ...string) {
	t.Helper()
	wanted := make([]map[string]any, len(languages))
	for i, l := range languages {
		wanted[i] = map[string]any{"language": l, "forced": false, "hearingImpaired": "allow", "audio": "always"}
	}
	for _, p := range requeststest.Decode[struct {
		Profiles []map[string]json.RawMessage `json:"profiles"`
	}](t, w.Keyed(t, http.MethodGet, "/api/v1/profiles", nil), http.StatusOK).Profiles {
		if string(p["contentType"]) != `"series"` {
			continue
		}
		var id string
		if err := json.Unmarshal(p["id"], &id); err != nil {
			t.Fatal(err)
		}
		body := map[string]any{"name": p["name"], "contentType": p["contentType"], "targets": p["targets"], "editions": p["editions"], "languages": wanted}
		if a := w.Keyed(t, http.MethodPut, "/api/v1/profiles/"+id+"?confirm=0&confirmSubtitles=0", body); a.Status != http.StatusOK {
			t.Fatalf("wanting %v on the series Profile = %d %s, want 200", languages, a.Status, a.Body)
		}
	}
}

func TestAReportClosesWhenItsWorkLeaves(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w, subs, ada, sam := searchLibrary(t)
		noor := w.Member(t, "Noor Haddad", nil)
		failing(t, w, http.StatusServiceUnavailable, everyProvider...)
		reportAs(t, w, sam, subs.Heat, "out_of_sync")
		reportAs(t, w, noor, subs.Heat, "wrong_language")
		heard := w.MyReportsChanged(t, sam)
		del := w.Call(t, ada, http.MethodPost, "/api/v1/works/delete", map[string]any{"workIds": []string{subs.Heat.ID}, "files": "delete"})
		if del.Status != http.StatusOK {
			t.Fatalf("Ada deleting Heat = %d %s, want 200", del.Status, del.Body)
		}
		w.Settled(t)
		for _, p := range []requeststest.Person{sam, noor} {
			if got := resolved(t, w, p); len(got) != 1 {
				t.Fatalf("%s's resolved notices are %+v, want one", p.Name, got)
			}
		}
		if n := entries(w.History(t), string(subtitles.SubtitleReportResolved)); n != 1 {
			t.Fatalf("History holds %d Subtitle report resolved, want 1", n)
		}
		if got := heard(); len(got) == 0 {
			t.Fatal("Sam heard no subtitles.my-reports-changed when the report closed")
		}
	})
}

func TestTheAdminClosesAReport(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w, subs, ada, sam := searchLibrary(t)
		noor := w.Member(t, "Noor Haddad", nil)
		episode := subs.Severance.Files[0]
		for _, p := range []requeststest.Person{sam, noor, ada} {
			reportAs(t, w, p, subs.Severance, "missing")
		}
		w.RunSubtitleSearch(t)
		var id storage.UUID
		libraryRow(t, w, `SELECT id FROM subtitles_report WHERE closed_at IS NULL`, nil, &id)
		const note = "No English release exists yet"
		if a := w.CloseReport(t, ada, id.String(), note); a.Status != http.StatusNoContent {
			t.Fatalf("Ada closing the report = %d %s, want 204", a.Status, a.Body)
		}
		w.Settled(t)
		for _, p := range []requeststest.Person{sam, noor} {
			if got := resolved(t, w, p); len(got) != 1 || got[0].Line != note {
				t.Fatalf("%s's resolved notices are %+v, want one carrying Ada's note", p.Name, got)
			}
		}
		if got := resolved(t, w, ada); len(got) != 0 {
			t.Fatalf("Ada, who closed the report, has resolved notices %+v, want none", got)
		}
		if got := w.ReportRows(t, episode); len(got) != 0 {
			t.Fatalf("the closed report still holds %s: %v", episode.Path, got)
		}
		if s := searchedOf(t, w, episode); s.priority != "" {
			t.Fatalf("after the close the episode's want is at priority %q, want none", s.priority)
		}
		refused(t, w.CloseReport(t, ada, id.String(), ""), http.StatusConflict, "subtitle_report_closed")
		refused(t, w.CloseReport(t, ada, storage.NewUUID().String(), ""), http.StatusNotFound, "subtitle_report_not_found")
	})
}

func TestAWantThatLeavesSticksTheReport(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w, subs, ada, sam := searchLibrary(t)
		thief := subs.Thief.Files[0]
		track := "/api/v1/files/" + thief.ID + "/subtitles/tracks/0/ignored"
		if a := w.Call(t, ada, http.MethodPut, track, nil); a.Status != http.StatusNoContent {
			t.Fatalf("Ada not counting Thief's track = %d %s, want 204", a.Status, a.Body)
		}
		failing(t, w, http.StatusServiceUnavailable, everyProvider...)
		reportAs(t, w, sam, subs.Thief, "missing")
		rowsBecome(t, w, thief, "searching")
		if a := w.Call(t, ada, http.MethodDelete, track, nil); a.Status != http.StatusNoContent {
			t.Fatalf("Ada counting Thief's track again = %d %s, want 204", a.Status, a.Body)
		}
		rowsBecome(t, w, thief, "stuck")

		episode := subs.Severance.Files[0]
		reportAs(t, w, sam, subs.Severance, "missing")
		rowsBecome(t, w, episode, "searching")
		seriesWant(t, w)
		rowsBecome(t, w, episode, "stuck not_wanted")
		seriesWant(t, w, "en")
		rowsBecome(t, w, episode, "searching")
	})
}
