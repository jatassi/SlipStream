package subtitles

import (
	"context"
	"errors"
	"slices"

	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/history/entry"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/subtitles/internal/db"
	"github.com/jatassi/slipstream/internal/works"
)

var (
	ErrReportNotFound = errors.New("no subtitle report has this id")
	ErrReportClosed   = errors.New("this subtitle report is closed")
)

// wants hears that fs's want rows may have changed: a want that left, one
// a text track now meets, or one that came back.
func (rw *reportTx) wants(ctx context.Context, fs []files.ID) error {
	rows, err := rw.openRowsOf(ctx, fs)
	if err != nil || len(rows) == 0 {
		return err
	}
	reported := make([]files.ID, len(rows))
	for i, r := range rows {
		reported[i] = r.File
	}
	reported = slices.Compact(reported)
	wants, err := rw.q.ListWantsIn(ctx, reported)
	if err != nil {
		return err
	}
	var wantless []fileRow
	for _, r := range rows {
		i := slices.IndexFunc(wants, func(w db.SubtitlesWant) bool {
			return w.FileID == r.File && w.Language == r.Want.Language.String() && w.Forced == r.Want.Forced
		})
		if i < 0 {
			wantless = append(wantless, r)
			continue
		}
		if err := rw.tell(ctx, []fileRow{r}, event{Kind: evWantBack, Attempt: wants[i].AttemptID}); err != nil {
			return err
		}
	}
	if len(wantless) == 0 {
		return nil
	}
	tracked, err := rw.embedded(ctx, reported)
	if err != nil {
		return err
	}
	for _, r := range wantless {
		e := event{Kind: evWantLeft}
		if tracked[WantKey{File: r.File, Want: r.Want}] {
			e = event{Kind: evEmbedded}
		}
		if err := rw.tell(ctx, []fileRow{r}, e); err != nil {
			return err
		}
	}
	return nil
}

// embedded is the wants of fs a text track meets, as wantsOf reads them
// now.
func (rw *reportTx) embedded(ctx context.Context, fs []files.ID) (map[WantKey]bool, error) {
	subjects, err := rw.s.cfg.Files.SubjectsOf(ctx, rw.tx, fs)
	if err != nil {
		return nil, err
	}
	c, err := rw.s.read(ctx, rw.tx, subjects)
	if err != nil {
		return nil, err
	}
	out := map[WantKey]bool{}
	for _, sub := range subjects {
		f := factsOf(sub, kindOfType(rw.s.cfg.Types[sub.Type]), ignoresOf(c.ignored[sub.ID]))
		for _, w := range wantsOf(f, c.langs[sub.Profile], func(Want) bool { return false }) {
			if w.Kind == Embedded {
				out[WantKey{File: sub.ID, Want: w.Want()}] = true
			}
		}
	}
	return out, nil
}

// leaving hears that d leaves, followed by by, or by nothing when by is
// zero. Its open rows move to by, which gets its subtitles rows first, with
// the subtitles their Members marked bad on d; with no replacer they go.
func (rw *reportTx) leaving(ctx context.Context, d, by files.ID) error {
	rows, err := rw.openRowsOf(ctx, []files.ID{d})
	if err != nil || len(rows) == 0 {
		return err
	}
	for _, r := range rows {
		if err := rw.touch(ctx, r.Report); err != nil {
			return err
		}
	}
	if !by.IsZero() {
		if err := rw.s.reconcileIn(ctx, rw.tx, rw, []files.ID{by}); err != nil {
			return err
		}
		if err := rw.q.CopyReportTried(ctx, db.CopyReportTriedParams{ToFile: by, FromFile: d}); err != nil {
			return err
		}
		if err := rw.q.MoveReportFiles(ctx, db.MoveReportFilesParams{ToFile: by, FromFile: d}); err != nil {
			return err
		}
	}
	return rw.q.DeleteReportFiles(ctx, d)
}

