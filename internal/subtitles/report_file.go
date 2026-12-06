package subtitles

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/history/entry"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/mediaservers"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/storing"
	"github.com/jatassi/slipstream/internal/subtitles/internal/db"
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
func (s *Subtitles) Report(ctx context.Context, by identity.Account, ask ReportAsk) (MemberItem, error) {
	var out MemberItem
	err := s.cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		rw := s.reportsIn(ctx, tx)
		f := filing{s: s, tx: tx, q: db.New(tx), rw: rw, by: by.Profile(), ask: ask, now: rw.now}
		set, err := f.q.GetSettings(ctx)
		if err != nil {
			return err
		}
		if !f.by.Admin && ReportsPerDay.Value(set.ReportsPerDay) == 0 {
			return ErrReportsOff
		}
		work, item, err := s.reportable(ctx, tx, ask)
		if err != nil {
			return err
		}
		f.work, f.wanting = work, item.wanting(ask.Want)
		open, err := f.q.GetOpenReport(ctx, db.GetOpenReportParams{ItemID: item.Item.ID, Language: ask.Want.Language.String(), Forced: ask.Want.Forced})
		switch {
		case err == nil:
			err = f.join(ctx, open)
		case errors.Is(err, storage.ErrNoRows):
			err = f.open(ctx, item.Item.ID, set)
		}
		if err != nil {
			return err
		}
		if err := f.rw.done(ctx); err != nil {
			return err
		}
		mine, err := myReports(ctx, f.q, work.ID, f.by.ID)
		out = item.member(mine)
		return err
	})
	return out, err
}

// reportable is ask's Work and Playable Item when a file of it wants ask's
// language, of a Content Type a Member may report on.
func (s *Subtitles) reportable(ctx context.Context, r storage.Reader[storage.Library], ask ReportAsk) (works.Summary, playable, error) {
	open, err := s.reportsOn(ctx, r, ask.Type)
	if err != nil {
		return works.Summary{}, playable{}, err
	}
	if !open {
		return works.Summary{}, playable{}, ErrNotReportable
	}
	work, err := memberWork(ctx, r, ask.Type, ask.Work)
	if err != nil {
		return works.Summary{}, playable{}, err
	}
	items, err := s.itemWants(ctx, r, work.ID)
	if err != nil {
		return works.Summary{}, playable{}, err
	}
	i := slices.IndexFunc(items, func(p playable) bool { return p.Item.Key == ask.Item })
	if i < 0 || len(items[i].wanting(ask.Want)) == 0 {
		return works.Summary{}, playable{}, ErrNotReportable
	}
	return work, items[i], nil
}

// reportsOn is whether t is a Content Type a Member may request, and so
// report subtitles of: requestable and enabled.
func (s *Subtitles) reportsOn(ctx context.Context, r storage.Reader[storage.Library], t works.TypeID) (bool, error) {
	if !slices.Contains(s.cfg.Requestable, t) {
		return false, nil
	}
	return works.Enabled(ctx, r, t)
}

// memberWork is the Work at t and key, ErrWorkNotFound when none.
func memberWork(ctx context.Context, r storage.Reader[storage.Library], t works.TypeID, key works.Key) (works.Summary, error) {
	work, held, err := works.SummaryByKeyIn(ctx, r, t, key)
	if err == nil && !held {
		err = ErrWorkNotFound
	}
	return work, err
}

// filing is one Report's Write.
type filing struct {
	s       *Subtitles
	tx      *storage.Tx[storage.Library]
	q       *db.Queries
	rw      *reportTx
	by      identity.Profile
	ask     ReportAsk
	now     time.Time
	work    works.Summary
	wanting []itemFile
}

