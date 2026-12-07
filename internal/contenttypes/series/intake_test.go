package series

import (
	"context"
	"database/sql"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	fakev1 "github.com/jatassi/slipstream/fakes/v1db"
	"github.com/jatassi/slipstream/internal/intake"
	"github.com/jatassi/slipstream/internal/intake/v1db"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/works"
)

// windowsV1 is the default v1 install as v1 on Windows wrote it, with
// Harbor Lights' specials unmonitored but their first episode monitored
// and its S02E02 unmonitored, a series with no TVDB id, an anime series
// and one with a second slot's file, after change edits it.
func windowsV1(t *testing.T, change func(d *fakev1.Description)) *v1db.DB {
	t.Helper()
	d := fakev1.Default(`D:\Plex\Movies`, `D:\Plex\Shows`)
	harbor := &d.Series[0]
	harbor.Seasons[1].Episodes[1].Monitored = false
	harbor.Seasons = append(harbor.Seasons, fakev1.Season{Number: 0, Episodes: []fakev1.Episode{{Number: 1, Title: "Making Of", Monitored: true, Status: "missing"}}})
	for _, s := range []fakev1.Series{
		{Title: "Tidewater", Year: 2020, Folder: "Tidewater (2020)", Monitored: true},
		{Title: "Moon Garden", Year: 2018, TVDB: 800003, Folder: "Moon Garden (2018)", Monitored: false},
		{Title: "Glass Pier", Year: 2021, TVDB: 800004, Folder: "Glass Pier (2021)", Monitored: true,
			Seasons: []fakev1.Season{{Number: 1, Monitored: true, Episodes: []fakev1.Episode{{Number: 1, Title: "Pilot", Monitored: true, Status: "available"}}}}},
	} {
		s.Root, s.Profile, s.Production, s.Added = "Shows", "HD", "ended", time.Date(2025, 6, 1, 12, 0, 0, 0, time.UTC)
		d.Series = append(d.Series, s)
	}
	if change != nil {
		change(&d)
	}
	world := t.TempDir()
	file := filepath.Join(world, "v1", "slipstream.db")
	if err := fakev1.Build(t.Context(), world, file, d, fakev1.Windows()); err != nil {
		t.Fatal(err)
	}
	exec(t, file,
		`UPDATE series SET format_type = 'anime', season_folder = 0 WHERE tvdb_id = 800003`,
		`UPDATE multi_version_settings SET enabled = 1`,
		`INSERT INTO episode_slot_assignments (episode_id, slot_id) SELECT e.id, v.id FROM episodes e JOIN series s ON s.id = e.series_id, version_slots v
			WHERE s.tvdb_id = 800004 AND v.slot_number = 2`)
	db, err := v1db.Open(file)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func exec(t *testing.T, file string, qs ...string) {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(file))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	for _, q := range qs {
		if _, err := db.ExecContext(t.Context(), q); err != nil {
			t.Fatal(err)
		}
	}
}

func noteOf(r *intake.Reason) string {
	if r == nil {
		return "-"
	}
	return string(r.Code)
}

