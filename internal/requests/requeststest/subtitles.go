package requeststest

import (
	"context"
	"encoding/json"
	"hash/crc32"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/jatassi/slipstream/fakes/scenario"
	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/live"
	"github.com/jatassi/slipstream/internal/mediaservers/mstest"
	"github.com/jatassi/slipstream/internal/storage"
)

// The Works Subtitled puts in the library.
const (
	Heat      = "Heat"
	Ronin     = "Ronin"
	Thief     = "Thief"
	Severance = "Severance"
)

func speech(seed uint64) []scenario.MediaAudio {
	return []scenario.MediaAudio{{Codec: "pcm_s16le", Channels: 1, Language: "eng", Default: true, Speech: &scenario.MediaSpeech{Seed: seed, Density: 0.4, Length: scenario.MinSpeech}}}
}

// Subtitled launches the World with English speech on Heat's 2160p and
// 1080p files, on Ronin's file and on Severance S02E03, under a Films
// Profile whose two Targets each of Heat's files fills. Heat also has a
// 720p file that fills neither, so it is Kept, and Thief's one file has an
// English text track. SubDL and SubSource each list a subtitle that
// follows Heat's speech, and SubDL one that doesn't; nothing is listed for
// the others. Call SubtitleLibrary once the World runs.
func Subtitled() Option {
	return func(s *scenario.Scenario) {
		s.TMDB.Movies = append(s.TMDB.Movies,
			scenario.TMDBMovie{ID: 9000401, IMDbID: "tt9000401", Title: Heat, Released: "1995-12-15", Runtime: 170 * time.Minute},
			scenario.TMDBMovie{ID: 9000402, IMDbID: "tt9000402", Title: Ronin, Released: "1998-09-25", Runtime: 122 * time.Minute},
			scenario.TMDBMovie{ID: 9000403, IMDbID: "tt9000403", Title: Thief, Released: "1981-03-27", Runtime: 123 * time.Minute},
		)
		s.TVDB.Series = append(s.TVDB.Series, scenario.TVDBSeries{
			ID: 9100401, Name: Severance, Status: "continuing", IMDb: "tt9100401",
			Seasons: []scenario.TVDBSeason{{Number: 2, Episodes: []scenario.TVDBEpisode{{ID: 9140203, Number: 3, Name: "Who Is Alive?", Aired: "2025-01-31"}}}},
		})
		hd := scenario.MediaVideo{Width: 1920, Height: 1080, Seconds: 1, HDR: "sdr"}
		s.Library.Folders = append(s.Library.Folders,
			scenario.LibraryFolder{Folder: "movies", Files: []scenario.MediaFile{
				{Path: heat2160, Video: scenario.MediaVideo{Width: 3840, Height: 2160, Seconds: 1, HDR: "sdr"}, Audio: speech(51)},
				{Path: heat1080, Video: hd, Audio: speech(51)},
				{Path: "Heat (1995) {tmdb-9000401}/Heat.1995.720p.WEB-DL.H264-FKW.mkv", Video: scenario.MediaVideo{Width: 1280, Height: 720, Seconds: 1, HDR: "sdr"}, Audio: []scenario.MediaAudio{{Codec: "aac", Channels: 2, Language: "eng"}}},
				{Path: "Ronin (1998) {tmdb-9000402}/Ronin.1998.1080p.WEB-DL.H264-FKW.mkv", Video: hd, Audio: speech(52)},
				{
					Path: "Thief (1981) {tmdb-9000403}/Thief.1981.1080p.WEB-DL.H264-FKW.mkv", Video: hd,
					Audio: []scenario.MediaAudio{{Codec: "aac", Channels: 2, Language: "eng"}}, Subtitles: []scenario.MediaSubtitle{{Language: "eng"}},
				},
			}},
			scenario.LibraryFolder{Folder: "series", Files: []scenario.MediaFile{
				{Path: "Severance [tvdbid-9100401]/Season 02/Severance - S02E03.mkv", Video: hd, Audio: speech(53)},
			}},
		)
		s.Library.Targets = append(s.Library.Targets,
			scenario.LibraryTarget{Name: "UHD", Tiers: [][]scenario.QualityKey{{"webdl-2160p"}}, Cutoff: "webdl-2160p"},
			scenario.LibraryTarget{Name: "HD", Tiers: [][]scenario.QualityKey{{"webdl-1080p"}}, Cutoff: "webdl-1080p"},
		)
		s.Library.Profiles = append(s.Library.Profiles, scenario.LibraryProfile{
			Name: "Films", ContentType: "movie", Default: true, Targets: []scenario.LibraryEntry{{Target: "UHD"}, {Target: "HD"}},
		})
		follows := []string{"movies/" + heat1080}
		s.SubtitleProviders.Catalog = append(s.SubtitleProviders.Catalog,
			scenario.CatalogSubtitle{ID: "heat-subdl", Provider: "subdl", Work: Heat, Language: "en", Release: "Heat.1995.1080p.WEB-DL.H264-OTHER", Sources: follows},
			scenario.CatalogSubtitle{ID: "heat-subsource", Provider: "subsource", Work: Heat, Language: "en", Release: "Heat.1995.2160p.WEB-DL.H265-OTHER", Sources: follows},
			scenario.CatalogSubtitle{ID: "heat-other-speech", Provider: "subdl", Work: Heat, Language: "en", Release: "Heat.1995.720p.WEB-DL.H264-OTHER"},
		)
	}
}

