package relaying

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"slices"
	"sync"
	"time"

	"github.com/jatassi/slipstream/internal/link"
	"github.com/jatassi/slipstream/internal/nodes"
	linkv1 "github.com/jatassi/slipstream/internal/pb/slipstream/link/v1"
	relayingv1 "github.com/jatassi/slipstream/internal/pb/slipstream/relaying/v1"
	"github.com/jatassi/slipstream/internal/reachability/judge"
	"github.com/jatassi/slipstream/internal/relaying/internal/db"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/storage"
)

// Control is the Controller half of Relaying: each relay's intent, the
// traffic it reports, and the mover.
type Control struct {
	cfg ControlConfig

	mu sync.Mutex
	// facts is what the pending move last read, for the Relay section.
	facts MoveFacts
}

type ControlConfig struct {
	Library *storage.DB[storage.Library]
	Roster  Roster
	Reach   Reach
	// Touch is the Relaying Control's Touch.
	Touch func(nodes ...role.NodeID)
	// Facts is a relay's latest Relaying facts.
	Facts func(role.NodeID) (*relayingv1.Facts, bool)
	// Changed wakes the mover after the nodes, reachability or certificate
	// change.
	Changed func(ctx context.Context) <-chan struct{}
	Timings Timings
	Now     func() time.Time
	Log     *slog.Logger
}

// Roster is the nodes board: *nodes.Service.
type Roster interface {
	Board() *nodes.Board
	NodeOf(key link.Key) (role.NodeID, bool)
}

// Reach is what the Controller half reads of reachability.
type Reach interface {
	// Table is derived per read inside the caller's transaction.
	Table(ctx context.Context, rd storage.Reader[storage.Library]) (judge.Table, error)
	// RelayedNames is every DNS name a relayed route depends on.
	RelayedNames(ctx context.Context) ([]string, error)
	// NamesOnly reports whether node's own lookup of every host returns
	// only node's addresses.
	NamesOnly(ctx context.Context, node role.NodeID, hosts []string) (bool, error)
	// PlexListsNew reports whether plex.tv lists node's relay URL for every
	// relayed Plex server.
	PlexListsNew(ctx context.Context, node role.NodeID) (bool, error)
	// RecheckRelayedPlex starts the units of relayed Plex servers whose
	// plex.tv listing doesn't name node yet.
	RecheckRelayedPlex(ctx context.Context, node role.NodeID) error
	// RoutesThrough is the name of each route in the last table read, in
	// its order, while node serves Relaying.
	RoutesThrough(node role.NodeID) []string
}

func NewControl(cfg ControlConfig) *Control { return &Control{cfg: cfg} }

var transportsOnWire = map[judge.Transport]linkv1.Transport{judge.TCP: linkv1.Transport_TRANSPORT_TCP, judge.UDP: linkv1.Transport_TRANSPORT_UDP}

// Derive is a relay's intent: the table and every paired key but its own,
// for the holder and the served Node, and only once relaying_served names
// a Node. While the row is empty the holder forwards nothing, so a Node
// that ever forwarded is the served Node or the holder, and Held keeps the
// served Node Draining from the commit that takes Relaying off it.
func (c *Control) Derive(ctx context.Context, rd storage.Reader[storage.Library], node role.NodeID) (*relayingv1.Intent, error) {
	row, err := db.New(rd).GetServed(ctx)
	if err != nil {
		return nil, fmt.Errorf("read the served relay: %w", err)
	}
	if row.NodeID == nil || (*row.NodeID != node && !c.cfg.Roster.Board().Who(role.Relaying).Holds(node)) {
		return &relayingv1.Intent{}, nil
	}
	t, err := c.cfg.Reach.Table(ctx, rd)
	if err != nil {
		return nil, err
	}
	peers, err := nodes.PeersIn(ctx, rd)
	if err != nil {
		return nil, err
	}
	in := &relayingv1.Intent{}
	for _, f := range t.Forwards {
		p, ok := peers[f.Target]
		if !ok || p.Removed {
			continue
		}
		in.Forwards = append(in.Forwards, &relayingv1.Forward{
			ForwardId: f.Exposure.Bytes(), Transport: transportsOnWire[f.Transport], Public: uint32(f.Public), Sni: f.SNI, Target: p.Key[:],
		})
	}
	for id, p := range peers {
		if id != node && !p.Removed {
			in.Admit = append(in.Admit, p.Key[:])
		}
	}
	slices.SortFunc(in.Admit, bytes.Compare)
	return in, nil
}
