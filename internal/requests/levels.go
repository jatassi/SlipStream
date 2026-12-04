//nolint:unused // RL fills and calls these in wave 2.
package requests

import (
	"context"
	"time"

	"github.com/jatassi/slipstream/internal/history/entry"
	"github.com/jatassi/slipstream/internal/requests/internal/db"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/works"
)

// Level is one level stamped ready, with the due time of the notice window
// it joined.
type Level struct {
	Key       works.Key
	ReadyAt   time.Time
	NoticeDue time.Time
}

// levelsDue is the whole-picked levels Available now and not stamped, when
// at least two levels are picked whole, AvailableAt is zero and
// Reading.Ready is false.
func levelsDue(*Row) []works.Key { return nil }

// windowAt is the open window's due when now is before the latest
// NoticeDue, else now plus wait.
func windowAt([]Level, time.Time, time.Duration) (due time.Time, joined bool) {
	return time.Time{}, false
}

// foldOf is "request/{id}/{due in µs}".
func foldOf(ID, time.Time) entry.Fold { return "" }

func (s *Requests) levelStampIn(context.Context, *storage.Tx[storage.Library], *db.Queries, *Row, time.Duration) error {
	return nil
}
