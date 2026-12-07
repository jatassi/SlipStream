// Package v1db builds SlipStream v1 0.10.1 databases for tests and
// Scenarios: it applies v1's own 77 migrations, vendored from the v0.10.1
// tag, then inserts the rows v1 writes at runtime, in v1's shapes.
package v1db

import (
	"cmp"
	"context"
	"database/sql"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/pressly/goose/v3"
	_ "modernc.org/sqlite" // the driver v1 0.10.1 and this builder write with
)

//go:embed testdata/v0.10.1/*.sql
var vendored embed.FS

// Version is the goose version a v1 0.10.1 database stands at.
const Version = 77

// passwordHash is bcrypt of "password" at v1's DefaultCost.
const passwordHash = "$2a$10$..ca8jnZ6YKww85DrIpDhu1gkeT.pK8XBtcpaYpbNb7SJOVt2xxWy" //nolint:gosec // G101: a fixture hash of a known password

// Style is how the v1 that wrote a database spelled paths and times.
type Style struct {
	windows bool
	zone    *time.Location
}

// Windows is v1 on Windows five hours west of UTC: roots keep their
// backslashes, media paths have forward slashes, and Go-written times
// carry that offset.
func Windows() Style { return Style{windows: true, zone: time.FixedZone("EST", -5*60*60)} }

// Host is v1 on this machine, in its local time zone.
func Host() Style { return Style{windows: runtime.GOOS == "windows", zone: time.Local} }

