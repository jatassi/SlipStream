package trash

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/jatassi/slipstream/internal/formats"
)

// Format is one Custom Format file of TRaSH Guides: docs/json/<app>/cf.
type Format struct {
	TrashID string
	// Format is the file pasted as S23 (Release parsing and Custom
	// Formats) pastes one, its Source the file verbatim and its Dialect
	// the app's.
	Format formats.Format
	// Scores are trash_scores: a score per score set.
	Scores map[string]int
}

// Score is f's score in set, else its default, else 0.
func (f Format) Score(set string) int {
	if n, ok := f.Scores[set]; ok {
		return n
	}
	return f.Scores[defaultSet]
}

const defaultSet = "default"

func formatOf(app App) func([]byte) (string, Format, error) {
	return func(b []byte) (string, Format, error) {
		var w struct {
			TrashID string         `json:"trash_id"`
			Scores  map[string]int `json:"trash_scores"`
		}
		if err := json.Unmarshal(b, &w); err != nil {
			return "", Format{}, fmt.Errorf("read the Custom Format: %w", err)
		}
		pasted, err := formats.Paste(b)
		if err != nil {
			return "", Format{}, err
		}
		f := pasted[0]
		f.Dialect = app.Dialect()
		return w.TrashID, Format{TrashID: w.TrashID, Format: f, Scores: w.Scores}, nil
	}
}

// QualityProfile is one quality profile file of TRaSH Guides:
// docs/json/<app>/quality-profiles.
type QualityProfile struct {
	TrashID string
	Name    string
	// Group is the sort band CONTRIBUTING.md defines: 1 is the default
	// public guide.
	Group          int
	UpgradeAllowed bool
	// Cutoff names an item of Items.
	Cutoff                string
	MinFormatScore        int
	CutoffFormatScore     int
	MinUpgradeFormatScore int
	// Items are highest priority first.
	Items []QualityItem
	// FormatItems are the formats every Target from it scores, by trash_id.
	FormatItems []string
	// ScoreSet is trash_score_set, "default" when it names none.
	ScoreSet string
	// Language is Radarr's language rule, such as "Original", "French" or
	// "Any", and "" for Sonarr.
	Language string
	// SizesID is the quality sizes file Sonarr's trash_quality_definition
	// names, and "" for Radarr.
	SizesID string
	// Private is visible: "private", a quality profile TRaSH Guides doesn't
	// show.
	Private bool
}

// QualityItem is one item of a quality profile: a quality, or a group of
// qualities ranked as one.
type QualityItem struct {
	Name    string
	Allowed bool
	// Qualities are the group's qualities, or the item's own name.
	Qualities []string
}

func qualityProfileOf(b []byte) (string, QualityProfile, error) {
	var w struct {
		TrashID               string            `json:"trash_id"`
		Name                  string            `json:"name"`
		Group                 int               `json:"group"`
		UpgradeAllowed        bool              `json:"upgradeAllowed"`
		Cutoff                string            `json:"cutoff"`
		MinFormatScore        int               `json:"minFormatScore"`
		CutoffFormatScore     int               `json:"cutoffFormatScore"`
		MinUpgradeFormatScore int               `json:"minUpgradeFormatScore"`
		Language              string            `json:"language"`
		FormatItems           map[string]string `json:"formatItems"`
		ScoreSet              string            `json:"trash_score_set"`
		QualityDefinition     map[string]string `json:"trash_quality_definition"`
		Visible               string            `json:"visible"`
		Items                 []struct {
			Name    string   `json:"name"`
			Allowed bool     `json:"allowed"`
			Items   []string `json:"items"`
		} `json:"items"`
	}
	if err := json.Unmarshal(b, &w); err != nil {
		return "", QualityProfile{}, fmt.Errorf("read the quality profile: %w", err)
	}
	if len(w.QualityDefinition) > 1 {
		return "", QualityProfile{}, fmt.Errorf("trash_quality_definition names %d quality sizes files, and a quality profile takes one", len(w.QualityDefinition))
	}
	p := QualityProfile{
		TrashID: w.TrashID, Name: w.Name, Group: w.Group, UpgradeAllowed: w.UpgradeAllowed, Cutoff: w.Cutoff,
		MinFormatScore: w.MinFormatScore, CutoffFormatScore: w.CutoffFormatScore, MinUpgradeFormatScore: w.MinUpgradeFormatScore,
		FormatItems: slices.Sorted(maps.Values(w.FormatItems)), ScoreSet: w.ScoreSet, Language: w.Language, Private: w.Visible == "private",
	}
	if p.ScoreSet == "" {
		p.ScoreSet = defaultSet
	}
	for _, id := range w.QualityDefinition {
		p.SizesID = id
	}
	for _, it := range w.Items {
		qs := it.Items
		if len(qs) == 0 {
			qs = []string{it.Name}
		}
		p.Items = append(p.Items, QualityItem{Name: it.Name, Allowed: it.Allowed, Qualities: qs})
	}
	return w.TrashID, p, nil
}

