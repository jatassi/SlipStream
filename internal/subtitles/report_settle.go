package subtitles

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/history/entry"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/language"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/subtitles/internal/db"
	"github.com/jatassi/slipstream/internal/works"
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
	// gone is the reports whose Work leaves the library in this Write.
	gone map[ReportID]struct{}
}

// reportsIn is tx's reportTx. It reads nothing until its first event.
func (s *Subtitles) reportsIn(_ context.Context, tx *storage.Tx[storage.Library]) *reportTx {
	return &reportTx{
		s: s, tx: tx, q: db.New(tx), now: s.cfg.Clock(),
		touched: map[ReportID]struct{}{}, files: map[files.ID]struct{}{}, stages: map[ReportID]Stage{}, members: map[ReportID]struct{}{},
		gone: map[ReportID]struct{}{},
	}
}

// searchPace is how settle paces the want it ends.
type searchPace uint8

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
func (rw *reportTx) fixed(ctx context.Context, k WantKey) error {
	rows, err := rw.rowsOfKey(ctx, k)
	if err != nil {
		return err
	}
	return rw.tell(ctx, rows, event{Kind: evFixed})
}

// unfixed hears that k's Sidecar row went.
func (rw *reportTx) unfixed(ctx context.Context, k WantKey) error {
	rows, err := rw.rowsOfKey(ctx, k)
	if err != nil || len(rows) == 0 {
		return err
	}
	lease, err := rw.lease(ctx, k)
	if err != nil {
		return err
	}
	return rw.tell(ctx, rows, event{Kind: evUnfixed, Attempt: lease})
}

// lease is the attempt holding k now, zero when none does or k's want
// went with its Sidecar.
func (rw *reportTx) lease(ctx context.Context, k WantKey) (storage.UUID, error) {
	row, err := rw.q.GetWant(ctx, wantParams(k))
	if errors.Is(err, storage.ErrNoRows) {
		return storage.UUID{}, nil
	}
	return row.AttemptID, err
}

// searched hears how attempt's search of k ended: stuck when it ended
// none_passed, nothing_found, no_provider, or paused by refused keys only.
func (rw *reportTx) searched(ctx context.Context, k WantKey, attempt storage.UUID, stuck bool) (searchPace, error) {
	rows, err := rw.rowsOfKey(ctx, k)
	if err != nil || len(rows) == 0 {
		return paceOwn, err
	}
	if stuck {
		if err := rw.tell(ctx, rows, event{Kind: evSearched, Attempt: attempt}); err != nil {
			return paceOwn, err
		}
	}
	held, err := rw.q.HeldIn(ctx, []files.ID{k.File})
	if err != nil {
		return paceOwn, err
	}
	switch {
	case !slices.ContainsFunc(held, func(h db.HeldInRow) bool { return h.Language == k.Language.String() && h.Forced == k.Forced }):
		return paceOwn, nil
	case slices.ContainsFunc(rows, func(r fileRow) bool { return r.EarlierAttempt != nil && *r.EarlierAttempt == attempt }):
		return paceEarlier, nil
	}
	return paceHeld, nil
}

// mapFailed hears that f's audio scan failed.
func (rw *reportTx) mapFailed(ctx context.Context, f files.ID) error {
	got, err := rw.q.ListOpenRowsOfFiles(ctx, []files.ID{f})
	if err != nil {
		return err
	}
	rows := make([]fileRow, len(got))
	for i, g := range got {
		if rows[i], err = rowOf(g.SubtitlesReportFile, g.Language, g.Forced); err != nil {
			return err
		}
	}
	return rw.tell(ctx, rows, event{Kind: evMapFailed})
}

// opened marks id as opened or joined in this Write.
func (rw *reportTx) opened(id ReportID) {
	rw.touched[id], rw.members[id], rw.stages[id] = struct{}{}, struct{}{}, 0
}

