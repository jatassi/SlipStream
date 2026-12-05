package netfacts

import (
	"context"
	"crypto/x509"
	"fmt"
	"log/slog"
	"net/http"
	"net/netip"
	"slices"
	"sync"
	"time"

	"github.com/jatassi/slipstream/internal/netfacts/gateway"
	"github.com/jatassi/slipstream/internal/netmodel"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/storage"
)

type Config struct {
	Env       Env
	Endpoints Endpoints
	Timings   Timings
	Rules     netmodel.Rules
	// HTTP reaches the router's UPnP description and control.
	HTTP *http.Client
	// Roots verify a tested address's certificate; nil is the system's.
	Roots *x509.CertPool
	// Local holds the router mappings this Node asked for.
	Local *storage.DB[storage.Local]
	// Node names this Node's UPnP entries.
	Node role.NodeID
	Log  *slog.Logger
}

// Netfacts is one Node's network facts: the passes that learn them, the
// watch that publishes a summary once a change held, and the service the
// Controller reads them through.
type Netfacts struct {
	cfg     Config
	gateway *gateway.Client
	mapper  *mapper
	// passing holds one pass at a time, so Reads that arrive together
	// share it.
	passing chan struct{}

	mu       sync.Mutex
	watching bool
	stun     []string
	maps     []Want
	// named6 is each address a Direct IPv6 route of this Node dials, and
	// pin the Stable IPv6 address: STUN asks from both.
	named6 []netip.Addr
	pin    netip.Addr
	last   pass
}

// pass is what one full pass observed.
type pass struct {
	at         time.Time
	interfaces []netmodel.Iface
	egress     netmodel.Egress
	gateway    netmodel.Gateway
	stun       []netmodel.STUNAnswer
	// router and router6 are the routers the pass read, nil when it read
	// none.
	router  *gateway.Target
	router6 *gateway.Target
	egress6 netmodel.Egress
	stun6   []netmodel.STUN6Answer
	class6  netmodel.Class6
	// pick6 is sticky: the next pass's prev.
	pick6 netip.Addr
}

func New(cfg Config) *Netfacts {
	client := &gateway.Client{Net: cfg.Env.Net, HTTP: cfg.HTTP, Timings: gateway.Timings{Exchange: cfg.Timings.Gateway, SSDPWait: cfg.Timings.SSDPWait}}
	return &Netfacts{
		cfg:     cfg,
		gateway: client,
		mapper: &mapper{
			local: cfg.Local, client: client, description: "SlipStream " + cfg.Node.String(), timings: cfg.Timings,
			at: func(ctx context.Context, family netmodel.Family, at netip.AddrPort, local netip.Addr) (gateway.Target, error) {
				switch {
				case family == netmodel.IPv4:
					return client.Toward(ctx, at, len(cfg.Endpoints.Gateway) > 0)
				case len(cfg.Endpoints.Gateway6) > 0:
					return gateway.At6(at, local), nil
				}
				return gateway.Discovered6(at.Addr(), local), nil
			},
			epochs: map[string]gateway.Epoch{}, lost: map[string]time.Time{},
		},
		passing: make(chan struct{}, 1),
	}
}

// Facts reads this Node's facts: interfaces, STUN and the router from the
// last full pass when it is younger than maxAge, else from a fresh one,
// and listeners and firewall fresh for ports. Local, or while the watch's
// intent says not to watch, nothing leaves the machine: interfaces are
// read fresh, and a local Read while watching carries the last pass's
// egress, router and STUN answers of both families.
func (n *Netfacts) Facts(ctx context.Context, ports []uint16, maxAge time.Duration, local bool) (netmodel.NetworkFacts, error) {
	n.mu.Lock()
	watching, last := n.watching, n.last
	n.mu.Unlock()
	var f netmodel.NetworkFacts
	if local || !watching {
		ifaces, err := n.interfaces(ctx)
		if err != nil {
			return f, err
		}
		f = netmodel.NetworkFacts{At: time.Now(), Interfaces: ifaces}
		if watching {
			f.Egress, f.Gateway, f.STUN = last.egress, last.gateway, last.stun
			f.Egress6, f.STUN6 = last.egress6, last.stun6
		}
		f.Class6, f.Pick6 = n.class6(ifaces, f.STUN6, last.pick6)
	} else {
		p, err := n.recent(ctx, maxAge)
		if err != nil {
			return f, err
		}
		f = p.facts()
	}
	listeners, rules, err := n.listening(ctx, ports, f.Egress.Iface)
	if err != nil {
		return f, err
	}
	f.Listeners, f.Firewall = listeners, rules
	f.Mappings, err = n.mapper.mappings(ctx)
	return f, err
}

