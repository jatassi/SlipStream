package subtitles

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/language"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/subtitles/internal/db"
	"github.com/jatassi/slipstream/internal/works"
)

// MemberWork is a Work's subtitles as a Member may report them. It holds
// keys and codes only: no WorkID, file id or other Account.
type MemberWork struct {
	Items []MemberItem
	// Left and Resets are by's reports left today and when they reset,
	// nil for an Admin.
	Left   *int64
	Resets *time.Time
	Off    bool
}

// MemberItem is one Playable Item and the languages some file of it wants.
type MemberItem struct {
	Key       works.Key
	Languages []MemberLanguage
}

// MemberLanguage is one wanted language and whether the reader is on an
// open report of it.
type MemberLanguage struct {
	Want     Want
	Reported bool
}

// ErrWorkNotFound is a key no Work has, or a Work of a type the Member
// can't open.
var ErrWorkNotFound = errors.New("no Work has this key")

// MemberSubtitles is the Work at t and work as by may report its
// subtitles.
func (s *Subtitles) MemberSubtitles(ctx context.Context, by identity.Account, t works.TypeID, work works.Key) (MemberWork, error) {
	var out MemberWork
	p := by.Profile()
	err := s.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[storage.Library]) error {
		open, err := s.reportsOn(ctx, r, t)
		if err != nil {
			return err
		}
		if !open {
			return ErrWorkNotFound
		}
		w, err := memberWork(ctx, r, t, work)
		if err != nil {
			return err
		}
		items, err := s.itemWants(ctx, r, w.ID)
		if err != nil {
			return err
		}
		q := db.New(r)
		mine, err := myReports(ctx, q, w.ID, p.ID)
		if err != nil {
			return err
		}
		for _, it := range items {
			out.Items = append(out.Items, it.member(mine))
		}
		if p.Admin {
			return nil
		}
		set, err := q.GetSettings(ctx)
		if err != nil {
			return err
		}
		start := dayStart(s.cfg.Clock(), s.cfg.Zone())
		opened, err := q.CountOpenedSince(ctx, db.CountOpenedSinceParams{AccountID: p.ID, Since: storage.FromTime(start)})
		limit := ReportsPerDay.Value(set.ReportsPerDay)
		out.Left, out.Resets, out.Off = new(max(limit-opened, 0)), new(start.AddDate(0, 0, 1)), limit == 0
		return err
	})
	return out, err
}

// reportKey is an Item's Wanted Language a report is on.
type reportKey struct {
	item works.ItemID
	want Want
}

// myReports is the keys of the open reports on w that account is on.
func myReports(ctx context.Context, q *db.Queries, w works.WorkID, account identity.AccountID) (map[reportKey]bool, error) {
	rows, err := q.ListMyReports(ctx, db.ListMyReportsParams{WorkID: w, AccountID: account})
	if err != nil {
		return nil, err
	}
	out := make(map[reportKey]bool, len(rows))
	for _, row := range rows {
		l, err := language.Parse(row.Language)
		if err != nil {
			return nil, err
		}
		out[reportKey{row.ItemID, Want{l, row.Forced}}] = true
	}
	return out, nil
}

// member is p as the reader on the open reports mine sees it: each
// language a file of it wants, in Profile order.
func (p playable) member(mine map[reportKey]bool) MemberItem {
	out := MemberItem{Key: p.Item.Key, Languages: []MemberLanguage{}}
	for _, f := range p.Files {
		for _, v := range f.Wants {
			if !slices.ContainsFunc(out.Languages, func(l MemberLanguage) bool { return l.Want == v.Want }) {
				out.Languages = append(out.Languages, MemberLanguage{Want: v.Want, Reported: mine[reportKey{p.Item.ID, v.Want}]})
			}
		}
	}
	return out
}