func (rw *reportTx) rowsOfKey(ctx context.Context, k WantKey) ([]fileRow, error) {
	got, err := rw.q.ListOpenRowsOfKey(ctx, db.ListOpenRowsOfKeyParams{FileID: k.File, Language: k.Language.String(), Forced: k.Forced})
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

func (rw *reportTx) reportRows(ctx context.Context, ids []ReportID) (map[ReportID][]fileRow, error) {
	got, err := rw.q.ListReportRows(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := map[ReportID][]fileRow{}
	for _, g := range got {
		r, err := rowOf(g.SubtitlesReportFile, g.Language, g.Forced)
		if err != nil {
			return nil, err
		}
		out[r.Report] = append(out[r.Report], r)
	}
	return out, nil
}

func rowOf(f db.SubtitlesReportFile, lang string, forced bool) (fileRow, error) {
	l, err := language.Parse(lang)
	if err != nil {
		return fileRow{}, err
	}
	r := fileRow{Report: f.ReportID, File: f.FileID, Want: Want{Language: l, Forced: forced}, State: FileState(f.State), Reason: Kept(deref(f.Reason))}
	if !f.ReplacedAt.IsZero() {
		r.ReplacedAt = new(f.ReplacedAt.Time())
	}
	if !f.EarlierAttempt.IsZero() {
		r.EarlierAttempt = new(f.EarlierAttempt)
	}
	return r, nil
}

// tell applies e to each of rows and writes each row it changed.
func (rw *reportTx) tell(ctx context.Context, rows []fileRow, e event) error {
	for _, r := range rows {
		n, changed := next(r, e)
		if !changed {
			continue
		}
		if err := rw.touch(ctx, r.Report); err != nil {
			return err
		}
		rw.files[r.File] = struct{}{}
		var replaced storage.Time
		if n.ReplacedAt != nil {
			replaced = storage.FromTime(*n.ReplacedAt)
		}
		err := rw.q.UpdateReportFile(ctx, db.UpdateReportFileParams{
			State: string(n.State), Reason: some(string(n.Reason)), ReplacedAt: replaced, EarlierAttempt: deref(n.EarlierAttempt),
			ReportID: n.Report, FileID: n.File,
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// touch notes id's stage before this Write first changes it.
func (rw *reportTx) touch(ctx context.Context, id ReportID) error {
	if _, ok := rw.touched[id]; ok {
		return nil
	}
	rows, err := rw.reportRows(ctx, []ReportID{id})
	if err != nil {
		return err
	}
	rw.touched[id], rw.stages[id] = struct{}{}, stageOf(false, rows[id])
	return nil
}

// done settles every report the Write touched: closes, Needs you, pace
// and events. Running it again changes nothing.
func (rw *reportTx) done(ctx context.Context) error {
	if len(rw.touched) == 0 {
		return nil
	}
	ids := slices.SortedFunc(maps.Keys(rw.touched), func(a, b ReportID) int { return a.Compare(b.UUID) })
	rows, err := rw.reportRows(ctx, ids)
	if err != nil {
		return err
	}
	var moved []works.WorkID
	var mine []db.SubtitlesReport
	for _, id := range ids {
		r, err := rw.q.GetReport(ctx, id)
		if err != nil {
			return err
		}
		stage, err := rw.conclude(ctx, r, rows[id])
		if err != nil {
			return err
		}
		for _, row := range rows[id] {
			rw.files[row.File] = struct{}{}
		}
		if stage != rw.stages[id] && !slices.Contains(moved, r.WorkID) {
			moved = append(moved, r.WorkID)
		}
		if _, ok := rw.members[id]; ok || stage == StageClosed {
			mine = append(mine, r)
		}
	}
	if err := rw.pace(ctx); err != nil {
		return err
	}
	told, err := rw.myReports(ctx, mine)
	if err != nil {
		return err
	}
	rw.publish(moved, told)
	clear(rw.touched)
	clear(rw.files)
	clear(rw.stages)
	clear(rw.members)
	clear(rw.gone)
	return nil
}

// conclude closes r as left when its Work leaves or no row is left, and
// as fixed when every row is fixed. It records
// that it needs you the first time a row is stuck, and answers its stage.
func (rw *reportTx) conclude(ctx context.Context, r db.SubtitlesReport, rows []fileRow) (Stage, error) {
	if !r.ClosedAt.IsZero() {
		return StageClosed, nil
	}
	_, gone := rw.gone[r.ID]
	switch {
	case gone, len(rows) == 0:
		return StageClosed, rw.closeAs(ctx, r, ClosedLeft)
	case !slices.ContainsFunc(rows, func(row fileRow) bool { return row.State != FileFixed }):
		return StageClosed, rw.closeAs(ctx, r, ClosedFixed)
	}
	stage := stageOf(false, rows)
	if stage != StageNeedsYou || !r.NeedsYouAt.IsZero() {
		return stage, nil
	}
	n, err := rw.q.SetNeedsYou(ctx, db.SetNeedsYouParams{NeedsYouAt: storage.FromTime(rw.now), ID: r.ID})
	if err != nil || n == 0 {
		return stage, err
	}
	stuck := rows[slices.IndexFunc(rows, func(row fileRow) bool { return row.State == FileStuck })]
	f, err := rw.needsYou(ctx, r, stuck)
	if err != nil {
		return stage, err
	}
	return stage, reportNeedsYouRow.Record(ctx, rw.tx, rw.s.cfg.History, f)
}

// closeAs closes r as how and tells each of its Accounts.
func (rw *reportTx) closeAs(ctx context.Context, r db.SubtitlesReport, how Closed) error {
	n, err := rw.q.CloseReport(ctx, db.CloseReportParams{ClosedAt: storage.FromTime(rw.now), Closed: some(string(how)), ID: r.ID})
	if err != nil || n == 0 {
		return err
	}
	ms, err := rw.q.ListReportMembers(ctx, []ReportID{r.ID})
	if err != nil {
		return err
	}
	readers := make([]identity.AccountID, len(ms))
	for i, m := range ms {
		readers[i] = m.AccountID
	}
	about, err := rw.about(ctx, r)
	if err != nil {
		return err
	}
	return reportResolvedRow.RecordTo(ctx, rw.tx, rw.s.cfg.History, ResolvedFacts{ReportFacts: about.facts(r), Closed: how}, entry.Address{Readers: readers})
}

// needsYou is the facts of r's Needs you entry, from its first stuck row:
// the stored reason, else the want's live State.
func (rw *reportTx) needsYou(ctx context.Context, r db.SubtitlesReport, stuck fileRow) (NeedsYouFacts, error) {
	about, err := rw.about(ctx, r)
	if err != nil {
		return NeedsYouFacts{}, err
	}
	f := NeedsYouFacts{ReportFacts: about.facts(r), Reason: stuck.Reason}
	switch stuck.Reason {
	case KeptReportedAgain:
		f.After = new(rw.now.Sub(*stuck.ReplacedAt))
	case KeptHasSubtitle:
		subs, err := rw.s.cfg.Files.SubjectsOf(ctx, rw.tx, []files.ID{stuck.File})
		if err != nil {
			return f, err
		}
		if len(subs) == 0 {
			return f, fmt.Errorf("file %s: %w", stuck.File, files.ErrNoFile)
		}
		f.Servers, err = rw.s.cfg.MediaServers.Covering(ctx, rw.tx, subs[0].Root)
		return f, err
	case KeptNotWanted:
	case "":
		st, err := rw.s.Outcome(ctx, rw.tx, stuck.File, stuck.Want)
		if err != nil {
			return f, err
		}
		f.Track, f.Upload, f.Missing = st.Kind == Embedded, st.Kind == Met, missingNames[st.Missing]
	}
	return f, nil
}

// pace makes each touched key's priority the held predicate: report and
// due now while held, cleared once not.
func (rw *reportTx) pace(ctx context.Context) error {
	if len(rw.files) == 0 {
		return nil
	}
	fs := slices.Collect(maps.Keys(rw.files))
	if err := rw.q.PaceHeld(ctx, db.PaceHeldParams{Now: storage.FromTime(rw.now), FileIds: fs}); err != nil {
		return err
	}
	if err := rw.q.ReleaseUnheld(ctx, fs); err != nil {
		return err
	}
	rw.s.drain.soon()
	return nil
}

// told is one my-reports-changed for one Account.
type told struct {
	account identity.AccountID
	v       MyReportsChanged
}

// myReports is a my-reports-changed for each Account on each of rs.
func (rw *reportTx) myReports(ctx context.Context, rs []db.SubtitlesReport) ([]told, error) {
	if len(rs) == 0 {
		return nil, nil
	}
	ids := make([]ReportID, len(rs))
	for i, r := range rs {
		ids[i] = r.ID
	}
	ms, err := rw.q.ListReportMembers(ctx, ids)
	if err != nil {
		return nil, err
	}
	var out []told
	for _, r := range rs {
		about, err := rw.about(ctx, r)
		if err != nil {
			return nil, err
		}
		v := MyReportsChanged{ContentType: string(about.work.Type), WorkKey: string(about.workKey), ItemKey: string(about.itemKey)}
		for _, m := range ms {
			if m.ReportID == r.ID {
				out = append(out, told{account: m.AccountID, v: v})
			}
		}
	}
	return out, nil
}

// publish tells the Admins of moved and each Account of its reports once
// the Write has committed. It publishes on a fresh context, since the
// Write's still reads as writing and live refuses a Publish inside one.
func (rw *reportTx) publish(moved []works.WorkID, mine []told) {
	if len(moved) == 0 && len(mine) == 0 {
		return
	}
	time.AfterFunc(rw.s.cfg.Timings.WakeDelay, func() {
		ctx := context.Background()
		if len(moved) > 0 {
			rw.s.cfg.Reports.Publish(ctx, ReportsChanged{WorkIDs: changedOf(moved, nil).WorkIDs})
		}
		for _, m := range mine {
			rw.s.cfg.MyReports.Publish(ctx, m.account.UUID, m.v)
		}
	})
}

// reportAbout is a report's Work and Item as History and a Member's
// event name them.
type reportAbout struct {
	work             entry.Work
	workKey, itemKey works.Key
	code, language   string
}

func (rw *reportTx) about(ctx context.Context, r db.SubtitlesReport) (reportAbout, error) {
	work, err := entry.WorkIn(ctx, rw.tx, rw.s.cfg.Works, r.WorkID)
	if err != nil {
		return reportAbout{}, err
	}
	tree, err := rw.s.cfg.Works.TreeIn(ctx, rw.tx, r.WorkID)
	if err != nil {
		return reportAbout{}, err
	}
	i := slices.IndexFunc(tree.Items, func(it works.Item) bool { return it.ID == r.ItemID })
	if i < 0 {
		return reportAbout{}, fmt.Errorf("read the Item %s: %w", r.ItemID, storage.ErrNoRows)
	}
	l, err := language.Parse(r.Language)
	if err != nil {
		return reportAbout{}, err
	}
	desc, _ := rw.s.cfg.Works.Describe(work.Type)
	it := tree.Items[i]
	return reportAbout{work: work, workKey: tree.Key, itemKey: it.Key, code: works.CodeOf(desc, it), language: l.Name()}, nil
}

func (a reportAbout) facts(r db.SubtitlesReport) ReportFacts {
	return ReportFacts{
		Work: a.work, WorkKey: string(a.workKey), ItemKey: string(a.itemKey), Code: a.code, Language: a.language, Forced: r.Forced, Report: r.ID.String(),
	}
}
