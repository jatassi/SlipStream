package subtitles

import (
	"fmt"
	"slices"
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

type fileRow struct {
	Report         ReportID
	File           files.ID
	Want           Want
	State          FileState
	Reason         Kept
	ReplacedAt     *time.Time
	EarlierAttempt *storage.UUID
}

type eventKind uint8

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

type event struct {
	Kind eventKind
	// Attempt is the ending attempt of evSearched, and the lease now of
	// evUnfixed and evWantBack, zero when none.
	Attempt storage.UUID
}

// next is one file row's life: the new row after e, and whether it
// changed. Following and leaving a doomed file move or delete rows in
// reportTx.leaving.
func next(r fileRow, e event) (fileRow, bool) {
	out := r
	switch {
	case e.Kind == evFixed && r.State != FileFixed:
		out = r.to(FileFixed, "")
	case e.Kind == evUnfixed && r.State != FileSearching,
		e.Kind == evWantBack && r.State == FileStuck && r.Reason == KeptNotWanted:
		out = r.to(FileSearching, "")
		if !e.Attempt.IsZero() {
			out.EarlierAttempt = &e.Attempt
		}
	case e.Kind == evSearched && r.State == FileSearching && (r.EarlierAttempt == nil || *r.EarlierAttempt != e.Attempt),
		e.Kind == evMapFailed && r.State == FileSearching:
		out = r.to(FileStuck, "")
	case e.Kind == evWantLeft && r.State != FileFixed:
		out = r.to(FileStuck, KeptNotWanted)
	case e.Kind == evEmbedded && r.State != FileFixed:
		out = r.to(FileStuck, "")
	}
	return out, out != r
}

// to is r in state with reason, the columns that go only with another
// state cleared.
func (r fileRow) to(state FileState, reason Kept) fileRow {
	r.State, r.Reason, r.EarlierAttempt = state, reason, nil
	if reason != KeptReportedAgain {
		r.ReplacedAt = nil
	}
	return r
}

// stageOf is a report's stage from whether it closed and its rows.
func stageOf(closed bool, rows []fileRow) Stage {
	switch {
	case closed:
		return StageClosed
	case slices.ContainsFunc(rows, func(r fileRow) bool { return r.State == FileStuck }):
		return StageNeedsYou
	}
	return StageSearching
}

// worse is the row kept when a moved row meets one the replacer holds:
// stuck over searching over fixed.
//
//nolint:unused // RW follows a replaced file in S47 (Subtitle reports) wave 2
func worse(a, b fileRow) fileRow {
	if b.State == FileStuck || b.State == FileSearching && a.State == FileFixed {
		return b
	}
	return a
}