// media is filepath.ToSlash(filepath.Join(root, rel...)) on the v1's OS.
func (s Style) media(root string, rel ...string) string {
	if s.windows {
		root = strings.ReplaceAll(root, `\`, "/")
	}
	return path.Join(append([]string{root}, rel...)...)
}

// goTime is a time.Time as modernc's default writer binds it: t.String().
// now adds the monotonic suffix a time.Now() value carries.
func (s Style) goTime(t time.Time, now bool) any {
	if t.IsZero() {
		return nil
	}
	v := t.In(s.zone).String()
	if now {
		v += " m=+3.000100001"
	}
	return v
}

// sqlTime is a time in CURRENT_TIMESTAMP's form.
func sqlTime(t time.Time) any {
	if t.IsZero() {
		return nil
	}
	return t.UTC().Format(time.DateTime)
}

// Build writes d to file as a v1 0.10.1 database, refusing a file outside
// world.
func Build(ctx context.Context, world, file string, d Description, s Style) error {
	if rel, err := filepath.Rel(world, file); err != nil || !filepath.IsLocal(rel) {
		return fmt.Errorf("v1db: %s is outside the world folder %s", file, world)
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o750); err != nil {
		return fmt.Errorf("v1db: %w", err)
	}
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(file)+"?_pragma=foreign_keys(0)&_pragma=journal_mode(WAL)")
	if err != nil {
		return fmt.Errorf("v1db: %w", err)
	}
	db.SetMaxOpenConns(1)
	err = build(ctx, db, d, s)
	if cerr := db.Close(); cerr != nil {
		err = errors.Join(err, fmt.Errorf("v1db: %w", cerr))
	}
	return err
}

// build migrates with foreign keys off, as v1 does, then writes d with
// them on.
func build(ctx context.Context, db *sql.DB, d Description, s Style) error {
	migrations, err := fs.Sub(vendored, "testdata/v0.10.1")
	if err != nil {
		return fmt.Errorf("v1db: %w", err)
	}
	p, err := goose.NewProvider(goose.DialectSQLite3, db, migrations)
	if err != nil {
		return fmt.Errorf("v1db: %w", err)
	}
	if _, err := p.Up(ctx); err != nil {
		return fmt.Errorf("v1db: migrate: %w", err)
	}
	if _, err := db.ExecContext(ctx, "PRAGMA foreign_keys = ON"); err != nil {
		return fmt.Errorf("v1db: %w", err)
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("v1db: %w", err)
	}
	w := writer{ctx: ctx, tx: tx, s: s, ids: map[string]int64{}}
	if err := w.write(d); err != nil {
		return errors.Join(err, tx.Rollback())
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("v1db: %w", err)
	}
	return nil
}

type writer struct {
	ctx context.Context
	tx  *sql.Tx
	s   Style
	ids map[string]int64
}

func (w writer) insert(q string, args ...any) (int64, error) {
	r, err := w.tx.ExecContext(w.ctx, q, args...)
	if err != nil {
		return 0, fmt.Errorf("v1db: %w: %s", err, q)
	}
	id, err := r.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("v1db: %w", err)
	}
	return id, nil
}

func (w writer) exec(q string, args ...any) error {
	_, err := w.insert(q, args...)
	return err
}

func key(kind string, name any) string { return fmt.Sprint(kind, "\x00", name) }

func (w writer) remember(kind string, name any, id int64) { w.ids[key(kind, name)] = id }

func (w writer) ref(kind, name string) (any, error) {
	if name == "" {
		return nil, nil
	}
	id, ok := w.ids[key(kind, name)]
	if !ok {
		return nil, fmt.Errorf("v1db: no %s named %q", kind, name)
	}
	return id, nil
}

func (w writer) write(d Description) error {
	steps := []func(Description) error{w.settings, w.users, w.profiles, w.roots, w.movies, w.series, w.limits, w.clients, w.prowlarr, w.notifications, w.connections, w.requests}
	for _, step := range steps {
		if err := step(d); err != nil {
			return err
		}
	}
	return nil
}

func (w writer) settings(d Description) error {
	for k, v := range d.Settings {
		if err := w.exec(`INSERT INTO settings (key, value, updated_at) VALUES (?, ?, CURRENT_TIMESTAMP)
			ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = CURRENT_TIMESTAMP`, k, v); err != nil {
			return err
		}
	}
	if d.MinimumFileSizeMB != nil {
		return w.exec(`UPDATE import_settings SET minimum_file_size_mb = ?`, *d.MinimumFileSizeMB)
	}
	return nil
}

func (w writer) users(d Description) error {
	for _, u := range d.Users {
		id, err := w.insert(`INSERT INTO portal_users (username, password_hash, auto_approve, enabled, is_admin, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?)`, u.Username, passwordHash, u.AutoApprove || u.Admin, !u.Disabled, u.Admin, sqlTime(u.Created), sqlTime(u.Created))
		if err != nil {
			return err
		}
		w.remember("user", u.Username, id)
	}
	return nil
}

func (w writer) profiles(d Description) error {
	for _, p := range d.Profiles {
		items := make([]profileItem, 0, len(qualities))
		for _, q := range qualities {
			items = append(items, profileItem{Quality: q, Allowed: slices.Contains(p.Allowed, q.ID)})
		}
		attrs := make([]string, 0, 4)
		for _, a := range []Attr{p.HDR, p.Video, p.Audio, p.Channels} {
			attrs = append(attrs, a.json(p.Legacy))
		}
		id, err := w.insert(`INSERT INTO quality_profiles (name, module_type, cutoff, items, hdr_settings, video_codec_settings,
			audio_codec_settings, audio_channel_settings, upgrades_enabled, allow_auto_approve, upgrade_strategy, cutoff_overrides_strategy)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			p.Name, p.Module, p.Cutoff, mustJSON(items), attrs[0], attrs[1], attrs[2], attrs[3], p.Upgrades, p.AutoApprove, p.Strategy, p.CutoffOverrides)
		if err != nil {
			return err
		}
		w.remember("profile "+string(p.Module), p.Name, id)
	}
	return nil
}

func (w writer) roots(d Description) error {
	for _, r := range d.Roots {
		id, err := w.insert(`INSERT INTO root_folders (path, name, module_type, free_space) VALUES (?, ?, ?, ?)`, r.Path, r.Name, r.Module, r.FreeSpace)
		if err != nil {
			return err
		}
		w.remember("root", r.Name, id)
	}
	return nil
}

func rootPath(d Description, name string) string {
	for _, r := range d.Roots {
		if r.Name == name {
			return r.Path
		}
	}
	return ""
}

