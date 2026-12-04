package trash

import (
	"cmp"
	"slices"
)

// offeredGroups are the display groups SlipStream offers quality profiles
// from. It leaves out SQP, whose band CONTRIBUTING.md restricts and whose
// guides moved to Discord, and TEST.
var offeredGroups = []string{"Standard", "Anime", "French", "German"}

// recommended is the quality profile first-run setup picks for each app:
// its first group-1 quality profile, which CONTRIBUTING.md calls the
// default public guide. TRaSH Guides names no default, so this is
// SlipStream's choice.
var recommended = map[App]string{
	Radarr: "d1d67249d3890e49bc12e275d989a7e9",
	Sonarr: "72dae194fc92bf828f32cde7744e51a1",
}

// Recommended is the trash_id of the quality profile first-run setup picks
// for app.
func Recommended(app App) string { return recommended[app] }

// Offer is one display group of the quality profiles SlipStream offers.
type Offer struct {
	Group           string
	QualityProfiles []QualityProfile
}

// Offered is the quality profiles SlipStream offers, by display group in
// TRaSH Guides' order and by name within one. A private quality profile
// isn't offered, and a group with none to offer is left out.
func (g *Guide) Offered() []Offer {
	var out []Offer
	for _, pg := range g.ProfileGroups {
		if !slices.Contains(offeredGroups, pg.Name) {
			continue
		}
		o := Offer{Group: pg.Name}
		for _, id := range pg.QualityProfiles {
			if p, ok := g.QualityProfiles[id]; ok && !p.Private {
				o.QualityProfiles = append(o.QualityProfiles, p)
			}
		}
		if len(o.QualityProfiles) == 0 {
			continue
		}
		slices.SortFunc(o.QualityProfiles, func(a, b QualityProfile) int { return cmp.Compare(a.Name, b.Name) })
		out = append(out, o)
	}
	return out
}

// GroupsFor are the Custom Format groups that apply to a quality profile,
// by name.
func (g *Guide) GroupsFor(qualityProfile string) []Group {
	var out []Group
	for _, gr := range g.Groups {
		if slices.Contains(gr.Include, qualityProfile) {
			out = append(out, gr)
		}
	}
	slices.SortFunc(out, func(a, b Group) int { return cmp.Compare(a.Name, b.Name) })
	return out
}

// Pick is what the Admin chose when adding a Target: the Custom Format
// groups by trash_id, and the formats chosen one at a time inside them.
// Seen is every format the picked groups offered one at a time when the
// Target last took TRaSH Guides' values, so a check can tell a new choice
// from one the Admin left unticked.
type Pick struct {
	Groups   []string `json:"groups"`
	Optional []string `json:"optional"`
	Seen     []string `json:"seen"`
}

// DefaultPick is what TRaSH Guides ticks for a quality profile: its
// default groups and the formats ticked inside them.
func (g *Guide) DefaultPick(qualityProfile string) Pick {
	var p Pick
	for _, gr := range g.GroupsFor(qualityProfile) {
		if gr.Default {
			p.Groups = append(p.Groups, gr.TrashID)
		}
	}
	for _, f := range g.choices(qualityProfile, p.Groups) {
		if f.Default {
			p.Optional = append(p.Optional, f.TrashID)
		}
	}
	return g.Settled(qualityProfile, p)
}

// choices are the formats the groups of trash_ids groups that apply to
// qualityProfile offer one at a time.
func (g *Guide) choices(qualityProfile string, groups []string) []GroupFormat {
	var out []GroupFormat
	for _, gid := range groups {
		gr, ok := g.Groups[gid]
		if !ok || !slices.Contains(gr.Include, qualityProfile) {
			continue
		}
		for _, f := range gr.Formats {
			if !f.Required {
				out = append(out, f)
			}
		}
	}
	return out
}

// Settled is p as g has it: a group that no longer applies and a format no
// longer offered drop out, and a new choice TRaSH Guides ticks is picked
// and seen. A Pick with no Seen is one the Admin just made, which saw
// every choice.
func (g *Guide) Settled(qualityProfile string, p Pick) Pick {
	out := Pick{Groups: slices.DeleteFunc(slices.Clone(p.Groups), func(id string) bool {
		gr, ok := g.Groups[id]
		return !ok || !slices.Contains(gr.Include, qualityProfile)
	})}
	for _, f := range g.choices(qualityProfile, out.Groups) {
		seen := p.Seen == nil || slices.Contains(p.Seen, f.TrashID)
		picked := slices.Contains(p.Optional, f.TrashID)
		if picked || f.Default && !seen {
			out.Optional = append(out.Optional, f.TrashID)
		}
		if seen || picked || f.Default {
			out.Seen = append(out.Seen, f.TrashID)
		}
	}
	slices.Sort(out.Optional)
	slices.Sort(out.Seen)
	out.Optional, out.Seen = slices.Compact(out.Optional), slices.Compact(out.Seen)
	return out
}

// NewChoices are the formats the picked groups offer that p has never
// seen and TRaSH Guides doesn't tick, by trash_id: choices the section
// lists, which add nothing on their own.
func (g *Guide) NewChoices(qualityProfile string, p Pick) []string {
	var out []string
	for _, f := range g.choices(qualityProfile, p.Groups) {
		if !f.Default && !slices.Contains(p.Seen, f.TrashID) {
			out = append(out, f.TrashID)
		}
	}
	return out
}
