package subtitlesapi_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/jatassi/slipstream/fakes/scenario"
	"github.com/jatassi/slipstream/internal/history/entry"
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

// eventually advances the clock a second at a time until cond holds,
// failing after ten minutes.
func eventually(t *testing.T, w *requeststest.World, what string, cond func() bool) {
	t.Helper()
	for range 600 {
		if cond() {
			return
		}
		w.Advance(time.Second)
	}
	t.Fatalf("after ten minutes %s still doesn't hold", what)
}

// words is the words of History's entries of kind, newest first.
func words(t *testing.T, w *requeststest.World, kind entry.Kind) []string {
	t.Helper()
	page := requeststest.Decode[struct {
		Entries []struct {
			Kind  entry.Kind `json:"kind"`
			Words string     `json:"words"`
		} `json:"entries"`
	}](t, w.Keyed(t, http.MethodGet, "/api/v1/history", nil), http.StatusOK)
	var out []string
	for _, e := range page.Entries {
		if e.Kind == kind {
			out = append(out, e.Words)
		}
	}
	return out
}

// namesEpisode checks that History holds entries of each kind and that
// each names the episode by code.
func namesEpisode(t *testing.T, w *requeststest.World, code string, kinds ...entry.Kind) {
	t.Helper()
	for _, kind := range kinds {
		got := words(t, w, kind)
		if len(got) == 0 {
			t.Errorf("History holds no %s entry", kind)
		}
		for _, g := range got {
			if !strings.Contains(g, code) {
				t.Errorf("History's %s entry reads %q, want it to name %s", kind, g, code)
			}
		}
	}
}

func rowsBecome(t *testing.T, w *requeststest.World, f requeststest.SubtitledFile, want ...string) {
	t.Helper()
	eventually(t, w, fmt.Sprintf("%s's report rows read %v", f.Path, want), func() bool { return slices.Equal(w.ReportRows(t, f), want) })
}

// profileWants has the Profile of sw's Content Type want only languages.
func profileWants(t *testing.T, w *requeststest.World, sw requeststest.SubtitledWork, languages ...string) {
	t.Helper()
	wanted := make([]map[string]any, len(languages))
	for i, l := range languages {
		wanted[i] = map[string]any{"language": l, "forced": false, "hearingImpaired": "allow", "audio": "always"}
	}
	for _, p := range requeststest.Decode[struct {
		Profiles []map[string]json.RawMessage `json:"profiles"`
	}](t, w.Keyed(t, http.MethodGet, "/api/v1/profiles", nil), http.StatusOK).Profiles {
		if string(p["contentType"]) != strconv.Quote(sw.ContentType) {
			continue
		}
		var id string
		if err := json.Unmarshal(p["id"], &id); err != nil {
			t.Fatal(err)
		}
		body := map[string]any{"name": p["name"], "contentType": p["contentType"], "targets": p["targets"], "editions": p["editions"], "languages": wanted}
		if a := w.Keyed(t, http.MethodPut, "/api/v1/profiles/"+id+"?confirm=0&confirmSubtitles=0", body); a.Status != http.StatusOK {
			t.Fatalf("wanting %v on %s's Profile = %d %s, want 200", languages, sw.Label, a.Status, a.Body)
		}
	}
}

// upgrades puts other releases of Heat's 1080p and 2160p files and of
// Ronin's file, each speaking as the file it upgrades, in a folder no root
// names, one folder each.
func upgrades(s *scenario.Scenario) {
	hd := scenario.MediaVideo{Width: 1920, Height: 1080, Seconds: 1, HDR: "sdr"}
	uhd := scenario.MediaVideo{Width: 3840, Height: 2160, Seconds: 1, HDR: "sdr"}
	speech := func(seed uint64) []scenario.MediaAudio {
		return []scenario.MediaAudio{{Codec: "pcm_s16le", Channels: 1, Language: "eng", Default: true, Speech: &scenario.MediaSpeech{Seed: seed, Density: 0.4, Length: scenario.MinSpeech}}}
	}
	var fs []scenario.MediaFile
	for _, f := range []struct {
		release string
		video   scenario.MediaVideo
		seed    uint64
	}{
		{heatHD, hd, 51},
		{heatUHD, uhd, 51},
		{roninHD, hd, 52},
	} {
		fs = append(fs, scenario.MediaFile{Path: f.release + "/" + f.release + ".mkv", Video: f.video, Audio: speech(f.seed)})
	}
	s.Library.Folders = append(s.Library.Folders, scenario.LibraryFolder{Folder: "upgrades", Files: fs})
}

