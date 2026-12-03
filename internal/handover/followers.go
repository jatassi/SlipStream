package handover

import "context"

// Followers runs on nas's running Controller.
type Followers struct{ svc *Service }

func (s *Service) Followers() *Followers { return &Followers{svc: s} }

// Run pushes Following{id, remaining} to each redirector once at start,
// then, on Live of a listed Node, deletes its row in a Write and pushes the
// redirector's remaining list.
func (f *Followers) Run(_ context.Context) error { return ErrNotBuilt }
