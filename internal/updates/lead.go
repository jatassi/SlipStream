package updates

import (
	"time"

	"github.com/jatassi/slipstream/internal/install"
)

// RunRow is the newest updates_runs row.
type RunRow struct{}

// SpaceShort is updates_state's stored shortfall.
type SpaceShort struct{}

// FeedState is the check's streak, rate limit and last success.
type FeedState struct{}

type LeadFacts struct {
	Self        Self
	Install     install.Kind
	Settings    Settings
	Nodes       []NodeFacts
	Rows        []Row
	Run         *RunView
	Latest      *RunRow
	Candidate   *Candidate
	Space       *SpaceShort
	Reconciling bool
	Converting  []NodeName
	NextWindow  time.Time
	Check       FeedState
	Now         time.Time
	Zone        *time.Location
}

type LeadState interface{ lead() }

func Lead(LeadFacts) LeadState { return nil }