// open opens a report on item, or refuses one past by's limit for the day.
func (f filing) open(ctx context.Context, item works.ItemID, set db.SubtitlesSetting) error {
	if !f.by.Admin {
		start := dayStart(f.now, f.s.cfg.Zone())
		n, err := f.q.CountOpenedSince(ctx, db.CountOpenedSinceParams{AccountID: f.by.ID, Since: storage.FromTime(start)})
		if err != nil {
			return err
		}
		if limit := ReportsPerDay.Value(set.ReportsPerDay); n >= limit {
			return &LimitError{Limit: limit, Resets: start.AddDate(0, 0, 1)}
		}
	}
	fixed, err := f.lastFixed(ctx, item, f.now.Add(-ReportAgain.Value(set.ReportAgainSeconds)))
	if err != nil {
		return err
	}
	fs := f.wanting
	if fixed.IsZero() {
		if fs, err = f.reached(ctx, fs); err != nil {
			return err
		}
	}
	rows, marked, err := f.files(ctx, fs, fixed)
	if err != nil {
		return err
	}
	id := ReportID{UUID: storage.NewUUID()}
	err = f.q.InsertReport(ctx, db.InsertReportParams{
		ID: id, ItemID: item, WorkID: f.work.ID, Language: f.ask.Want.Language.String(), Forced: f.ask.Want.Forced,
		Again: !fixed.IsZero(), OpenedAt: storage.FromTime(f.now),
	})
	if err != nil {
		return err
	}
	return f.filed(ctx, id, rows, true, FiledFacts{Marked: marked})
}

// join puts by on the open report and adds the files by's problem reaches
// that it doesn't hold.
func (f filing) join(ctx context.Context, open db.SubtitlesReport) error {
	members, err := f.q.ListReportMembers(ctx, []ReportID{open.ID})
	if err != nil {
		return err
	}
	if slices.ContainsFunc(members, func(m db.SubtitlesReportMember) bool { return m.AccountID == f.by.ID }) {
		return ErrAlreadyReported
	}
	held, err := f.q.ListReportRows(ctx, []ReportID{open.ID})
	if err != nil {
		return err
	}
	reached, err := f.reached(ctx, f.wanting)
	if err != nil {
		return err
	}
	var adds []itemFile
	for _, it := range reached {
		i := slices.IndexFunc(held, func(row db.ListReportRowsRow) bool { return row.SubtitlesReportFile.FileID == it.Subject.ID })
		st := it.state(f.ask.Want)
		switch {
		case i < 0:
			adds = append(adds, it)
		case FileState(held[i].SubtitlesReportFile.State) == FileFixed && st.Sidecar != nil:
			err := f.q.UpdateReportFile(ctx, db.UpdateReportFileParams{
				ReportID: open.ID, FileID: it.Subject.ID, State: string(FileStuck), Reason: new(string(KeptReportedAgain)), ReplacedAt: st.Sidecar.Added,
			})
			if err != nil {
				return err
			}
		}
	}
	var fixed storage.Time
	if open.Again {
		if fixed, err = f.lastFixed(ctx, open.ItemID, time.Unix(0, 0)); err != nil {
			return err
		}
	}
	rows, marked, err := f.files(ctx, adds, fixed)
	if err != nil {
		return err
	}
	facts := FiledFacts{Marked: marked, Join: true}
	if i := slices.IndexFunc(members, func(m db.SubtitlesReportMember) bool { return m.Opened }); i >= 0 {
		opener, err := identity.Contact(ctx, f.tx, members[i].AccountID)
		if err != nil {
			return err
		}
		facts.Joined = opener.Name
	}
	return f.filed(ctx, open.ID, rows, false, facts)
}

// lastFixed is when the newest report on the Item's language closed
// fixed at or after since, zero when none did.
func (f filing) lastFixed(ctx context.Context, item works.ItemID, since time.Time) (storage.Time, error) {
	at, err := f.q.LastFixed(ctx, db.LastFixedParams{ItemID: item, Language: f.ask.Want.Language.String(), Forced: f.ask.Want.Forced, Since: storage.FromTime(since)})
	if errors.Is(err, storage.ErrNoRows) {
		return storage.Time{}, nil
	}
	return at, err
}

// reached is the files of fs by's problem reaches: for Out of sync the one
// by played last when a play matches, else every one.
func (f filing) reached(ctx context.Context, fs []itemFile) ([]itemFile, error) {
	if f.ask.Problem != OutOfSync || len(fs) < 2 {
		return fs, nil
	}
	ids := make([]files.ID, len(fs))
	for i, it := range fs {
		ids[i] = it.Subject.ID
	}
	played, ok, err := f.s.cfg.MediaServers.LastPlayed(ctx, f.tx, f.by.ID, ids)
	if err != nil || !ok {
		return fs, err
	}
	return []itemFile{fs[slices.Index(ids, played)]}, nil
}