func (w writer) movies(d Description) error {
	for _, m := range d.Movies {
		root, err := w.ref("root", m.Root)
		if err != nil {
			return err
		}
		profile, err := w.ref("profile movie", m.Profile)
		if err != nil {
			return err
		}
		by, err := w.ref("user", m.AddedBy)
		if err != nil {
			return err
		}
		dir := w.s.media(rootPath(d, m.Root), m.Folder)
		id, err := w.insert(`INSERT INTO movies (title, sort_title, year, tmdb_id, imdb_id, path, root_folder_id, quality_profile_id,
			monitored, status, release_date, added_by, added_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			m.Title, strings.ToLower(m.Title), m.Year, nullInt(m.TMDB), nullString(m.IMDB), dir, root, profile,
			m.Monitored, m.Status, w.s.goTime(m.Released, false), by, sqlTime(m.Added), sqlTime(m.Added))
		if err != nil {
			return err
		}
		w.remember("movie", m.TMDB, id)
		for _, f := range m.Files {
			if err := w.file("movie_files", "movie_id", id, w.s.media(dir, f.Name), f); err != nil {
				return err
			}
		}
	}
	return nil
}

func (w writer) file(table, owner string, ownerID int64, p string, f File) error {
	q := qualities[f.Quality-1]
	return w.exec(`INSERT INTO `+table+` (`+owner+`, path, size, quality, quality_id, resolution, imported_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		ownerID, p, f.Size, q.Name, q.ID, fmt.Sprintf("%dp", q.Resolution), w.s.goTime(f.Imported, true))
}

func (w writer) series(d Description) error {
	for _, sr := range d.Series {
		root, err := w.ref("root", sr.Root)
		if err != nil {
			return err
		}
		profile, err := w.ref("profile tv", sr.Profile)
		if err != nil {
			return err
		}
		by, err := w.ref("user", sr.AddedBy)
		if err != nil {
			return err
		}
		dir := w.s.media(rootPath(d, sr.Root), sr.Folder)
		id, err := w.insert(`INSERT INTO series (title, sort_title, year, tvdb_id, tmdb_id, path, root_folder_id, quality_profile_id,
			monitored, production_status, added_by, added_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			sr.Title, strings.ToLower(sr.Title), sr.Year, nullInt(sr.TVDB), nullInt(sr.TMDB), dir, root, profile,
			sr.Monitored, sr.Production, by, sqlTime(sr.Added), sqlTime(sr.Added))
		if err != nil {
			return err
		}
		w.remember("series", sr.TVDB, id)
		for _, se := range sr.Seasons {
			if err := w.season(id, dir, se); err != nil {
				return err
			}
		}
	}
	return nil
}

func (w writer) season(seriesID int64, dir string, se Season) error {
	if err := w.exec(`INSERT INTO seasons (series_id, season_number, monitored) VALUES (?, ?, ?)`, seriesID, se.Number, se.Monitored); err != nil {
		return err
	}
	for _, e := range se.Episodes {
		id, err := w.insert(`INSERT INTO episodes (series_id, season_number, episode_number, title, air_date, monitored, status)
			VALUES (?, ?, ?, ?, ?, ?, ?)`, seriesID, se.Number, e.Number, e.Title, w.s.goTime(e.Aired, false), e.Monitored, e.Status)
		if err != nil {
			return err
		}
		if e.File != nil {
			if err := w.file("episode_files", "episode_id", id, w.s.media(dir, e.File.Name), *e.File); err != nil {
				return err
			}
		}
	}
	return nil
}

func (w writer) limits(d Description) error {
	for _, u := range d.Users {
		for _, l := range u.Limits {
			profile, err := w.ref("profile "+string(l.Module), l.Profile)
			if err != nil {
				return err
			}
			if err := w.exec(`INSERT INTO portal_user_module_settings (user_id, module_type, quota_limit, quota_used, quality_profile_id, period_start)
				VALUES (?, ?, ?, ?, ?, ?)`, w.ids[key("user", u.Username)], l.Module, l.Quota, l.Used, profile, w.s.goTime(l.Reset, false)); err != nil {
				return err
			}
		}
	}
	return nil
}

func (w writer) clients(d Description) error {
	for _, c := range d.Clients {
		if err := w.exec(`INSERT INTO download_clients (name, type, host, port, username, password, use_ssl, api_key, category, url_base,
			priority, enabled, import_delay_seconds, cleanup_mode, seed_ratio_target) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			c.Name, c.Type, c.Host, c.Port, nullString(c.Username), nullString(c.Password), c.SSL, nullString(c.APIKey), nullString(c.Category),
			c.URLBase, c.Priority, c.Enabled, c.ImportDelay, c.Cleanup, c.SeedRatio); err != nil {
			return err
		}
	}
	return nil
}

func (w writer) prowlarr(d Description) error {
	p := d.Prowlarr
	if p == nil {
		return nil
	}
	if err := w.exec(`UPDATE prowlarr_config SET enabled = ?, url = ?, api_key = ?, updated_at = CURRENT_TIMESTAMP WHERE id = 1`, p.Enabled, p.URL, p.APIKey); err != nil {
		return err
	}
	for _, i := range p.Indexers {
		if err := w.exec(`INSERT INTO prowlarr_indexer_settings (prowlarr_indexer_id, priority, content_type) VALUES (?, ?, ?)`, i.ID, i.Priority, i.ContentType); err != nil {
			return err
		}
	}
	return nil
}

func (w writer) notifications(d Description) error {
	for _, n := range d.Notifications {
		if err := w.exec(`INSERT INTO notifications (name, type, enabled, settings, event_toggles, include_health_warnings) VALUES (?, ?, ?, ?, ?, ?)`,
			n.Name, n.Type, n.Enabled, mustJSON(n.Settings), mustJSON(n.Events), n.HealthWarnings); err != nil {
			return err
		}
	}
	return nil
}

func (w writer) connections(d Description) error {
	for _, u := range d.Users {
		for _, c := range u.Connections {
			if err := w.exec(`INSERT INTO user_notifications (user_id, type, name, settings, on_available, on_approved, on_denied, enabled)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, w.ids[key("user", u.Username)], c.Type, c.Name, mustJSON(c.Settings), c.OnAvailable, c.OnApproved, c.OnDenied, c.Enabled); err != nil {
				return err
			}
		}
	}
	return nil
}

func (w writer) requests(d Description) error {
	for _, r := range d.Requests {
		by, err := w.ref("user", r.By)
		if err != nil {
			return err
		}
		approver, err := w.ref("user", r.ApprovedBy)
		if err != nil {
			return err
		}
		module, media := "tv", w.ids[key("series", r.TVDB)]
		if r.Entity == EntityMovie {
			module, media = "movie", w.ids[key("movie", r.TMDB)]
		}
		var seasons, monitor any
		if len(r.Seasons) > 0 {
			seasons = mustJSON(r.Seasons)
		}
		if r.Future {
			monitor = "future"
		}
		id, err := w.insert(`INSERT INTO requests (user_id, module_type, entity_type, tmdb_id, tvdb_id, title, year, season_number, episode_number,
			status, monitor_type, denied_reason, approved_at, approved_by, media_id, requested_seasons, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			by, module, r.Entity, nullInt(r.TMDB), nullInt(r.TVDB), r.Title, r.Year, nullInt(int64(r.Season)), nullInt(int64(r.Episode)),
			r.Status, monitor, nullString(r.DeniedReason), sqlTime(r.Approved), approver, nullInt(media), seasons, sqlTime(r.Created), sqlTime(r.Created))
		if err != nil {
			return err
		}
		if err := w.followers(id, r.Followers); err != nil {
			return err
		}
	}
	return nil
}

func (w writer) followers(requestID int64, usernames []string) error {
	for _, u := range usernames {
		follower, err := w.ref("user", u)
		if err != nil {
			return err
		}
		if err := w.exec(`INSERT INTO request_watchers (request_id, user_id) VALUES (?, ?)`, requestID, follower); err != nil {
			return err
		}
	}
	return nil
}

func (a Attr) json(legacy bool) string {
	if legacy {
		return mustJSON(map[string]any{"mode": cmp.Or(a.Mode, "acceptable"), "values": append([]string{}, a.Values...)})
	}
	items := map[string]string{}
	for _, v := range a.Values {
		items[v] = a.Mode
	}
	return mustJSON(map[string]any{"items": items})
}

func mustJSON(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return string(b)
}

func nullInt(v int64) any {
	if v == 0 {
		return nil
	}
	return v
}

func nullString(v string) any {
	if v == "" {
		return nil
	}
	return v
}
