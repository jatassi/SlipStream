package updates

import (
	"context"

	"github.com/jatassi/slipstream/internal/lifecycle"
	"github.com/jatassi/slipstream/internal/semver"
)

// SwapFiles deletes every To.old and To.new beside a move while the record
// is still at quiescing, then advances to swapping, applies each move,
// then advances to swapped, asking lifecycle.UpdateStep before each write.
func SwapFiles(context.Context, lifecycle.Dir, Swap, func(UpdateStep) error) error {
	return errNotBuilt
}

// PutBack applies the put-backs and leaves the record as it is.
func PutBack(context.Context, lifecycle.Dir, *lifecycle.Restore, semver.Version, func(UpdateStep) error) error {
	return errNotBuilt
}
