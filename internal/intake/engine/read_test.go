package engine_test

import (
	"database/sql"
	"fmt"
	"github.com/jatassi/slipstream/internal/intake/engine"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	fakev1 "github.com/jatassi/slipstream/fakes/v1db"
	"github.com/jatassi/slipstream/fakes/v1db/v1parts"
	"github.com/jatassi/slipstream/internal/intake"
	"github.com/jatassi/slipstream/internal/intake/v1db"
	"github.com/jatassi/slipstream/internal/works"
)

func TestV1TimesReadByTheirOffset(t *testing.T) {
	tests := []struct {
		raw  string
		want time.Time
	}{
		{"2026-03-02 15:11:12", time.Date(2026, 3, 2, 15, 11, 12, 0, time.UTC)},
		{"2025-03-18 10:11:12.1234567 -0500 EST m=+3.000100001", time.Date(2025, 3, 18, 15, 11, 12, 123456700, time.UTC)},
		{"2026-03-09 00:00:00 -0500 Eastern Standard Time", time.Date(2026, 3, 9, 5, 0, 0, 0, time.UTC)},
		{"2026-03-09 06:30:00 +0130 +0130", time.Date(2026, 3, 9, 5, 0, 0, 0, time.UTC)},
		{"2026-03-02", time.Date(2026, 3, 2, 0, 0, 0, 0, time.UTC)},
		{"2026-03-02T15:11:12Z", time.Date(2026, 3, 2, 15, 11, 12, 0, time.UTC)},
		{"", time.Time{}},
	}
	for _, tt := range tests {
		var got v1db.Time
		if err := got.Scan(tt.raw); err != nil {
			t.Errorf("Scan(%q) = %v", tt.raw, err)
			continue
		}
		if !got.Equal(tt.want) {
			t.Errorf("Scan(%q) = %v, want %v", tt.raw, got.UTC(), tt.want)
		}
	}
}

