package movie_test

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
	"github.com/jatassi/slipstream/internal/contenttypes/movie"
	"github.com/jatassi/slipstream/internal/intake"
	"github.com/jatassi/slipstream/internal/intake/v1db"
	"github.com/jatassi/slipstream/internal/metadata"
	"github.com/jatassi/slipstream/internal/metadata/metadatatest"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/works"
)

var part = library().IntakeV1()

// windowsV1 is the default v1 install as v1 on Windows wrote it, with
// Paper Lanterns unmonitored, a movie with no TMDB id and one with a
// second slot's file, after change edits it and then each of edits runs.
func windowsV1(t *testing.T, change func(d *fakev1.Description), edits ...string) *v1db.DB {
	t.Helper()
	d := fakev1.Default(`D:\Plex\Movies`, `D:\Plex\Shows`)
	d.Movies[1].Monitored = false
	d.Movies = append(d.Movies,
		fakev1.Movie{Title: "Homemade", Year: 2016, Root: "Movies", Folder: "Homemade (2016)", Profile: "HD", Monitored: true, Status: "missing", Added: time.Date(2025, 6, 1, 12, 0, 0, 0, time.UTC)},
		fakev1.Movie{Title: "Twin Peaks Road", Year: 2022, TMDB: 900005, Root: "Movies", Folder: "Twin Peaks Road (2022)", Profile: "HD", Monitored: true, Status: "available",
			Added: time.Date(2025, 6, 1, 12, 0, 0, 0, time.UTC)},
	)
	if change != nil {
		change(&d)
	}
	world := t.TempDir()
	file := filepath.Join(world, "v1", "slipstream.db")
	if err := fakev1.Build(t.Context(), world, file, d, fakev1.Windows()); err != nil {
		t.Fatal(err)
	}
	conn, err := sql.Open("sqlite", "file:"+filepath.ToSlash(file))
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range append([]string{
		`UPDATE multi_version_settings SET enabled = 1`,
		`INSERT INTO movie_slot_assignments (movie_id, slot_id) SELECT m.id, v.id FROM movies m, version_slots v WHERE m.tmdb_id = 900005 AND v.slot_number = 2`,
	}, edits...) {
		if _, err := conn.ExecContext(t.Context(), q); err != nil {
			t.Fatal(err)
		}
	}
	_ = conn.Close()
	db, err := v1db.Open(file)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func noteOf(r *intake.Reason) string {
	if r == nil {
		return "-"
	}
	return string(r.Code)
}

func TestEveryV1MovieIsAWorkKeyedByItsTMDBID(t *testing.T) {
	ws, err := part.Works(t.Context(), windowsV1(t, nil))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, w := range ws {
		got = append(got, fmt.Sprintf("%q %q at %q in %d as %d added %s %s note=%s", w.Key, w.Label, w.Path, w.Folder, w.Profile,
			w.AddedAt.UTC().Format(time.DateTime), w.Own, noteOf(w.Note)))
	}
	want := []string{
		`"900001" "The Quiet Orchard (2019)" at "D:/Plex/Movies/The Quiet Orchard (2019)" in 1 as 1 added 2025-03-17 15:11:12 {"monitored":true} note=-`,
		`"900002" "Paper Lanterns (2021)" at "D:/Plex/Movies/Paper Lanterns (2021)" in 1 as 2 added 2026-02-10 15:11:12 {"monitored":false} note=-`,
		`"" "Homemade (2016)" at "D:/Plex/Movies/Homemade (2016)" in 1 as 1 added 2025-06-01 12:00:00 {"monitored":true} note=-`,
		`"900005" "Twin Peaks Road (2022)" at "D:/Plex/Movies/Twin Peaks Road (2022)" in 1 as 1 added 2025-06-01 12:00:00 {"monitored":true} note=slots`,
	}
	if !slices.Equal(got, want) {
		t.Errorf("Works =\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestAMovieIsMonitoredAsV1Had(t *testing.T) {
	sh := open(t, metadatatest.Serve(map[works.TypeID]metadata.Source{movie.Def.ID(): serve(t, catalog(t)).open()}))
	for _, monitored := range []bool{true, false} {
		tree := sh.add(t, map[bool]works.Key{true: "9000002", false: "9000004"}[monitored])
		err := sh.lib.Write(t.Context(), func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
			return part.Monitor(ctx, tx, tree.Summary, works.KeysOf(tree), nil, fmt.Appendf(nil, `{"monitored":%v}`, monitored))
		})
		if err != nil {
			t.Fatal(err)
		}
		sh.read(t, func(ctx context.Context, r storage.Reader[storage.Library]) error {
			trees, err := works.OutlinesIn(ctx, r, works.Only([]works.WorkID{tree.ID}))
			if err != nil {
				return err
			}
			if got := trees[0]; got.Items[0].Monitored != monitored || got.MonitorNew != monitored {
				t.Errorf("v1 monitored %v: Item monitored %v, monitor new %v", monitored, got.Items[0].Monitored, got.MonitorNew)
			}
			return nil
		})
	}
}

func TestARequestForAMoviePicksTheWholeMovie(t *testing.T) {
	for kind, want := range map[string]bool{"movie": true, "season": false} {
		p, ok := part.Picks(intake.Entity{Kind: kind}, works.KeyTree{}, nil)
		if ok != want || len(p.Levels)+len(p.Items) > 0 {
			t.Errorf("%s: picks %v %v, want none %v", kind, p, ok, want)
		}
	}
	if got := part.RequestKey(900001, 800001); got != "900001" {
		t.Errorf("RequestKey = %q, want the TMDB id", got)
	}
}

func TestV1SettingsKeyedByMovieComeToTheMovieType(t *testing.T) {
	tests := []struct {
		name   string
		values map[string]string
		edit   string
		source string
		want   string
	}{
		{"search after adding", map[string]string{"addflow_movie_search_on_add": "true"}, "", "addflow_movie_search_on_add", "add-defaults map[movie.add.search:true] -"},
		{"the default limit", nil, "", "requests_default_movie_quota", `requests map[requests.limit.movie:{"count":4}] -`},
		{"the default root", nil, "", "default_root_folder_movie", "stays first_setup"},
		{"the default client", nil, "", "default_download_client_movie", "stays no_setting"},
		{"naming", nil, "", "module_naming_settings.movie", `naming map[movie.naming.colon:"smart" ` +
			`movie.naming.file.standard:"{Movie Title} ({Year}) - {Edition Tag} {Target} {Quality Title}" movie.naming.folder:"{Movie Title} ({Year})" movie.naming.renameFiles:true] -`},
		{"naming with a custom colon", nil, `UPDATE module_naming_settings SET setting_value = CASE setting_key WHEN 'colon_replacement' THEN 'custom' ELSE '_' END
			WHERE module_type = 'movie' AND setting_key IN ('colon_replacement', 'custom_colon_replacement')`, "module_naming_settings.movie", `naming map[movie.naming.colon:"custom" movie.naming.colonCustom:"_" ` +
			`movie.naming.file.standard:"{Movie Title} ({Year}) - {Edition Tag} {Target} {Quality Title}" movie.naming.folder:"{Movie Title} ({Year})" movie.naming.renameFiles:true] -`},
		{"naming SlipStream can't bind", nil, `UPDATE module_naming_settings SET setting_value = '{Movie Title} {Nonsense}' WHERE setting_key = 'movie-folder'`,
			"module_naming_settings.movie", "stays range"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var edits []string
			if tt.edit != "" {
				edits = append(edits, tt.edit)
			}
			db := windowsV1(t, func(d *fakev1.Description) { maps.Copy(d.Settings, tt.values) }, edits...)
			set, err := part.Settings(t.Context(), db)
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
			}
			if got != tt.want {
				t.Errorf("%s = %s, want %s", tt.source, got, tt.want)
			}
		})
	}
}
