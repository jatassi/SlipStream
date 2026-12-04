package requests

import (
	"context"

	"github.com/jatassi/slipstream/internal/identity"
)

// Seen is a Row as one Account sees it. Its Note, Reason and DecidedBy
// are empty unless the viewer made or follows the Request or is an Admin.
type Seen struct {
	Row
	Mine      bool
	Following bool
	// FollowedBy is the name of the Watcher the Request passes to if the
	// viewer cancels it, only when Mine; nil otherwise.
	FollowedBy *string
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

// seenBy is r as viewer sees it: the one place a Request's note, reason
// and decider leave requests.
func seenBy(viewer identity.Account, r *Row) Seen {
	me := viewer.Profile().ID
	seen := Seen{Row: *r, Mine: made(r.stored, me), Following: follows(r.stored, me)}
	if seen.Mine && len(r.Watchers) > 0 {
		seen.FollowedBy = new(r.Watchers[0].Name)
	}
	if !seen.Mine && !seen.Following && !viewer.Profile().Admin {
		seen.Note, seen.Reason, seen.DecidedBy = Note{}, Reason{}, nil
	}
	return seen
}
