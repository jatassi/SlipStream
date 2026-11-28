package requests

import (
	"context"

	"github.com/jatassi/slipstream/internal/identity"
)

// Seen is a Row as one Account sees it. Its Note and Reason are empty
// unless the viewer made or follows the Request or is an Admin.
type Seen struct {
	Row
	Mine      bool
	Following bool
}

// One is Request id as by sees it.
func (s *Requests) One(ctx context.Context, by identity.Account, id ID) (Seen, error) {
	snap, err := s.wait(ctx)
	if err != nil {
		return Seen{}, err
	}
	r, ok := snap.rows[id]
	if !ok {
		return Seen{}, ErrNotFound
	}
	return seenBy(by, r), nil
}

// seenBy is r as viewer sees it: the one place a Request's note and
// reason leave requests.
func seenBy(viewer identity.Account, r *Row) Seen {
	me := viewer.Profile().ID
	seen := Seen{Row: *r, Mine: made(r.stored, me), Following: follows(r.stored, me)}
	if !seen.Mine && !seen.Following && !viewer.Profile().Admin {
		seen.Note, seen.Reason = Note{}, Reason{}
	}
	return seen
}
