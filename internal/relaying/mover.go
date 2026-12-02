package relaying

import (
	"time"

	"github.com/jatassi/slipstream/internal/link"
	"github.com/jatassi/slipstream/internal/nodes"
	"github.com/jatassi/slipstream/internal/role"
)

// Assignment is the relay's standing and the move, derived from the nodes
// board and relaying_served.
type Assignment struct {
	// Holder is nil while no Node has Relaying.
	Holder *Seat
	// Draining is the served Node while a move is pending, nil once it left
	// the board.
	Draining *Seat
	Move     *Move
}

type Seat struct {
	Node     role.NodeID
	Key      link.Key
	Standing nodes.Standing
}

// Move is pending exactly while relaying_served names a Node that isn't
// the holder.
type Move struct {
	// To is zero when Relaying was taken with no heir.
	From, To role.NodeID
	Since    time.Time
}

func AssignmentOf(_ *nodes.Board, _ *role.NodeID, _ func(role.NodeID) (link.Key, bool), _ time.Time) Assignment {
	return Assignment{}
}

// MoveFacts is what Settle reads beside the Assignment.
type MoveFacts struct {
	OldStanding nodes.Standing
	// OldGone: relaying_served names a Node no longer on the board.
	OldGone    bool
	WrittenOff bool
	// NamesNew: every relayed name, looked up from the new relay, names
	// only the new relay.
	NamesNew bool
	// PlexListsNew: plex.tv lists the new relay's URL for every relayed
	// Plex server.
	PlexListsNew bool
}

// Clear is why a pending move ends.
type Clear uint8

const (
	// NoHolder: relaying_served is emptied.
	NoHolder Clear = iota + 1
	// OldGone: relaying_served names the holder.
	OldGone
	// Stopped is the Admin's "Stop the old relay".
	Stopped
	// OldOffline: the old relay is Offline or Lapsed. Reconnecting never
	// ends a move.
	OldOffline
	// NamesNew: DNS and plex.tv both name the new relay.
	NamesNew
)

// Settle reports whether the pending move ends and why. The first Clear,
// in the constants' order, wins.
func Settle(_ Assignment, _ MoveFacts) (Clear, bool) { return 0, false }

// Waiting is what a pending move still waits on, for the Relay section.
type Waiting uint8

const (
	WaitingForDNS Waiting = iota + 1
	WaitingForPlex
)

func WaitingOf(_ MoveFacts) []Waiting { return nil }
