package engine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/jatassi/slipstream/internal/intake"
	"github.com/jatassi/slipstream/internal/storage"
	"maps"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jatassi/slipstream/internal/intake/v1db"
	"github.com/jatassi/slipstream/internal/works"
)

// v1Version is the goose version of v1 0.9.10 to 0.10.1, whose schemas
// are the same.
const v1Version = 77

// recognize is why the snapshot at file, of the source file named name,
// isn't a v1 0.10.1 database, "" when it is one.
func recognize(ctx context.Context, file, name string) (Refusal, error) {
	if strings.EqualFold(path.Base(v1db.Slashed(name)), "slipstream_dev.db") {
		return V1Developer, nil
	}
	db, err := v1db.Open(file)
	if err != nil {
		return "", err
	}
	defer func() { _ = db.Close() }()
	var tables int
	err = db.QueryRow(ctx, `SELECT count(*) FROM sqlite_master WHERE type = 'table' AND name = 'goose_db_version'`).Scan(&tables)
	if err != nil || tables == 0 {
		return NotV1, nil
	}
	var modules int
	if err := db.QueryRow(ctx, `SELECT count(*) FROM sqlite_master WHERE type = 'table' AND name IN ('goose_db_version_movie', 'goose_db_version_tv')`).Scan(&modules); err != nil {
		return "", fmt.Errorf("read v1's tables: %w", err)
	}
	var version *int64
	if err := db.QueryRow(ctx, `SELECT max(version_id) FROM goose_db_version WHERE is_applied`).Scan(&version); err != nil {
		return NotV1, nil
	}
	switch {
	case modules > 0 || version == nil || *version == 0:
		return NotV1, nil
	case *version < v1Version:
		return V1TooOld, nil
	case *version > v1Version:
		return V1TooNew, nil
	}
	return "", nil
}

// readV1 reads the snapshot at file: the tables no Content Type names
// here, and each type's through its part.
func readV1(ctx context.Context, file string, parts map[works.TypeID]intake.V1Part) (Snapshot, error) {
	db, err := v1db.Open(file)
	if err != nil {
		return Snapshot{}, err
	}
	defer func() { _ = db.Close() }()
	r := reader{db: db, parts: parts, types: map[string]works.TypeID{}}
	for _, t := range slices.Sorted(maps.Keys(parts)) {
		if m := parts[t].ModuleType(); m != "" {
			r.types[m] = t
		}
	}
	var s Snapshot
	claimed := map[string]bool{}
	for _, t := range slices.Sorted(maps.Keys(parts)) {
		ws, err := parts[t].Works(ctx, db)
		if err != nil {
			return Snapshot{}, fmt.Errorf("read v1's %s: %w", t, err)
		}
		for _, w := range ws {
			s.Works = append(s.Works, TypedWork{Type: t, Work: w})
		}
		set, err := parts[t].Settings(ctx, db)
		if err != nil {
			return Snapshot{}, fmt.Errorf("read v1's %s settings: %w", t, err)
		}
		for _, st := range set {
			claimed[st.SourceID] = true
		}
		s.Settings = append(s.Settings, set...)
	}
	steps := []func(context.Context, *Snapshot) error{r.folders, r.profiles, r.people, r.limits, r.requests, r.watchers, r.clients, r.connections, r.indexers}
	for _, step := range steps {
		if err := step(ctx, &s); err != nil {
			return Snapshot{}, err
		}
	}
	untyped, err := r.settings(ctx, claimed)
	if err != nil {
		return Snapshot{}, err
	}
	s.Settings = append(untyped, s.Settings...)
	return s, nil
}

type reader struct {
	db    *v1db.DB
	parts map[works.TypeID]intake.V1Part
	// types is each claimed module_type's Content Type.
	types map[string]works.TypeID
}

type row interface{ Scan(dest ...any) error }

