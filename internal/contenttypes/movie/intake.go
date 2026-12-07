package movie

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/jatassi/slipstream/internal/intake"
	"github.com/jatassi/slipstream/internal/intake/v1db"
	"github.com/jatassi/slipstream/internal/library"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/works"
)

func (*Movie) IntakeV1() intake.V1Part { return v1Part{} }

// v1Part reads v1's movies module: its movies table, keyed by TMDB id.
type v1Part struct{}

// v1Own is a v1 movie's monitoring.
type v1Own struct {
	Monitored bool `json:"monitored"`
}

func (v1Part) ModuleType() string { return "movie" }

func (v1Part) Works(ctx context.Context, db *v1db.DB) ([]intake.Work, error) {
	rows, err := db.Query(ctx, `SELECT m.id, coalesce(m.tmdb_id, 0), m.title, coalesce(m.year, 0), coalesce(m.path, ''), coalesce(m.root_folder_id, 0),
		coalesce(m.quality_profile_id, 0), m.monitored, CAST(m.added_at AS TEXT),
		EXISTS (SELECT 1 FROM movie_slot_assignments a JOIN version_slots v ON v.id = a.slot_id
			WHERE a.movie_id = m.id AND v.slot_number > 1 AND (SELECT enabled FROM multi_version_settings WHERE id = 1))
		FROM movies m ORDER BY m.id`)
	if err != nil {
		return nil, fmt.Errorf("read v1's movies: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []intake.Work
	for rows.Next() {
		var (
			id, tmdb, year int64
			w              intake.Work
			own            v1Own
			added          v1db.Time
			slots          bool
		)
		if err := rows.Scan(&id, &tmdb, &w.Label, &year, &w.Path, &w.Folder, &w.Profile, &own.Monitored, &added, &slots); err != nil {
			return nil, fmt.Errorf("read v1's movies: %w", err)
		}
		w.SourceID, w.AddedAt, w.Key = strconv.FormatInt(id, 10), added.Time, keyOfV1(tmdb)
		if year > 0 {
			w.Label = fmt.Sprintf("%s (%d)", w.Label, year)
		}
		if slots {
			w.Note = intake.Because(intake.Slots)
		}
		if w.Own, err = json.Marshal(own); err != nil {
			return nil, fmt.Errorf("encode a v1 movie's monitoring: %w", err)
		}
		out = append(out, w)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read v1's movies: %w", err)
	}
	return out, nil
}

func keyOfV1(tmdb int64) works.Key {
	if tmdb == 0 {
		return ""
	}
	return works.Key(strconv.FormatInt(tmdb, 10))
}

func (v1Part) Settings(ctx context.Context, db *v1db.DB) ([]intake.Setting, error) {
	t := Def.ID()
	values, err := db.Values(ctx, "addflow_movie_search_on_add", "requests_default_movie_quota",
		"default_root_folder_movie", "default_quality_profile_movie", "default_download_client_movie", "default_indexer_movie")
	if err != nil {
		return nil, err
	}
	var out []intake.Setting
	if v, ok := values["addflow_movie_search_on_add"]; ok {
		out = append(out, intake.V1Takes("addflow_movie_search_on_add", "Search after adding a movie", intake.SectionAddDefaults, t, string(t)+".add.search", v == "true", intake.OnOff(v == "true")))
	}
	if v, ok := values["requests_default_movie_quota"]; ok {
		out = append(out, intake.V1Limit("requests_default_movie_quota", "Movie Requests a week", t, v))
	}
	out = append(out, intake.V1Defaults("movie", "movies", values)...)
	v1, err := db.Naming(ctx, "movie")
	if err != nil {
		return nil, err
	}
	return append(out, intake.V1Names("module_naming_settings.movie", "Movie file and folder names", t, declaration, Def.TRaSH(), v1, false,
		v1["movie-folder"], nil, map[string]string{"file.standard": v1["movie-file"]})), nil
}

func (v1Part) Monitor(ctx context.Context, tx *storage.Tx[storage.Library], w works.Summary, tree works.KeyTree, _, own []byte) error {
	var o v1Own
	if err := json.Unmarshal(own, &o); err != nil {
		return fmt.Errorf("decode a v1 movie's monitoring: %w", err)
	}
	on := map[works.Key]bool{}
	for _, it := range tree.Items {
		on[it.Key] = o.Monitored
	}
	if err := works.SetMonitorNewIn(ctx, tx, w.ID, o.Monitored); err != nil {
		return err
	}
	return intake.MonitorKeys(ctx, tx, w.ID, on)
}

func (v1Part) RequestKey(tmdb, _ int64) works.Key { return keyOfV1(tmdb) }

func (v1Part) Picks(e intake.Entity, _ works.KeyTree, _ []byte) (library.Picks, bool) {
	return library.Picks{}, e.Kind == "movie"
}
