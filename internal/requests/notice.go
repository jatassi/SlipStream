//nolint:unused,unparam // RQ fills and calls these in wave 2.
package requests

import (
	"context"
	"time"

	"github.com/jatassi/slipstream/internal/history/entry"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/storage"
)

// heard is what a kind's readers are read from, in the Write that records
// it.
type heard struct {
	st stored
	f  Facts
	by actor
	// to is a pass-on's new requester.
	to *identity.AccountID
}

// hears is the spec's "Who hears which kind". A kind it leaves out has no
// readers.
var hears = map[entry.Kind]func(h heard) []identity.AccountID{}

// everyone is the requester (none for a Former Member), then the
// Watchers, earliest first, less the Account that acted.
func (heard) everyone() []identity.AccountID { return nil }

// window is when a notice is due and which waiting notice it replaces.
type window struct {
	due time.Time
	// wait is due less now, 0 for a delete.
	wait time.Duration
	// fold is "" to replace nothing.
	fold entry.Fold
}

// notice is one entry with its facts and readers, read once from the
// Request in the Write that records it.
type notice struct {
	row     entry.Row[Facts]
	facts   Facts
	address entry.Address
}

func (s *Requests) noticeIn(_ context.Context, _ *storage.Tx[storage.Library], row entry.Row[Facts], _ ID, _ actor, _ window) (notice, error) {
	return notice{row: row}, nil
}

// removing is n naming p as what approval left out.
func (n notice) removing([]Pick) notice { return n }

func (n notice) recordIn(ctx context.Context, tx *storage.Tx[storage.Library], rec entry.Recorder) error {
	return n.row.RecordTo(ctx, tx, rec, n.facts, n.address)
}
