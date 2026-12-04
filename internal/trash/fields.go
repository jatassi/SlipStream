package trash

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/jatassi/slipstream/internal/formats"
	"github.com/jatassi/slipstream/internal/release"
	"github.com/jatassi/slipstream/internal/targets"
)

// FormatFields are a format's fields: its name, whether it's included when
// renaming, and each condition by name, a second of one name as
// "condition:<name>#2".
func FormatFields(f formats.Format) Fields {
	out := Fields{"name": canonical(f.Name), "includeWhenRenaming": canonical(f.IncludeWhenRenaming)}
	seen := map[string]int{}
	for _, c := range f.Conditions {
		seen[c.Name]++
		key := Field("condition:" + c.Name)
		if n := seen[c.Name]; n > 1 {
			key = Field(fmt.Sprintf("condition:%s#%d", c.Name, n))
		}
		out[key] = canonical(struct {
			Kind     formats.Kind    `json:"kind"`
			Negate   bool            `json:"negate"`
			Required bool            `json:"required"`
			Fields   json.RawMessage `json:"fields"`
		}{c.Kind, c.Negate, c.Required, canonicalRaw(c.Fields)})
	}
	return out
}

// TargetFields are a Target's fields from its Spec and its scores by
// format trash_id: its tiers, cutoff, score settings, audio language
// filter, each score and each accepted quality's sizes, a size s leaves
// out at its floor.
func TargetFields(s targets.Spec, scores map[string]int) Fields {
	out := Fields{
		"minimum":      canonical(s.Scores.Minimum),
		"upgradeUntil": canonical(s.Scores.UpgradeUntil),
		"increment":    canonical(s.Scores.Increment),
	}
	tiers := make([][]release.Quality, len(s.Tiers))
	for i, tier := range s.Tiers {
		tiers[i] = tier
		if slices.Contains(tier, s.Cutoff) {
			out["cutoff"] = canonical(tier[0])
		}
		for _, q := range tier {
			size, ok := s.Sizes[q]
			if !ok {
				size = targets.Floor(q)
			}
			out[Field("size:"+q.String()+".min")] = canonical(size.Min)
			if size.Max != nil {
				out[Field("size:"+q.String()+".max")] = canonical(*size.Max)
			}
		}
	}
	out["qualities"] = canonical(tiers)
	if l := s.Filters.Language; l.Mode != targets.Any {
		out["language"] = canonical(struct {
			Mode   targets.Mode       `json:"mode"`
			Values []release.Language `json:"values"`
		}{l.Mode, l.Values})
	}
	for id, n := range scores {
		if n != 0 {
			out[Field("score:"+id)] = canonical(n)
		}
	}
	return out
}

// Fields are t's fields as TargetFields reads them.
func (t Target) Fields() Fields { return TargetFields(t.Spec, t.Scores) }

// canonical is v as JSON with sorted keys, no spaces and no HTML escapes,
// so equal values have equal bytes.
func canonical(v any) json.RawMessage {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		panic(fmt.Sprintf("trash: write a field: %v", err))
	}
	return bytes.TrimSuffix(b.Bytes(), []byte("\n"))
}

// canonicalRaw is a condition's fields, which formats.Paste has read, as
// canonical writes them, numbers as written.
func canonicalRaw(raw json.RawMessage) json.RawMessage {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		panic(fmt.Sprintf("trash: read a condition's fields: %v", err))
	}
	return canonical(v)
}