// worksLeaving hears that ws leave the library: each of their open
// reports closes left, before the delete takes their Items.
func (rw *reportTx) worksLeaving(ctx context.Context, ws []works.WorkID) error {
	ids, err := rw.q.ListOpenOfWorks(ctx, ws)
	if err != nil {
		return err
	}
	for _, id := range ids {
		if err := rw.touch(ctx, id); err != nil {
			return err
		}
		rw.gone[id] = struct{}{}
	}
	return nil
}

// WorksLeaving hears that ws leave the library, in the delete's Write
// before their rows go.
func (s *Subtitles) WorksLeaving(ctx context.Context, tx *storage.Tx[storage.Library], ws []works.WorkID) error {
	rw := s.reportsIn(ctx, tx)
	if err := rw.worksLeaving(ctx, ws); err != nil {
		return err
	}
	return rw.done(ctx)
}

// inherited hears that f took Sidecars parked for it by the file it
// replaced. Its rows keep their state; a want an inherited Sidecar meets
// is no longer held, so it loses the report's priority.
func (rw *reportTx) inherited(ctx context.Context, f files.ID) error {
	rows, err := rw.openRowsOf(ctx, []files.ID{f})
	if err != nil {
		return err
	}
	for _, r := range rows {
		if err := rw.touch(ctx, r.Report); err != nil {
			return err
		}
	}
	rw.files[f] = struct{}{}
	return nil
}

// orphans closes as left every open report the bulk pass finds with no
// file.
func (rw *reportTx) orphans(ctx context.Context) error {
	ids, err := rw.q.ListEmptyOpen(ctx)
	if err != nil {
		return err
	}
	for _, id := range ids {
		if err := rw.touch(ctx, id); err != nil {
			return err
		}
	}
	return nil
}

// close closes id for the Admin by, with note for its Members.
func (rw *reportTx) close(ctx context.Context, id ReportID, by identity.Admin, note string) error {
	r, err := rw.q.GetReport(ctx, id)
	switch {
	case errors.Is(err, storage.ErrNoRows):
		return ErrReportNotFound
	case err != nil:
		return err
	case !r.ClosedAt.IsZero():
		return ErrReportClosed
	}
	if err := rw.touch(ctx, id); err != nil {
		return err
	}
	var closer identity.AccountID
	if a, ok := by.Account(); ok {
		closer = a.Profile().ID
	}
	_, err = rw.q.CloseReport(ctx, db.CloseReportParams{ClosedAt: storage.FromTime(rw.now), Closed: some(string(ClosedByAdmin)), ClosedBy: closer, Note: some(note), ID: id})
	if err != nil {
		return err
	}
	ms, err := rw.q.ListReportMembers(ctx, []ReportID{id})
	if err != nil {
		return err
	}
	var readers []identity.AccountID
	for _, m := range ms {
		if m.AccountID != closer {
			readers = append(readers, m.AccountID)
		}
	}
	about, err := rw.about(ctx, r)
	if err != nil {
		return err
	}
	return reportResolvedRow.RecordTo(ctx, rw.tx, rw.s.cfg.History, ResolvedFacts{ReportFacts: about.facts(r), Closed: ClosedByAdmin, Note: note}, entry.Address{Readers: readers})
}

func (rw *reportTx) openRowsOf(ctx context.Context, fs []files.ID) ([]fileRow, error) {
	got, err := rw.q.ListOpenRowsOfFiles(ctx, fs)
	if err != nil {
		return nil, err
	}
	out := make([]fileRow, len(got))
	for i, g := range got {
		if out[i], err = rowOf(g.SubtitlesReportFile, g.Language, g.Forced); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// CloseReport closes the open report id for the Admin by, with a note
// for its Members.
func (s *Subtitles) CloseReport(ctx context.Context, by identity.Admin, id ReportID, note string) error {
	return s.cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		rw := s.reportsIn(ctx, tx)
		if err := rw.close(ctx, id, by, note); err != nil {
			return err
		}
		return rw.done(ctx)
	})
}
