package subtitles

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/works"
)

// ReportAsk is a Member's or an Admin's report of a Wanted Language on
// one Item.
type ReportAsk struct {
	Type    works.TypeID
	Work    works.Key
	Item    works.Key
	Want    Want
	Problem Problem
	// Note is at most 200 characters, checked by the schema and the API.
	Note string
}

var (
	ErrReportsOff      = errors.New("subtitle reports are off")
	ErrNotReportable   = errors.New("these subtitles can't be reported")
	ErrAlreadyReported = errors.New("you already reported these subtitles")
)

// LimitError is a Member's report past their reports for the day.
type LimitError struct {
	Limit  int64
	Resets time.Time
}

func (e *LimitError) Error() string {
	return fmt.Sprintf("reached the limit of %d subtitle reports a day", e.Limit)
}

// Report files by's report of ask's subtitles, or joins the open one, in
// one Write, and answers the Item as by reads it.
func (s *Subtitles) Report(context.Context, identity.Account, ReportAsk) (MemberItem, error) {
	return MemberItem{}, ErrNotReportable
}

// itemFile is one file of a Playable Item, the State of each language it
// wants (Met, Missing, Embedded) and the Sidecar that meets each Met one.
//
//nolint:unused // RF fills filing in S47 (Subtitle reports) wave 1
type itemFile struct {
	Subject files.Subject
	Wants   map[Want]State
	Sidecar map[Want]*Sidecar
}

// itemWants is the one batched read behind filing's gates, its file set,
// the Out of sync read and the Member read: each Playable Item of w's
// files, never Outcome per file.
//
//nolint:unused // RF fills filing in S47 (Subtitle reports) wave 1
func (s *Subtitles) itemWants(context.Context, storage.Reader[storage.Library], works.WorkID) (map[works.ItemID][]itemFile, error) {
	return nil, nil
}

// dayStart is the midnight before now in zone, when a Member's reports
// for the day start.
//
//nolint:unused // RF fills filing in S47 (Subtitle reports) wave 1
func dayStart(now time.Time, _ *time.Location) time.Time { return now }

// act is what filing does to one file before its row.
//
//nolint:unused // RF fills filing in S47 (Subtitle reports) wave 1
type act uint8

//nolint:unused // RF fills filing in S47 (Subtitle reports) wave 1
const (
	actNone act = iota
	actMarkBad
	actSearch
	// actRescan is a missing report on a Met file: SidecarsChanged with
	// SidecarReplaced at the Sidecar's path.
	actRescan
)

// planFile is filing's plan for one file: what it does and the row it
// writes. refused is refusedOnly for the want's kind.
//
//nolint:unused // RF fills filing in S47 (Subtitle reports) wave 1
func planFile(State, *Sidecar, bool, Problem) (act, FileState, Kept) {
	return actNone, "", ""
}
