package handover

import (
	"context"
	"fmt"

	"github.com/jatassi/slipstream/internal/lifecycle"
	handoverv1 "github.com/jatassi/slipstream/internal/pb/slipstream/handover/v1"
)

// Release is home's running Controller at aborted or abandoned.
type Release struct {
	svc *Service
	op  *lifecycle.Handover
}

// Run pushes Discard (aborted) or Abandoned (abandoned) to the peer once,
// best effort. Announce finishes the record.
func (r *Release) Run(ctx context.Context) error {
	peer, _, err := peerIDs(r.op.Peer)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, r.svc.cfg.Handshake)
	defer cancel()
	c := r.svc.cfg.Peers.Node(peer)
	if r.op.Send.Stage == lifecycle.SendAbandoned {
		_, err = c.Abandoned(ctx, &handoverv1.AbandonedRequest{Id: r.op.ID})
	} else {
		_, err = c.Discard(ctx, &handoverv1.DiscardRequest{Id: r.op.ID})
	}
	if err != nil {
		r.svc.cfg.Log.Warn("couldn't report the end of the Controller change to the other Node", "stage", r.op.Send.Stage, "err", err)
	}
	return nil
}

// Announce runs Config.Release in the first Write after the catalog
// seals, then advances Announced, which finishes the record. Config.Release
// is keyed by the stamp, so a restart between the two only finishes.
func (r *Release) Announce(ctx context.Context) error {
	if err := r.svc.cfg.Release(ctx, r.op); err != nil {
		return fmt.Errorf("record the ended Controller change: %w", err)
	}
	_, _, err := sendStep(r.svc, r.op, lifecycle.SendAnnounced, nil)
	return err
}
