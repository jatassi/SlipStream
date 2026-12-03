package handover

import (
	"context"
	"fmt"

	handoverv1 "github.com/jatassi/slipstream/internal/pb/slipstream/handover/v1"
	"github.com/jatassi/slipstream/internal/role"
)

// Followers runs on nas's running Controller.
type Followers struct{ svc *Service }

func (s *Service) Followers() *Followers { return &Followers{svc: s} }

// Run pushes Following{id, remaining} to each redirector once at start.
// nodes pushes the next list when a listed Node's first Hello arrives.
// A redirector that can't be reached hears at that next push.
func (f *Followers) Run(ctx context.Context) error {
	cfg := f.svc.cfg
	stamp, err := cfg.Stamp(ctx)
	if err != nil {
		return fmt.Errorf("read the generation: %w", err)
	}
	rows, err := cfg.Gather.Following(ctx)
	if err != nil {
		return fmt.Errorf("read the Nodes following another Node: %w", err)
	}
	remaining := map[role.NodeID][][]byte{}
	var order []role.NodeID
	for _, row := range rows {
		if _, ok := remaining[row.Redirector]; !ok {
			order = append(order, row.Redirector)
		}
		remaining[row.Redirector] = append(remaining[row.Redirector], row.ID.Bytes())
	}
	for _, red := range order {
		req := &handoverv1.FollowingRequest{Id: stamp.ID, Remaining: remaining[red]}
		if _, err := cfg.Peers.Node(red).Following(ctx, req); err != nil {
			cfg.Log.Info("the Node that was the Controller didn't receive the following list", "node", red, "error", err)
		}
	}
	return nil
}