const (
	heatHD  = "Heat.1995.1080p.WEB-DL.H264-RPK"
	heatUHD = "Heat.1995.2160p.WEB-DL.H265-RPK"
	roninHD = "Ronin.1998.1080p.WEB-DL.H264-RPK"
)

type importFile struct {
	Position int           `json:"position"`
	Outcome  string        `json:"outcome"`
	FileID   string        `json:"fileId"`
	Forces   []importForce `json:"forces"`
}

type importForce struct {
	Cell    json.RawMessage `json:"cell"`
	Deletes []string        `json:"deletes"`
}

// upgrade copies release from the upgrades folder to the Controller's
// download folder, imports it by hand and forces it into the Target old
// fills, which dooms old with release as its replacer. It answers
// release's file once old is gone.
func upgrade(t *testing.T, w *requeststest.World, old requeststest.SubtitledFile, release string) requeststest.SubtitledFile {
	t.Helper()
	var root, rel string
	var node storage.UUID
	libraryRow(t, w, `SELECT r.path, r.node_id, f.path FROM files_file f JOIN roots_root r ON r.id = f.root_id WHERE f.id = ?`, []any{fileID(t, old)}, &root, &node, &rel)
	b, err := os.ReadFile(filepath.Join(filepath.Dir(root), "upgrades", release, release+".mkv"))
	if err != nil {
		t.Fatal(err)
	}
	folder := filepath.Join(w.API().Node("home").DataDir, "downloads", "upgrades", release)
	if err := os.MkdirAll(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, release+".mkv"), b, 0o600); err != nil {
		t.Fatal(err)
	}
	opened := requeststest.Decode[struct {
		Imports []struct {
			ID string `json:"id"`
		} `json:"imports"`
	}](t, w.Keyed(t, http.MethodPost, "/api/v1/imports", map[string]string{"nodeId": node.String(), "folder": folder}), http.StatusCreated)
	if len(opened.Imports) != 1 {
		t.Fatalf("importing %s opened %d Imports, want 1", release, len(opened.Imports))
	}
	at := "/api/v1/imports/" + opened.Imports[0].ID
	file := func() importFile {
		fs := requeststest.Decode[struct {
			Files []importFile `json:"files"`
		}](t, w.Keyed(t, http.MethodGet, at, nil), http.StatusOK).Files
		if len(fs) != 1 {
			t.Fatalf("the Import of %s holds %d files, want 1", release, len(fs))
		}
		return fs[0]
	}
	var f importFile
	eventually(t, w, release+" waits for the Admin", func() bool { f = file(); return f.Outcome == "waiting" })
	i := slices.IndexFunc(f.Forces, func(o importForce) bool { return slices.Equal(o.Deletes, []string{rel}) })
	if i < 0 {
		t.Fatalf("%s can't be forced into the Target %s fills: %+v", release, rel, f.Forces)
	}
	force := map[string]any{"action": "force", "cell": f.Forces[i].Cell}
	if a := w.Keyed(t, http.MethodPost, at+"/files/"+strconv.Itoa(f.Position), force); a.Status != http.StatusOK {
		t.Fatalf("forcing %s = %d %s, want 200", release, a.Status, a.Body)
	}
	if a := w.Keyed(t, http.MethodPost, "/api/v1/imports/confirm", map[string][]string{"importIds": {opened.Imports[0].ID}}); a.Status != http.StatusOK {
		t.Fatalf("confirming %s = %d %s, want 200", release, a.Status, a.Body)
	}
	eventually(t, w, release+" replaces "+old.Path, func() bool {
		var left int
		libraryRow(t, w, `SELECT count(*) FROM files_file WHERE id = ?`, []any{fileID(t, old)}, &left)
		f = file()
		return f.FileID != "" && left == 0
	})
	made := requeststest.SubtitledFile{ID: f.FileID}
	libraryRow(t, w, `SELECT path FROM files_file WHERE id = ?`, []any{fileID(t, made)}, &rel)
	made.Path = filepath.Base(root) + "/" + rel
	return made
}