func TestAWorksFolderIsItsPathUnderItsV1Folder(t *testing.T) {
	tests := []struct {
		folder, path string
		want         string
		ok           bool
	}{
		{`D:\Plex\Movies`, "D:/Plex/Movies/Alien (1979)", "Alien (1979)", true},
		{`D:\Plex\Movies`, "d:/plex/movies/Alien (1979)", "Alien (1979)", true},
		{`D:\Plex\Movies\`, `D:\Plex\Movies\Alien (1979)\Extras`, "Alien (1979)/Extras", true},
		{`\\nas\media`, "//NAS/Media/Heat (1995)", "Heat (1995)", true},
		{"/media/Movies", "/media/movies/Heat (1995)", "", false},
		{"/media/Movies", "/media/Movies2/Heat (1995)", "", false},
		{"/media/Movies", "/media/Movies", "", false},
		{"/", "/Heat (1995)", "Heat (1995)", true},
	}
	for _, tt := range tests {
		got, ok := engine.Under(tt.folder, tt.path)
		if got != tt.want || ok != tt.ok {
			t.Errorf("under(%q, %q) = %q, %v, want %q, %v", tt.folder, tt.path, got, ok, tt.want, tt.ok)
		}
	}
}

// windowsV1 builds the default v1 install as v1 on Windows wrote it, with
// v1's scheduled search settings saved.
func windowsV1(t *testing.T) string {
	t.Helper()
	d := fakev1.Default(`D:\Plex\Movies`, `D:\Plex\Shows`)
	d.Settings["rsssync_settings"] = `{"enabled":true,"intervalMin":5}`
	d.Settings["autosearch_settings"] = `{"enabled":true,"intervalHours":6,"backoffThreshold":3}`
	d.Settings["history_retention"] = `{"enabled":true,"retentionDays":400}`
	world := t.TempDir()
	file := filepath.Join(world, "v1", "slipstream.db")
	if err := fakev1.Build(t.Context(), world, file, d, fakev1.Windows()); err != nil {
		t.Fatal(err)
	}
	return file
}

var testParts = map[works.TypeID]intake.V1Part{"films": v1parts.Movies, "shows": v1parts.TV}

func TestTheV1ReaderReadsWhatV1OnWindowsWrote(t *testing.T) {
	s, err := engine.ReadV1(t.Context(), windowsV1(t), testParts)
	if err != nil {
		t.Fatal(err)
	}
	got := summary(s)
	want := map[string]string{
		"folders":  `films D:\Plex\Movies|shows D:\Plex\Shows`,
		"works":    `films 900001 The Quiet Orchard (2019) in 1 at "The Quiet Orchard (2019)" added 2025-03-17 15:11:12|films 900002 Paper Lanterns (2021) in 1 at "Paper Lanterns (2021)" added 2026-02-10 15:11:12|shows 800001 Harbor Lights (2024) in 2 at "Harbor Lights (2024)" added 2025-04-06 15:11:12`,
		"profiles": "films HD auto=false|films Any auto=true|shows HD auto=false",
		"people":   "admin admin=true disabled=false|maya@example.com admin=false disabled=false|theo admin=false disabled=true|june admin=false disabled=false|deputy admin=true disabled=false",
		"limits":   "2 films NULL|2 shows 0|3 films 5|4 films 150",
		"requests": `films 900003 pending movie [] by none work "" future=false made 2026-02-27 15:11:12|` +
			`shows 800001 approved series [1 2] by 1 work "1" future=true made 2025-04-05 15:11:12|` +
			`shows 800002 denied season [1] by none work "" future=false made 2025-10-03 15:11:12|` +
			`shows 800001 searching episode [] by none work "1" future=false made 2026-02-26 15:11:12|` +
			`films 900002 downloading movie [] by none work "2" future=false made 2026-02-10 15:11:12|` +
			`shows 800001 failed season [2] by 5 work "1" future=false made 2026-02-23 15:11:12|` +
			`films 900001 available movie [] by 1 work "1" future=false made 2025-03-17 15:11:12`,
		"watchers":    "1:4|5:2|7:2|7:3",
		"clients":     "transmission 192.168.1.20:9091 ssl=false base=/transmission/ user=seed pass=transmission-secret on=true",
		"connections": "admin admin-1 plex on=true|admin admin-2 email on=true|2 member-1 discord on=true|2 member-2 ntfy on=true",
		"indexers":    "Prowlarr at http://192.168.1.20:9696",
	}
	for name, w := range want {
		if got[name] != w {
			t.Errorf("%s =\n%s\nwant\n%s", name, got[name], w)
		}
	}
	settings := strings.Split(got["settings"], "|")
	for _, w := range []string{
		`rsssync_settings.enabled grabs map[search.rssOn:false]`,
		`rsssync_settings.intervalMin stays range`,
		`autosearch_settings.enabled grabs map[search.backlogOn:false]`,
		`autosearch_settings.intervalHours grabs map[tasks.backlog-search.cadence:21600]`,
		`autosearch_settings.backoffThreshold stays no_setting`,
		`history_retention history map[history.keepFor:34560000]`,
		`requests_search_rate_limit requests map[requests.searches:30]`,
		`requests_portal_enabled requests map[requests.open:true]`,
		`api_key stays no_setting`,
		`import_settings.minimum_file_size_mb imports map[library.importing.smallestVideo:104857600]`,
		`import_settings.video_extensions imports map[library.importing.videoExtensions:[".mkv",".mp4",".avi",".m4v",".mov",".wmv",".ts",".m2ts",".webm"]]`,
	} {
		if !slices.Contains(settings, w) {
			t.Errorf("settings lack %q:\n%s", w, strings.Join(settings, "\n"))
		}
	}
	for _, st := range s.Settings {
		if strings.Contains(fmt.Sprint(st.Patch), "0123456789abcdef") || strings.Contains(st.Label, "0123456789abcdef") {
			t.Errorf("setting %s carries the API key", st.SourceID)
		}
	}
}

// summary is s as one line per row, joined by | under each table.
func summary(s engine.Snapshot) map[string]string {
	got := map[string]string{}
	join := func(name, v string) { got[name] = strings.TrimPrefix(got[name]+"|"+v, "|") }
	for _, f := range s.Folders {
		join("folders", fmt.Sprintf("%s %s", f.Type, f.Path))
	}
	for _, w := range s.Works {
		f, rel, _ := engine.FolderOf(w.Work, s.Folders)
		join("works", fmt.Sprintf("%s %s %s in %d at %q added %s", w.Type, w.Key, w.Label, f.ID, rel, w.AddedAt.UTC().Format(time.DateTime)))
	}
	for _, p := range s.Profiles {
		join("profiles", fmt.Sprintf("%s %s auto=%v", p.Type, p.Name, p.AutoApprove))
	}
	for _, p := range s.People {
		join("people", fmt.Sprintf("%s admin=%v disabled=%v", p.Username, p.Admin, p.Disabled))
	}
	for _, l := range s.Limits {
		q := "NULL"
		if l.Quota != nil {
			q = strconv.FormatInt(*l.Quota, 10)
		}
		join("limits", fmt.Sprintf("%d %s %s", l.Person, l.Type, q))
	}
	for _, q := range s.Requests {
		by := "none"
		if q.ApprovedBy != nil {
			by = fmt.Sprint(*q.ApprovedBy)
		}
		join("requests", fmt.Sprintf("%s %s %s %s %v by %s work %q future=%v made %s", q.Type, q.Key, q.Status, q.Entity.Kind, q.Entity.Seasons, by, q.Work, q.Future,
			q.CreatedAt.UTC().Format(time.DateTime)))
		for _, w := range q.Watchers {
			join("watchers", fmt.Sprintf("%s:%d", q.SourceID, w.Person))
		}
	}
	for _, c := range s.Clients {
		join("clients", fmt.Sprintf("%s %s:%d ssl=%v base=%s user=%s pass=%s on=%v", c.Type, c.Host, c.Port, c.SSL, c.URLBase, c.Username, c.Password, c.Enabled))
	}
	for _, c := range s.Connections {
		owner := "admin"
		if c.Owner != nil {
			owner = fmt.Sprint(*c.Owner)
		}
		join("connections", fmt.Sprintf("%s %s %s on=%v", owner, c.SourceID, c.Type, c.Enabled))
	}
	for _, i := range s.Indexers {
		join("indexers", i.Label)
	}
	for _, st := range s.Settings {
		v := "stays " + string(codeOf(st.Stays))
		if st.Stays == nil {
			v = fmt.Sprintf("%s %s", st.Section, st.Patch)
		}
		join("settings", st.SourceID+" "+v)
	}
	return got
}

func codeOf(r *intake.Reason) intake.Code {
	if r == nil {
		return ""
	}
	return r.Code
}

func TestOnlyAV1_0_10_1DatabaseIsRead(t *testing.T) {
	file := windowsV1(t)
	version := func(n int) func(t *testing.T) string {
		return func(t *testing.T) string {
			t.Helper()
			out := filepath.Join(t.TempDir(), "slipstream.db")
			copyFile(t, file, out)
			exec(t, out, `DELETE FROM goose_db_version WHERE version_id > ?`, n)
			if n > engine.V1Version {
				exec(t, out, `INSERT INTO goose_db_version (version_id, is_applied) VALUES (?, 1)`, n)
			}
			return out
		}
	}
	tests := []struct {
		name string
		file func(t *testing.T) string
		as   string
		want engine.Refusal
	}{
		{"v1 0.10.1", func(*testing.T) string { return file }, "slipstream.db", ""},
		{"developer mode", func(*testing.T) string { return file }, `C:\Users\jo\AppData\Local\SlipStream\slipstream_dev.db`, engine.V1Developer},
		{"older", version(76), "slipstream.db", engine.V1TooOld},
		{"newer", version(78), "slipstream.db", engine.V1TooNew},
		{"a module's migrations", func(t *testing.T) string {
			out := filepath.Join(t.TempDir(), "slipstream.db")
			copyFile(t, file, out)
			exec(t, out, `CREATE TABLE goose_db_version_movie (id INTEGER)`)
			return out
		}, "slipstream.db", engine.NotV1},
		{"another program's database", func(t *testing.T) string {
			out := filepath.Join(t.TempDir(), "other.db")
			exec(t, out, `CREATE TABLE things (id INTEGER)`)
			return out
		}, "other.db", engine.NotV1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := engine.Recognize(t.Context(), tt.file(t), tt.as)
			if err != nil || got != tt.want {
				t.Fatalf("recognize = %q, %v, want %q", got, err, tt.want)
			}
		})
	}
}

func copyFile(t *testing.T, from, to string) {
	t.Helper()
	b, err := os.ReadFile(from)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(to, b, 0o600); err != nil {
		t.Fatal(err)
	}
}

func exec(t *testing.T, file, q string, args ...any) {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(file))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if _, err := db.ExecContext(t.Context(), q, args...); err != nil {
		t.Fatal(err)
	}
}
