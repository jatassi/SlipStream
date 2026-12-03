// Package stage derives a Request's stage from its Items' facts. It is
// pure.
package stage

import (
	"time"

	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/works"
)

// Decision is requests.Decision's three values, which stage can't import.
type Decision uint8

const (
	Pending Decision = iota + 1
	Approved
	Denied
)

type Grab uint8

const (
	NoGrab Grab = iota
	GrabFetching
	GrabDownloading
	// GrabImporting is reading, sending, placing or waiting.
	GrabImporting
)

// Item is one requested Item's facts, from files.Readiness.
type Item struct {
	Key works.Key
	// Level is its top level, "" for a type with no levels.
	Level    works.Key
	Playable bool
	Released bool
	// ReleaseDay is the start of its release day in the Controller's zone,
	// zero when unknown.
	ReleaseDay time.Time
	Monitored  bool
	Grab       Grab
	// Grabs are the in-flight Grabs downloading it, for progress.
	Grabs      []storage.UUID
	Converting bool
	// Failed: a cell reads Failed.
	Failed bool
}

type Reading uint8

const (
	Playable Reading = iota + 1
	NotReleased
	Processing
	Downloading
	Searching
	Idle
)

// readings is the spec's Item table in order. An Item no row holds reads
// Idle.
var readings = [...]struct {
	is   Reading
	when func(it Item, reconciling bool) bool
}{
	{Playable, func(it Item, _ bool) bool { return it.Playable }},
	{NotReleased, func(it Item, _ bool) bool { return !it.Released }},
	{Processing, func(it Item, _ bool) bool { return it.Grab == GrabImporting || it.Converting }},
	{Downloading, func(it Item, _ bool) bool { return it.Grab == GrabFetching || it.Grab == GrabDownloading }},
	{Searching, func(it Item, reconciling bool) bool { return it.Monitored && !reconciling }},
}

// Read is the readings table: the first row that holds.
func Read(it Item, reconciling bool) Reading {
	for _, r := range readings {
		if r.when(it, reconciling) {
			return r.is
		}
	}
	return Idle
}

// Stage is a Request's stage. Its wire values are pending, approved, searching, downloading,
// processing, available and denied.
type Stage uint8

const (
	StagePending Stage = iota + 1
	StageApproved
	StageSearching
	StageDownloading
	StageProcessing
	StageAvailable
	StageDenied
)

// Why is the set of Delayed reasons that hold.
type Why uint8

const (
	DelayedNoFile Why = 1 << iota
	DelayedFailed
	DelayedUnmonitored
)

type Request struct {
	Decision  Decision
	DecidedAt time.Time
	// AvailableAt is zero until stamped.
	AvailableAt time.Time
	// InLibrary: work_id is set.
	InLibrary bool
	// Items are the picks resolved to live Items, gone picks dropped.
	Items        []Item
	Reconciling  bool
	Now          time.Time
	DelayedAfter time.Duration
}

type Level struct {
	Key   works.Key
	Stage Stage
	// Downloads are the level's own downloading Grabs.
	Downloads []storage.UUID
}

type Out struct {
	Stage Stage
	// Levels is one per top level a pick touches, in tree order.
	Levels []Level
	// Delayed is zero when not Delayed.
	Delayed Why
	// Unreleased: Pending or approved, and nothing requested is released
	// yet.
	Unreleased bool
	ReleaseDay time.Time
	// Gone: approved, not Available, and the Work left the library.
	Gone bool
	// Ready: Available holds now, so the loop stamps available_at.
	Ready bool
	// Deadline is the next time Delayed or a release could change Out,
	// zero for none.
	Deadline time.Time
	// Downloads are the Grabs whose progress the stage carries.
	Downloads []storage.UUID
}

// staged is the Request stage a released, unplayable Item's reading
// holds it at.
var staged = [...]Stage{
	Idle:        StageApproved,
	Searching:   StageSearching,
	Downloading: StageDownloading,
	Processing:  StageProcessing,
}

