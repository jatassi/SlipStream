package transfers

import (
	"net"
	"strconv"

	"github.com/jatassi/slipstream/internal/nodes"
	"github.com/jatassi/slipstream/internal/role"
)

// End is how one end of a Transfer stands, as judge reads it.
type End struct {
	Standing   nodes.Standing
	Controller bool
	// DrainsStorage: the Node finishes its Storage work and takes no new
	// Transfers into its roots.
	DrainsStorage bool
}

// RelayEnd is the Node assigned Relaying.
type RelayEnd struct {
	Node     role.NodeID
	Name     string
	Standing nodes.Standing
}

// Away is whether r is offline or lapsed, so no splice reaches it.
func (r RelayEnd) Away() bool {
	return r.Standing == nodes.Offline || r.Standing == nodes.LapsedNode
}

// Board is the roster at one instant. Changed closes when a newer one
// replaces it.
type Board interface {
	End(node role.NodeID) (End, bool)
	// Relay is the Node assigned Relaying, false while none is.
	Relay() (RelayEnd, bool)
	Changed() <-chan struct{}
}

// BoardOf reads b's ends.
func BoardOf(b *nodes.Board) Board { return nodesBoard{b} }

type nodesBoard struct{ b *nodes.Board }

func (b nodesBoard) End(node role.NodeID) (End, bool) {
	v, ok := b.b.Node(node)
	if !ok {
		return End{}, false
	}
	return End{Standing: v.Standing, Controller: v.Controller, DrainsStorage: b.b.Who(role.Storage).State(node) == nodes.Draining}, true
}

func (b nodesBoard) Relay() (RelayEnd, bool) {
	holding := b.b.Who(role.Relaying).Holding()
	if len(holding) == 0 {
		return RelayEnd{}, false
	}
	v, _ := b.b.Node(holding[0])
	return RelayEnd{Node: v.ID, Name: v.Name, Standing: v.Standing}, true
}

func (b nodesBoard) Changed() <-chan struct{} { return b.b.Changed() }

// LinkPort is the port p's link listens on: its first address's, 0 while
// it has none.
func LinkPort(p nodes.Peer) uint16 {
	for _, a := range p.Addresses {
		if _, port, err := net.SplitHostPort(a); err == nil {
			if n, err := strconv.ParseUint(port, 10, 16); err == nil {
				return uint16(n)
			}
		}
	}
	return 0
}
