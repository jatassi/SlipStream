package updates

import (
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
func Choose(ChooseFacts) (Candidate, bool) { return Candidate{}, false }
