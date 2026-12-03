package handover

import (
	"context"
	"slices"
	"time"

	"github.com/jatassi/slipstream/internal/lifecycle"
	handoverv1 "github.com/jatassi/slipstream/internal/pb/slipstream/handover/v1"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/rpc"
	"github.com/jatassi/slipstream/internal/storage"
)

// nodeHandler is HandoverService on every Node. Its dispatch admits only
// the Controller of record.
type nodeHandler struct{ s *Service }

func (h nodeHandler) Check(ctx context.Context, req *handoverv1.CheckRequest) (*handoverv1.CheckResponse, error) {
	return h.s.check(ctx, req)
}

func (h nodeHandler) Ship(ctx context.Context, req *handoverv1.ShipRequest) (*handoverv1.ShipResponse, error) {
	r, err := h.s.running()
	if err != nil {
		return nil, err
	}
	return r.Ship(ctx, req)
}

func (h nodeHandler) Commit(ctx context.Context, req *handoverv1.CommitRequest) (*handoverv1.CommitResponse, error) {
	r, err := h.s.running()
	if err != nil {
		return nil, err
	}
	return r.Commit(ctx, req)
}

func (h nodeHandler) Discard(ctx context.Context, req *handoverv1.DiscardRequest) (*handoverv1.DiscardResponse, error) {
	if r := h.s.receiver.Load(); r != nil {
		if err := r.Discard(ctx, req.GetId()); err != nil {
			return nil, err
		}
	}
	return &handoverv1.DiscardResponse{}, nil
}

func (h nodeHandler) Abandoned(ctx context.Context, req *handoverv1.AbandonedRequest) (*handoverv1.AbandonedResponse, error) {
	if r := h.s.receiver.Load(); r != nil {
		if err := r.Abandoned(ctx, req.GetId()); err != nil {
			return nil, err
		}
	}
	return &handoverv1.AbandonedResponse{}, nil
}

// Pausing holds a Serving Worker's front until the change ends.
func (h nodeHandler) Pausing(_ context.Context, req *handoverv1.PausingRequest) (*handoverv1.PausingResponse, error) {
	if h.s.cfg.Pausing != nil {
		h.s.cfg.Pausing(time.Unix(req.GetUntilUnix(), 0), h.s.cfg.Timings.AbandonAfter)
	}
	return &handoverv1.PausingResponse{}, nil
}

// Following is the new Controller's list of the Nodes still following
// through this one: on paused home, the change took effect; on a Worker
// that redirects, its remaining list.
func (h nodeHandler) Following(_ context.Context, req *handoverv1.FollowingRequest) (*handoverv1.FollowingResponse, error) {
	if snd := h.s.sender.Load(); snd != nil {
		if err := snd.Following(req.GetId()); err != nil {
			return nil, rpc.Errorf(rpc.CodeInternal, "step down: %v", err)
		}
		return &handoverv1.FollowingResponse{}, nil
	}
	if h.s.cfg.Redirecting == nil {
		return &handoverv1.FollowingResponse{}, nil
	}
	remaining := make([]role.NodeID, 0, len(req.GetRemaining()))
	for _, b := range req.GetRemaining() {
		id, err := storage.UUIDFromBytes(b)
		if err != nil {
			return nil, rpc.Errorf(rpc.CodeInvalidArgument, "a remaining Node id: %v", err)
		}
		remaining = append(remaining, role.NodeID{UUID: id})
	}
	if err := h.s.cfg.Redirecting.SetRedirecting(remaining); err != nil {
		return nil, rpc.Errorf(rpc.CodeInternal, "write pairing.json: %v", err)
	}
	return &handoverv1.FollowingResponse{}, nil
}

func (s *Service) running() (*Receiver, error) {
	r := s.receiver.Load()
	if r == nil {
		return nil, rpc.Errorf(rpc.CodeUnavailable, "no Receiver runs on this Node")
	}
	return r, nil
}

// peerHandler is HandoverPeerService on both paused halves and every
// running Controller. A paused half's link admits only its record's peer.
// A running Controller admits its own Nodes only.
type peerHandler struct{ s *Service }

func (h peerHandler) Status(ctx context.Context, req *handoverv1.StatusRequest) (*handoverv1.StatusResponse, error) {
	a, err := h.answer(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	return &handoverv1.StatusResponse{Answer: a}, nil
}

func (h peerHandler) Swapped(ctx context.Context, req *handoverv1.SwappedRequest) (*handoverv1.SwappedResponse, error) {
	snd := h.s.sender.Load()
	if snd == nil {
		a, err := h.answer(ctx, req.GetId())
		if err != nil {
			return nil, err
		}
		return &handoverv1.SwappedResponse{Answer: a}, nil
	}
	a, err := snd.Swapped(req.GetId())
	if err != nil {
		return nil, rpc.Errorf(rpc.CodeInternal, "step down: %v", err)
	}
	return &handoverv1.SwappedResponse{Answer: handoverv1.Answer(a)}, nil
}

// Go is answered by paused nas's Receiver, and by a running Controller
// whose stamp says it took the change.
func (h peerHandler) Go(ctx context.Context, req *handoverv1.GoRequest) (*handoverv1.GoResponse, error) {
	if h.s.cfg.Stamp == nil {
		r, err := h.s.running()
		if err != nil {
			return nil, err
		}
		if err := r.Go(ctx, req.GetId()); err != nil {
			return nil, err
		}
		return &handoverv1.GoResponse{}, nil
	}
	if err := h.admit(ctx); err != nil {
		return nil, err
	}
	stamp, err := h.s.cfg.Stamp(ctx)
	if err != nil {
		return nil, rpc.Errorf(rpc.CodeInternal, "read the generation: %v", err)
	}
	if stamp != (Stamp{ID: req.GetId(), Outcome: OutcomeChanged}) {
		return nil, rpc.Errorf(rpc.CodeFailedPrecondition, "this Controller didn't take change %s", req.GetId())
	}
	return &handoverv1.GoResponse{}, nil
}

// answer is StatusOf from this disk's record and, on a running Controller,
// its stamp.
func (h peerHandler) answer(ctx context.Context, id string) (handoverv1.Answer, error) {
	if err := h.admit(ctx); err != nil {
		return 0, err
	}
	rec, _, err := h.s.cfg.Dir.Read()
	if err != nil {
		return 0, rpc.Errorf(rpc.CodeInternal, "read the lifecycle record: %v", err)
	}
	op, _ := rec.(*lifecycle.Handover)
	var stamp Stamp
	if h.s.cfg.Stamp != nil {
		if stamp, err = h.s.cfg.Stamp(ctx); err != nil {
			return 0, rpc.Errorf(rpc.CodeInternal, "read the generation: %v", err)
		}
	}
	return handoverv1.Answer(StatusOf(op, id, stamp, h.s.cfg.Stamp != nil)), nil
}

func (h peerHandler) admit(ctx context.Context) error {
	if h.s.cfg.Stamp == nil {
		return nil
	}
	caller, _ := rpc.CallerOf(ctx)
	members, err := h.s.cfg.Gather.Members(ctx)
	if err != nil {
		return rpc.Errorf(rpc.CodeInternal, "read the Nodes: %v", err)
	}
	if !slices.ContainsFunc(members, func(m Member) bool { return m.Key == caller }) {
		return rpc.Errorf(rpc.CodePermissionDenied, "only this Controller's Nodes can call HandoverPeerService")
	}
	return nil
}
