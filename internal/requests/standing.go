package requests

import (
	"slices"
	"time"

	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/grabs"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/release"
	"github.com/jatassi/slipstream/internal/targets"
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
// released Items are all Playable, and the count of the other Playable
// Items. Released counts its released live Items, and Playable the ones
// of those that are Playable.
type Ready struct {
	Levels   []ReadyLevel
	Items    int
	Released int
	Playable int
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

// standingOf is where ref stands for caller: w is the Work's readiness
// when the library holds it, nil otherwise, and catalog when it comes out
// by the read's own source while the library doesn't hold it. It is the
// only maker of Standing.
func (s *snapshot) standingOf(ref WorkRef, work works.WorkID, w *files.WorkReadiness, catalog Release, caller identity.AccountID) Standing {
	st := Standing{Work: work}
	rows := s.activeOn(ref)
	st.Request = s.briefOf(rows, caller)
	if st.Request == nil {
		st.Request = s.endedOf(ref, caller)
	}
	if w == nil {
		st.Availability = availabilityOf(files.WorkReadiness{}, false, len(rows) > 0)
		st.Unreleased, st.ReleaseDay = catalog.Unreleased, catalog.Day
		return st
	}
	st.Availability = availabilityOf(*w, true, len(rows) > 0)
	st.Ready = readyOf(*w)
	st.Unreleased, st.ReleaseDay = heldRelease(*w)
	return st
}

// activeOn is every active Request on ref, earliest first: Pending, or
// approved and not Available while the library holds its Work.
func (s *snapshot) activeOn(ref WorkRef) []*Row {
	var out []*Row
	for _, id := range s.byRef[ref] {
		r := s.rows[id]
		if r.Decision == Pending || r.Decision == Approved && r.AvailableAt.IsZero() && r.Work != nil {
			out = append(out, r)
		}
	}
	return out
}

// briefOf is the Request of rows the caller made or follows, else the
// earliest, nil for none.
func (s *snapshot) briefOf(rows []*Row, caller identity.AccountID) *Brief {
	if len(rows) == 0 {
		return nil
	}
	i := max(slices.IndexFunc(rows, func(r *Row) bool { return involves(r.stored, caller) }), 0)
	return briefFrom(rows[i], caller)
}

// endedOf is the caller's own latest Request on ref that is Denied, or
// approved while its Work left the library, nil for none.
func (s *snapshot) endedOf(ref WorkRef, caller identity.AccountID) *Brief {
	ids := s.byRef[ref]
	for i := len(ids) - 1; i >= 0; i-- {
		r := s.rows[ids[i]]
		if made(r.stored, caller) && (r.Decision == Denied || r.Reading.Gone) {
			return briefFrom(r, caller)
		}
	}
	return nil
}

// briefFrom is r as the caller's brief of it reads.
func briefFrom(r *Row, caller identity.AccountID) *Brief {
	b := &Brief{
		ID: r.ID, Stage: r.Reading.Stage, Delayed: r.Reading.Delayed != 0, Unreleased: r.Reading.Unreleased, ReleaseDay: r.Reading.ReleaseDay,
		Progress: r.Progress, Gone: r.Reading.Gone, Mine: made(r.stored, caller), Following: follows(r.stored, caller),
	}
	if r.Requester != nil {
		b.Requester = new(r.Requester.Name)
	}
	return b
}

// readyOf is the levels of w whose released live Items are all Playable,
// one at least, the count of its other Playable live Items, and its
// released and released Playable live Items. An aside level's Items count
// among the others.
func readyOf(w files.WorkReadiness) Ready {
	in := map[works.LevelID][]files.ItemReadiness{}
	var out Ready
	for _, it := range w.Tree.Items {
		if !it.Live() {
			continue
		}
		f := w.Items[it.ID]
		in[it.LevelID] = append(in[it.LevelID], f)
		if f.Released {
			out.Released++
			if f.Playable {
				out.Playable++
			}
		}
	}
	for _, l := range w.Tree.Levels {
		items := in[l.ID]
		delete(in, l.ID)
		if !l.Aside && whole(items) {
			out.Levels = append(out.Levels, ReadyLevel{Key: l.Key, Label: l.Label, Number: l.Position})
			continue
		}
		out.Items += playableIn(items)
	}
	for _, items := range in {
		out.Items += playableIn(items)
	}
	return out
}

// whole is whether items hold a released Item and every released one is
// Playable.
func whole(items []files.ItemReadiness) bool {
	released := false
	for _, it := range items {
		if it.Released && !it.Playable {
			return false
		}
		released = released || it.Released
	}
	return released
}

func playableIn(items []files.ItemReadiness) int {
	n := 0
	for _, it := range items {
		if it.Playable {
			n++
		}
	}
	return n
}

// heldRelease is whether w has live Items and none is released yet, and
// then the earliest day one comes out, zero when no day is known.
func heldRelease(w files.WorkReadiness) (unreleased bool, day time.Time) {
	for _, it := range w.Tree.Items {
		if !it.Live() {
			continue
		}
		f := w.Items[it.ID]
		if f.Released {
			return false, time.Time{}
		}
		unreleased = true
		if from, ok := f.Timing.From(); ok && (day.IsZero() || from.Before(day)) {
			day = from
		}
	}
	return unreleased, day
}

// catalogRelease is what the catalog's date of c says of when it comes
// out by today. An undated candidate reads released, since nothing says
// otherwise.
func catalogRelease(c works.Candidate, today time.Time) Release {
	if c.Released == (works.Date{}) {
		return Release{}
	}
	t := targets.Timing{Released: release.Known(c.Released)}
	if t.ReleasedBy(today) {
		return Release{}
	}
	day, _ := t.From()
	return Release{Unreleased: true, Day: day}
}
