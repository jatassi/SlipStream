package v1db_test

import (
	"database/sql"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/jatassi/slipstream/fakes/v1db"
)

func TestBuild(t *testing.T) {
	host := map[bool]string{true: `C:\Media\`, false: "/media/"}[runtime.GOOS == "windows"]
	tests := []struct {
		name            string
		style           v1db.Style
		movies, tv      string
		root, moviePath string
		episodeFile     string
		imported, reset string
	}{
		{
			name: "windows", style: v1db.Windows(), movies: `D:\Plex\Movies`, tv: `D:\Plex\Shows`,
			root:        `D:\Plex\Movies`,
			moviePath:   "D:/Plex/Movies/The Quiet Orchard (2019)",
			episodeFile: "D:/Plex/Shows/Harbor Lights (2024)/Season 01/Harbor Lights - S01E01 - Low Tide.mkv",
			imported:    "2025-03-18 10:11:12.1234567 -0500 EST m=+3.000100001",
			reset:       "2026-03-09 00:00:00 -0500 EST",
		},
		{
			name: "host", style: v1db.Host(), movies: host + "Movies", tv: host + "Shows",
			root:        host + "Movies",
			moviePath:   filepath.ToSlash(host) + "Movies/The Quiet Orchard (2019)",
			episodeFile: filepath.ToSlash(host) + "Shows/Harbor Lights (2024)/Season 01/Harbor Lights - S01E01 - Low Tide.mkv",
			imported:    time.Date(2025, 3, 18, 15, 11, 12, 123456700, time.UTC).Local().String() + " m=+3.000100001",
			reset:       time.Date(2026, 3, 9, 5, 0, 0, 0, time.UTC).Local().String(),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			world := t.TempDir()
			file := filepath.Join(world, "v1", "slipstream.db")
			if err := v1db.Build(t.Context(), world, file, v1db.Default(tt.movies, tt.tv), tt.style); err != nil {
				t.Fatal(err)
			}
			got := readAll(t, file)
			want := map[string]string{
				"version":         "77",
				"fk violations":   "0",
				"admins":          "admin,deputy",
				"disabled":        "theo",
				"limits":          "maya@example.com movie NULL|maya@example.com tv 0|theo movie 5|june movie 150",
				"statuses":        "approved,available,denied,downloading,failed,pending,searching",
				"entities":        "episode,movie,season,series",
				"follows":         "4",
				"approved by":     "admin,deputy",
				"api key":         "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
				"profile attrs":   `HD {"items":{"DV":"preferred","HDR10":"preferred"}}|Any {"mode":"notAllowed","values":["AV1"]}|HD {"items":{}}`,
				"client":          "transmission 9091 transmission-secret",
				"prowlarr":        "1 http://192.168.1.20:9696 prowlarr-secret 2",
				"admin channels":  "email 1|plex 1",
				"member channels": "discord|ntfy",
				"root":            tt.root,
				"movie path":      tt.moviePath,
				"episode file":    tt.episodeFile,
				"imported":        tt.imported,
				"reset":           tt.reset,
				"media links":     "Harbor Lights|Harbor Lights|Harbor Lights|Paper Lanterns|The Quiet Orchard",
			}
			for name, w := range want {
				if got[name] != w {
					t.Errorf("%s = %q, want %q", name, got[name], w)
				}
			}
		})
	}
}

func readAll(t *testing.T, file string) map[string]string {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(file)+"?mode=ro")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	got := map[string]string{}
	for name, q := range readBack {
		var v sql.NullString
		if err := db.QueryRowContext(t.Context(), q).Scan(&v); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		got[name] = v.String
	}
	return got
}

var readBack = map[string]string{
	"version":         `SELECT max(version_id) FROM goose_db_version`,
	"fk violations":   `SELECT count(*) FROM pragma_foreign_key_check`,
	"admins":          `SELECT group_concat(username, ',' ORDER BY id) FROM portal_users WHERE is_admin = 1 AND auto_approve = 1`,
	"disabled":        `SELECT group_concat(username) FROM portal_users WHERE enabled = 0`,
	"limits":          `SELECT group_concat(u.username || ' ' || s.module_type || ' ' || coalesce(s.quota_limit, 'NULL'), '|' ORDER BY u.id, s.module_type) FROM portal_user_module_settings s JOIN portal_users u ON u.id = s.user_id`,
	"statuses":        `SELECT group_concat(DISTINCT status ORDER BY status) FROM requests`,
	"entities":        `SELECT group_concat(DISTINCT entity_type ORDER BY entity_type) FROM requests`,
	"follows":         `SELECT count(*) FROM request_watchers`,
	"approved by":     `SELECT group_concat(DISTINCT u.username ORDER BY u.id) FROM requests r JOIN portal_users u ON u.id = r.approved_by`,
	"api key":         `SELECT value FROM settings WHERE key = 'api_key'`,
	"profile attrs":   `SELECT group_concat(name || ' ' || coalesce(nullif(video_codec_settings, '{"items":{}}'), hdr_settings), '|' ORDER BY id) FROM quality_profiles`,
	"client":          `SELECT type || ' ' || port || ' ' || password FROM download_clients`,
	"prowlarr":        `SELECT enabled || ' ' || url || ' ' || api_key || ' ' || (SELECT count(*) FROM prowlarr_indexer_settings) FROM prowlarr_config`,
	"admin channels":  `SELECT group_concat(type || ' ' || enabled, '|' ORDER BY type) FROM notifications`,
	"member channels": `SELECT group_concat(type, '|' ORDER BY type) FROM user_notifications`,
	"root":            `SELECT path FROM root_folders WHERE name = 'Movies'`,
	"movie path":      `SELECT path FROM movies WHERE tmdb_id = 900001`,
	"episode file":    `SELECT f.path FROM episode_files f JOIN episodes e ON e.id = f.episode_id WHERE e.season_number = 1 AND e.episode_number = 1`,
	"imported":        `SELECT CAST(imported_at AS TEXT) FROM movie_files`,
	"reset":           `SELECT CAST(period_start AS TEXT) FROM portal_user_module_settings WHERE quota_limit = 5`,
	"media links": `SELECT group_concat(coalesce(m.title, s.title), '|' ORDER BY coalesce(m.title, s.title)) FROM requests r
		LEFT JOIN movies m ON r.module_type = 'movie' AND m.id = r.media_id LEFT JOIN series s ON r.module_type = 'tv' AND s.id = r.media_id`,
}

func TestBuildRefusesAFileOutsideTheWorld(t *testing.T) {
	world := t.TempDir()
	for _, file := range []string{filepath.Join(filepath.Dir(world), "slipstream.db"), filepath.Join(world, "..", "slipstream.db"), world} {
		if err := v1db.Build(t.Context(), world, file, v1db.Description{}, v1db.Windows()); err == nil {
			t.Errorf("Build(%s) wrote outside %s", file, world)
		}
	}
}
