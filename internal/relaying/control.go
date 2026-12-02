package relaying

import (
	"context"
	"log/slog"
	"time"

	"github.com/jatassi/slipstream/internal/link"
	"github.com/jatassi/slipstream/internal/nodes"
	relayingv1 "github.com/jatassi/slipstream/internal/pb/slipstream/relaying/v1"
	"github.com/jatassi/slipstream/internal/reachability/judge"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/storage"
)

// Control is the Controller half of Relaying.
type Control struct{}

type ControlConfig struct {
	Library *storage.DB[storage.Library]
	Roster  Roster
	Reach   Reach
	Keys    func(role.NodeID) (link.Key, bool)
	Timings Timings
	Now     func() time.Time
	Log     *slog.Logger
}

type Roster interface {
	Board() *nodes.Board
	WrittenOff(r role.Name, n role.NodeID) bool
	// Paired is every Node not removed.
	Paired(ctx context.Context) ([]role.NodeID, error)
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
}

func NewControl(_ ControlConfig) *Control { return &Control{} }

// Derive is a relay's intent: the table and every paired key but its own,
// for the holder and the served Node, and only once relaying_served names
// a Node.
func (*Control) Derive(context.Context, storage.Reader[storage.Library], role.NodeID) (*relayingv1.Intent, error) {
	return &relayingv1.Intent{}, nil
}

// Apply adds one result's bytes to the Node's UTC day and prunes days
// older than 31.
func (*Control) Apply(context.Context, *storage.Tx[storage.Library], role.NodeID, *relayingv1.Result) error {
	return nil
}

// Run is the mover: it writes relaying_served and ends pending moves.
func (*Control) Run(ctx context.Context) error {
	<-ctx.Done()
	return nil
}
