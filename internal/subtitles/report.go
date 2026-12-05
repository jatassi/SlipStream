package subtitles

import (
	"fmt"
	"time"

	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/subtitles/internal/db"
)

type ReportID = db.ReportID

// Problem is what a Member says is wrong with a subtitle.
type Problem string

const (
	OutOfSync     Problem = "out_of_sync"
	WrongLanguage Problem = "wrong_language"
	WrongItem     Problem = "wrong_item"
	BadText       Problem = "bad_text"
	NoSubtitles   Problem = "missing"
)

var problems = []Problem{OutOfSync, WrongLanguage, WrongItem, BadText, NoSubtitles}

func ParseProblem(s string) (Problem, error) {
	for _, p := range problems {
		if string(p) == s {
			return p, nil
		}
	}
	return "", fmt.Errorf("no subtitle problem is named %q", s)
}

// FileState is where one file of a report stands.
type FileState string

const (
	FileSearching FileState = "searching"
	FileFixed     FileState = "fixed"
	FileStuck     FileState = "stuck"
)

// Kept is a stuck row's stored reason, set only when the want's live State
// can't tell it. "" words the row from the live State.
type Kept string

const (
	KeptReportedAgain Kept = "reported_again"
	KeptHasSubtitle   Kept = "has_subtitle"
	KeptNotWanted     Kept = "not_wanted"
)

// Closed is how a report closed.
type Closed string

const (
	ClosedFixed   Closed = "fixed"
	ClosedByAdmin Closed = "by_admin"
	ClosedLeft    Closed = "left"
)

// Stage is a report's stage, derived from its rows (ADR 0020).
type Stage uint8

const (
	StageSearching Stage = iota + 1
	StageNeedsYou
	StageClosed
)

var stageNames = map[Stage]string{StageSearching: "searching", StageNeedsYou: "needs_you", StageClosed: "closed"}

func (s Stage) String() string { return stageNames[s] }

//nolint:unused // RS fills the state machine in S47 (Subtitle reports) wave 1
type fileRow struct {
	Report         ReportID
	File           files.ID
	Want           Want
	State          FileState
	Reason         Kept
	ReplacedAt     *time.Time
	EarlierAttempt *storage.UUID
}

//nolint:unused // RS fills the state machine in S47 (Subtitle reports) wave 1
type eventKind uint8

//nolint:unused // RS fills the state machine in S47 (Subtitle reports) wave 1
const (
	evFixed eventKind = iota + 1
	evUnfixed
	// evSearched is a stuck ending: none_passed, nothing_found,
	// no_provider, or paused by refused keys only.
	evSearched
	evMapFailed
	evWantLeft
	evEmbedded
	evWantBack
)

//nolint:unused // RS fills the state machine in S47 (Subtitle reports) wave 1
type event struct {
	Kind eventKind
	// Attempt is the ending attempt of evSearched, and the lease now of
	// evUnfixed and evWantBack, zero when none.
	Attempt storage.UUID
}

// next is one file row's life: the new row after e, and whether it
// changed. Following and leaving a doomed file move or delete rows in
// reportTx.leaving.
//
//nolint:unused // RS fills the state machine in S47 (Subtitle reports) wave 1
func next(r fileRow, _ event) (fileRow, bool) { return r, false }

// stageOf is a report's stage from whether it closed and its rows.
//
//nolint:unused // RS fills the state machine in S47 (Subtitle reports) wave 1
func stageOf(bool, []fileRow) Stage { return 0 }

// worse is the row kept when a moved row meets one the replacer holds:
// stuck over searching over fixed.
//
//nolint:unused // RS fills the state machine in S47 (Subtitle reports) wave 1
func worse(a, _ fileRow) fileRow { return a }
