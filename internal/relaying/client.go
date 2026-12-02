package relaying

import (
	"context"
	"net/netip"
	"sync"
	"sync/atomic"

	"google.golang.org/protobuf/types/known/emptypb"

	"github.com/jatassi/slipstream/internal/link"
	netv1 "github.com/jatassi/slipstream/internal/pb/slipstream/network/v1"
	"github.com/jatassi/slipstream/internal/role"
)

// Client is every Node's side of the relay, run on the Network intent: it
// sets the link's relays and how it dials, keeps a relay session while the
// intent lists targets, and admits Forwards by the intent.
type Client struct {
	link      ClientLink
	fromRelay func(peer link.Key) (role.NodeID, bool)
	intent    atomic.Pointer[clientIntent]

	mu      sync.Mutex
	release func()
}

type clientIntent struct {
	relays  map[link.Key]bool
	targets map[[16]byte]Target
}

// ClientLink is what the Client sets on the Node link.
type ClientLink interface {
	SetRelays(link.Relays)
	UseRelay() (release func())
	SetDialing(link.Dialing)
}

// NewClient takes the peer check. On the Controller it is the roster,
// whose Relaying Nodes include the one draining it. On a Worker it is nil,
// and the Client checks its own intent's relay keys.
func NewClient(l ClientLink, fromRelay func(peer link.Key) (role.NodeID, bool)) *Client {
	return &Client{link: l, fromRelay: fromRelay}
}

var linkTransportsOf = map[netv1.Transport]link.Transport{netv1.Transport_TRANSPORT_TCP: link.TCP, netv1.Transport_TRANSPORT_UDP: link.UDP}

var linkFamilies = map[netv1.LinkFamily]link.Family{
	netv1.LinkFamily_LINK_FAMILY_UNSPECIFIED: link.FamilyAuto,
	netv1.LinkFamily_LINK_FAMILY_AUTO:        link.FamilyAuto,
	netv1.LinkFamily_LINK_FAMILY_IPV6:        link.FamilyIPv6,
	netv1.LinkFamily_LINK_FAMILY_IPV4:        link.FamilyIPv4,
}

func (c *Client) Watch(ctx context.Context, h role.Holder[*netv1.Intent, *netv1.Facts, *emptypb.Empty]) error {
	for snap := range h.Intent(ctx) {
		in := snap.Intent
		c.link.SetRelays(link.Relays{Current: relayOf(in.GetRelay()), Draining: relayOf(in.GetDrainingRelay())})
		source6, _ := netip.AddrFromSlice(in.GetStableIpv6())
		c.link.SetDialing(link.Dialing{Family: linkFamilies[in.GetLinkFamily()], Source6: source6})
		ci := &clientIntent{relays: map[link.Key]bool{}, targets: map[[16]byte]Target{}}
		for _, r := range []*netv1.Relay{in.GetRelay(), in.GetDrainingRelay()} {
			if key, err := link.KeyFromBytes(r.GetKey()); err == nil {
				ci.relays[key] = true
			}
		}
		for _, t := range in.GetTargets() {
			if id := t.GetForwardId(); len(id) == len([16]byte{}) {
				ci.targets[[16]byte(id)] = Target{Local: t.GetLocal(), Transport: linkTransportsOf[t.GetTransport()], Relayed: t.GetLocal() == ""}
			}
		}
		c.intent.Store(ci)
		c.use(len(ci.targets) > 0)
	}
	return nil
}

func (c *Client) use(on bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	switch {
	case on && c.release == nil:
		c.release = c.link.UseRelay()
	case !on && c.release != nil:
		c.release()
		c.release = nil
	}
}

// Release forgets the intent: no relay, no target and no relay session.
func (c *Client) Release(context.Context) error {
	c.intent.Store(nil)
	c.use(false)
	c.link.SetRelays(link.Relays{})
	return nil
}

func relayOf(r *netv1.Relay) *link.Target {
	key, err := link.KeyFromBytes(r.GetKey())
	if err != nil {
		return nil
	}
	var addrs []netip.AddrPort
	for _, e := range r.GetAddresses() {
		if ip, ok := netip.AddrFromSlice(e.GetIp()); ok {
			addrs = append(addrs, netip.AddrPortFrom(ip.Unmap(), uint16(e.GetPort()))) //nolint:gosec // G115: the Controller writes link ports, which fit
		}
	}
	t := &link.Target{Key: key}
	if len(addrs) > 0 {
		t.Addresses, _ = link.ParseAddresses(addrs)
	}
	return t
}

// Admit admits a Forward from a relay whose id is one of this Node's own
// Network intent targets with that transport. Local comes from the intent,
// never the header.
func (c *Client) Admit(peer link.Key, h link.Forward) (Target, error) {
	ci := c.intent.Load()
	var via role.NodeID
	switch {
	case c.fromRelay != nil:
		id, ok := c.fromRelay(peer)
		if !ok {
			return Target{}, ErrNotRelay
		}
		via = id
	case ci == nil || !ci.relays[peer]:
		return Target{}, ErrNotRelay
	}
	if ci == nil {
		return Target{}, ErrUnknownForward
	}
	t, ok := ci.targets[h.ID]
	if !ok || t.Transport != h.Transport {
		return Target{}, ErrUnknownForward
	}
	t.Via = via
	return t, nil
}
