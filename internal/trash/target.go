package trash

import (
	"errors"
	"fmt"
	"slices"

	"golang.org/x/text/cases"

	"github.com/jatassi/slipstream/internal/release"
	"github.com/jatassi/slipstream/internal/targets"
)

// Target is a quality profile translated into SlipStream's Target, with
// the formats it needs.
type Target struct {
	App            App
	QualityProfile QualityProfile
	// Spec has no name, and no format scores, since its formats have no
	// ids until they are held. Scores holds them.
	Spec targets.Spec
	// Scores are each needed format's score by trash_id, a 0 left out.
	Scores map[string]int
	// Formats are every format the Target needs, scored or not, by
	// trash_id.
	Formats []Format
	// LeftOut are the TRaSH qualities SlipStream has no quality for.
	LeftOut []string
	// Unrefused are the TRaSH qualities the quality profile refuses that
	// read as a quality the Target accepts, so a tier can't refuse them.
	Unrefused []Unrefused
}

// Unrefused is a quality a quality profile refuses, Name, read as Quality,
// which the Target accepts.
type Unrefused struct {
	Name    string
	Quality release.Quality
}

// ErrNotInSnapshot is a quality profile the snapshot doesn't have.
var ErrNotInSnapshot = errors.New("this version of TRaSH Guides doesn't have that quality profile")

// PickError is a Pick naming a group that doesn't apply to the quality
// profile, or a format that isn't a choice of a picked group.
type PickError struct {
	Group  string
	Format string
}

func (e *PickError) Error() string {
	if e.Group != "" {
		return fmt.Sprintf("the Custom Format group %s doesn't apply to the quality profile", e.Group)
	}
	return fmt.Sprintf("the Custom Format %s isn't a choice in a picked group", e.Format)
}

// sizeFiles are Radarr's quality sizes files by whether a score set is for
// anime: TRaSH Guides' docs/json/radarr/quality-size/anime.json and
// movie.json.
var sizeFiles = map[bool]string{true: "c2aa9540a57d273a9e03a538efe0ca1b", false: "aed34b9f60ee115dfa7918b742336277"}

var animeSets = []string{"anime-radarr", "german-anime"}

// ceilings are each app's largest size, which means no maximum.
var ceilings = map[App]float64{Radarr: 2000, Sonarr: 1000}

// Target translates the quality profile with trash_id qualityProfile and
// what p picks into a Target. A quality profile the snapshot lacks is
// ErrNotInSnapshot, and a pick that doesn't fit it a *PickError.
func (g *Guide) Target(qualityProfile string, p Pick) (Target, error) {
	qp, ok := g.QualityProfiles[qualityProfile]
	if !ok {
		return Target{}, ErrNotInSnapshot
	}
	l, err := layoutOf(g.App, qp)
	if err != nil {
		return Target{}, err
	}
	tiers, cutoff := l.tiers, l.cutoff
	t := Target{App: g.App, QualityProfile: qp, Scores: map[string]int{}, LeftOut: l.leftOut, Unrefused: l.unrefused}
	t.Spec = targets.Spec{
		Tiers:   tiers,
		Cutoff:  tiers[cutoff][0],
		Propers: targets.DontPrefer,
		Scores:  targets.Scores{Minimum: qp.MinFormatScore, UpgradeUntil: qp.CutoffFormatScore, Increment: max(qp.MinUpgradeFormatScore, 1)},
	}
	if !qp.UpgradeAllowed {
		t.Spec.Cutoff = tiers[len(tiers)-1][0]
		t.Spec.Scores.UpgradeUntil = qp.MinFormatScore
	}
	if t.Spec.Filters.Language, err = languageOf(qp.Language); err != nil {
		return Target{}, err
	}
	if t.Spec.Sizes, err = g.sizes(qp, tiers); err != nil {
		return Target{}, err
	}
	needed, err := g.needed(qp, p)
	if err != nil {
		return Target{}, err
	}
	for _, id := range needed {
		f, ok := g.Formats[id]
		if !ok {
			return Target{}, fmt.Errorf("the quality profile %s needs the Custom Format %s, which TRaSH Guides doesn't have", qp.Name, id)
		}
		t.Formats = append(t.Formats, f)
		if n := f.Score(qp.ScoreSet); n != 0 {
			t.Scores[id] = n
		}
	}
	return t, nil
}

// layout is a quality profile's allowed items, top first, each as a tier
// of the qualities they read as that no tier above holds, with the index
// of the cutoff's tier: the cutoff item's, or the nearest above when it
// adds none.
type layout struct {
	tiers     [][]release.Quality
	cutoff    int
	leftOut   []string
	unrefused []Unrefused
}

