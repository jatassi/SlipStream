package relaying

import (
	"context"
	"errors"
	"log/slog"
	"net"

	"github.com/jatassi/slipstream/internal/link"
	"github.com/jatassi/slipstream/internal/role"
)

// Target is where an admitted forward goes on this Node.
type Target struct {
	// Local is the host:port to dial, empty for the UI and portal.
	Local     string
	Transport link.Transport
	Via       role.NodeID
	// Relayed hands the connection to the relayed TLS listener.
	Relayed bool
}

// Admit checks one Forward header from peer.
type Admit func(peer link.Key, h link.Forward) (Target, error)

var (
	ErrNotRelay       = errors.New("relaying: the peer has no Relaying Role")
	ErrUnknownForward = errors.New("relaying: no forward with that id targets this Node")
)

// Sink is the receiving end of every Forward on a Node.
type Sink struct{}

func NewSink(_ Admit, _ Net, _ Timings, _ *slog.Logger) *Sink { return &Sink{} }

// Serve is the KindForward handler.
func (*Sink) Serve(_ link.Key, st link.Stream) { _ = st.Reset() }

// Local delivers a forward whose target is this Node without the link.
func (*Sink) Local(_ context.Context, _ link.Forward, c net.Conn) { _ = c.Close() }
