package handover

import (
	"github.com/jatassi/slipstream/internal/lifecycle"
	"github.com/jatassi/slipstream/internal/role"
)

// RedirectSet is every live Node but home, nas and dropped, in id order.
// Workers that can't connect stay in it.
func RedirectSet(_ []Member, _, _ role.NodeID, _ []role.NodeID) []lifecycle.Entry {
	return nil
}
