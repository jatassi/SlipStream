package subtitles

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/language"
	"github.com/jatassi/slipstream/internal/roots"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/subtitles/internal/db"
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

func (s *Subtitles) ReportCounts(ctx context.Context) (ReportCounts, error) {
	var out ReportCounts
	err := s.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[storage.Library]) error {
		row, err := db.New(r).ReportCounts(ctx)
		if errors.Is(err, storage.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		out.Waiting = int(row.Waiting)
		if out.Waiting == 1 {
			out.Work = &row.WorkID
		}
		return nil
	})
	return out, err
}

// workReports is w's open reports, and the report holding each of their
// files' wants. rootOf is the root of each of w's files.
func (s *Subtitles) workReports(ctx context.Context, r storage.Reader[storage.Library], w works.WorkID, rootOf map[files.ID]roots.ID) ([]ReportView, map[WantKey]WantReport, error) {
	q := db.New(r)
	rows, err := q.ListReportsOfWork(ctx, w)
	if err != nil || len(rows) == 0 {
		return nil, nil, err
	}
	var reports [][]db.ListReportsOfWorkRow
	for _, row := range rows {
		if n := len(reports); n > 0 && reports[n-1][0].ID == row.ID {
			reports[n-1] = append(reports[n-1], row)
			continue
		}
		reports = append(reports, []db.ListReportsOfWorkRow{row})
	}
	reporters, err := reportersOf(ctx, r, q, reports)
	if err != nil {
		return nil, nil, err
	}
	ws, err := s.cfg.Works.RowsIn(ctx, r, works.Scope{Works: []works.WorkID{w}})
	if err != nil {
		return nil, nil, err
	}
	desc, _ := s.cfg.Works.Describe(ws[0].ContentType)
	held := map[WantKey]WantReport{}
	out := make([]ReportView, len(reports))
	for i, of := range reports {
		l, err := language.Parse(of[0].Language)
		if err != nil {
			return nil, nil, err
		}
		j := slices.IndexFunc(ws[0].Items, func(it works.Item) bool { return it.ID == of[0].ItemID })
		if j < 0 {
			return nil, nil, fmt.Errorf("read the Item %s: %w", of[0].ItemID, storage.ErrNoRows)
		}
		v := ReportView{ID: of[0].ID, Item: ws[0].Items[j].Key, Code: works.CodeOf(desc, ws[0].Items[j]), Want: Want{l, of[0].Forced}, Files: len(of), Reporters: reporters[of[0].ID]}
		frs := make([]fileRow, len(of))
		for k, row := range of {
			frs[k] = fileRow{File: row.FileID, State: FileState(row.State), Reason: Kept(deref(row.Reason))}
			held[WantKey{File: row.FileID, Want: v.Want}] = WantReport{ID: v.ID, State: frs[k].State, Reason: frs[k].Reason}
		}
		v.Stage = stageOf(false, frs)
		if k := slices.IndexFunc(frs, func(fr fileRow) bool { return fr.State == FileStuck }); k >= 0 {
			if err := s.stuck(ctx, r, &v, of[k], rootOf[of[k].FileID]); err != nil {
				return nil, nil, err
			}
		}
		out[i] = v
	}
	return out, held, nil
}

// reportersOf is each report's Accounts in the order they filed.
func reportersOf(ctx context.Context, r storage.Reader[storage.Library], q *db.Queries, reports [][]db.ListReportsOfWorkRow) (map[ReportID][]Reporter, error) {
	ids := make([]ReportID, len(reports))
	for i, of := range reports {
		ids[i] = of[0].ID
	}
	members, err := q.ListReportMembers(ctx, ids)
	if err != nil {
		return nil, err
	}
	accounts := make([]identity.AccountID, len(members))
	for i, m := range members {
		accounts[i] = m.AccountID
	}
	names, err := identity.Contacts(ctx, r, accounts)
	if err != nil {
		return nil, err
	}
	out := make(map[ReportID][]Reporter, len(ids))
	for _, m := range members {
		out[m.ReportID] = append(out[m.ReportID], Reporter{Name: names[m.AccountID].Name, Problem: Problem(m.Problem), Note: deref(m.Note), At: m.FiledAt.Time(), Opened: m.Opened})
	}
	return out, nil
}

// stuck sets v's stuck file from row, which sits in root, with its
// reason, how long after new subtitles a reported_again report came and
// the Media Servers covering a has_subtitle file's root.
func (s *Subtitles) stuck(ctx context.Context, r storage.Reader[storage.Library], v *ReportView, row db.ListReportsOfWorkRow, root roots.ID) error {
	v.Stuck, v.Reason = &row.FileID, Kept(deref(row.Reason))
	if v.Reason == KeptReportedAgain {
		replaced := row.ReplacedAt.Time()
		if i := slices.IndexFunc(v.Reporters, func(p Reporter) bool { return !p.At.Before(replaced) }); i >= 0 {
			v.ReplacedAfter = new(v.Reporters[i].At.Sub(replaced))
		}
	}
	if v.Reason != KeptHasSubtitle {
		return nil
	}
	var err error
	v.Servers, err = s.cfg.MediaServers.Covering(ctx, r, root)
	return err
}
