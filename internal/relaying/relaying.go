// Package relaying is the Relaying Role of S52 (Relay Node). The Controller
// derives the Relay Node's intent from reachability's table and decides
// when a move ends. The Relay Node binds the intent's listeners, forwards
// each client to the Node a forward names over the Node link, and relays
// splices between the Nodes the intent admits.
package relaying

import (
	"context"
	"embed"
	"net"
	"net/netip"
	"time"

	"github.com/jatassi/slipstream/internal/link"
	"github.com/jatassi/slipstream/internal/storage"
)

type file = storage.Library

//go:embed schema/*.sql
var schemaFiles embed.FS

// Schema is relaying's tables. It is listed after nodes, whose rows they
// reference.
func Schema() storage.Schema[file] { return storage.NewSchema[file]("relaying", schemaFiles) }

type Timings struct {
	// Drain is how long Release keeps open connections before it closes them.
	Drain   time.Duration `yaml:"drain"`
	UDPIdle time.Duration `yaml:"udp_idle"`
	// HelloWait bounds the read of a client's TLS ClientHello.
	HelloWait time.Duration `yaml:"hello_wait"`
	// DirectAfter is how long direct dials fail before the keeper splices a
	// session through the relay.
	DirectAfter time.Duration `yaml:"direct_after"`
	DNSRecheck  time.Duration `yaml:"dns_recheck"`
	// PlexRecheck is how often a pending move reruns the relayed Plex units
	// whose plex.tv listing doesn't name the new relay yet.
	PlexRecheck time.Duration `yaml:"plex_recheck"`
	// Figures is the shortest gap between two reports of live figures.
	Figures time.Duration `yaml:"figures"`
}

func DefaultTimings() Timings {
	return Timings{
		Drain:       30 * time.Second,
		UDPIdle:     time.Minute,
		HelloWait:   10 * time.Second,
		DirectAfter: 2 * time.Minute,
		DNSRecheck:  30 * time.Second,
		PlexRecheck: 5 * time.Minute,
		Figures:     10 * time.Second,
	}
}

// Section is the relaying config block.
type Section struct {
	// PortOffset is added to every public port the relay binds, so a test
	// world can run a relay without root.
	PortOffset uint16 `yaml:"port_offset"`
	// HelloMax bounds the bytes of a client's TLS ClientHello.
	HelloMax int `yaml:"hello_max"`
	// ProxyFrom: a PROXY v2 header is required on connections from this
	// address. Empty in production.
	ProxyFrom netip.Addr `yaml:"proxy_from"`
}

func DefaultSection() Section { return Section{HelloMax: 16 << 10} }

// Net is where the relay binds and the sink dials.
type Net interface {
	link.Network
	// ListenPacket binds "udp4" or "udp6".
	ListenPacket(network, address string) (net.PacketConn, error)
}

// Link is what the relay and the sink use of the Node link.
type Link interface {
	OpenForward(ctx context.Context, to link.Key, f link.Forward) (link.Stream, error)
	RelaySplices(admit link.SpliceAdmit)
	State(link.Key) link.State
	SetRelays(link.Relays)
	UseRelay() (release func())
	SetDialing(link.Dialing)
}
