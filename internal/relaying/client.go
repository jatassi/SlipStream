package relaying

import (
	"context"
	"net/netip"
	"sync"
	"sync/atomic"
	"time"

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

	// drain is how long a relay the intent drops stays listed, so the
	// connections it holds while it drains keep their session.
	drain time.Duration
	// pick is the Node's IPv6 pick, which link dials leave from while the
	// intent sets no Stable IPv6 address.
	pick func() netip.Addr

	mu      sync.Mutex
	release func()
	// listed is what the link has now. leaving is a relay the intent
	// dropped, listed as draining until its timer ends.
	listed, wanted link.Relays
	leaving        *link.Target
	leave          *time.Timer
}

type clientIntent struct {
	targets map[[16]byte]Target
}

// ClientLink is what the Client sets on the Node link.
type ClientLink interface {
	SetRelays(link.Relays)
	UseRelay() (release func())
	SetDialing(link.Dialing)
}

// NewClient takes the peer check and the relay's drain. On the Controller
// the check is the roster, whose Relaying Nodes include the one draining
// it. On a Worker it is nil, and the Client checks its own intent's relay
// keys.
func NewClient(l ClientLink, fromRelay func(peer link.Key) (role.NodeID, bool), drain time.Duration, pick func() netip.Addr) *Client {
	return &Client{link: l, fromRelay: fromRelay, drain: drain, pick: pick}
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
		c.setRelays(link.Relays{Current: relayOf(in.GetRelay()), Draining: relayOf(in.GetDrainingRelay())})
		source6, _ := netip.AddrFromSlice(in.GetStableIpv6())
		c.link.SetDialing(link.Dialing{Family: linkFamilies[in.GetLinkFamily()], Source6: source6, Pick: c.pick})
		ci := &clientIntent{targets: map[[16]byte]Target{}}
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

// setRelays sets the link's relays to want, keeping a relay that want
// drops listed as draining for the drain.
func (c *Client) setRelays(want link.Relays) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.wanted = want
	for _, r := range []*link.Target{c.listed.Current, c.listed.Draining} {
		if r != nil && !lists(want, r.Key) && want.Draining == nil {
			c.leaving = r
			if c.leave != nil {
				c.leave.Stop()
			}
			c.leave = time.AfterFunc(c.drain, c.left)
		}
	}
	if c.leaving != nil && (lists(want, c.leaving.Key) || want.Draining != nil) {
		c.forget()
	}
	set := want
	if c.leaving != nil {
		set.Draining = c.leaving
	}
	c.listed = set
	c.link.SetRelays(set)
}

// left ends a dropped relay's drain.
func (c *Client) left() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.leaving == nil {
		return
	}
	c.forget()
	c.listed = c.wanted
	c.link.SetRelays(c.wanted)
}

// isRelay reports whether the link lists peer as a relay.
func (c *Client) isRelay(peer link.Key) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return lists(c.listed, peer)
}

// forget drops the leaving relay. Callers hold c.mu.
func (c *Client) forget() {
	c.leaving = nil
	if c.leave != nil {
		c.leave.Stop()
		c.leave = nil
	}
}

func lists(r link.Relays, key link.Key) bool {
	return (r.Current != nil && r.Current.Key == key) || (r.Draining != nil && r.Draining.Key == key)
}

// Release forgets the intent: no relay, no target and no relay session.
func (c *Client) Release(context.Context) error {
	c.intent.Store(nil)
	c.use(false)
	c.mu.Lock()
	c.forget()
	c.listed, c.wanted = link.Relays{}, link.Relays{}
	c.mu.Unlock()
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

// Targets is whether this Node's own intent lists id, so Admit lets in a
// relay's Forward for it.
func (c *Client) Targets(id [16]byte) bool {
	ci := c.intent.Load()
	if ci == nil {
		return false
	}
	_, ok := ci.targets[id]
	return ok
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
	case !c.isRelay(peer):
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