func TestEveryV1SeriesIsAWorkKeyedByItsTVDBID(t *testing.T) {
	ws, err := v1Part{}.Works(t.Context(), windowsV1(t, nil))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, w := range ws {
		got = append(got, fmt.Sprintf("%q %q at %q in %d as %d added %s folders=%v note=%s", w.Key, w.Label, w.Path, w.Folder, w.Profile,
			w.AddedAt.UTC().Format(time.DateTime), w.LevelFolders, noteOf(w.Note)))
	}
	want := []string{
		`"800001" "Harbor Lights (2024)" at "D:/Plex/Shows/Harbor Lights (2024)" in 2 as 3 added 2025-04-06 15:11:12 folders=true note=-`,
		`"" "Tidewater (2020)" at "D:/Plex/Shows/Tidewater (2020)" in 2 as 3 added 2025-06-01 12:00:00 folders=true note=-`,
		`"800003" "Moon Garden (2018)" at "D:/Plex/Shows/Moon Garden (2018)" in 2 as 3 added 2025-06-01 12:00:00 folders=false note=anime`,
		`"800004" "Glass Pier (2021)" at "D:/Plex/Shows/Glass Pier (2021)" in 2 as 3 added 2025-06-01 12:00:00 folders=true note=slots`,
	}
	if !slices.Equal(got, want) {
		t.Errorf("Works =\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestMonitoringLandsByAiredNumbers(t *testing.T) {
	ws, err := v1Part{}.Works(t.Context(), windowsV1(t, nil))
	if err != nil {
		t.Fatal(err)
	}
	sh := open(t)
	rec := newShow(800001, "Harbor Lights", 2, 2, 3)
	tree := sh.add(t, rec)
	detail, err := encode(rec)
	if err != nil {
		t.Fatal(err)
	}
	err = sh.lib.Write(t.Context(), func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		return v1Part{}.Monitor(ctx, tx, tree.Summary, works.KeysOf(tree), detail, ws[0].Own)
	})
	if err != nil {
		t.Fatal(err)
	}
	var after works.Tree
	sh.read(t, func(ctx context.Context, r storage.Reader[storage.Library]) error {
		trees, err := works.OutlinesIn(ctx, r, works.Only([]works.WorkID{tree.ID}))
		after = trees[0]
		return err
	})
	tests := []struct {
		name string
		key  works.Key
		want bool
	}{
		{"an episode v1 monitored", "80000101001", true},
		{"an episode v1 didn't monitor", "80000102002", false},
		{"an episode v1 lacks in a season it monitored", "80000102003", true},
		{"a special v1 monitored", "80000100001", true},
		{"a special v1 lacks in its unmonitored specials", "80000100002", false},
	}
	for _, tt := range tests {
		if got := itemOf(t, after, tt.key).Monitored; got != tt.want {
			t.Errorf("%s: %s monitored = %v, want %v", tt.name, tt.key, got, tt.want)
		}
	}
	if !after.MonitorNew || after.MonitorAsides {
		t.Errorf("monitor new = %v, specials = %v, want true, false", after.MonitorNew, after.MonitorAsides)
	}
}

func TestARequestPicksByAiredNumbers(t *testing.T) {
	detail, err := encode(newShow(800001, "Harbor Lights", 0, 2, 3))
	if err != nil {
		t.Fatal(err)
	}
	two, nine, three := 2, 9, 3
	tests := []struct {
		name   string
		e      intake.Entity
		levels string
		items  string
		ok     bool
	}{
		{"a whole series", intake.Entity{Kind: "series"}, "", "", true},
		{"a series' requested seasons", intake.Entity{Kind: "series", Seasons: []int{1, 2}}, "80000101 80000102", "", true},
		{"a season with its requested seasons", intake.Entity{Kind: "season", Season: &two, Seasons: []int{1}}, "80000101 80000102", "", true},
		{"a season the record lacks", intake.Entity{Kind: "season", Season: &nine}, "", "", false},
		{"an episode", intake.Entity{Kind: "episode", Season: &two, Episode: &three}, "", "80000102003", true},
		{"an episode the record lacks", intake.Entity{Kind: "episode", Season: &nine, Episode: &three}, "", "", false},
		{"a movie", intake.Entity{Kind: "movie"}, "", "", false},
	}
	for _, tt := range tests {
		p, ok := v1Part{}.Picks(tt.e, works.KeyTree{}, detail)
		levels, items := fmt.Sprint(p.Levels), fmt.Sprint(p.Items)
		if ok != tt.ok || levels != "["+tt.levels+"]" || items != "["+tt.items+"]" {
			t.Errorf("%s: picks %s %s %v, want [%s] [%s] %v", tt.name, levels, items, ok, tt.levels, tt.items, tt.ok)
		}
	}
}

func TestV1SettingsKeyedByTVComeToTheSeriesType(t *testing.T) {
	tests := []struct {
		name   string
		values map[string]string
		source string
		want   string
	}{
		{"search after adding", nil, "addflow_series_search_on_add", `add-defaults map[series.add.search:"none"] -`},
		{"a search v1 named another way", map[string]string{"addflow_series_search_on_add": "everything"}, "addflow_series_search_on_add", "stays no_setting"},
		{"the monitoring preset", map[string]string{"addflow_series_monitor_on_add": "first_season"}, "addflow_series_monitor_on_add", `add-defaults map[series.add.monitor:"first"] -`},
		{"specials", map[string]string{"addflow_series_include_specials": "true"}, "addflow_series_include_specials", "add-defaults map[series.add.asides:true] -"},
		{"the default limit", nil, "requests_default_tv_quota", `requests map[requests.limit.series:{"count":3}] -`},
		{"no default limit", map[string]string{"requests_default_tv_quota": "0"}, "requests_default_tv_quota", `requests map[requests.limit.series:{"count":0,"noLimit":true}] -`},
		{"a default limit above SlipStream's", map[string]string{"requests_default_tv_quota": "150"}, "requests_default_tv_quota", `requests map[requests.limit.series:{"count":100}] range`},
		{"the default root", nil, "default_root_folder_tv", "stays first_setup"},
		{"the default Profile", nil, "default_quality_profile_tv", "stays first_setup"},
		{"the default indexer", nil, "default_indexer_tv", "stays no_setting"},
		{"naming", nil, "module_naming_settings.tv", `naming map[series.naming.aside:"Specials" series.naming.colon:"smart" ` +
			`series.naming.file.absolute:"{Series Title} - S{season:00}E{episode:00} - {Episode Title} - {Edition} {Target} {Quality Full}" ` +
			`series.naming.file.daily:"{Series Title} - {Air-Date} - {Episode Title} - {Edition} {Target} {Quality Full}" ` +
			`series.naming.file.standard:"{Series Title} - S{season:00}E{episode:00} - {Edition} {Target} - {Quality Title}" ` +
			`series.naming.folder:"{Series Title}" series.naming.levels.1:"Season {season}" series.naming.multiEpisode:"extend" series.naming.renameFiles:true] -`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			set, err := v1Part{}.Settings(t.Context(), windowsV1(t, func(d *fakev1.Description) { maps.Copy(d.Settings, tt.values) }))
			if err != nil {
				t.Fatal(err)
			}
			i := slices.IndexFunc(set, func(s intake.Setting) bool { return s.SourceID == tt.source })
			if i < 0 {
				t.Fatalf("no setting %s", tt.source)
			}
			s := set[i]
			got := "stays " + noteOf(s.Stays)
			if s.Stays == nil {
				got = fmt.Sprintf("%s %s %s", s.Section, s.Patch, noteOf(s.Note))
				if s.Type != Def.ID() {
					t.Errorf("type = %s, want %s", s.Type, Def.ID())
				}
			}
			if got != tt.want {
				t.Errorf("%s = %s, want %s", tt.source, got, tt.want)
			}
		})
	}
}
