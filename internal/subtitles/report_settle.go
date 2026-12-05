package subtitles

import (
	"context"
	"time"

	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/subtitles/internal/db"
)

// reportTx is the one writer of report rows in a Write that can change a
// reported file. The Write tells it events at the named sites and ends
// with done.
type reportTx struct {
	s   *Subtitles
	tx  *storage.Tx[storage.Library]
	q   *db.Queries
	now time.Time
	// touched is the reports this Write changed, files the keys to pace,
	// stages each report's stage before its first change, for
	// reports-changed, and members the reports that opened or gained a
	// member, for my-reports-changed.
	touched map[ReportID]struct{}
	files   map[files.ID]struct{}
	stages  map[ReportID]Stage
	members map[ReportID]struct{}
}

// reportsIn is tx's reportTx. It reads nothing until its first event.
func (s *Subtitles) reportsIn(_ context.Context, tx *storage.Tx[storage.Library]) *reportTx {
	return &reportTx{
		s: s, tx: tx, q: db.New(tx), now: s.cfg.Clock(),
		touched: map[ReportID]struct{}{}, files: map[files.ID]struct{}{}, stages: map[ReportID]Stage{}, members: map[ReportID]struct{}{},
	}
}

// searchPace is how settle paces the want it ends.
type searchPace uint8

//nolint:unused // RS answers each pace in S47 (Subtitle reports) wave 1
const (
	// paceOwn is a want no report holds: today's rule, priority cleared.
	paceOwn searchPace = iota
	// paceHeld is a held want: priority report, due at the pause's end or
	// within the report gap, never NULL.
	paceHeld
	// paceEarlier is a held want whose attempt is a row's
	// earlier_attempt: due now.
	paceEarlier
)

// fixed hears that a Sidecar row with a new id met k.
func (rw *reportTx) fixed(context.Context, WantKey) error { return nil }

// unfixed hears that k's Sidecar row went.
func (rw *reportTx) unfixed(context.Context, WantKey) error { return nil }

// searched hears how attempt's search of k ended: stuck when it ended
// none_passed, nothing_found, no_provider, or paused by refused keys only.
func (rw *reportTx) searched(context.Context, WantKey, storage.UUID, bool) (searchPace, error) {
	return paceOwn, nil
}

// mapFailed hears that f's audio scan failed.
func (rw *reportTx) mapFailed(context.Context, files.ID) error { return nil }

// opened marks id as opened or joined in this Write.
//
//nolint:unused // RF calls it from filing in S47 (Subtitle reports) wave 1
func (rw *reportTx) opened(ReportID) {}

// done settles every report the Write touched: closes, Needs you, pace
// and events. Running it again changes nothing.
func (rw *reportTx) done(context.Context) error { return nil }