const (
	heat2160 = "Heat (1995) {tmdb-9000401}/Heat.1995.2160p.WEB-DL.H265-FKW.mkv"
	heat1080 = "Heat (1995) {tmdb-9000401}/Heat.1995.1080p.WEB-DL.H264-FKW.mkv"
)

// SubtitledFile is a library file of a Work Subtitled put in the library.
type SubtitledFile struct {
	ID string
	// Path is where it sits under the media dir, '/' separated.
	Path string
}

// SubtitledWork is a Work Subtitled put in the library, with the one Item
// reports name and the files that want English, by path.
type SubtitledWork struct {
	ID, ContentType, Key, Label, Item string
	Files                             []SubtitledFile
}

// Subtitles is the library SubtitleLibrary set up.
type Subtitles struct {
	// Heat's 2160p and 1080p files are met by provider subtitles; its 720p
	// file is Kept, so it isn't among Files.
	Heat SubtitledWork
	// Ronin's file is met by an upload.
	Ronin SubtitledWork
	// Thief's file is met by its text track.
	Thief SubtitledWork
	// Severance's S02E03 is missing English, never searched.
	Severance SubtitledWork
}

// SubtitleLibrary sets up the library Subtitled launched with: SubDL and
// SubSource keyed, English wanted on every Profile, each Work's audio
// scanned, Heat's two files met by a search and Ronin's by an upload kept
// though its timing fails.
func (w *World) SubtitleLibrary(t *testing.T) Subtitles {
	t.Helper()
	for _, p := range []string{"subdl", "subsource"} {
		if a := w.Keyed(t, http.MethodPut, "/api/v1/subtitles/providers/"+p+"/key", map[string]string{"key": "requests-" + p}); a.Status != http.StatusOK {
			t.Fatalf("keying %s = %d %s, want 200", p, a.Status, a.Body)
		}
	}
	w.WantSubtitles(t, "en")
	subs := Subtitles{Heat: w.subtitled(t, Heat, "movies"), Ronin: w.subtitled(t, Ronin, "movies"), Thief: w.subtitled(t, Thief, "movies"), Severance: w.subtitled(t, Severance, "series")}
	for _, f := range subs.Heat.Files {
		if a := w.Keyed(t, http.MethodPost, "/api/v1/files/"+f.ID+"/subtitles/en/search", nil); a.Status != http.StatusAccepted {
			t.Fatalf("searching %s = %d %s, want 202", f.Path, a.Status, a.Body)
		}
	}
	w.RunSubtitleSearch(t)
	for _, f := range subs.Heat.Files {
		if got := w.English(t, subs.Heat, f); !strings.HasPrefix(got, "met provider ") {
			t.Fatalf("after a search %s's English reads %s, want met by a provider's subtitle", f.Path, got)
		}
	}
	w.upload(t, subs.Ronin.Files[0])
	return subs
}

