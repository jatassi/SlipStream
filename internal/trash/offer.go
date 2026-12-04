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
type Pick struct {
	Groups   []string
	Optional []string
}

// DefaultPick is what TRaSH Guides ticks for a quality profile: its
// default groups and the formats ticked inside them.
func (g *Guide) DefaultPick(qualityProfile string) Pick {
	var p Pick
	for _, gr := range g.GroupsFor(qualityProfile) {
		if !gr.Default {
			continue
		}
		p.Groups = append(p.Groups, gr.TrashID)
		for _, f := range gr.Formats {
			if !f.Required && f.Default {
				p.Optional = append(p.Optional, f.TrashID)
			}
		}
	}
	return p
}
