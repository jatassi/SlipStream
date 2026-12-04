package notifications

import (
	"context"
	"time"

	"github.com/jatassi/slipstream/internal/history/entry"
	"github.com/jatassi/slipstream/internal/identity"
)

// MyRow is one row of a Member's list, worded for that Member now.
type MyRow struct {
	Seq  Seq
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
	// KeptFor is how long History keeps entries.
	KeptFor time.Duration
}

// MyFeed is up to limit of by's rows below before, or the newest when
// before is nil.
func (s *Service) MyFeed(context.Context, identity.Account, *Seq, int) (MyFeed, error) {
	return MyFeed{}, nil
}

// MySeen moves by's read mark forward to through, never back.
func (s *Service) MySeen(context.Context, identity.Account, Seq) error { return nil }
