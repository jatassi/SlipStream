package requests

import (
	"context"

	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/library"
	"github.com/jatassi/slipstream/internal/roots"
	"github.com/jatassi/slipstream/internal/targets"
	"github.com/jatassi/slipstream/internal/works"
)

type Search uint8

const (
	SearchNow Search = iota
	SearchByHand
)

type Choices struct {
	// Picks nil keeps every pick.
	Picks   *library.Picks
	Future  *bool
	Profile *targets.ProfileID
	Root    *roots.ID
	// Reason is optional: 1 to 200 characters when present.
	Reason *Reason
	Search Search
}

func (c Choices) FutureOr(stored bool) bool {
	if c.Future == nil {
		return stored
	}
	return *c.Future
}

// ApproveResult is an approved Request and what its approval monitored.
type ApproveResult struct {
	Request Row
	Work    works.WorkID
	Items   []works.ItemID
}

func (s *Requests) Approve(context.Context, identity.Admin, ID, Choices) (ApproveResult, error) {
	return ApproveResult{}, errNotBuilt
}
