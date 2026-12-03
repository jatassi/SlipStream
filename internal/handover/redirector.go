package handover

import "context"

// Redirector runs on home as a Worker while pairing.Redirects() is ok.
type Redirector struct{ svc *Service }

func (s *Service) Redirector() *Redirector { return &Redirector{svc: s} }

// Run Keeps each entry with Dial addresses with Target.Redirect set, and
// sends HandoverPeerService.Go(id) to nas at each Live change until one
// answers.
func (r *Redirector) Run(_ context.Context) error { return ErrNotBuilt }