// files acts on each of fs and answers its row: every one stuck as
// reported again when fixed is set, else as planFile says, effects first.
// marked is how many were marked bad.
func (f filing) files(ctx context.Context, fs []itemFile, fixed storage.Time) (rows []db.InsertReportFileParams, marked int, err error) {
	if !fixed.IsZero() {
		for _, it := range fs {
			rows = append(rows, db.InsertReportFileParams{FileID: it.Subject.ID, State: string(FileStuck), Reason: new(string(KeptReportedAgain)), ReplacedAt: fixed})
		}
		return rows, 0, nil
	}
	if len(fs) == 0 {
		return nil, 0, nil
	}
	providers, err := f.s.providersIn(ctx, f.tx)
	if err != nil {
		return nil, 0, err
	}
	refused := refusedOnly(providers, kindOfType(f.s.cfg.Types[fs[0].Subject.Type]), f.now)
	var mark, search []files.ID
	var rescan []mediaservers.SidecarChange
	for _, it := range fs {
		st := it.state(f.ask.Want)
		a, state, reason := planFile(st, refused, f.ask.Problem)
		switch a {
		case actMarkBad:
			mark = append(mark, it.Subject.ID)
		case actSearch:
			search = append(search, it.Subject.ID)
		case actRescan:
			rel, err := storing.ParseRel(st.Sidecar.at(it.Subject.Path.String()))
			if err != nil {
				return nil, 0, err
			}
			rescan = append(rescan, mediaservers.SidecarChange{Kind: mediaservers.SidecarReplaced, Root: it.Subject.Root, Path: rel, Sidecar: st.Sidecar.ID})
		case actNone:
		}
		rows = append(rows, db.InsertReportFileParams{FileID: it.Subject.ID, State: string(state), Reason: some(string(reason))})
	}
	if len(mark) > 0 {
		if err := f.s.MarkBad(ctx, f.tx, mark, f.ask.Want, reportMarker(f.by.ID, f.by.DisplayName)); err != nil {
			return nil, 0, err
		}
	}
	if len(search) > 0 {
		if err := f.s.SearchNow(ctx, f.tx, search, f.ask.Want, ByReport); err != nil {
			return nil, 0, err
		}
	}
	if len(rescan) > 0 {
		if err := f.s.cfg.MediaServers.SidecarsChanged(ctx, f.tx, rescan); err != nil {
			return nil, 0, err
		}
	}
	return rows, len(mark), f.leases(ctx, rows)
}

// leases sets each searching row's earlier attempt: the want's lease now.
func (f filing) leases(ctx context.Context, rows []db.InsertReportFileParams) error {
	ids := make([]files.ID, len(rows))
	for i, row := range rows {
		ids[i] = row.FileID
	}
	wants, err := f.q.ListWantsIn(ctx, ids)
	if err != nil {
		return err
	}
	for i, row := range rows {
		j := slices.IndexFunc(wants, func(w db.SubtitlesWant) bool {
			return w.FileID == row.FileID && w.Language == f.ask.Want.Language.String() && w.Forced == f.ask.Want.Forced
		})
		if FileState(row.State) == FileSearching && j >= 0 {
			rows[i].EarlierAttempt = wants[j].AttemptID
		}
	}
	return nil
}

// filed writes by's member row and the report's new file rows, and
// records the Subtitle report entry.
func (f filing) filed(ctx context.Context, id ReportID, rows []db.InsertReportFileParams, opened bool, facts FiledFacts) error {
	err := f.q.InsertReportMember(ctx, db.InsertReportMemberParams{
		ReportID: id, AccountID: f.by.ID, Problem: string(f.ask.Problem), Note: some(f.ask.Note), FiledAt: storage.FromTime(f.now), Opened: opened,
	})
	if err != nil {
		return err
	}
	for _, row := range rows {
		row.ReportID = id
		if err := f.q.InsertReportFile(ctx, row); err != nil {
			return err
		}
	}
	facts.ReportFacts, err = f.s.reportFacts(ctx, f.tx, f.work.ID, f.ask, id)
	if err != nil {
		return err
	}
	facts.By, facts.Problem, facts.Note = entry.Actor{Name: f.by.DisplayName}, f.ask.Problem, f.ask.Note
	if err := reportRow.Record(ctx, f.tx, f.s.cfg.History, facts); err != nil {
		return err
	}
	f.rw.opened(id)
	return nil
}

// reportFacts is what every entry of report id on ask's Item and language
// tells.
func (s *Subtitles) reportFacts(ctx context.Context, r storage.Reader[storage.Library], work works.WorkID, ask ReportAsk, id ReportID) (ReportFacts, error) {
	w, err := entry.WorkIn(ctx, r, s.cfg.Works, work)
	return ReportFacts{
		Work: w, WorkKey: string(ask.Work), ItemKey: string(ask.Item), Language: ask.Want.Language.Name(), Forced: ask.Want.Forced, Report: id.String(),
	}, err
}