// Pick6 is the last pass's pick, the internal address this Node's IPv6
// connections leave from while no Stable IPv6 address is set.
func (n *Netfacts) Pick6() netip.Addr {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.last.pick6
}

// Addresses is every address this Node's interfaces hold, read fresh, and
// what STUN mapped them to in the last pass. Nothing leaves the machine.
func (n *Netfacts) Addresses(ctx context.Context) (public, ifaces []netip.Addr, err error) {
	n.mu.Lock()
	stun := n.last.stun
	n.mu.Unlock()
	for _, a := range stun {
		if a.Mapped.IsValid() {
			public = append(public, a.Mapped.Addr().Unmap())
		}
	}
	read, err := n.interfaces(ctx)
	for _, i := range read {
		for _, a := range i.Addrs {
			ifaces = append(ifaces, a.Prefix.Addr().Unmap())
		}
	}
	return public, ifaces, err
}

func (p pass) facts() netmodel.NetworkFacts {
	return netmodel.NetworkFacts{
		At: p.at, Watched: true, Interfaces: p.interfaces, Egress: p.egress, Gateway: p.gateway, STUN: p.stun,
		Egress6: p.egress6, STUN6: p.stun6, Class6: p.class6, Pick6: p.pick6,
	}
}

// class6 is the IPv6 class and the pick. The pick follows the class of
// prev's answer, and the class is then the pick's answer's.
func (n *Netfacts) class6(ifaces []netmodel.Iface, answers []netmodel.STUN6Answer, prev netip.Addr) (netmodel.Class6, netip.Addr) {
	r := n.cfg.Rules
	pick := netmodel.Pick6(r, ifaces, prev, r.Network6(ifaces, answers, prev))
	return r.Network6(ifaces, answers, pick), pick
}

// egress6 is the interface the first IPv6 Binding left by.
func egress6(ifaces []netmodel.Iface, answers []netmodel.STUN6Answer) netmodel.Egress {
	for _, a := range answers {
		for _, i := range ifaces {
			for _, ia := range i.Addrs {
				if ia.Prefix.Addr() == a.Local.Addr() {
					return netmodel.Egress{Iface: i.Name, Local: a.Local.Addr()}
				}
			}
		}
	}
	return netmodel.Egress{}
}

// recent is the last pass when it is younger than maxAge, else a fresh
// one. A Read waiting on another's pass takes that pass.
func (n *Netfacts) recent(ctx context.Context, maxAge time.Duration) (pass, error) {
	asked := time.Now()
	select {
	case n.passing <- struct{}{}:
	case <-ctx.Done():
		return pass{}, fmt.Errorf("wait for the network pass: %w", ctx.Err())
	}
	defer func() { <-n.passing }()
	n.mu.Lock()
	last := n.last
	n.mu.Unlock()
	if !last.at.IsZero() && (maxAge > 0 && time.Since(last.at) < maxAge || !last.at.Before(asked)) {
		return last, nil
	}
	return n.pass(ctx)
}

