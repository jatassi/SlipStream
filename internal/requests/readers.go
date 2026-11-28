package requests

import (
	"context"

	"github.com/jatassi/slipstream/internal/works"
)

// Counts is the views' counts as the last pass left them, once the first
// pass has run.
func (s *Requests) Counts(ctx context.Context) (Counts, error) {
	snap, err := s.wait(ctx)
	if err != nil {
		return Counts{}, err
	}
	return snap.counts, nil
}

// Requested is whether an approved Request that isn't Available yet names
// any of items of w.
func (s *Requests) Requested(w works.WorkID, items []works.ItemID) bool {
	named := s.snap().requested[w]
	for _, it := range items {
		if named[it] {
			return true
		}
	}
	return false
}

// RequestedWorks is every Work an approved Request names.
func (s *Requests) RequestedWorks() map[works.WorkID]bool {
	out := map[works.WorkID]bool{}
	for _, r := range s.snap().rows {
		if r.Decision == Approved && r.Work != nil {
			out[*r.Work] = true
		}
	}
	return out
}

// RequestedBy is the display name of whoever made the earliest Request
// naming w, false when there is none or its requester is a Former Member.
func (s *Requests) RequestedBy(w works.WorkID) (name string, ok bool) {
	snap := s.snap()
	ids := snap.byWork[w]
	if len(ids) == 0 {
		return "", false
	}
	first := snap.rows[ids[0]]
	if first.Requester == nil {
		return "", false
	}
	return first.Requester.Name, true
}
