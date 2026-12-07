package requeststest

import (
	"context"
	"testing"

	"github.com/jatassi/slipstream/internal/notifications"
	"github.com/jatassi/slipstream/internal/requests"
	"github.com/jatassi/slipstream/internal/storage"
)

// BringAllIn has every Request read as brought in by an Intake from now
// on.
func (w *World) BringAllIn() { w.allIn.Store(true) }

func (w *World) broughtIn(_ context.Context, _ storage.Reader[storage.Library], ids []requests.ID) (map[requests.ID]bool, error) {
	if !w.allIn.Load() {
		return nil, nil
	}
	out := make(map[requests.ID]bool, len(ids))
	for _, id := range ids {
		out[id] = true
	}
	return out, nil
}

// Dispatcher is the running Controller's notifications.
func (w *World) Dispatcher() *notifications.Service { return w.half().Notifications }

// BringIn runs fn in one Write on the Controller's library, as an
// Intake's batch does, then has Requests settle and the dispatcher wake.
func (w *World) BringIn(t *testing.T, fn func(ctx context.Context, tx *storage.Tx[storage.Library]) error) {
	t.Helper()
	if err := w.Lib().Write(t.Context(), fn); err != nil {
		t.Fatal(err)
	}
	if err := w.Requests().SettleAll(t.Context()); err != nil {
		t.Fatal(err)
	}
	w.Dispatcher().BroughtIn(t.Context())
}