func layoutOf(app App, qp QualityProfile) (layout, error) {
	l := layout{cutoff: -1}
	accepted := map[release.Quality]bool{}
	var refused []string
	for _, it := range qp.Items {
		var tier []release.Quality
		for _, name := range it.Qualities {
			q, ok := QualityOf(app, name)
			switch {
			case !ok:
				if !slices.Contains(l.leftOut, name) {
					l.leftOut = append(l.leftOut, name)
				}
			case !it.Allowed:
				refused = append(refused, name)
			case !accepted[q]:
				accepted[q] = true
				tier = append(tier, q)
			}
		}
		if len(tier) > 0 {
			l.tiers = append(l.tiers, tier)
		}
		if it.Name == qp.Cutoff {
			l.cutoff = len(l.tiers) - 1
		}
	}
	if l.cutoff < 0 {
		return layout{}, fmt.Errorf("the quality profile %s's cutoff %s is no allowed quality", qp.Name, qp.Cutoff)
	}
	for _, name := range refused {
		if q, _ := QualityOf(app, name); accepted[q] {
			l.unrefused = append(l.unrefused, Unrefused{Name: name, Quality: q})
		}
	}
	return l, nil
}

// languageOf is Radarr's language rule as an audio language filter: Any,
// and Sonarr's none, add no filter.
func languageOf(language string) (targets.Filter[release.Language], error) {
	if language == "" || language == "Any" {
		return targets.Filter[release.Language]{Mode: targets.Any}, nil
	}
	l, ok := release.UpstreamLanguage(language)
	if !ok {
		return targets.Filter[release.Language]{}, fmt.Errorf("the language %s has no ISO 639 code", language)
	}
	return targets.Filter[release.Language]{Mode: targets.Only, Values: []release.Language{l}}, nil
}

// sizes are each accepted quality's sizes from the quality profile's
// sizes file: the row of its own name, else the lowest minimum and the
// highest maximum of the rows that read as it. A ceiling is no maximum. A
// quality the file doesn't list keeps its floor.
func (g *Guide) sizes(qp QualityProfile, tiers [][]release.Quality) (map[release.Quality]targets.Size, error) {
	id := qp.SizesID
	if g.App == Radarr {
		id = sizeFiles[slices.Contains(animeSets, qp.ScoreSet)]
	}
	file, ok := g.Sizes[id]
	if !ok {
		return nil, fmt.Errorf("the quality profile %s's quality sizes %s aren't in TRaSH Guides", qp.Name, id)
	}
	rows := map[release.Quality][]QualitySize{}
	for _, r := range file.Qualities {
		if q, ok := QualityOf(g.App, r.Quality); ok && slices.ContainsFunc(tiers, func(t []release.Quality) bool { return slices.Contains(t, q) }) {
			rows[q] = append(rows[q], r)
		}
	}
	out := map[release.Quality]targets.Size{}
	for q, rs := range rows {
		row := rs[0]
		if i := slices.IndexFunc(rs, func(r QualitySize) bool { return r.Quality == q.Info().Name }); i >= 0 {
			row = rs[i]
		} else {
			for _, r := range rs[1:] {
				row.Min, row.Max = min(row.Min, r.Min), max(row.Max, r.Max)
			}
		}
		s := targets.Size{Min: row.Min}
		if row.Max < ceilings[g.App] {
			s.Max = &row.Max
		}
		out[q] = s
	}
	return out, nil
}

// needed is every format the Target scores, by trash_id: the quality
// profile's own, each picked group's required ones and the optional ones
// p picks inside them.
func (g *Guide) needed(qp QualityProfile, p Pick) ([]string, error) {
	ids := slices.Clone(qp.FormatItems)
	choices := map[string]bool{}
	for _, gid := range p.Groups {
		gr, ok := g.Groups[gid]
		if !ok || !slices.Contains(gr.Include, qp.TrashID) {
			return nil, &PickError{Group: gid}
		}
		for _, f := range gr.Formats {
			if f.Required {
				ids = append(ids, f.TrashID)
			} else {
				choices[f.TrashID] = true
			}
		}
	}
	for _, id := range p.Optional {
		if !choices[id] {
			return nil, &PickError{Format: id}
		}
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return slices.Compact(ids), nil
}

// Name is the Target's name among taken names: the highest resolution of
// its cutoff tier, such as "1080p", when no taken name folds like it, else
// the quality profile's name, else the first free of "<name> 2",
// "<name> 3" and on.
func (t Target) Name(taken []string) string {
	fold := cases.Fold()
	used := map[string]bool{}
	for _, n := range taken {
		used[fold.String(n)] = true
	}
	free := func(n string) bool { return n != "" && !used[fold.String(n)] }
	if res := t.cutoffResolution(); res != 0 && free(res.String()) {
		return res.String()
	}
	name := t.QualityProfile.Name
	for n := 2; !free(name); n++ {
		name = fmt.Sprintf("%s %d", t.QualityProfile.Name, n)
	}
	return name
}

func (t Target) cutoffResolution() release.Resolution {
	var best release.Resolution
	for _, tier := range t.Spec.Tiers {
		if !slices.Contains(tier, t.Spec.Cutoff) {
			continue
		}
		for _, q := range tier {
			if r := q.Info().Resolution; r != 0 && (best == 0 || r < best) {
				best = r
			}
		}
	}
	return best
}