// TestAReportFollowsItsFile has Sam report Heat's 1080p he played and Noor
// join for its 2160p, each marking its file's subtitle bad, and Sam report
// Ronin's upload. With SubDL down, the 1080p is fixed by SubSource and the
// 2160p, refusing that subtitle and the 1080p's copy of it, is stuck. Then
// each of the three files is upgraded: each row moves to the new file as
// it stood, a carried subtitle fixing none, and once SubDL is back the
// 2160p's replacer takes SubDL's subtitle and the report closes.
func TestAReportFollowsItsFile(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := requeststest.New(t, requeststest.Subtitled(), upgrades)
		subs := w.SubtitleLibrary(t)
		sam := w.Member(t, "Sam Reyes", nil)
		noor := w.Member(t, "Noor Haddad", nil)
		hd, uhd := subs.Heat.Files[0], subs.Heat.Files[1]
		for f, want := range map[requeststest.SubtitledFile]string{hd: "met provider subdl", uhd: "met provider subsource"} {
			if got := w.English(t, subs.Heat, f); got != want {
				t.Fatalf("before any report %s's English reads %q, want %q", f.Path, got, want)
			}
		}
		w.Played(t, sam, hd, time.Now().Add(-time.Hour))
		failing(t, w, http.StatusServiceUnavailable, everyProvider...)
		reportAs(t, w, sam, subs.Heat, "out_of_sync")
		reportAs(t, w, noor, subs.Heat, "wrong_language")
		reportAs(t, w, sam, subs.Ronin, "out_of_sync")
		w.Faults().Clear("subsource")
		rowsBecome(t, w, hd, "fixed")
		rowsBecome(t, w, uhd, "stuck")

		hdNext := upgrade(t, w, hd, heatHD)
		uhdNext := upgrade(t, w, uhd, heatUHD)
		roninNext := upgrade(t, w, subs.Ronin.Files[0], roninHD)
		for _, c := range []struct {
			name     string
			f        requeststest.SubtitledFile
			rows     []string
			sidecars int
		}{
			{"the fixed 1080p's replacer, its subtitle carried over", hdNext, []string{"fixed"}, 1},
			{"the stuck 2160p's replacer", uhdNext, []string{"stuck"}, 0},
			{"Ronin's replacer, its upload carried over", roninNext, []string{"stuck"}, 1},
		} {
			eventually(t, w, c.name+" holds its subtitle files", func() bool { return len(w.Sidecars(t, c.f)) == c.sidecars })
			if got := w.ReportRows(t, c.f); !slices.Equal(got, c.rows) {
				t.Fatalf("%s reads %v, want %v", c.name, got, c.rows)
			}
		}
		if s := searchedOf(t, w, uhdNext); s.priority != "report" {
			t.Fatalf("the 2160p's replacer's English want is at priority %q, want report", s.priority)
		}

		w.Faults().Clear("subdl")
		w.RunSubtitleSearch(t)
		if got := w.English(t, subs.Heat, uhdNext); got != "met provider subdl" {
			t.Fatalf("the 2160p's replacer's English reads %q, want met by SubDL's subtitle, never the one Noor marked bad", got)
		}
		w.Settled(t)
		for _, p := range []requeststest.Person{sam, noor} {
			if got := resolved(t, w, p); len(got) != 1 {
				t.Fatalf("%s's resolved notices are %+v, want one for Heat", p.Name, got)
			}
		}
	})
}

