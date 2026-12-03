package handover

import (
	"context"
	"fmt"
	"time"

	"github.com/jatassi/slipstream/internal/link"
	"github.com/jatassi/slipstream/internal/pairing"
	handoverv1 "github.com/jatassi/slipstream/internal/pb/slipstream/handover/v1"
	"github.com/jatassi/slipstream/internal/role"
)

// Redirecting is a Worker's pairing as the Redirector and the Following
// handler reach it: *pairing.Pairing.
type Redirecting interface {
	Redirects() (pairing.Redirecting, bool)
	SetRedirecting(remaining []role.NodeID) error
}

// Redirector runs on home as a Worker while pairing.Redirects() is ok.
type Redirector struct{ svc *Service }

func (s *Service) Redirector() *Redirector { return &Redirector{svc: s} }

// Run Keeps each entry with Dial addresses with Target.Redirect set, and
// sends HandoverPeerService.Go(id) to nas at each Live change and at the
// redial delay until nas answers.
func (r *Redirector) Run(ctx context.Context) error {
	cfg := r.svc.cfg
	red, ok := cfg.Redirecting.Redirects()
	if !ok {
		return nil
	}
	n, err := link.ReadNotice(cfg.Key, red.Notice)
	if err != nil {
		return fmt.Errorf("read this Node's own notice: %w", err)
	}
	for _, e := range red.Entries {
		if !e.Dial.IsZero() {
			cfg.Link.Keep(link.Target{Key: e.Key, Addresses: e.Dial, Redirect: &red.Notice})
		}
	}
	changes := cfg.Link.Subscribe(ctx)
	for tries := 0; ; tries++ {
		if _, err := cfg.Peers.Peer().Go(ctx, &handoverv1.GoRequest{Id: red.HandoverID}); err == nil {
			return nil
		}
		retry := time.After(cfg.Redial(tries))
	wait:
		for {
			select {
			case <-ctx.Done():
				return nil
			case <-retry:
				break wait
			case c := <-changes:
				if _, live := c.State.(link.Live); live && c.Key == n.NewKey {
					tries = -1
					break wait
				}
			}
		}
	}
}
