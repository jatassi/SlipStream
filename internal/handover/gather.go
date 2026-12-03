package handover

import (
	"context"
	"time"

	"github.com/jatassi/slipstream/internal/link"
	handoverv1 "github.com/jatassi/slipstream/internal/pb/slipstream/handover/v1"
	"github.com/jatassi/slipstream/internal/role"
)

// Gatherers is every read the preview and Start make on home's running
// Controller, filled at the composition root, so handover imports none of
// their packages.
type Gatherers struct {
	// Members is a narrow copy of nodes.Service.Board.
	Members func(ctx context.Context) ([]Member, error)
	// Record is this disk's lifecycle op name, "" when none.
	Record      func() (string, error)
	Reconciling func(ctx context.Context) (ReconcileState, error)
	Check       func(ctx context.Context, target role.NodeID, probeOffset int64) (*handoverv1.CheckResponse, error)
	// Estimate is storage.DB.Estimate of library.db.
	Estimate func(ctx context.Context) (int64, error)
	// PairRate is the transfers_pair EWMA in bytes a second.
	PairRate func(ctx context.Context, a, b role.NodeID) (float64, bool)
	Reach    func(ctx context.Context, from role.NodeID, to link.Addresses) bool
	// Following is nodes_following: an earlier change's stragglers.
	Following    func(ctx context.Context) ([]Straggler, error)
	Destinations func(ctx context.Context, target role.NodeID) (allOnTarget bool, err error)
	// Rollback is updates.Offer.
	Rollback func(ctx context.Context) (version string, offered bool, err error)
	Zone     func() (set bool, loc *time.Location)
	// MediaServers names the Media Servers whose fallback is available or
	// none.
	MediaServers func(ctx context.Context) ([]string, error)
	// ViaPairs is the pairs whose Transfers go through the Node link,
	// neither end target.
	ViaPairs    func(ctx context.Context, target role.NodeID) ([]PairFact, error)
	Certificate func(ctx context.Context) (CertificateSource, error)
	// RelayUI is reachability.RoutesThrough.
	RelayUI func() bool
	// Generation is nodes_generation, read frozen.
	Generation func(ctx context.Context) (uint64, error)
	// DropFollowing is nodes.DropFollowing: each affected redirector's
	// remaining list.
	DropFollowing func(ctx context.Context, ids []role.NodeID) (map[role.NodeID][]role.NodeID, error)
}

type Standing uint8

const (
	StandingLive Standing = iota + 1
	StandingOffline
	StandingMismatched
)

type ReconcileState uint8

const (
	NotReconciling ReconcileState = iota
	Reconciling
	Superseded
)

type Member struct {
	ID       role.NodeID
	Name     string
	Key      link.Key
	Standing Standing
	Version  string
	Serving  bool
	// Address is what the Node advertises.
	Address link.Addresses
	// Dial is its nodes_dial addresses.
	Dial link.Addresses
}

type Straggler struct {
	ID, Redirector role.NodeID
	Name           string
}

// PairFact is a pair of Nodes, by name, and how many of their Transfers
// went through the Node link.
type PairFact struct {
	A, B  string
	Count int
}

type CertificateSource struct {
	OwnFiles        bool
	Cert, Key, Name string
}

// Gather is the shell: the Gatherers, one Check on the target, up to four
// probe Checks when no pair rate exists, and Reach at most 10 at a time.
func Gather(_ context.Context, _ Gatherers, _, _ role.NodeID) (Facts, error) {
	return Facts{}, ErrNotBuilt
}