// TestAReportClosesWhenItsWorkLeaves deletes Heat while Sam's report, which
// Noor joined, holds one file stuck and the other fixed, the stuck one
// doomed first. The report closes left, never fixed, and the reports Sam
// opened today still count against his limit.
func TestAReportClosesWhenItsWorkLeaves(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w, subs, ada, sam := searchLibrary(t)
		noor := w.Member(t, "Noor Haddad", nil)
		failing(t, w, http.StatusServiceUnavailable, everyProvider...)
		reportAs(t, w, sam, subs.Heat, "out_of_sync")
		reportAs(t, w, noor, subs.Heat, "wrong_language")
		ids := []storage.UUID{fileID(t, subs.Heat.Files[0]), fileID(t, subs.Heat.Files[1])}
		slices.SortFunc(ids, func(a, b storage.UUID) int { return a.Compare(b) })
		exec(t, w, `UPDATE subtitles_report_file SET state = 'stuck', earlier_attempt = NULL WHERE file_id = ?`, ids[0])
		exec(t, w, `UPDATE subtitles_report_file SET state = 'fixed', earlier_attempt = NULL WHERE file_id = ?`, ids[1])
		left := memberRead(t, w, sam, subs.Ronin).Left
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
		var closed string
		libraryRow(t, w, `SELECT coalesce(closed, 'open') FROM subtitles_report`, nil, &closed)
		if closed != string(subtitles.ClosedLeft) {
			t.Errorf("Heat's report closed %s, want left", closed)
		}
		if got := memberRead(t, w, sam, subs.Ronin).Left; *got != *left {
			t.Errorf("after Heat left, Sam has %d reports left today, want %d as before", *got, *left)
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
		namesEpisode(t, w, "S02E03", subtitles.SubtitleReport, subtitles.SubtitleReportNeedsYou)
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
		profileWants(t, w, subs.Severance)
		rowsBecome(t, w, episode, "stuck not_wanted")
		profileWants(t, w, subs.Severance, "en")
		rowsBecome(t, w, episode, "searching")
	})
}

// TestAnUpgradeKeepsAReportedAgainRow has Sam, with Subtitle search off,
// report the 1080p he played: its report search fixes it with a copy of
// the 2160p's subtitle. Sam reports it again, so it is stuck as reported
// again, and the 1080p is upgraded: its replacer inherits that copy and
// its row stays stuck, with no search replacing the subtitle.
func TestAnUpgradeKeepsAReportedAgainRow(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := requeststest.New(t, requeststest.Subtitled(), upgrades)
		subs := w.SubtitleLibrary(t)
		sam := w.Member(t, "Sam Reyes", nil)
		hd := subs.Heat.Files[0]
		if a := w.Keyed(t, http.MethodPatch, "/api/v1/subtitles/settings", map[string]any{"values": map[string]any{"subtitles.searchOn": false}}); a.Status != http.StatusOK {
			t.Fatalf("turning Subtitle search off = %d %s", a.Status, a.Body)
		}
		w.Played(t, sam, hd, time.Now().Add(-time.Hour))
		reportAs(t, w, sam, subs.Heat, "out_of_sync")
		w.RunSubtitleSearch(t)
		reportAs(t, w, sam, subs.Heat, "out_of_sync")
		rowsBecome(t, w, hd, "stuck reported_again")

		hdNext := upgrade(t, w, hd, heatHD)
		eventually(t, w, "the 1080p's replacer holds its subtitle file", func() bool { return len(w.Sidecars(t, hdNext)) == 1 })
		w.RunSubtitleSearch(t)
		w.Settled(t)
		if got := w.ReportRows(t, hdNext); !slices.Equal(got, []string{"stuck reported_again"}) {
			t.Fatalf("the 1080p's replacer reads %v, want stuck reported_again", got)
		}
		if got := w.English(t, subs.Heat, hdNext); got != "met sibling" {
			t.Fatalf("the 1080p's replacer's English reads %q, want met by the copy it inherited", got)
		}
	})
}