type profiles struct {
	Profiles []map[string]json.RawMessage `json:"profiles"`
}

// WantSubtitles puts wants, each as "en" or "en-forced", on every
// Profile, whatever the audio.
func (w *World) WantSubtitles(t *testing.T, wants ...string) {
	t.Helper()
	languages := make([]map[string]any, len(wants))
	for i, want := range wants {
		l, forced := strings.CutSuffix(want, "-forced")
		languages[i] = map[string]any{"language": l, "forced": forced, "hearingImpaired": "allow", "audio": "always"}
	}
	for _, p := range Decode[profiles](t, w.Keyed(t, http.MethodGet, "/api/v1/profiles", nil), http.StatusOK).Profiles {
		var id string
		if err := json.Unmarshal(p["id"], &id); err != nil {
			t.Fatal(err)
		}
		body := map[string]any{"name": p["name"], "contentType": p["contentType"], "targets": p["targets"], "editions": p["editions"], "languages": languages}
		if a := w.Keyed(t, http.MethodPut, "/api/v1/profiles/"+id+"?confirm=0&confirmSubtitles=0", body); a.Status != http.StatusOK {
			t.Fatalf("wanting %v on Profile %s = %d %s, want 200", wants, id, a.Status, a.Body)
		}
	}
	synctest.Wait()
}

type wantState struct {
	Want  string `json:"want"`
	State struct {
		Kind    string  `json:"kind"`
		Missing *string `json:"missing"`
		Sidecar *struct {
			Source   string  `json:"source"`
			Provider *string `json:"provider"`
		} `json:"sidecar"`
	} `json:"state"`
}

type fileSubtitles struct {
	FileID string      `json:"fileId"`
	Path   string      `json:"path"`
	Wants  []wantState `json:"wants"`
}

func (w *World) fileSubtitles(t *testing.T, work string) []fileSubtitles {
	t.Helper()
	return Decode[struct {
		Files []fileSubtitles `json:"files"`
	}](t, w.Keyed(t, http.MethodGet, "/api/v1/works/"+work+"/subtitles", nil), http.StatusOK).Files
}

// English is f's English want as "kind", "missing <reason>", or "met
// <source>" with the provider of a provider's subtitle, "unwanted" when it
// has none.
func (w *World) English(t *testing.T, work SubtitledWork, f SubtitledFile) string {
	t.Helper()
	for _, fs := range w.fileSubtitles(t, work.ID) {
		if fs.FileID != f.ID {
			continue
		}
		for _, ws := range fs.Wants {
			switch {
			case ws.Want != "en":
			case ws.State.Missing != nil:
				return ws.State.Kind + " " + *ws.State.Missing
			case ws.State.Sidecar != nil && ws.State.Sidecar.Provider != nil:
				return ws.State.Kind + " " + ws.State.Sidecar.Source + " " + *ws.State.Sidecar.Provider
			case ws.State.Sidecar != nil:
				return ws.State.Kind + " " + ws.State.Sidecar.Source
			default:
				return ws.State.Kind
			}
		}
	}
	return "unwanted"
}

// subtitled is the Work labeled label once a library scan added it and
// scanned the audio of every file that wants English.
func (w *World) subtitled(t *testing.T, label, folder string) SubtitledWork {
	t.Helper()
	var sw SubtitledWork
	w.until(t, "the library lists "+label, func() bool {
		for _, r := range Decode[struct {
			Rows []struct {
				ID, ContentType, Key, Label string
			} `json:"rows"`
		}](t, w.Keyed(t, http.MethodGet, "/api/v1/library", nil), http.StatusOK).Rows {
			if r.Label == label {
				sw = SubtitledWork{ID: r.ID, ContentType: r.ContentType, Key: r.Key, Label: label}
				return true
			}
		}
		return false
	})
	items := Decode[struct {
		Items []struct {
			Key string `json:"key"`
		} `json:"items"`
	}](t, w.Keyed(t, http.MethodGet, "/api/v1/works/"+sw.ID, nil), http.StatusOK).Items
	sw.Item = items[0].Key
	w.until(t, label+"'s audio is scanned", func() bool {
		sw.Files = nil
		for _, f := range w.fileSubtitles(t, sw.ID) {
			for _, ws := range f.Wants {
				if ws.Want != "en" {
					continue
				}
				if ws.State.Missing != nil && *ws.State.Missing == "map_due" {
					return false
				}
				sw.Files = append(sw.Files, SubtitledFile{ID: f.FileID, Path: folder + "/" + f.Path})
			}
		}
		return len(sw.Files) > 0
	})
	return sw
}

