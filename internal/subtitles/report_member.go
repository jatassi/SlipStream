package subtitles

import (
	"context"
	"errors"
	"time"

	"github.com/jatassi/slipstream/internal/identity"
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
func (s *Subtitles) MemberSubtitles(ctx context.Context, by identity.Account, _ works.TypeID, _ works.Key) (MemberWork, error) {
	var out MemberWork
	if by.Profile().Admin {
		return out, nil
	}
	err := s.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[storage.Library]) error {
		row, err := db.New(r).GetSettings(ctx)
		out.Left = new(ReportsPerDay.Value(row.ReportsPerDay))
		return err
	})
	return out, err
}
