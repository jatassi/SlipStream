package subtitles

import (
	"context"
	"errors"

	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/identity"
)

var (
	ErrReportNotFound = errors.New("no subtitle report has this id")
	ErrReportClosed   = errors.New("this subtitle report is closed")
)

// wants hears that fs's want rows may have changed: a want that left, one
// a text track now meets, or one that came back.
func (rw *reportTx) wants(context.Context, []files.ID) error { return nil }

// leaving hears that d leaves, followed by by, or by nothing when by is
// zero.
func (rw *reportTx) leaving(_ context.Context, _, _ files.ID) error { return nil }

// orphans closes as left every open report the bulk pass finds with no
// file.
func (rw *reportTx) orphans(context.Context) error { return nil }

// close closes id for the Admin by, with note for its Members.
//
//nolint:unused // RW fills closing in S47 (Subtitle reports) wave 2
func (rw *reportTx) close(context.Context, ReportID, identity.Admin, string) error { return nil }

// CloseReport closes the open report id for the Admin by, with a note
// for its Members.
func (s *Subtitles) CloseReport(context.Context, identity.Admin, ReportID, string) error {
	return ErrReportNotFound
}