func (w *World) upload(t *testing.T, f SubtitledFile) {
	t.Helper()
	at := "/api/v1/files/" + f.ID + "/subtitles"
	srt := "1\n00:00:01,000 --> 00:00:02,000\nNot this film's lines.\n"
	started := Decode[struct {
		AttemptID string `json:"attemptId"`
	}](t, w.Keyed(t, http.MethodPost, at+"/en/upload", map[string]any{"name": "upload.en.srt", "bytes": []byte(srt)}), http.StatusAccepted)
	var upload string
	w.until(t, "the upload of "+f.Path+" is refused", func() bool {
		a := Decode[struct {
			Step     string  `json:"step"`
			UploadID *string `json:"uploadId"`
		}](t, w.Keyed(t, http.MethodGet, at+"/attempts/"+started.AttemptID, nil), http.StatusOK)
		if a.UploadID != nil {
			upload = *a.UploadID
		}
		return a.Step == "finished"
	})
	if a := w.Keyed(t, http.MethodPost, at+"/uploads/"+upload+"/keep", nil); a.Status != http.StatusNoContent {
		t.Fatalf("keeping the upload of %s = %d %s, want 204", f.Path, a.Status, a.Body)
	}
	w.until(t, f.Path+"'s upload is placed", func() bool { return len(w.Sidecars(t, f)) == 1 })
}

// until advances the clock a second at a time until cond holds, failing
// after ten minutes.
func (w *World) until(t *testing.T, what string, cond func() bool) {
	t.Helper()
	for range 600 {
		if cond() {
			return
		}
		w.Advance(time.Second)
	}
	t.Fatalf("after ten minutes %s still doesn't hold", what)
}

// RunSubtitleSearch advances the clock until no subtitle search or
// subtitle file write is due, queued or running.
func (w *World) RunSubtitleSearch(t *testing.T) {
	t.Helper()
	w.until(t, "Subtitle search is idle", func() bool {
		var busy int
		err := w.Lib().Read(t.Context(), func(ctx context.Context, r storage.Reader[storage.Library]) error {
			return r.QueryRowContext(ctx, `SELECT
				(SELECT count(*) FROM subtitles_want WHERE queued_at IS NOT NULL OR attempt_id IS NOT NULL OR (priority IS NOT NULL AND due_at <= ?1))
				+ (SELECT count(*) FROM subtitles_write)
				+ (SELECT count(*) FROM subtitles_removal WHERE next_at <= ?1)`, storage.FromTime(time.Now())).Scan(&busy)
		})
		if err != nil {
			t.Fatal(err)
		}
		return busy == 0
	})
}

// ReportAsk is a reportSubtitles body.
type ReportAsk struct {
	ContentType string `json:"contentType"`
	WorkKey     string `json:"workKey"`
	ItemKey     string `json:"itemKey"`
	Language    string `json:"language"`
	Forced      bool   `json:"forced"`
	Problem     string `json:"problem"`
	Note        string `json:"note,omitempty"`
}

// Ask is a report of the Work's Item's English subtitles for problem.
func (sw SubtitledWork) Ask(problem string) ReportAsk {
	return ReportAsk{ContentType: sw.ContentType, WorkKey: sw.Key, ItemKey: sw.Item, Language: "en", Problem: problem}
}

// Report has as report ask.
func (w *World) Report(t *testing.T, as Person, ask ReportAsk) Answer {
	t.Helper()
	return w.Call(t, as, http.MethodPost, "/api/v1/account/subtitles/reports", ask)
}

// MemberSubtitles is the Work's subtitles as as may report them.
func (w *World) MemberSubtitles(t *testing.T, as Person, sw SubtitledWork) Answer {
	t.Helper()
	return w.Call(t, as, http.MethodGet, "/api/v1/account/subtitles/works/"+sw.ContentType+"/"+sw.Key, nil)
}

