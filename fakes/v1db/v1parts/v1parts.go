// Package v1parts has stand-in parts that read v1's movies and series
// tables as plain Works keyed by their TMDB and TVDB ids, for tests of the
// Intake engine, which names no Content Type.
package v1parts

import (
	"context"
	"fmt"
	"strconv"

	"github.com/jatassi/slipstream/internal/intake"
	"github.com/jatassi/slipstream/internal/intake/v1db"
	"github.com/jatassi/slipstream/internal/library"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/works"
)

// Part reads v1's table Table of module Module, keying each row by the
// column Key, and picks a whole Work for every Request.
type Part struct {
	Module string
	Table  string
	Key    string
}

// Movies and TV read v1's movies and series tables.
var (
	Movies = Part{Module: "movie", Table: "movies", Key: "tmdb_id"}
	TV     = Part{Module: "tv", Table: "series", Key: "tvdb_id"}
)

func (p Part) ModuleType() string { return p.Module }

func (p Part) Works(ctx context.Context, db *v1db.DB) ([]intake.Work, error) {
	rows, err := db.Query(ctx, fmt.Sprintf(`SELECT id, coalesce(%s, 0), title, coalesce(year, 0), coalesce(path, ''), coalesce(root_folder_id, 0),
		coalesce(quality_profile_id, 0), CAST(added_at AS TEXT) FROM %s ORDER BY id`, p.Key, p.Table))
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []intake.Work
	for rows.Next() {
		var (
			id, key, year int64
			w             intake.Work
			added         v1db.Time
		)
		if err := rows.Scan(&id, &key, &w.Label, &year, &w.Path, &w.Folder, &w.Profile, &added); err != nil {
			return nil, fmt.Errorf("read v1's %s: %w", p.Table, err)
		}
		w.SourceID, w.AddedAt = strconv.FormatInt(id, 10), added.Time
		w.Label = fmt.Sprintf("%s (%d)", w.Label, year)
		if key > 0 {
			w.Key = works.Key(strconv.FormatInt(key, 10))
		}
		out = append(out, w)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read v1's %s: %w", p.Table, err)
	}
	return out, nil
}

func (Part) Settings(context.Context, *v1db.DB) ([]intake.Setting, error) { return nil, nil }

func (Part) Monitor(context.Context, *storage.Tx[storage.Library], works.Summary, works.KeyTree, []byte, []byte) error {
	return nil
}

func (p Part) RequestKey(tmdb, tvdb int64) works.Key {
	id := tmdb
	if p.Key == TV.Key {
		id = tvdb
	}
	if id == 0 {
		return ""
	}
	return works.Key(strconv.FormatInt(id, 10))
}

func (Part) Picks(intake.Entity, works.KeyTree, []byte) (library.Picks, bool) {
	return library.Picks{}, true
}