// Group is one Custom Format group file of TRaSH Guides:
// docs/json/<app>/cf-groups.
type Group struct {
	TrashID string
	Name    string
	// Default is whether TRaSH Guides ticks the group.
	Default bool
	Formats []GroupFormat
	// Include are the quality profiles it applies to, by trash_id.
	Include []string
}

// GroupFormat is one format of a group. A required one comes with the
// group, and any other is a choice of its own, ticked when Default.
type GroupFormat struct {
	TrashID  string
	Required bool
	Default  bool
}

func groupOf(b []byte) (string, Group, error) {
	var w struct {
		TrashID string `json:"trash_id"`
		Name    string `json:"name"`
		Default string `json:"default"`
		Formats []struct {
			TrashID  string `json:"trash_id"`
			Required bool   `json:"required"`
			Default  bool   `json:"default"`
		} `json:"custom_formats"`
		Profiles struct {
			Include map[string]string `json:"include"`
		} `json:"quality_profiles"`
	}
	if err := json.Unmarshal(b, &w); err != nil {
		return "", Group{}, fmt.Errorf("read the Custom Format group: %w", err)
	}
	g := Group{TrashID: w.TrashID, Name: w.Name, Default: w.Default == "true", Include: slices.Sorted(maps.Values(w.Profiles.Include))}
	for _, f := range w.Formats {
		g.Formats = append(g.Formats, GroupFormat(f))
	}
	return w.TrashID, g, nil
}

// Sizes is one quality sizes file of TRaSH Guides:
// docs/json/<app>/quality-size.
type Sizes struct {
	TrashID   string
	Type      string
	Qualities []QualitySize
}

// QualitySize is one quality's sizes in MB per minute, which Radarr and
// Sonarr read as MiB per minute.
type QualitySize struct {
	Quality string
	Min     float64
	Max     float64
}

func sizesOf(b []byte) (string, Sizes, error) {
	var w struct {
		TrashID   string `json:"trash_id"`
		Type      string `json:"type"`
		Qualities []struct {
			Quality string  `json:"quality"`
			Min     float64 `json:"min"`
			Max     float64 `json:"max"`
		} `json:"qualities"`
	}
	if err := json.Unmarshal(b, &w); err != nil {
		return "", Sizes{}, fmt.Errorf("read the quality sizes: %w", err)
	}
	s := Sizes{TrashID: w.TrashID, Type: w.Type}
	for _, q := range w.Qualities {
		s.Qualities = append(s.Qualities, QualitySize(q))
	}
	return w.TrashID, s, nil
}

// ProfileGroup is one display group of quality profiles.
type ProfileGroup struct {
	Name string
	// QualityProfiles are by trash_id.
	QualityProfiles []string
}

func profileGroupsOf(blob func(string) ([]byte, error), files []string) ([]ProfileGroup, error) {
	var out []ProfileGroup
	for _, file := range files {
		var w []struct {
			Name     string            `json:"name"`
			Profiles map[string]string `json:"profiles"`
		}
		if err := readJSON(blob, file, &w); err != nil {
			return nil, err
		}
		for _, g := range w {
			out = append(out, ProfileGroup{Name: g.Name, QualityProfiles: slices.Sorted(maps.Values(g.Profiles))})
		}
	}
	return out, nil
}

func conflictsOf(blob func(string) ([]byte, error), files []string) ([][]string, error) {
	var out [][]string
	for _, file := range files {
		var w struct {
			Sets []map[string]json.RawMessage `json:"custom_formats"`
		}
		if err := readJSON(blob, file, &w); err != nil {
			return nil, err
		}
		for _, set := range w.Sets {
			out = append(out, slices.Sorted(maps.Keys(set)))
		}
	}
	return out, nil
}

// namingOf flattens each naming file's nested sections into one map.
func namingOf(blob func(string) ([]byte, error), files []string) (map[string]string, error) {
	out := map[string]string{}
	for _, file := range files {
		var w map[string]any
		if err := readJSON(blob, file, &w); err != nil {
			return nil, err
		}
		if err := flatten(out, "", w); err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
	}
	return out, nil
}

func flatten(out map[string]string, prefix string, m map[string]any) error {
	for k, v := range m {
		key := strings.TrimPrefix(prefix+"."+k, ".")
		switch v := v.(type) {
		case string:
			out[key] = v
		case map[string]any:
			if err := flatten(out, key, v); err != nil {
				return err
			}
		default:
			return fmt.Errorf("%s is a %T, and a naming file holds templates", key, v)
		}
	}
	return nil
}
