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
// per field of a JSON value, and import_settings' columns. RSS sync and
// Backlog search come over off whether or not v1 saved its own.
func (r reader) settings(ctx context.Context, claimed map[string]bool) ([]intake.Setting, error) {
	out := []intake.Setting{off("rsssync_settings.enabled", grabs.RSSOn), off("autosearch_settings.enabled", grabs.BacklogOn)}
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
		take("import_settings.minimum_file_size_mb", imports.SmallestVideo.Label, intake.SectionImports, imports.SmallestVideo.Key, smallest*setting.MB, setting.SizeWords(smallest*setting.MB), func(raw json.RawMessage) error {
			_, err := imports.SmallestVideo.ParseJSON(raw)
			return err
		}),
		take("import_settings.video_extensions", imports.VideoExtensions.Label, intake.SectionImports, imports.VideoExtensions.Key, exts, strings.Join(exts, ", "), func(raw json.RawMessage) error {
			_, err := imports.VideoExtensions.ParseJSON(raw)
			return err
		}),
		none("import_settings.validation_level", "Import validation level"),
		none("import_settings.match_conflict_behavior", "When an import matches two movies or series"),
		none("import_settings.unknown_media_behavior", "Files that match nothing on import"),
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
			take(key+".intervalMin", grabs.RSSEvery.Label, intake.SectionGrabs, grabs.RSSEvery.Key, int64(time.Duration(v.IntervalMin)*time.Minute/time.Second),
				setting.Words(time.Duration(v.IntervalMin)*time.Minute), func(raw json.RawMessage) error {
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
			take(key+".intervalHours", grabs.BacklogEvery.Label, intake.SectionGrabs, grabs.BacklogEvery.Key, int64(time.Duration(v.IntervalHours)*time.Hour/time.Second),
				setting.Words(time.Duration(v.IntervalHours)*time.Hour), func(raw json.RawMessage) error {
				_, err := grabs.BacklogEvery.ParseJSON(raw)
				return err
			}),
			none(key+".backoffThreshold", "Failed searches before automatic search backs off"),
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
			return []intake.Setting{none(key, history.KeepFor.Label)}, nil
		}
		keep := time.Duration(v.Days) * 24 * time.Hour
		return []intake.Setting{take(key, history.KeepFor.Label, intake.SectionHistory, history.KeepFor.Key, int64(keep/time.Second), setting.Words(keep), func(raw json.RawMessage) error {
			_, err := history.KeepFor.ParseJSON(raw)
			return err
		})}, nil
	case "requests_search_rate_limit":
		n, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return []intake.Setting{none(key, requests.Searches.Label)}, nil //nolint:nilerr // a value v1 never wrote has no counterpart
		}
		return []intake.Setting{take(key, requests.Searches.Label, intake.SectionRequests, requests.Searches.Key, n, setting.Grouped(n), func(raw json.RawMessage) error {
			_, err := requests.Searches.ParseJSON(raw)
			return err
		})}, nil
	case "requests_portal_enabled":
		return []intake.Setting{take(key, requests.Open.Label, intake.SectionRequests, requests.Open.Key, value == "true", intake.OnOff(value == "true"), func(json.RawMessage) error { return nil })}, nil
	}
	return []intake.Setting{none(key, labelOf(key))}, nil
}

// v1Labels is what each v1 setting with no counterpart means.
var v1Labels = map[string]string{
	"api_key":                         "API key",
	"jwt_secret":                      "Sign-in secret",
	"portal_jwt_secret":               "Requests sign-in secret",
	"server_port":                     "Server port",
	"log_level":                       "Log level",
	"log_compress":                    "Compress old logs",
	"log_max_age_days":                "Keep logs for",
	"log_max_backups":                 "Old logs to keep",
	"log_max_size_mb":                 "Largest log file",
	"external_access_enabled":         "External access",
	"update_auto_install":             "Install updates automatically",
	"webauthn_rp_id":                  "Passkey domain",
	"webauthn_rp_display_name":        "Passkey name",
	"webauthn_rp_origins":             "Passkey addresses",
	"requests_admin_notify_new":       "Tell Admins about new Requests",
	"requests_default_season_quota":   "Season Requests a week",
	"requests_default_episode_quota":  "Episode Requests a week",
	"requests_default_root_folder_id": "Library root for Requests",
}

// labelOf is what v1's setting key means, or key for one SlipStream
// doesn't know.
func labelOf(key string) string {
	if l, ok := v1Labels[key]; ok {
		return l
	}
	return key
}

// take is a setting Section takes as key = value, which words says,
// staying behind with range's refusal when check refuses it.
func take(source, label string, section intake.Section, key string, value any, words string, check func(json.RawMessage) error) intake.Setting {
	raw, err := json.Marshal(value)
	if err != nil {
		panic(err)
	}
	s := intake.Setting{SourceID: source, Label: label, Value: words, Section: section, Patch: setting.Patch{key: raw}}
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
	return intake.Setting{SourceID: source, Label: s.Label, Value: intake.OnOff(false), Section: intake.SectionGrabs, Patch: setting.Patch{s.Key: json.RawMessage("false")}}
}

func none(source, label string) intake.Setting {
	return intake.Setting{SourceID: source, Label: label, Stays: intake.Because(intake.NoSetting)}
}
