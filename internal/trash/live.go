package trash

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/jatassi/slipstream/internal/formats"
	"github.com/jatassi/slipstream/internal/release"
	"github.com/jatassi/slipstream/internal/targets"
)

// conditionField is a condition's field and its name.
type conditionField struct {
	field Field
	name  string
}

// conditionFields are conds' fields in order: "condition:<name>", and a
// second of one name "condition:<name>#2".
func conditionFields(conds []formats.Condition) []conditionField {
	out := make([]conditionField, len(conds))
	seen := map[string]int{}
	for i, c := range conds {
		seen[c.Name]++
		out[i] = conditionField{Field("condition:" + c.Name), c.Name}
		if n := seen[c.Name]; n > 1 {
			out[i].field = Field(fmt.Sprintf("condition:%s#%d", c.Name, n))
		}
	}
	return out
}

type conditionValue struct {
	Kind     formats.Kind    `json:"kind"`
	Negate   bool            `json:"negate"`
	Required bool            `json:"required"`
	Fields   json.RawMessage `json:"fields"`
}

// liveFormat is f with the values of fs: its name, renaming flag and
// conditions, in theirs' order and then f's, keeping f's id, dialect and
// pasted document.
func liveFormat(f formats.Format, fs Fields, theirs []formats.Condition) (formats.Format, error) {
	out := formats.Format{ID: f.ID, Dialect: f.Dialect, Source: f.Source}
	if err := json.Unmarshal(fs["name"], &out.Name); err != nil {
		return formats.Format{}, fmt.Errorf("read the name: %w", err)
	}
	if err := json.Unmarshal(fs["includeWhenRenaming"], &out.IncludeWhenRenaming); err != nil {
		return formats.Format{}, fmt.Errorf("read the renaming flag: %w", err)
	}
	done := map[Field]bool{}
	for _, c := range append(conditionFields(theirs), conditionFields(f.Conditions)...) {
		raw, ok := fs[c.field]
		if !ok || done[c.field] {
			continue
		}
		done[c.field] = true
		var v conditionValue
		if err := json.Unmarshal(raw, &v); err != nil {
			return formats.Format{}, fmt.Errorf("read %s: %w", c.field, err)
		}
		out.Conditions = append(out.Conditions, formats.Condition{Name: c.name, Kind: v.Kind, Negate: v.Negate, Required: v.Required, Fields: v.Fields})
	}
	return out, nil
}

// liveSpec is s with the values of fs: its tiers, cutoff, score settings,
// audio language filter, sizes and the scores of the formats ids names by
// trash_id. Scores of formats ids doesn't name stay as s has them, and so
// do its name, other filters, Propers, Hold and Conversion settings.
func liveSpec(s targets.Spec, fs Fields, ids map[string]formats.ID) (targets.Spec, error) {
	out := s
	for field, into := range map[Field]any{
		"qualities": &out.Tiers, "cutoff": &out.Cutoff,
		"minimum": &out.Scores.Minimum, "upgradeUntil": &out.Scores.UpgradeUntil, "increment": &out.Scores.Increment,
	} {
		if err := json.Unmarshal(fs[field], into); err != nil {
			return targets.Spec{}, fmt.Errorf("read %s: %w", field, err)
		}
	}
	var err error
	if out.Filters.Language, err = liveLanguage(fs); err != nil {
		return targets.Spec{}, err
	}
	if out.Sizes, err = liveSizes(out.Tiers, fs); err != nil {
		return targets.Spec{}, err
	}
	if out.Scores.Formats, err = liveScores(s.Scores.Formats, fs, ids); err != nil {
		return targets.Spec{}, err
	}
	return out, nil
}

func liveLanguage(fs Fields) (targets.Filter[release.Language], error) {
	raw, ok := fs["language"]
	if !ok {
		return targets.Filter[release.Language]{Mode: targets.Any}, nil
	}
	var l struct {
		Mode   targets.Mode       `json:"mode"`
		Values []release.Language `json:"values"`
	}
	if err := json.Unmarshal(raw, &l); err != nil {
		return targets.Filter[release.Language]{}, fmt.Errorf("read language: %w", err)
	}
	return targets.Filter[release.Language]{Mode: l.Mode, Values: l.Values}, nil
}

// liveSizes are the sizes in fs of each quality of tiers: its floor where
// fs has no minimum, and no maximum where fs has none.
func liveSizes(tiers [][]release.Quality, fs Fields) (map[release.Quality]targets.Size, error) {
	out := map[release.Quality]targets.Size{}
	for _, q := range slices.Concat(tiers...) {
		size := targets.Floor(q)
		if raw, ok := fs[Field("size:"+q.String()+".min")]; ok {
			if err := json.Unmarshal(raw, &size.Min); err != nil {
				return nil, fmt.Errorf("read %s's minimum size: %w", q, err)
			}
		}
		size.Max = nil
		if raw, ok := fs[Field("size:"+q.String()+".max")]; ok {
			size.Max = new(float64)
			if err := json.Unmarshal(raw, size.Max); err != nil {
				return nil, fmt.Errorf("read %s's maximum size: %w", q, err)
			}
		}
		out[q] = size
	}
	return out, nil
}

// liveScores are scores with each format of ids, by trash_id, scored as
// fs has it.
func liveScores(scores map[formats.ID]int, fs Fields, ids map[string]formats.ID) (map[formats.ID]int, error) {
	tracked := map[formats.ID]bool{}
	for _, id := range ids {
		tracked[id] = true
	}
	out := map[formats.ID]int{}
	for id, n := range scores {
		if !tracked[id] {
			out[id] = n
		}
	}
	for field, raw := range fs {
		tid, scored := strings.CutPrefix(string(field), "score:")
		id, ok := ids[tid]
		if !scored || !ok {
			continue
		}
		var n int
		if err := json.Unmarshal(raw, &n); err != nil {
			return nil, fmt.Errorf("read %s: %w", field, err)
		}
		out[id] = n
	}
	return out, nil
}
