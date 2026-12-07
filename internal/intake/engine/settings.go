package engine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/jatassi/slipstream/internal/intake"
	"github.com/jatassi/slipstream/internal/storage"
	"strconv"
	"strings"
	"time"

	"github.com/jatassi/slipstream/internal/grabs"
	"github.com/jatassi/slipstream/internal/history"
	"github.com/jatassi/slipstream/internal/imports"
	"github.com/jatassi/slipstream/internal/requests"
	"github.com/jatassi/slipstream/internal/setting"
)

// settings reads v1's settings that no part claimed, one row per key or
// per field of a JSON value, and import_settings' columns.
func (r reader) settings(ctx context.Context, claimed map[string]bool) ([]intake.Setting, error) {
	var out []intake.Setting
	err := r.each(ctx, `SELECT key, coalesce(value, '') FROM settings ORDER BY key`, func(rows row) error {
		var key, value string
		if err := rows.Scan(&key, &value); err != nil {
			return err
		}
		if claimed[key] {
			return nil
		}
		set, err := untyped(key, value)
		if err != nil {
			return fmt.Errorf("setting %s: %w", key, err)
		}
		for _, s := range set {
			if !claimed[s.SourceID] {
				out = append(out, s)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	var (
		smallest                             int64
		extensions, level, conflict, unknown string
	)
	err = r.db.QueryRow(ctx, `SELECT minimum_file_size_mb, video_extensions, validation_level, match_conflict_behavior, unknown_media_behavior
		FROM import_settings WHERE id = 1`).Scan(&smallest, &extensions, &level, &conflict, &unknown)
	switch {
	case errors.Is(err, storage.ErrNoRows):
		return out, nil
	case err != nil:
		return nil, fmt.Errorf("read v1's import settings: %w", err)
	}
	var exts []string
	for e := range strings.SplitSeq(extensions, ",") {
		if e = strings.TrimSpace(e); e != "" {
			exts = append(exts, e)
		}
	}
	return append(out,
		take("import_settings.minimum_file_size_mb", intake.SectionImports, imports.SmallestVideo.Key, smallest*setting.MB, func(raw json.RawMessage) error {
			_, err := imports.SmallestVideo.ParseJSON(raw)
			return err
		}),
		take("import_settings.video_extensions", intake.SectionImports, imports.VideoExtensions.Key, exts, func(raw json.RawMessage) error {
			_, err := imports.VideoExtensions.ParseJSON(raw)
			return err
		}),
		none("import_settings.validation_level"),
		none("import_settings.match_conflict_behavior"),
		none("import_settings.unknown_media_behavior"),
	), nil
}

// untyped is how one v1 settings key comes over.
func untyped(key, value string) ([]intake.Setting, error) {
	switch key {
	case "rsssync_settings":
		var v struct {
			IntervalMin int64 `json:"intervalMin"`
		}
		if err := json.Unmarshal([]byte(value), &v); err != nil {
			return nil, fmt.Errorf("v1's %s: %w", key, err)
		}
		return []intake.Setting{
			off(key+".enabled", grabs.RSSOn),
			take(key+".intervalMin", intake.SectionGrabs, grabs.RSSEvery.Key, int64(time.Duration(v.IntervalMin)*time.Minute/time.Second), func(raw json.RawMessage) error {
				_, err := grabs.RSSEvery.ParseJSON(raw)
				return err
			}),
		}, nil
	case "autosearch_settings":
		var v struct {
			IntervalHours int64 `json:"intervalHours"`
		}
		if err := json.Unmarshal([]byte(value), &v); err != nil {
			return nil, fmt.Errorf("v1's %s: %w", key, err)
		}
		return []intake.Setting{
			off(key+".enabled", grabs.BacklogOn),
			take(key+".intervalHours", intake.SectionGrabs, grabs.BacklogEvery.Key, int64(time.Duration(v.IntervalHours)*time.Hour/time.Second), func(raw json.RawMessage) error {
				_, err := grabs.BacklogEvery.ParseJSON(raw)
				return err
			}),
			none(key + ".backoffThreshold"),
		}, nil
	case "history_retention":
		var v struct {
			Enabled bool  `json:"enabled"`
			Days    int64 `json:"retentionDays"`
		}
		if err := json.Unmarshal([]byte(value), &v); err != nil {
			return nil, fmt.Errorf("v1's %s: %w", key, err)
		}
		if !v.Enabled {
			return []intake.Setting{none(key)}, nil
		}
		return []intake.Setting{take(key, intake.SectionHistory, history.KeepFor.Key, int64(time.Duration(v.Days)*24*time.Hour/time.Second), func(raw json.RawMessage) error {
			_, err := history.KeepFor.ParseJSON(raw)
			return err
		})}, nil
	case "requests_search_rate_limit":
		n, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return []intake.Setting{none(key)}, nil //nolint:nilerr // a value v1 never wrote has no counterpart
		}
		return []intake.Setting{take(key, intake.SectionRequests, requests.Searches.Key, n, func(raw json.RawMessage) error {
			_, err := requests.Searches.ParseJSON(raw)
			return err
		})}, nil
	case "requests_portal_enabled":
		return []intake.Setting{take(key, intake.SectionRequests, requests.Open.Key, value == "true", func(json.RawMessage) error { return nil })}, nil
	}
	return []intake.Setting{none(key)}, nil
}

// take is a setting Section takes as key = value, staying behind with
// range's refusal when check refuses it.
func take(source string, section intake.Section, key string, value any, check func(json.RawMessage) error) intake.Setting {
	raw, err := json.Marshal(value)
	if err != nil {
		panic(err)
	}
	s := intake.Setting{SourceID: source, Label: source, Section: section, Patch: setting.Patch{key: raw}}
	if err := check(raw); err != nil {
		sentence := err.Error()
		if rerr, ok := errors.AsType[*setting.RangeError](err); ok {
			sentence = rerr.Sentence
		}
		s.Section, s.Patch, s.Stays = "", nil, intake.Because(intake.Range, "sentence", sentence)
	}
	return s
}

// off writes switch s off, whatever v1 had.
func off(source string, s setting.Switch) intake.Setting {
	return intake.Setting{SourceID: source, Label: source, Section: intake.SectionGrabs, Patch: setting.Patch{s.Key: json.RawMessage("false")}}
}

func none(source string) intake.Setting {
	return intake.Setting{SourceID: source, Label: source, Stays: intake.Because(intake.NoSetting)}
}
