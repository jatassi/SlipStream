// Package jobs is what every start site and the update run share: the
// gate a start reads inside the Write it guards, this Node's own update
// hold, and the owners the run waits on and puts back.
package jobs

import (
	"context"
	"errors"
	"sync/atomic"

	"github.com/jatassi/slipstream/internal/storage"
)

// Reason is why a start waits. Reconciling wins over Updating, since
// Reconciling's halts are stronger.
type Reason uint8

const (
	Open Reason = iota
	Reconciling
	Updating
)

type Gate struct {
	// Reconciling is nil on a Worker.
	Reconciling func(ctx context.Context, r storage.Reader[storage.Library]) (bool, error)
	Updating    *UpdateHold
}

func (g Gate) Start(ctx context.Context, r storage.Reader[storage.Library]) (Reason, error) {
	if g.Reconciling != nil {
		reconciling, err := g.Reconciling(ctx, r)
		if err != nil {
			return Open, err
		}
		if reconciling {
			return Reconciling, nil
		}
	}
	if g.Updating.Held() {
		return Updating, nil
	}
	return Open, nil
}

// ErrUpdating is a start refused under Updating; each *api package maps
// it to api.Updating beside ErrReconciling.
var ErrUpdating = errors.New("SlipStream is updating")

// UpdateHold is this Node's own update record, held in memory: set by the
// resume when a record exists and by the run before it writes one,
// released by the pass, the run's end and Cancel.
type UpdateHold struct{ run atomic.Pointer[string] }

func (u *UpdateHold) Hold(run string) { u.run.Store(&run) }

// Release ends the hold of run. A hold of another run stays.
func (u *UpdateHold) Release(run string) {
	if held := u.run.Load(); held != nil && *held == run {
		u.run.CompareAndSwap(held, nil)
	}
}

func (u *UpdateHold) Held() bool { return u.run.Load() != nil }
