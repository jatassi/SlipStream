package requests

import (
	"context"

	"github.com/jatassi/slipstream/internal/works"
)

// Counts is the views' counts as the last pass left them, once the first
// pass has run.
func (s *Requests) Counts(context.Context) (Counts, error) { return Counts{}, nil }

// Requested is whether an approved Request that isn't Available yet names
// any of items of w.
func (s *Requests) Requested(works.WorkID, []works.ItemID) bool { return false }

// RequestedWorks is every Work an approved Request names.
func (s *Requests) RequestedWorks() map[works.WorkID]bool { return nil }

// RequestedBy is the display name of whoever made the earliest Request
// naming w.
func (s *Requests) RequestedBy(works.WorkID) (name string, ok bool) { return "", false }
