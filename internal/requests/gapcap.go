package requests

import (
	"context"
	"time"

	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/works"
)

// GapCap is the longest gap between searches for items of w while an
// approved Request that isn't Available yet names them, false for no cap.
func (s *Requests) GapCap(context.Context, storage.Reader[storage.Library], works.WorkID, []works.ItemID) (time.Duration, bool) {
	return 0, false
}