// Of derives r's stage, and the same per top level over that level's
// Items alone.
func Of(r Request) Out {
	out := fold(r, r.Items)
	var levels []works.Key
	byLevel := map[works.Key][]Item{}
	for _, it := range r.Items {
		if it.Level == "" {
			continue
		}
		if _, seen := byLevel[it.Level]; !seen {
			levels = append(levels, it.Level)
		}
		byLevel[it.Level] = append(byLevel[it.Level], it)
	}
	for _, l := range levels {
		lo := fold(r, byLevel[l])
		out.Levels = append(out.Levels, Level{Key: l, Stage: lo.Stage, Downloads: lo.Downloads})
	}
	return out
}

// fold reads release facts and downloads from items first, so both hold
// whatever the decision, then derives the stage.
func fold(r Request, items []Item) Out {
	var (
		out       Out
		released  bool
		release   time.Time
		downloads []storage.UUID
	)
	least := StageAvailable
	for _, it := range items {
		switch {
		case !it.Released:
			out.ReleaseDay = earliest(out.ReleaseDay, it.ReleaseDay)
			release = soonest(release, it.ReleaseDay, r.Now)
		case it.Playable:
			released = true
		default:
			released = true
			reading := Read(it, r.Reconciling)
			least = min(least, staged[reading])
			if reading == Downloading {
				downloads = append(downloads, it.Grabs...)
			}
			why, due := delay(it, r)
			out.Delayed |= why
			out.Deadline = soonest(out.Deadline, due, r.Now)
		}
	}
	out.Downloads = unique(downloads)
	if released {
		out.ReleaseDay = time.Time{}
	} else {
		out.Unreleased = len(items) > 0
	}
	switch {
	case r.Decision == Pending && out.Unreleased:
		return Out{Stage: StagePending, Unreleased: true, ReleaseDay: out.ReleaseDay, Deadline: release, Downloads: out.Downloads}
	case r.Decision == Pending:
		return Out{Stage: StagePending, Downloads: out.Downloads}
	case r.Decision == Denied:
		return Out{Stage: StageDenied, Downloads: out.Downloads}
	case !r.AvailableAt.IsZero():
		return Out{Stage: StageAvailable, Downloads: out.Downloads}
	case !r.InLibrary:
		return Out{Stage: StageApproved, Gone: true}
	case !released:
		out.Stage = StageApproved
	case least == StageAvailable:
		return Out{Stage: StageAvailable, Ready: true}
	default:
		out.Stage = least
	}
	out.Deadline = earliest(out.Deadline, release)
	return out
}

// delay is why a released, unplayable Item holds its Request Delayed, and
// when its Delayed time comes: the Delayed time after approval, or after
// its release when that is later.
func delay(it Item, r Request) (Why, time.Time) {
	start := r.DecidedAt
	if it.ReleaseDay.After(start) {
		start = it.ReleaseDay
	}
	due := start.Add(r.DelayedAfter)
	var why Why
	if !due.After(r.Now) {
		why |= DelayedNoFile
	}
	if it.Failed {
		why |= DelayedFailed
	}
	if !it.Monitored {
		why |= DelayedUnmonitored
	}
	return why, due
}

// soonest is the earlier of deadline and t, counting t only when it is
// after now.
func soonest(deadline, t, now time.Time) time.Time {
	if !t.After(now) {
		return deadline
	}
	return earliest(deadline, t)
}

// earliest is the earlier of a and b, where zero is none.
func earliest(a, b time.Time) time.Time {
	if a.IsZero() || (!b.IsZero() && b.Before(a)) {
		return b
	}
	return a
}

func unique(ids []storage.UUID) []storage.UUID {
	seen := make(map[storage.UUID]bool, len(ids))
	var out []storage.UUID
	for _, id := range ids {
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}
