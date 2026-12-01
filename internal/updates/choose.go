package updates

import (
	"slices"
	"time"

	"github.com/jatassi/slipstream/internal/semver"
	"github.com/jatassi/slipstream/internal/updates/manifest"
)

type Known struct {
	Version   semver.Version
	Channel   manifest.Channel
	Published time.Time
	Skipped   bool
	Pulled    bool
	HeldAt    *time.Time
}

type Candidate struct {
	Known
	// Notes is every version after self up to the candidate, newest
	// first: What's new.
	Notes []Known
}

type Chooser uint8

const (
	Automatic Chooser = iota
	Admin
)

type ChooseFacts struct {
	Self     Self
	Accepted semver.Version
	Versions Versions
	Known    []Known
	By       Chooser
}

// Choose is the newest verified, unpulled version above self on the chosen
// versions, never below accepted. Automatic skips a skipped version; Admin
// takes a skipped version only when it is the only one above self.
func Choose(f ChooseFacts) (Candidate, bool) {
	var above []Known
	for _, k := range f.Known {
		if f.Self.Version.Less(k.Version) && !k.Version.Less(f.Accepted) && !k.Pulled && (f.Versions == VersionsBeta || k.Channel == manifest.Stable) {
			above = append(above, k)
		}
	}
	slices.SortFunc(above, func(a, b Known) int { return b.Version.Compare(a.Version) })
	i := slices.IndexFunc(above, func(k Known) bool { return !k.Skipped })
	if i < 0 && f.By == Admin && len(above) == 1 {
		i = 0
	}
	if i < 0 {
		return Candidate{}, false
	}
	return Candidate{Known: above[i], Notes: above[i:]}, true
}
