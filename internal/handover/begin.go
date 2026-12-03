package handover

import (
	"context"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/jatassi/slipstream/internal/lifecycle"
	handoverv1 "github.com/jatassi/slipstream/internal/pb/slipstream/handover/v1"
	"github.com/jatassi/slipstream/internal/pb/slipstream/handover/v1/handoverv1connect"
	"github.com/jatassi/slipstream/internal/role"
)

type StartRequest struct {
	By string
	// ContinueWithout is the asks of either kind the Admin checked.
	ContinueWithout []role.NodeID
	// TimeZone is nil when not asked.
	TimeZone *string
}

// RefusedError is Start's refusal, RefuseUnanswered for an unchecked ask.
type RefusedError struct{ Refusal Refusal }

func (e *RefusedError) Error() string {
	return fmt.Sprintf("the change is refused: %s", e.Refusal.Reason)
}

// Start checks the preview again, drops the stragglers the Admin continued
// without, tells each live Serving Node the pause is coming, and writes the
// pausing record. It answers the change's id. The caller restarts once its
// response is sent.
func (s *Service) Start(ctx context.Context, target role.NodeID, r StartRequest) (string, error) {
	f, err := Gather(ctx, s.cfg.Gather, s.cfg.Self, target)
	if err != nil {
		return "", err
	}
	p := Verdict(f)
	if p.Case == CaseRefused {
		return "", &RefusedError{Refusal: *p.Refusal}
	}
	var dropped []role.NodeID
	for _, a := range p.Asks {
		if !slices.Contains(r.ContinueWithout, a.Node) {
			return "", &RefusedError{Refusal: Refusal{Reason: RefuseUnanswered}}
		}
		if a.Kind == AskStraggler {
			dropped = append(dropped, a.Node)
		}
	}
	if p.Tells.TimeZone && r.TimeZone == nil {
		return "", &RefusedError{Refusal: Refusal{Reason: RefuseUnanswered}}
	}
	id, err := NewID(s.cfg.Rand)
	if err != nil {
		return "", err
	}
	if err := s.drop(ctx, dropped); err != nil {
		return "", err
	}
	now := s.cfg.Clock()
	until := now.Add(p.Estimate)
	var serving []role.NodeID
	for _, m := range append(f.Workers, f.Target) {
		if m.Serving && m.Standing == StandingLive {
			serving = append(serving, m.ID)
		}
	}
	s.pushEach(ctx, serving, "tell a Serving Node the Controller is pausing", func(ctx context.Context, c handoverv1connect.HandoverServiceClient) error {
		_, err := c.Pausing(ctx, &handoverv1.PausingRequest{UntilUnix: until.Unix()})
		return err
	})
	op := &lifecycle.Handover{
		ID:   id,
		Peer: peerOf(f.Target),
		Send: &lifecycle.Send{
			Stage:    lifecycle.SendPausing,
			By:       r.By,
			Dropped:  idStrings(dropped),
			TimeZone: r.TimeZone,
			Self:     s.cfg.Self.String(),
			Estimate: lifecycle.Estimate{Bytes: f.LibraryBytes, Rate: int64(f.Rate.BytesPerSecond)},
		},
		At: now,
	}
	if err := s.cfg.Dir.Begin(op); err != nil {
		return "", err
	}
	return id, nil
}

// drop deletes the following rows of the stragglers the Admin continued
// without, then sends each affected redirector its remaining list.
func (s *Service) drop(ctx context.Context, dropped []role.NodeID) error {
	if len(dropped) == 0 {
		return nil
	}
	remaining, err := s.cfg.Gather.DropFollowing(ctx, dropped)
	if err != nil {
		return fmt.Errorf("drop the Nodes the change continues without: %w", err)
	}
	for redirector, left := range remaining {
		req := &handoverv1.FollowingRequest{}
		for _, id := range left {
			req.Remaining = append(req.Remaining, id.Bytes())
		}
		s.pushEach(ctx, []role.NodeID{redirector}, "send the remaining following list", func(ctx context.Context, c handoverv1connect.HandoverServiceClient) error {
			_, err := c.Following(ctx, req)
			return err
		})
	}
	return nil
}

// pushEach calls each Node at once, each bounded by Handshake, and logs a
// failure. Nothing waits for a push to land.
func (s *Service) pushEach(ctx context.Context, ids []role.NodeID, what string, call func(context.Context, handoverv1connect.HandoverServiceClient) error) {
	var wg sync.WaitGroup
	for _, id := range ids {
		wg.Go(func() {
			ctx, cancel := context.WithTimeout(ctx, s.cfg.Handshake)
			defer cancel()
			if err := call(ctx, s.cfg.Peers.Node(id)); err != nil {
				s.cfg.Log.Warn("couldn't "+what, "node", id, "err", err)
			}
		})
	}
	wg.Wait()
}

func peerOf(m Member) lifecycle.Peer {
	p := lifecycle.Peer{NodeID: m.ID.String(), Key: m.Key[:], Name: m.Name}
	for _, a := range m.Address.All() {
		p.Addresses = append(p.Addresses, a.String())
	}
	return p
}

func idStrings(ids []role.NodeID) []string {
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		out = append(out, id.String())
	}
	return out
}

// estimate is how long the copy should take at the rate Start measured,
// 0 when none was.
func estimate(e lifecycle.Estimate) time.Duration {
	if e.Rate <= 0 {
		return 0
	}
	return time.Duration(float64(e.Bytes) / float64(e.Rate) * float64(time.Second))
}
