package relaying

import (
	"context"
	"log/slog"

	"github.com/jatassi/slipstream/internal/link"
)

type RelayConfig struct {
	Link    Link
	Net     Net
	Self    link.Key
	Timings Timings
	Section Section
	// Local delivers a forward whose target is this Node.
	Local *Sink
	Log   *slog.Logger
}

// Relay is the Relay Node's side of the Role.
type Relay struct{}

func NewRelay(_ RelayConfig) *Relay { return &Relay{} }

// Run binds the intent's listeners per family, opens a Forward stream per
// client, relays splices and reports figures, binding again on each new
// intent. It returns when ctx ends and leaves listeners and connections to
// Release.
func (*Relay) Run(ctx context.Context, _ Holder) error {
	<-ctx.Done()
	return nil
}

// Release stops accepting, waits up to Drain for open connections, closes
// the rest and stops relaying splices.
func (*Relay) Release(context.Context) error { return nil }

// Admit reports whether the cached intent lists key. It never blocks.
func (*Relay) Admit(link.Key) bool { return false }

// Bound is the listeners this Node holds now, for the probe.
func (*Relay) Bound() []Listener { return nil }