// playable is one Playable Item of a Work and its files that want some
// language.
type playable struct {
	Item  works.Item
	Files []itemFile
}

// wanting is p's files that want w.
func (p playable) wanting(w Want) []itemFile {
	var out []itemFile
	for _, f := range p.Files {
		if slices.ContainsFunc(f.Wants, func(v fileWant) bool { return v.Want == w }) {
			out = append(out, f)
		}
	}
	return out
}

// itemFile is one file of a Playable Item and the wants it has, Met,
// Missing or Embedded, in Profile order.
type itemFile struct {
	Subject files.Subject
	Wants   []fileWant
}

type fileWant struct {
	Want  Want
	State State
}

func (f itemFile) state(w Want) State {
	i := slices.IndexFunc(f.Wants, func(v fileWant) bool { return v.Want == w })
	return f.Wants[i].State
}

// itemWants is the one batched read behind filing's gates, its file set,
// the Out of sync read and the Member read: each Playable Item of w in
// tree order with its files, never Outcome per file.
func (s *Subtitles) itemWants(ctx context.Context, r storage.Reader[storage.Library], w works.WorkID) ([]playable, error) {
	ready, err := s.cfg.Files.Readiness(ctx, r, works.Only([]works.WorkID{w}))
	if err != nil {
		return nil, err
	}
	fs, err := s.wantingFiles(ctx, r, w)
	if err != nil {
		return nil, err
	}
	wr := ready[w]
	var out []playable
	for _, it := range wr.Tree.Items {
		if !wr.Items[it.ID].Playable {
			continue
		}
		p := playable{Item: it}
		for _, f := range fs {
			if slices.Contains(f.Subject.Items, it.ID) {
				p.Files = append(p.Files, f)
			}
		}
		out = append(out, p)
	}
	return out, nil
}

// wantingFiles is w's files that want some language, with those wants.
func (s *Subtitles) wantingFiles(ctx context.Context, r storage.Reader[storage.Library], w works.WorkID) ([]itemFile, error) {
	var out []itemFile
	var after files.ID
	for {
		subjects, err := s.cfg.Files.Subjects(ctx, r, after, s.cfg.Timings.ReconcileChunk, works.Only([]works.WorkID{w}))
		if err != nil || len(subjects) == 0 {
			return out, err
		}
		views, err := s.fileViews(ctx, r, subjects)
		if err != nil {
			return nil, err
		}
		for i, v := range views {
			f := itemFile{Subject: subjects[i]}
			for _, wv := range v.Wants {
				if wv.State.Kind != NotNeeded {
					f.Wants = append(f.Wants, fileWant{Want: Want{wv.Wanted.Language, wv.Wanted.Forced}, State: wv.State})
				}
			}
			if len(f.Wants) > 0 {
				out = append(out, f)
			}
		}
		after = subjects[len(subjects)-1].ID
	}
}

// dayStart is the midnight before now in zone, when a Member's reports
// for the day start.
func dayStart(now time.Time, zone *time.Location) time.Time {
	y, m, d := now.In(zone).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, zone)
}

// act is what filing does to one file before its row.
type act uint8

const (
	actNone act = iota
	actMarkBad
	actSearch
	// actRescan is a missing report on a Met file: SidecarsChanged with
	// SidecarReplaced at the Sidecar's path.
	actRescan
)

// planFile is filing's plan for one file whose want reads st: what it
// does and the row it writes. refused is refusedOnly for the want's kind.
func planFile(st State, refused bool, p Problem) (act, FileState, Kept) {
	switch {
	case st.Kind == Met && p == NoSubtitles:
		return actRescan, FileStuck, KeptHasSubtitle
	case st.Kind == Met && fetched(st.Sidecar.Source):
		return actMarkBad, FileSearching, ""
	case st.Kind == Met, st.Kind == Embedded:
		return actNone, FileStuck, ""
	case st.Missing == Paused && refused:
		return actSearch, FileStuck, ""
	case slices.Contains([]MissingReason{NothingFound, NonePassed, NeverSearched, MapDue, Paused}, st.Missing):
		return actSearch, FileSearching, ""
	}
	return actSearch, FileStuck, ""
}