// pass observes the interfaces, asks each STUN server over IPv4, reads the
// router the STUN socket's route leaves by, then asks each over IPv6 from
// the pick and the addresses the intent names, and reads the IPv6 router.
// It then keeps each family's mappings on that family's router.
func (n *Netfacts) pass(ctx context.Context) (pass, error) {
	start := time.Now()
	ctx, cancel := context.WithTimeout(ctx, n.cfg.Timings.Pass)
	defer cancel()
	n.mu.Lock()
	servers, prev := slices.Clone(n.stun), n.last.pick6
	named := slices.Clone(n.named6)
	if n.pin.IsValid() {
		named = append(named, n.pin)
	}
	n.mu.Unlock()
	ifaces, err := n.interfaces(ctx)
	if err != nil {
		return pass{}, err
	}
	p := pass{at: start, interfaces: ifaces}
	var local netip.Addr
	var epoch gateway.Epoch
	p.stun, local = n.askSTUN(ctx, servers)
	if local.IsValid() {
		route, err := n.cfg.Env.Route(ctx, local)
		if err != nil {
			return pass{}, fmt.Errorf("read the route: %w", err)
		}
		p.egress = netmodel.Egress{Iface: route.Iface, Local: local}
		if gw, ok := n.target(route, local); ok {
			if p.gateway, epoch, err = n.gateway.Read(ctx, gw, nil); err != nil {
				return pass{}, err
			}
			p.gateway.Addr = route.Gateway
			p.router = &gw
		}
	}
	has6 := n.cfg.Rules.Class6(ifaces) != netmodel.Class6None
	if has6 {
		p.stun6 = n.askSTUN6(ctx, servers, netmodel.Sources6(n.cfg.Rules, ifaces, prev, named))
	}
	p.egress6 = egress6(ifaces, p.stun6)
	p.class6, p.pick6 = n.class6(ifaces, p.stun6, prev)
	if p.gateway.Addr6, err = n.cfg.Env.Router6(ctx); err != nil {
		return pass{}, fmt.Errorf("read the IPv6 router: %w", err)
	}
	var read6 gateway.Read6
	if gw, ok := n.target6(p.gateway.Addr6, p.pick6); ok && has6 {
		if read6, err = n.gateway.Read6(ctx, gw); err != nil {
			return pass{}, err
		}
		p.gateway.Protocols6 = read6.Protocols
		p.router6 = &gw
	}
	n.mu.Lock()
	n.last = p
	maps := n.maps
	n.mu.Unlock()
	for _, s := range []side{side4(p.router, p.gateway, epoch), side6(p.router6, read6)} {
		if err := n.mapper.reconcile(ctx, s, maps); err != nil {
			n.cfg.Log.Warn("couldn't keep this Node's router mappings", "family", s.family.String(), "err", err.Error())
		}
	}
	return p, nil
}

// target is the router to ask: the gateway entry, which names it by
// address, else the route's gateway, none when the route has none.
func (n *Netfacts) target(route Route, local netip.Addr) (gateway.Target, bool) {
	if len(n.cfg.Endpoints.Gateway) > 0 {
		e := n.cfg.Endpoints.Gateway[0]
		at, err := netip.ParseAddrPort(e.String())
		return gateway.At(at, local), err == nil
	}
	return gateway.Discovered(route.Gateway, local), route.Gateway.IsValid()
}

// target6 is the IPv6 router to ask from local: the gateway6 entry, else
// the default router, none when there is none.
func (n *Netfacts) target6(router, local netip.Addr) (gateway.Target, bool) {
	if len(n.cfg.Endpoints.Gateway6) > 0 {
		at, err := netip.ParseAddrPort(n.cfg.Endpoints.Gateway6[0].String())
		return gateway.At6(at, local), err == nil
	}
	return gateway.Discovered6(router, local), router.IsValid()
}

func (n *Netfacts) interfaces(ctx context.Context) ([]netmodel.Iface, error) {
	ifaces, err := n.cfg.Env.Interfaces(ctx)
	if err != nil {
		return nil, fmt.Errorf("read the interfaces: %w", err)
	}
	for i := range ifaces {
		for j := range ifaces[i].Addrs {
			ifaces[i].Addrs[j].Class = n.cfg.Rules.Of(ifaces[i].Addrs[j].Prefix.Addr())
		}
	}
	return ifaces, nil
}

// listening reads what listens on ports and what the firewall says of
// each for connections arriving on egress, with SlipStream's own
// listeners as the Node knows them.
func (n *Netfacts) listening(ctx context.Context, ports []uint16, egress string) ([]netmodel.Listener, []netmodel.Rule, error) {
	if len(ports) == 0 {
		return nil, nil, nil
	}
	listeners, err := n.cfg.Env.Sockets(ctx, ports)
	if err != nil {
		return nil, nil, fmt.Errorf("read the listeners: %w", err)
	}
	for _, own := range n.cfg.Env.Self() {
		if !slices.Contains(ports, own.Port) {
			continue
		}
		listeners = slices.DeleteFunc(listeners, func(l netmodel.Listener) bool { return l.Port == own.Port })
		listeners = append(listeners, own)
	}
	qs := make([]Query, 0, 2*len(ports))
	for _, p := range ports {
		qs = append(qs, Query{Port: p, Family: netmodel.IPv4}, Query{Port: p, Family: netmodel.IPv6})
	}
	rules, err := n.cfg.Env.Firewall(ctx, egress, qs)
	if err != nil {
		return nil, nil, fmt.Errorf("read the firewall: %w", err)
	}
	return listeners, rules, nil
}