// CloseReport has as close report id with note.
func (w *World) CloseReport(t *testing.T, as Person, id, note string) Answer {
	t.Helper()
	return w.Call(t, as, http.MethodPost, "/api/v1/subtitles/reports/"+id+"/close", map[string]string{"note": note})
}

// Played records as's play of f at at on a Plex server, as as's linked
// Plex user, as capture would.
func (w *World) Played(t *testing.T, as Person, f SubtitledFile, at time.Time) {
	t.Helper()
	account, err := accountOf(as)
	if err != nil {
		t.Fatal(err)
	}
	id, err := storage.ParseUUID(f.ID)
	if err != nil {
		t.Fatal(err)
	}
	user := strconv.FormatUint(uint64(crc32.ChecksumIEEE([]byte(as.Account))), 10)
	err = w.Lib().Write(t.Context(), func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		return mstest.Played(ctx, tx, mstest.PlayedRow{Server: "Office Plex", Kind: "plex", Account: account, UserID: user, File: files.ID{UUID: id}, At: at})
	})
	if err != nil {
		t.Fatal(err)
	}
}

// MyReportsChanged starts recording each subtitles.my-reports-changed
// as's stream receives, and answers the ones so far, as JSON.
func (w *World) MyReportsChanged(t *testing.T, as Person) func() []string {
	t.Helper()
	account, err := storage.ParseUUID(as.Account)
	if err != nil {
		t.Fatal(err)
	}
	sub := w.Hub().Subscribe(live.Viewer{Account: account}, "")
	t.Cleanup(sub.Close)
	var mu sync.Mutex
	var got []string
	go func() {
		for {
			msg, err := sub.Next(t.Context())
			if err != nil {
				return
			}
			if msg.Name != "subtitles.my-reports-changed" {
				continue
			}
			b, err := json.Marshal(msg.Data)
			if err != nil {
				b = []byte(err.Error())
			}
			mu.Lock()
			got = append(got, string(b))
			mu.Unlock()
		}
	}()
	return func() []string {
		synctest.Wait()
		mu.Lock()
		defer mu.Unlock()
		return slices.Clone(got)
	}
}

// Sidecars are the names of the subtitle files beside f's video on disk.
func (w *World) Sidecars(t *testing.T, f SubtitledFile) []string {
	t.Helper()
	video := filepath.Join(w.sim.Manifest().MediaDir, filepath.FromSlash(f.Path))
	stem := strings.TrimSuffix(filepath.Base(video), filepath.Ext(video)) + "."
	entries, err := os.ReadDir(filepath.Dir(video))
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), stem) && path.Ext(e.Name()) == ".srt" {
			out = append(out, e.Name())
		}
	}
	slices.Sort(out)
	return out
}

// Notices are as's notifications from subtitle reports, newest first.
func (w *World) Notices(t *testing.T, as Person) []Notification {
	t.Helper()
	var out []Notification
	for _, n := range w.Notifications(t, as) {
		if strings.HasPrefix(n.Event, "subtitle_report") {
			out = append(out, n)
		}
	}
	return out
}

// ReportRows are f's rows in open subtitle reports, each as its state and,
// when stored, its reason: "searching", "stuck has_subtitle".
func (w *World) ReportRows(t *testing.T, f SubtitledFile) []string {
	t.Helper()
	id, err := storage.ParseUUID(f.ID)
	if err != nil {
		t.Fatal(err)
	}
	var rows string
	err = w.Lib().Read(t.Context(), func(ctx context.Context, r storage.Reader[storage.Library]) error {
		return r.QueryRowContext(ctx, `SELECT coalesce(group_concat(row, char(10)), '') FROM (
			SELECT rf.state || coalesce(' ' || rf.reason, '') AS row FROM subtitles_report_file rf
			JOIN subtitles_report r ON r.id = rf.report_id WHERE rf.file_id = ? AND r.closed_at IS NULL ORDER BY r.opened_at)`, id).Scan(&rows)
	})
	if err != nil {
		t.Fatal(err)
	}
	if rows == "" {
		return nil
	}
	return strings.Split(rows, "\n")
}
