package relaying

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/jatassi/slipstream/internal/link"
	"github.com/jatassi/slipstream/internal/nodes"
	"github.com/jatassi/slipstream/internal/relaying/internal/db"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/storage"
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

// AssignmentOf reads the holder from b, and a move from served, the Node
// relaying_served names (nil while it names none), last written at since.
func AssignmentOf(b *nodes.Board, served *role.NodeID, keys func(role.NodeID) (link.Key, bool), since time.Time) Assignment {
	seat := func(id role.NodeID) *Seat {
		v, ok := b.Node(id)
		if !ok {
			return nil
		}
		key, _ := keys(id)
		return &Seat{Node: id, Key: key, Standing: v.Standing}
	}
	var a Assignment
	if held := b.Who(role.Relaying).Holding(); len(held) > 0 {
		a.Holder = seat(held[0])
	}
	if served == nil || (a.Holder != nil && a.Holder.Node == *served) {
		return a
	}
	a.Move = &Move{From: *served, Since: since}
	if a.Holder != nil {
		a.Move.To = a.Holder.Node
	}
	a.Draining = seat(*served)
	return a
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

func (c Clear) String() string {
	return [...]string{"", "no holder", "old relay gone", "stopped", "old relay offline", "names the new relay"}[c]
}

// Settle reports whether the pending move ends and why. The first Clear,
// in the constants' order, wins.
func Settle(a Assignment, f MoveFacts) (Clear, bool) {
	switch {
	case a.Move == nil:
		return 0, false
	case a.Holder == nil:
		return NoHolder, true
	case f.OldGone:
		return OldGone, true
	case f.WrittenOff:
		return Stopped, true
	case f.OldStanding == nodes.Offline || f.OldStanding == nodes.LapsedNode:
		return OldOffline, true
	case f.NamesNew && f.PlexListsNew:
		return NamesNew, true
	}
	return 0, false
}

// Waiting is what a pending move still waits on, for the Relay section.
type Waiting uint8

const (
	WaitingForDNS Waiting = iota + 1
	WaitingForPlex
)

func WaitingOf(f MoveFacts) []Waiting {
	var out []Waiting
	if !f.NamesNew {
		out = append(out, WaitingForDNS)
	}
	if !f.PlexListsNew {
		out = append(out, WaitingForPlex)
	}
	return out
}

// Run is the mover. On each change of the board, reachability or the
// certificate it touches the holder and the served Node, whose intents are
// derived per read, and the Nodes that were either last time. It writes
// relaying_served when the row is empty and a Node holds Relaying, and
// while a move is pending runs Settle, again every DNSRecheck, rerunning
// the relayed Plex units every PlexRecheck until plex.tv lists the new
// relay.
func (c *Control) Run(ctx context.Context) error {
	changed := c.cfg.Changed(ctx)
	var (
		seats  []role.NodeID
		plexAt time.Time
	)
	for {
		board := c.cfg.Roster.Board()
		a, served, err := c.assignment(ctx, board)
		if err != nil {
			return err
		}
		seats = c.touchSeats(a, seats)
		var (
			recheck <-chan time.Time
			wrote   bool
		)
		switch {
		case served == nil && a.Holder != nil:
			wrote, err = true, c.setServed(ctx, a, &a.Holder.Node)
		case a.Move != nil:
			recheck = time.After(c.cfg.Timings.DNSRecheck)
			wrote, plexAt, err = c.step(ctx, board, a, plexAt)
		}
		if err != nil && ctx.Err() == nil {
			c.cfg.Log.ErrorContext(ctx, "move the Relay Node", "err", err.Error())
		}
		if wrote && err == nil {
			continue
		}
		select {
		case <-ctx.Done():
			return nil
		case <-changed:
		case <-board.Changed():
		case <-recheck:
		}
	}
}

func (c *Control) assignment(ctx context.Context, board *nodes.Board) (Assignment, *role.NodeID, error) {
	var (
		a      Assignment
		served *role.NodeID
	)
	err := c.cfg.Library.Read(ctx, func(ctx context.Context, rd storage.Reader[file]) error {
		row, err := db.New(rd).GetServed(ctx)
		if err != nil {
			return fmt.Errorf("read the served relay: %w", err)
		}
		peers, err := nodes.PeersIn(ctx, rd)
		if err != nil {
			return err
		}
		served = row.NodeID
		a = AssignmentOf(board, served, keysOf(peers), row.ServedAt.Time())
		return nil
	})
	return a, served, err
}

func keysOf(peers map[role.NodeID]nodes.Peer) func(role.NodeID) (link.Key, bool) {
	return func(id role.NodeID) (link.Key, bool) {
		p, ok := peers[id]
		return p.Key, ok && !p.Removed
	}
}

func (c *Control) touchSeats(a Assignment, last []role.NodeID) []role.NodeID {
	var now []role.NodeID
	if a.Holder != nil {
		now = append(now, a.Holder.Node)
	}
	if a.Move != nil {
		now = append(now, a.Move.From)
	}
	if touch := slices.Concat(last, now); len(touch) > 0 {
		c.cfg.Touch(touch...)
	}
	return now
}

// step runs Settle on the pending move a, and reruns the relayed Plex
// units when plexAt is a PlexRecheck ago. It answers whether it moved
// relaying_served, and when it last reran the units.
func (c *Control) step(ctx context.Context, board *nodes.Board, a Assignment, plexAt time.Time) (bool, time.Time, error) {
	f := MoveFacts{OldGone: a.Draining == nil, WrittenOff: board.Who(role.Relaying).WrittenOff(a.Move.From)}
	if a.Draining != nil {
		f.OldStanding = a.Draining.Standing
	}
	if a.Holder != nil {
		var err error
		if f.NamesNew, f.PlexListsNew, err = c.namesNew(ctx, a.Holder.Node); err != nil {
			return false, plexAt, err
		}
	}
	c.mu.Lock()
	c.facts = f
	c.mu.Unlock()
	if why, ok := Settle(a, f); ok {
		var next *role.NodeID
		if a.Holder != nil {
			next = &a.Holder.Node
		}
		c.cfg.Log.InfoContext(ctx, "the relay move finished", "reason", why.String())
		return true, plexAt, c.setServed(ctx, a, next)
	}
	if f.PlexListsNew || c.cfg.Now().Sub(plexAt) < c.cfg.Timings.PlexRecheck {
		return false, plexAt, nil
	}
	return false, c.cfg.Now(), c.cfg.Reach.RecheckRelayedPlex(ctx, a.Holder.Node)
}

// namesNew is whether every relayed name looks up from to as to's
// addresses alone, and whether plex.tv lists to's URL for every relayed
// Plex server.
func (c *Control) namesNew(ctx context.Context, to role.NodeID) (names, plex bool, err error) {
	hosts, err := c.cfg.Reach.RelayedNames(ctx)
	if err != nil {
		return false, false, err
	}
	if names, err = c.cfg.Reach.NamesOnly(ctx, to, hosts); err != nil {
		return false, false, err
	}
	plex, err = c.cfg.Reach.PlexListsNew(ctx, to)
	return names, plex, err
}

// setServed writes relaying_served, then touches the Nodes it named and
// names, so nodes counts the work each holds again.
func (c *Control) setServed(ctx context.Context, a Assignment, next *role.NodeID) error {
	err := c.cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[file]) error {
		return db.New(tx).SetServed(ctx, db.SetServedParams{NodeID: next, ServedAt: storage.FromTime(c.cfg.Now())})
	})
	if err != nil {
		return fmt.Errorf("record the served relay: %w", err)
	}
	var touch []role.NodeID
	if a.Move != nil {
		touch = append(touch, a.Move.From)
	}
	if next != nil {
		touch = append(touch, *next)
	}
	c.cfg.Touch(touch...)
	return nil
}
