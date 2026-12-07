package series

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"

	"github.com/jatassi/slipstream/internal/intake"
	"github.com/jatassi/slipstream/internal/intake/v1db"
	"github.com/jatassi/slipstream/internal/library"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/works"
)

func (*Series) IntakeV1() intake.V1Part { return v1Part{} }

// v1Part reads v1's tv module: its series, seasons and episodes tables,
// keyed by TVDB id. v1 numbers seasons and episodes in Aired order.
type v1Part struct{}

// v1Own is a v1 series' monitoring: the series', and each season's and
// episode's by Aired numbers.
type v1Own struct {
	Monitored bool              `json:"monitored"`
	Seasons   map[int64]v1Level `json:"seasons,omitempty"`
}

type v1Level struct {
	Monitored bool           `json:"monitored"`
	Episodes  map[int64]bool `json:"episodes,omitempty"`
}

func (v1Part) ModuleType() string { return "tv" }

func (p v1Part) Works(ctx context.Context, db *v1db.DB) ([]intake.Work, error) {
	owns, err := p.monitoring(ctx, db)
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(ctx, `SELECT s.id, coalesce(s.tvdb_id, 0), s.title, coalesce(s.year, 0), coalesce(s.path, ''), coalesce(s.root_folder_id, 0),
		coalesce(s.quality_profile_id, 0), s.monitored, s.season_folder, coalesce(s.format_type, '') = 'anime', CAST(s.added_at AS TEXT),
		EXISTS (SELECT 1 FROM episode_slot_assignments a JOIN episodes e ON e.id = a.episode_id JOIN version_slots v ON v.id = a.slot_id
			WHERE e.series_id = s.id AND v.slot_number > 1 AND (SELECT enabled FROM multi_version_settings WHERE id = 1))
		FROM series s ORDER BY s.id`)
	if err != nil {
		return nil, fmt.Errorf("read v1's series: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []intake.Work
	for rows.Next() {
		var (
			id, tvdb, year int64
			w              intake.Work
			monitored      bool
			anime, slots   bool
			added          v1db.Time
		)
		if err := rows.Scan(&id, &tvdb, &w.Label, &year, &w.Path, &w.Folder, &w.Profile, &monitored, &w.LevelFolders, &anime, &added, &slots); err != nil {
			return nil, fmt.Errorf("read v1's series: %w", err)
		}
		w.SourceID, w.AddedAt, w.Key = strconv.FormatInt(id, 10), added.Time, keyOfV1(tvdb)
		if year > 0 {
			w.Label = fmt.Sprintf("%s (%d)", w.Label, year)
		}
		switch {
		case anime:
			w.Note = intake.Because(intake.Anime, "sentence", "Set Episode order to Absolute on the series to keep it.")
		case slots:
			w.Note = intake.Because(intake.Slots)
		}
		own := owns[id]
		own.Monitored = monitored
		if w.Own, err = json.Marshal(own); err != nil {
			return nil, fmt.Errorf("encode a v1 series' monitoring: %w", err)
		}
		out = append(out, w)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read v1's series: %w", err)
	}
	return out, nil
}

// monitoring is each v1 series' seasons' and episodes' monitoring.
func (v1Part) monitoring(ctx context.Context, db *v1db.DB) (map[int64]v1Own, error) {
	owns := map[int64]v1Own{}
	read := func(q string, put func(l *v1Level, episode int64, monitored bool)) error {
		rows, err := db.Query(ctx, q)
		if err != nil {
			return fmt.Errorf("read v1's episodes: %w", err)
		}
		defer func() { _ = rows.Close() }()
		for rows.Next() {
			var series, season, episode int64
			var monitored bool
			if err := rows.Scan(&series, &season, &episode, &monitored); err != nil {
				return fmt.Errorf("read v1's episodes: %w", err)
			}
			if owns[series].Seasons == nil {
				owns[series] = v1Own{Seasons: map[int64]v1Level{}}
			}
			l := owns[series].Seasons[season]
			put(&l, episode, monitored)
			owns[series].Seasons[season] = l
		}
		if err := rows.Err(); err != nil {
			return fmt.Errorf("read v1's episodes: %w", err)
		}
		return nil
	}
	err := read(`SELECT series_id, season_number, 0, monitored FROM seasons`, func(l *v1Level, _ int64, monitored bool) {
		l.Monitored = monitored
	})
	if err != nil {
		return nil, err
	}
	err = read(`SELECT series_id, season_number, episode_number, monitored FROM episodes`, func(l *v1Level, episode int64, monitored bool) {
		if l.Episodes == nil {
			l.Episodes = map[int64]bool{}
		}
		l.Episodes[episode] = monitored
	})
	return owns, err
}

func keyOfV1(tvdb int64) works.Key {
	if tvdb == 0 {
		return ""
	}
	return keyOf(tvdb)
}

// v1Searches and v1Presets are v1's add-flow words as the add defaults'.
var (
	v1Searches = map[string]string{
		"no": string(works.SearchNone), "all": string(works.SearchMonitored), "first_episode": string(works.SearchFirstItem),
		"first_season": string(works.SearchFirstLevel), "latest_season": string(works.SearchLatestLevel),
	}
	v1Presets = map[string]string{
		"all": string(works.PresetAll), "future": string(works.PresetFuture), "first_season": string(works.PresetFirst),
		"latest_season": string(works.PresetLatest), "none": string(works.PresetNone),
	}
)

func (v1Part) Settings(ctx context.Context, db *v1db.DB) ([]intake.Setting, error) {
	t := Def.ID()
	values, err := db.Values(ctx, "addflow_series_search_on_add", "addflow_series_monitor_on_add", "addflow_series_include_specials",
		"requests_default_tv_quota", "default_root_folder_tv", "default_quality_profile_tv", "default_download_client_tv", "default_indexer_tv")
	if err != nil {
		return nil, err
	}
	var out []intake.Setting
	word := func(source, label, key string, words map[string]string, named func(string) string) {
		v, ok := values[source]
		switch {
		case !ok:
		case words[v] == "":
			out = append(out, intake.V1Stays(source, label, intake.Because(intake.NoSetting)))
		default:
			out = append(out, intake.V1Takes(source, label, intake.SectionAddDefaults, t, key, words[v], named(words[v])))
		}
	}
	word("addflow_series_search_on_add", "Search after adding a series", string(t)+".add.search", v1Searches,
		func(v string) string { return Description.ScopeLabel(works.SearchScope(v)) })
	word("addflow_series_monitor_on_add", "Episodes to monitor when adding a series", string(t)+".add.monitor", v1Presets,
		func(v string) string { return Description.PresetLabel(works.Preset(v)) })
	if v, ok := values["addflow_series_include_specials"]; ok {
		out = append(out, intake.V1Takes("addflow_series_include_specials", "Include specials when adding a series", intake.SectionAddDefaults, t, string(t)+".add.asides", v == "true",
			intake.OnOff(v == "true")))
	}
	if v, ok := values["requests_default_tv_quota"]; ok {
		out = append(out, intake.V1Limit("requests_default_tv_quota", "Series Requests a week", t, v))
	}
	out = append(out, intake.V1Defaults("tv", "series", values)...)
	v1, err := db.Naming(ctx, "tv")
	if err != nil {
		return nil, err
	}
	return append(out, intake.V1Names("module_naming_settings.tv", "Series file and folder names", t, declaration, Def.TRaSH(), v1, true,
		v1["series-folder"], map[string]string{"levels.1": v1["season-folder"], "aside": v1["specials-folder"]},
		map[string]string{"file." + standard: v1["episode-file.standard"], "file." + daily: v1["episode-file.daily"], "file." + absolute: v1["episode-file.anime"]})), nil
}

func (v1Part) Monitor(ctx context.Context, tx *storage.Tx[storage.Library], w works.Summary, _ works.KeyTree, detail, own []byte) error {
	var o v1Own
	if err := json.Unmarshal(own, &o); err != nil {
		return fmt.Errorf("decode a v1 series' monitoring: %w", err)
	}
	rec, err := decode(detail)
	if err != nil {
		return err
	}
	on := map[works.Key]bool{}
	for _, e := range rec.Episodes {
		season, number := e.Season, e.Number
		if e.AiredSeason != nil {
			season, number = *e.AiredSeason, *e.AiredNumber
		}
		l := o.Seasons[season]
		monitored, ok := l.Episodes[number]
		if !ok || e.AiredSeason == nil {
			monitored = o.Monitored && l.Monitored
		}
		on[keyOf(int64(e.ID))] = monitored
	}
	if err := works.SetRulesIn(ctx, tx, w.ID, o.Monitored, o.Seasons[0].Monitored); err != nil {
		return err
	}
	return intake.MonitorKeys(ctx, tx, w.ID, on)
}

func (v1Part) RequestKey(_, tvdb int64) works.Key { return keyOfV1(tvdb) }

// Picks is a series Request's requested seasons as levels, none for the
// whole series, a season Request's season and requested seasons, and an
// episode Request's episode, each by its Aired numbers. A pick the
// record lacks is dropped.
func (v1Part) Picks(e intake.Entity, _ works.KeyTree, detail []byte) (library.Picks, bool) {
	rec, err := decode(detail)
	if err != nil {
		return library.Picks{}, false
	}
	var p library.Picks
	var asked []int
	switch e.Kind {
	case "series":
		if len(e.Seasons) == 0 {
			return p, true
		}
		asked = e.Seasons
	case "season":
		asked = slices.Clone(e.Seasons)
		if e.Season != nil && !slices.Contains(asked, *e.Season) {
			asked = append(asked, *e.Season)
		}
	case "episode":
		if e.Season == nil || e.Episode == nil {
			return p, false
		}
		for _, ep := range rec.Episodes {
			if ep.AiredSeason != nil && *ep.AiredSeason == int64(*e.Season) && *ep.AiredNumber == int64(*e.Episode) {
				p.Items = append(p.Items, keyOf(int64(ep.ID)))
			}
		}
		return p, len(p.Items) > 0
	default:
		return p, false
	}
	for _, s := range rec.Seasons {
		if slices.Contains(asked, int(s.Number)) {
			p.Levels = append(p.Levels, keyOf(int64(s.ID)))
		}
	}
	return p, len(p.Levels) > 0
}
