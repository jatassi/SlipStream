package updates

import "github.com/jatassi/slipstream/internal/nodes"

// Updating is how node stands with its update, for its Nodes item.
func (u *Updates) Updating(nodes.ID) nodes.UpdateStanding { return nodes.NotUpdating{} }
