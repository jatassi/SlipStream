package notifications

import (
	"context"
	"errors"
	"math"
	"time"

	"github.com/jatassi/slipstream/internal/history/entry"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/notifications/internal/db"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/when"
)

// MyRow is one row of a Member's list, worded for that Member now.
type MyRow struct {
	Seq Seq
	// At is when the row reached the list, so the list's times read newest
	// first.
	At   time.Time
	Kind entry.Kind
	// Message has no Open in, and no Link once its Work is gone.
	Message entry.Message
	Unread  bool
}

type MyFeed struct {
	// Rows are newest first.
	Rows []MyRow
	// Unread is at most unreadCap.
	Unread int
	// Before is the next page's cursor, nil at the end.
	Before *Seq
}

// MyFeed is up to limit of by's rows below before, or the newest when
// before is nil.
func (s *Service) MyFeed(ctx context.Context, by identity.Account, before *Seq, limit int) (MyFeed, error) {
	id := by.Profile().ID
	below := Seq(math.MaxInt64)
	if before != nil {
		below = *before
	}
	var out MyFeed
	err := s.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[file]) error {
		q := db.New(r)
		mark, err := myMark(ctx, q, id)
		if err != nil {
			return err
		}
		unread, err := q.CountMyUnread(ctx, db.CountMyUnreadParams{AccountID: id, Seq: mark})
		if err != nil {
			return err
		}
		out.Unread = int(unread)
		rows, err := q.ListMemberShown(ctx, db.ListMemberShownParams{AccountID: id, Before: below, Limit: int64(limit)})
		if err != nil {
			return err
		}
		if out.Rows, err = s.myRows(ctx, r, id, rows, mark); err != nil {
			return err
		}
		if len(rows) == limit && limit > 0 {
			out.Before = &rows[len(rows)-1].Seq
		}
		return nil
	})
	return out, err
}

// myRows are rows worded for id now, unread above mark.
func (s *Service) myRows(ctx context.Context, r storage.Reader[file], id identity.AccountID, rows []db.NotificationsMemberShown, mark Seq) ([]MyRow, error) {
	heads := make([]head, len(rows))
	for i, row := range rows {
		heads[i] = head{ID: row.EventID, Kind: row.Kind, At: row.At.Time()}
	}
	events, err := eventsOf(ctx, r, heads)
	if err != nil {
		return nil, err
	}
	kept, err := keptOf(ctx, r, events)
	if err != nil {
		return nil, err
	}
	c := entry.Context{Reader: when.Reader{Now: time.Now(), Zone: s.cfg.Zone()}, Member: &entry.Reader{Account: id}}
	out := make([]MyRow, len(rows))
	for i, row := range rows {
		e := events[row.EventID]
		msg, err := s.worded(e, c)
		if err != nil {
			return nil, err
		}
		if !e.Work.IsZero() && !kept[e.Work] {
			msg.Link = entry.Link{}
		}
		out[i] = MyRow{Seq: row.Seq, At: row.ShownAt.Time(), Kind: e.Kind, Message: msg, Unread: row.Seq > mark}
	}
	return out, nil
}

// myMark is the newest seq id has read, 0 before it reads any.
func myMark(ctx context.Context, q *db.Queries, id identity.AccountID) (Seq, error) {
	seq, err := q.GetMemberSeen(ctx, id)
	if errors.Is(err, storage.ErrNoRows) {
		return 0, nil
	}
	return seq, err
}

// MySeen moves by's read mark forward to through, or to its newest row
// when through is past it, never back. It tells by's other screens after
// the commit.
func (s *Service) MySeen(ctx context.Context, by identity.Account, through Seq) error {
	id := by.Profile().ID
	err := s.cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[file]) error {
		q := db.New(tx)
		newest, err := q.ListMemberShown(ctx, db.ListMemberShownParams{AccountID: id, Before: math.MaxInt64, Limit: 1})
		if err != nil || len(newest) == 0 {
			return err
		}
		return q.UpsertMemberSeen(ctx, db.UpsertMemberSeenParams{AccountID: id, Seq: min(through, newest[0].Seq)})
	})
	if err != nil {
		return err
	}
	s.cfg.Mine.Publish(ctx, id.UUID, MyChanged{Feed: true})
	return nil
}
