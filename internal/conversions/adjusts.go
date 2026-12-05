package conversions

import (
	"path"
	"slices"

	"github.com/jatassi/slipstream/internal/encode"
	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/targets"
)

// adjusts is the adjustments downloaded files want: a file is due on its
// own when a Grab brought it, it was never adjusted, and it landed after
// its Target's choices were turned on; an Admin's pick asks for it over a
// decline. An open adjustment stays while its file fills its Target and
// the choices are on. A file the choices leave as it is wants nothing
// unless picked.
func adjusts(ds []files.Downloaded, goals map[targets.TargetID]targets.Target, open []Row, declined map[Pair]bool, a ask) []Want {
	var out []Want
	for _, d := range ds {
		if r, ok := openAdjust(open, d.File.ID); ok {
			if p, ok := r.pair(); ok && slices.Contains(d.Fills, p.Target) && goals[p.Target].Steps != nil {
				out = append(out, Want{Pair: p, Action: ActionAdjust})
			}
			continue
		}
		t, ok := highest(d.Fills, goals)
		if !ok {
			continue
		}
		pair := Pair{Source: d.File.ID, Target: t.ID}
		picked := a.Names(d.File.ID)
		due := !d.File.GrabID.IsZero() && d.File.Steps == nil && !d.LandedAt.Before(t.Steps.Since) && !declined[pair]
		if !picked && (!due || !changes(t, d)) {
			continue
		}
		out = append(out, Want{
			Pair: pair, Action: ActionAdjust, Work: d.Work, Items: d.Items, Edition: d.Edition, Version: t.Steps.Version,
			Upgrade: d.Replaced, Grab: d.File.GrabID, SourceName: path.Base(d.File.Path),
		})
	}
	return out
}

// highest is the first Target d fills, in Profile order, with choices on.
func highest(fills []targets.TargetID, goals map[targets.TargetID]targets.Target) (targets.Target, bool) {
	for _, id := range fills {
		if t, ok := goals[id]; ok && t.Steps != nil {
			return t, true
		}
	}
	return targets.Target{}, false
}

func openAdjust(open []Row, f files.ID) (Row, bool) {
	i := slices.IndexFunc(open, func(r Row) bool { return r.Action == ActionAdjust && r.SourceFile != nil && *r.SourceFile == f })
	if i < 0 {
		return Row{}, false
	}
	return open[i], true
}

// changes is whether t's choices change d's stored record.
func changes(t targets.Target, d files.Downloaded) bool {
	src := encode.SourceOf(d.File.Media, d.File.Size)
	return encode.Adjust(t.Steps.Steps, src, targets.KeepOf(t), d.Original).Changes(src)
}