// each runs q and scan on every row.
func (r reader) each(ctx context.Context, q string, scan func(row) error) error {
	rows, err := r.db.Query(ctx, q)
	if err != nil {
		return fmt.Errorf("read v1: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		if err := scan(rows); err != nil {
			return fmt.Errorf("read v1: %w", err)
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("read v1: %w", err)
	}
	return nil
}

func (r reader) folders(ctx context.Context, s *Snapshot) error {
	return r.each(ctx, `SELECT id, path, module_type FROM root_folders ORDER BY id`, func(rows row) error {
		var f Folder
		var module string
		if err := rows.Scan(&f.ID, &f.Path, &module); err != nil {
			return err
		}
		if t, ok := r.types[module]; ok {
			f.Type = t
			s.Folders = append(s.Folders, f)
		}
		return nil
	})
}

func (r reader) profiles(ctx context.Context, s *Snapshot) error {
	return r.each(ctx, `SELECT id, name, module_type, allow_auto_approve FROM quality_profiles ORDER BY id`, func(rows row) error {
		var p Profile
		var module string
		if err := rows.Scan(&p.ID, &p.Name, &module, &p.AutoApprove); err != nil {
			return err
		}
		if t, ok := r.types[module]; ok {
			p.Type = t
			s.Profiles = append(s.Profiles, p)
		}
		return nil
	})
}

func (r reader) people(ctx context.Context, s *Snapshot) error {
	return r.each(ctx, `SELECT id, username, is_admin, enabled, auto_approve, CAST(created_at AS TEXT) FROM portal_users ORDER BY id`, func(rows row) error {
		var p Person
		var enabled bool
		var created v1db.Time
		if err := rows.Scan(&p.ID, &p.Username, &p.Admin, &enabled, &p.AutoApprove, &created); err != nil {
			return err
		}
		p.Disabled, p.CreatedAt = !enabled, created.Time
		s.People = append(s.People, p)
		return nil
	})
}

func (r reader) limits(ctx context.Context, s *Snapshot) error {
	return r.each(ctx, `SELECT user_id, module_type, quota_limit, quality_profile_id FROM portal_user_module_settings ORDER BY user_id, module_type`, func(rows row) error {
		var l Limit
		var module string
		if err := rows.Scan(&l.Person, &module, &l.Quota, &l.Profile); err != nil {
			return err
		}
		t, ok := r.types[module]
		if !ok {
			return nil
		}
		l.Type = t
		s.Limits = append(s.Limits, l)
		return nil
	})
}

func (r reader) requests(ctx context.Context, s *Snapshot) error {
	return r.each(ctx, `SELECT id, user_id, module_type, entity_type, coalesce(tmdb_id, 0), coalesce(tvdb_id, 0), title, coalesce(year, 0),
		season_number, episode_number, requested_seasons, status, coalesce(monitor_type, ''), coalesce(denied_reason, ''),
		CAST(approved_at AS TEXT), approved_by, coalesce(media_id, 0), CAST(created_at AS TEXT), CAST(updated_at AS TEXT)
		FROM requests ORDER BY id`, func(rows row) error {
		var (
			q                          Request
			id, tmdb, tvdb, year, work int64
			module, monitor            string
			season, episode, approver  *int64
			seasons                    *string
			approved, created, updated v1db.Time
		)
		if err := rows.Scan(&id, &q.Requester, &module, &q.Entity.Kind, &tmdb, &tvdb, &q.Label, &year, &season, &episode, &seasons,
			&q.Status, &monitor, &q.Denied, &approved, &approver, &work, &created, &updated); err != nil {
			return err
		}
		t, ok := r.types[module]
		if !ok {
			return nil
		}
		q.SourceID, q.Type, q.Future = strconv.FormatInt(id, 10), t, monitor == "future"
		q.ApprovedAt, q.CreatedAt, q.UpdatedAt = approved.Time, created.Time, updated.Time
		if year > 0 {
			q.Label = fmt.Sprintf("%s (%d)", q.Label, year)
		}
		if work > 0 {
			q.Work = strconv.FormatInt(work, 10)
		}
		if season != nil {
			n := int(*season)
			q.Entity.Season = &n
		}
		if episode != nil {
			n := int(*episode)
			q.Entity.Episode = &n
		}
		if approver != nil {
			p := intake.PersonID(*approver)
			q.ApprovedBy = &p
		}
		if seasons != nil && *seasons != "" {
			if err := json.Unmarshal([]byte(*seasons), &q.Entity.Seasons); err != nil {
				return fmt.Errorf("request %d's requested_seasons: %w", id, err)
			}
		}
		q.Key = r.parts[t].RequestKey(tmdb, tvdb)
		s.Requests = append(s.Requests, q)
		return nil
	})
}

func (r reader) watchers(ctx context.Context, s *Snapshot) error {
	byID := map[string]int{}
	for i, q := range s.Requests {
		byID[q.SourceID] = i
	}
	return r.each(ctx, `SELECT request_id, user_id, CAST(created_at AS TEXT) FROM request_watchers ORDER BY request_id, user_id`, func(rows row) error {
		var request int64
		var w Watcher
		var at v1db.Time
		if err := rows.Scan(&request, &w.Person, &at); err != nil {
			return err
		}
		if i, ok := byID[strconv.FormatInt(request, 10)]; ok {
			w.At = at.Time
			s.Requests[i].Watchers = append(s.Requests[i].Watchers, w)
		}
		return nil
	})
}

func (r reader) clients(ctx context.Context, s *Snapshot) error {
	return r.each(ctx, `SELECT id, name, type, host, port, coalesce(username, ''), coalesce(password, ''), use_ssl, coalesce(api_key, ''),
		coalesce(category, ''), url_base, enabled, import_delay_seconds FROM download_clients ORDER BY id`, func(rows row) error {
		var c Client
		var id, delay int64
		if err := rows.Scan(&id, &c.Name, &c.Type, &c.Host, &c.Port, &c.Username, &c.Password, &c.SSL, &c.APIKey, &c.Category, &c.URLBase, &c.Enabled, &delay); err != nil {
			return err
		}
		c.SourceID, c.ImportDelay = strconv.FormatInt(id, 10), time.Duration(delay)*time.Second
		s.Clients = append(s.Clients, c)
		return nil
	})
}

func (r reader) connections(ctx context.Context, s *Snapshot) error {
	err := r.each(ctx, `SELECT id, name, type, enabled, settings, event_toggles, include_health_warnings FROM notifications ORDER BY id`, func(rows row) error {
		var c Connection
		var id int64
		var settings, events string
		if err := rows.Scan(&id, &c.Name, &c.Type, &c.Enabled, &settings, &events, &c.HealthWarnings); err != nil {
			return err
		}
		c.SourceID = "admin-" + strconv.FormatInt(id, 10)
		if err := unmarshalSettings(settings, &c.Settings); err != nil {
			return fmt.Errorf("connection %s: %w", c.Name, err)
		}
		if err := unmarshalSettings(events, &c.Events); err != nil {
			return fmt.Errorf("connection %s's events: %w", c.Name, err)
		}
		s.Connections = append(s.Connections, c)
		return nil
	})
	if err != nil {
		return err
	}
	return r.each(ctx, `SELECT id, user_id, name, type, enabled, settings, on_available, on_approved, on_denied FROM user_notifications ORDER BY id`, func(rows row) error {
		var c Connection
		var id int64
		var owner intake.PersonID
		var settings string
		if err := rows.Scan(&id, &owner, &c.Name, &c.Type, &c.Enabled, &settings, &c.OnAvailable, &c.OnApproved, &c.OnDenied); err != nil {
			return err
		}
		c.SourceID, c.Owner = "member-"+strconv.FormatInt(id, 10), &owner
		if err := unmarshalSettings(settings, &c.Settings); err != nil {
			return fmt.Errorf("connection %s: %w", c.Name, err)
		}
		s.Connections = append(s.Connections, c)
		return nil
	})
}

func unmarshalSettings[T any](raw string, into *T) error {
	if raw == "" {
		return nil
	}
	if err := json.Unmarshal([]byte(raw), into); err != nil {
		return fmt.Errorf("v1's settings JSON: %w", err)
	}
	return nil
}

func (r reader) indexers(ctx context.Context, s *Snapshot) error {
	err := r.each(ctx, `SELECT id, name FROM indexers ORDER BY id`, func(rows row) error {
		var id int64
		var name string
		if err := rows.Scan(&id, &name); err != nil {
			return err
		}
		s.Indexers = append(s.Indexers, Indexer{SourceID: strconv.FormatInt(id, 10), Label: name})
		return nil
	})
	if err != nil {
		return err
	}
	var on bool
	var url string
	err = r.db.QueryRow(ctx, `SELECT enabled, url FROM prowlarr_config WHERE id = 1`).Scan(&on, &url)
	switch {
	case errors.Is(err, storage.ErrNoRows):
		return nil
	case err != nil:
		return fmt.Errorf("read v1's Prowlarr: %w", err)
	case on:
		s.Indexers = append(s.Indexers, Indexer{SourceID: "prowlarr", Label: "Prowlarr at " + url})
	}
	return nil
}
