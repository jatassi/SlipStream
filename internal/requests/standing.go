package requests

import (
	"time"

	"github.com/jatassi/slipstream/internal/grabs"
	"github.com/jatassi/slipstream/internal/works"
)

// WorkRef names a Work by its catalog key, in the library or not.
type WorkRef struct {
	Type works.TypeID
	Key  works.Key
}

// Brief is the Request a Member read names: the active one the caller
// made or follows, else the earliest active one, else the caller's own
// latest ended one (Denied, or approved with its Work gone).
type Brief struct {
	ID      ID
	Stage   Stage
	Delayed bool
	// Unreleased: nothing it requests is out yet. Pending carries it only
	// while its Work is held.
	Unreleased bool
	// ReleaseDay is the first day something it requests comes out, zero
	// unless Unreleased with a known day.
	ReleaseDay time.Time
	// Progress is summed over its requested Items' downloading Grabs, nil
	// while none downloads.
	Progress *grabs.Progress
	// Gone: approved, not Available, and the Work left the library.
	Gone      bool
	Mine      bool
	Following bool
	// Requester is the requester's display name, nil for a Former Member.
	Requester *string
}

// Release is what a read knows of when a Work not in the library comes
// out: the catalog's date in search, the type's rules in a preview.
type Release struct {
	Unreleased bool
	// Day is zero when unknown.
	Day time.Time
}

type ReadyLevel struct {
	Key   works.Key
	Label string
	// Number is the level's Position, the season's number for a series.
	Number int
}

// Ready is what of a held Work is ready to watch: the levels whose
// released Items are all Playable, and the count of the other Playable Items.
type Ready struct {
	Levels []ReadyLevel
	Items  int
}

// Standing is where one Work stands for one caller. standingOf is its
// only maker; search, the library page and the Work read share it.
type Standing struct {
	// Work is zero when not in the library.
	Work         works.WorkID
	Availability Availability
	Ready        Ready
	Unreleased   bool
	// ReleaseDay is zero unless Unreleased with a known day.
	ReleaseDay time.Time
	// Request is nil when no Request names it for the caller.
	Request *Brief
}
