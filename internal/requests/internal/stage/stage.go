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

// Read is the readings table: the first row that holds.
func Read(Item, bool) Reading { return 0 }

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
}

type Out struct {
	Stage Stage
	// Levels is one per top level a pick touches, in tree order.
	Levels []Level
	// Delayed is zero when not Delayed.
	Delayed    Why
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

func Of(Request) Out { return Out{} }
