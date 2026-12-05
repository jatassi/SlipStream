package subtitles

import (
	"context"
	"time"

	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/works"
)

// WantReport is the open report holding one file's want: its id, and the
// file's state and stored reason.
type WantReport struct {
	ID     ReportID
	State  FileState
	Reason Kept
}

// ReportView is one open report on a Work.
type ReportView struct {
	ID    ReportID
	Item  works.Key
	Code  string
	Want  Want
	Stage Stage
	// Stuck is the first stuck file and Reason its stored reason, "" to
	// word it from that file's live State.
	Stuck  *files.ID
	Reason Kept
	// ReplacedAfter is how long after new subtitles a reported_again row
	// was reported.
	ReplacedAfter *time.Duration
	// Servers are the Media Servers covering a has_subtitle file's root.
	Servers   []string
	Files     int
	Reporters []Reporter
}

// Reporter is one Account on a report.
type Reporter struct {
	// Name is "" when the Account is gone.
	Name    string
	Problem Problem
	Note    string
	At      time.Time
	Opened  bool
}

// ReportCounts is the open reports in Needs you, for the shell.
type ReportCounts struct {
	Waiting int
	// Work is the Work of the one report waiting, nil unless Waiting is 1.
	Work *works.WorkID
}

func (s *Subtitles) ReportCounts(context.Context) (ReportCounts, error) {
	return ReportCounts{}, nil
}
