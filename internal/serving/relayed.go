package serving

import (
	"net"

	"github.com/jatassi/slipstream/internal/role"
)

// RelayedConn is a connection the Relay Node forwarded to the Controller.
// Its RemoteAddr is the client's.
type RelayedConn interface {
	net.Conn
	RelayedBy() role.NodeID
}

// RelayedListener is the Controller's end of the Relay Node's forwards to
// the UI and portal: each one is a connection its relayed HTTPS server
// accepts.
type RelayedListener struct{ queue }

func NewRelayed() *RelayedListener { return &RelayedListener{newQueue()} }

// Offer hands c to the server, or closes it once the listener closed.
func (l *RelayedListener) Offer(c RelayedConn) {
	if !l.offer(c) {
		_ = c.Close()
	}
}

func (l *RelayedListener) Addr() net.Addr { return relayAddr{} }

type relayAddr struct{}

func (relayAddr) Network() string { return "relay" }
func (relayAddr) String() string  { return "relay" }
