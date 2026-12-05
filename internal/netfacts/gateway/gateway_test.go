package gateway_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"reflect"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/jatassi/slipstream/fakes/events"
	"github.com/jatassi/slipstream/fakes/fake"
	"github.com/jatassi/slipstream/fakes/fake/faketest"
	fakegateway "github.com/jatassi/slipstream/fakes/gateway"
	"github.com/jatassi/slipstream/fakes/scenario"
	"github.com/jatassi/slipstream/internal/netfacts/gateway"
	"github.com/jatassi/slipstream/internal/netfacts/script"
	"github.com/jatassi/slipstream/internal/netmodel"
)

var nodes = []string{"atlas", "den", "nas", "pi", "box", "seedbox", "nuc", "mac"}

func world() scenario.Scenario {
	site := map[string]string{"atlas": "home", "den": "cell", "nas": "double", "pi": "permanent", "box": "other", "seedbox": "vps", "nuc": "igd2", "mac": "shut6"}
	s := scenario.Scenario{Name: "gateway", Network: &scenario.Network{Sites: []scenario.Site{
		{Name: "home", WAN: "public", Address: "203.0.113.9", Mapping: []string{"pcp", "nat-pmp", "upnp"}, Prefix6: "2001:db8:1::/64", Pinholes: "pcp", Forwards: []scenario.Forward{{Node: "atlas", Service: "plex", Listed: true}}},
		{Name: "cell", WAN: "cgnat", Address: "203.0.113.50", Gateway: "100.64.12.7", Mapping: []string{"pcp", "nat-pmp"}},
		{Name: "double", WAN: "private", Address: "203.0.113.60", Gateway: "192.168.0.5", Mapping: []string{"upnp"}},
		{Name: "permanent", WAN: "public", Address: "203.0.113.70", Mapping: []string{"nat-pmp", "upnp"}, Refuse: "725"},
		{Name: "other", WAN: "empty", Address: "203.0.113.80", Mapping: []string{"pcp", "nat-pmp", "upnp"}},
		{Name: "vps", WAN: "none", Address: "192.0.2.44"},
		{Name: "igd2", WAN: "public", Address: "203.0.113.90", Prefix6: "2001:db8:2::/64", Pinholes: "igd2"},
		{Name: "shut6", WAN: "public", Address: "203.0.113.94", Prefix6: "2001:db8:6::/64", Pinholes: "igd2", PinholeRefuse: "inbound-not-allowed"},
	}}}
	for _, n := range nodes {
		s.Nodes = append(s.Nodes, scenario.Node{Name: n, Setup: scenario.SetupJoin, Site: site[n]})
	}
	s.Nodes[0].Setup = scenario.SetupController
	return s
}

// loopback is one Node's network in the Fake world: IPv4 as the host has
// it, UDP to an IPv6 address sent to 127.0.0.1 on the same port behind
// script.Envelope, and TCP to an IPv6 address through the Node's IGD
// front. It records where each IPv6 socket left from.
type loopback struct {
	igd    faketest.Served
	origin string
	mu     sync.Mutex
	from   []source
}

type source struct {
	addr netip.Addr
	tcp  bool
}

func (l *loopback) sources() []source {
	l.mu.Lock()
	defer l.mu.Unlock()
	return slices.Clone(l.from)
}

func (l *loopback) record(local netip.Addr, tcp bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.from = append(l.from, source{local, tcp})
}

func (*loopback) DialUDP(_ context.Context, raddr netip.AddrPort) (net.Conn, error) {
	c, err := net.DialUDP("udp", nil, net.UDPAddrFromAddrPort(raddr))
	if err != nil {
		return nil, fmt.Errorf("open a UDP socket to %s: %w", raddr, err)
	}
	return c, nil
}

func (l *loopback) DialUDPFrom(_ context.Context, local netip.Addr, raddr netip.AddrPort) (net.Conn, error) {
	if raddr.Addr().Is4() {
		c, err := net.DialUDP("udp", net.UDPAddrFromAddrPort(netip.AddrPortFrom(local, 0)), net.UDPAddrFromAddrPort(raddr))
		if err != nil {
			return nil, fmt.Errorf("open a UDP socket from %s to %s: %w", local, raddr, err)
		}
		return c, nil
	}
	l.record(local, false)
	c, err := net.DialUDP("udp", nil, net.UDPAddrFromAddrPort(netip.AddrPortFrom(netip.MustParseAddr("127.0.0.1"), raddr.Port())))
	if err != nil {
		return nil, fmt.Errorf("open a UDP socket to %s: %w", raddr, err)
	}
	return enveloped{UDPConn: c, src: netip.AddrPortFrom(local, netip.MustParseAddrPort(c.LocalAddr().String()).Port()), dst: raddr}, nil
}

func (*loopback) ListenUDP(_ context.Context, local netip.AddrPort) (net.PacketConn, error) {
	c, err := net.ListenUDP("udp", net.UDPAddrFromAddrPort(local))
	if err != nil {
		return nil, fmt.Errorf("open a UDP socket on %s: %w", local, err)
	}
	return c, nil
}

func (l *loopback) DialTCPFrom(ctx context.Context, local netip.Addr, raddr netip.AddrPort) (net.Conn, error) {
	if raddr.Addr().Is6() {
		l.record(local, true)
		return l.igd.Dial(ctx, l.origin)
	}
	c, err := (&net.Dialer{LocalAddr: net.TCPAddrFromAddrPort(netip.AddrPortFrom(local, 0))}).DialContext(ctx, "tcp", raddr.String())
	if err != nil {
		return nil, fmt.Errorf("connect to %s from %s: %w", raddr, local, err)
	}
	return c, nil
}

// enveloped is a UDP socket to an IPv6 address as the scripted network
// opens it: each datagram behind its envelope, from the intended source.
type enveloped struct {
	*net.UDPConn
	src, dst netip.AddrPort
}

func (e enveloped) Write(p []byte) (int, error) {
	if _, err := e.UDPConn.Write(append(script.Envelope(e.src, e.dst), p...)); err != nil {
		return 0, err //nolint:wrapcheck // the socket's own error, as net.Conn callers expect
	}
	return len(p), nil
}

func (e enveloped) LocalAddr() net.Addr { return net.UDPAddrFromAddrPort(e.src) }

func client(igd faketest.Served, t *testing.T, origin string) (*gateway.Client, *loopback) {
	t.Helper()
	l := &loopback{igd: igd, origin: origin}
	return &gateway.Client{Net: l, HTTP: igd.From(t, origin), Timings: gateway.Timings{Exchange: 200 * time.Millisecond, SSDPWait: 200 * time.Millisecond}}, l
}

// A read learns each router's protocols, WAN and listed forwards, and asks
// nothing that changes a mapping.
func TestReadLearnsEachRouterAndWritesNothing(t *testing.T) {
	s := world()
	var fronts fake.Fronts
	for i, n := range append(slices.Clone(nodes), events.World) {
		fronts = append(fronts,
			fake.Front{Target: "plex", Node: n, Address: fake.Address{AddrPort: netip.AddrPortFrom(netip.MustParseAddr("127.0.0.1"), uint16(32400+i))}},
			fake.Front{Target: "gateway-igd", Node: n, Address: fake.Address{AddrPort: netip.AddrPortFrom(netip.MustParseAddr("127.0.0.1"), uint16(41000+i))}})
	}
	shared := fake.NewShared()
	origins := faketest.WithOrigins(append(slices.Clone(nodes), events.World)...)
	udp := faketest.UDP(t, fakegateway.Fake, s, origins, faketest.WithShared(shared), faketest.WithFronts(fronts))
	igd := faketest.InMemory(t, fakegateway.IGD, s, origins, faketest.WithShared(shared), faketest.WithFronts(fronts))
	yes, no := netmodel.Yes, netmodel.No
	for _, c := range []struct {
		origin string
		want   netmodel.Gateway
	}{
		{"atlas", netmodel.Gateway{
			Protocols: netmodel.Protocols{PCP: yes, NATPMP: yes, UPnP: yes}, WAN: netip.MustParseAddr("203.0.113.9"),
			Forwards: []netmodel.Forward{{External: 32400, Client: netip.MustParseAddr("192.168.1.10"), Internal: 32400, Description: "plex"}},
		}},
		{"den", netmodel.Gateway{Protocols: netmodel.Protocols{PCP: yes, NATPMP: yes, UPnP: no}, WAN: netip.MustParseAddr("100.64.12.7")}},
		{"nas", netmodel.Gateway{Protocols: netmodel.Protocols{PCP: no, NATPMP: no, UPnP: yes}, WAN: netip.MustParseAddr("192.168.0.5")}},
		{"pi", netmodel.Gateway{Protocols: netmodel.Protocols{PCP: no, NATPMP: yes, UPnP: yes}, WAN: netip.MustParseAddr("203.0.113.70")}},
		{"box", netmodel.Gateway{Protocols: netmodel.Protocols{PCP: yes, NATPMP: yes, UPnP: yes}}},
		{"seedbox", netmodel.Gateway{Protocols: netmodel.Protocols{PCP: no, NATPMP: no, UPnP: no}}},
	} {
		client, _ := client(igd, t, c.origin)
		got, epoch, err := client.Read(t.Context(), gateway.At(udp.Sockets[c.origin], netip.MustParseAddr("192.168.1.20")), []uint16{32400, 8484})
		if err != nil || !reflect.DeepEqual(got, c.want) || epoch.At.IsZero() == (c.want.Protocols.PCP == yes) {
			t.Errorf("%s's router reads %+v, epoch %+v, %v; want %+v, an epoch only from PCP", c.origin, got, epoch, err, c.want)
		}
	}
	for _, c := range []struct {
		origin  string
		want    netmodel.Protocols6
		inbound netmodel.Tri
	}{
		{"atlas", netmodel.Protocols6{PCP: yes, IGD2: no}, netmodel.Unknown},
		{"nuc", netmodel.Protocols6{PCP: no, IGD2: yes}, yes},
		{"mac", netmodel.Protocols6{PCP: no, IGD2: yes}, no},
		{"den", netmodel.Protocols6{PCP: no, IGD2: no}, netmodel.Unknown},
	} {
		client, l := client(igd, t, c.origin)
		local := netip.MustParseAddr("2001:db8:1::20")
		got, err := client.Read6(t.Context(), gateway.At6(netip.AddrPortFrom(netip.MustParseAddr("fe80::1"), udp.Sockets[c.origin].Port()), local))
		if err != nil || got.Protocols != c.want || got.Inbound != c.inbound || got.Epoch.At.IsZero() == (c.want.PCP == yes) {
			t.Errorf("%s's IPv6 router reads %+v, %v; want %+v, inbound %v, an epoch only from PCP", c.origin, got, err, c.want, c.inbound)
		}
		for _, s := range l.sources() {
			if s.addr != local {
				t.Errorf("%s's IPv6 read left from %s, want %s", c.origin, s.addr, local)
			}
		}
	}
	recs := udp.Records(t)
	if len(recs) == 0 {
		t.Fatal("the routers recorded no request")
	}
	for _, r := range recs {
		var req fakegateway.Request
		if err := json.Unmarshal(r.Data, &req); err != nil || req.Write {
			t.Errorf("a read sent %s, which changes a mapping", r.Data)
		}
	}
}

// Each protocol maps a port on a router that speaks it, a renewal keeps
// one mapping, and a delete leaves none, twice over; each refusal answers
// its kind and leaves nothing behind. Over IPv6 each pinhole is asked
// from its own address, and an IGD:2 renewal of a pinhole the router
// forgot opens it again.
func TestMapAndUnmapOnEachRouter(t *testing.T) {
	origins := []string{"atlas", "den", "nas", "pi", "box", "seedbox", "pc", "tv", "nuc", "nvr", "mini"}
	site := map[string]string{
		"atlas": "all", "den": "natpmp", "pc": "natpmp", "nas": "igd", "pi": "permanent", "box": "locked", "seedbox": "other",
		"tv": "deny6", "nuc": "full6", "nvr": "nat6", "mini": "restart",
	}
	s := scenario.Scenario{Name: "mapping", Network: &scenario.Network{Sites: []scenario.Site{
		{Name: "all", WAN: "public", Address: "203.0.113.9", Mapping: []string{"pcp", "nat-pmp", "upnp"}, Prefix6: "2001:db8:1::/64", Pinholes: "pcp"},
		{Name: "natpmp", WAN: "public", Address: "203.0.113.20", Mapping: []string{"nat-pmp", "upnp"}},
		{Name: "igd", WAN: "public", Address: "203.0.113.30", Mapping: []string{"upnp"}, Prefix6: "2001:db8:3::/64", Pinholes: "igd2"},
		{Name: "permanent", WAN: "public", Address: "203.0.113.40", Mapping: []string{"upnp"}, Refuse: "725"},
		{Name: "locked", WAN: "public", Address: "203.0.113.50", Mapping: []string{"upnp"}, Refuse: "606"},
		{Name: "other", WAN: "public", Address: "203.0.113.60", Mapping: []string{"pcp", "upnp"}, Refuse: "other-port"},
		{Name: "deny6", WAN: "public", Address: "203.0.113.92", Prefix6: "2001:db8:4::/64", Pinholes: "pcp", PinholeRefuse: "not-authorized"},
		{Name: "full6", WAN: "public", Address: "203.0.113.93", Prefix6: "2001:db8:5::/64", Pinholes: "pcp", PinholeRefuse: "no-resources"},
		{Name: "nat6", WAN: "public", Address: "203.0.113.95", Prefix6: "2001:db8:6::/64", Pinholes: "pcp", PinholeRefuse: "address-mismatch"},
		{Name: "restart", WAN: "public", Address: "203.0.113.96", Prefix6: "2001:db8:7::/64", Pinholes: "igd2"},
	}}}
	for _, n := range origins {
		s.Nodes = append(s.Nodes, scenario.Node{Name: n, Setup: scenario.SetupJoin, Site: site[n]})
	}
	s.Nodes[0].Setup = scenario.SetupController
	var fronts fake.Fronts
	for i, n := range append(slices.Clone(origins), events.World) {
		fronts = append(fronts, fake.Front{Target: "gateway-igd", Node: n, Address: fake.Address{AddrPort: netip.AddrPortFrom(netip.MustParseAddr("127.0.0.1"), uint16(42000+i))}})
	}
	shared := fake.NewShared()
	opts := faketest.WithOrigins(append(slices.Clone(origins), events.World)...)
	udp := faketest.UDP(t, fakegateway.Fake, s, opts, faketest.WithShared(shared), faketest.WithFronts(fronts))
	igd := faketest.InMemory(t, fakegateway.IGD, s, opts, faketest.WithShared(shared), faketest.WithFronts(fronts))
	for _, c := range []mapCase{
		{origin: "atlas", method: netmodel.MapPCP, lifetime: time.Hour},
		{origin: "den", method: netmodel.MapNATPMP, lifetime: time.Hour},
		{origin: "nas", method: netmodel.MapUPnP, lifetime: time.Hour},
		{origin: "pi", method: netmodel.MapUPnP},
		{origin: "box", method: netmodel.MapUPnP, refused: netmodel.NotAuthorized},
		{origin: "seedbox", method: netmodel.MapPCP, refused: netmodel.OtherPort},
		{origin: "pc", method: netmodel.MapPCP, silent: true},
	} {
		client, _ := client(igd, t, c.origin)
		gw, err := client.Toward(t.Context(), udp.Sockets[c.origin], true)
		if err != nil {
			t.Fatal(err)
		}
		checkMapping(t, client, gw, c)
	}
	pcp, igd2 := netmodel.MapPCP, netmodel.MapIGD2Pinhole
	for _, c := range []pinholeCase{
		{"a PCP pinhole", "atlas", pcp, "2001:db8:1::20", 32400, false,
			gateway.Answer{Kind: gateway.Granted, External: 32400, ExternalAddr: netip.MustParseAddr("2001:db8:1::20"), Lifetime: time.Hour},
			[]string{"pcp map", "pcp map", "pcp delete", "pcp delete"}},
		{"an IGDv2 pinhole", "nas", igd2, "2001:db8:3::22", 32400, false,
			gateway.Answer{Kind: gateway.Granted, External: 32400, Lifetime: time.Hour, UniqueID: 1},
			[]string{"upnp AddPinhole", "upnp UpdatePinhole", "upnp DeletePinhole", "upnp DeletePinhole"}},
		{"PCP NOT_AUTHORIZED", "tv", pcp, "2001:db8:4::27", 32400, false,
			gateway.Answer{Kind: gateway.Refused, Refused: netmodel.NotAuthorized, Code: 2}, []string{"pcp map"}},
		{"PCP NO_RESOURCES asks again after the answer's lifetime", "nuc", pcp, "2001:db8:5::28", 32400, false,
			gateway.Answer{Kind: gateway.Retry, After: 30 * time.Second, Code: 8}, []string{"pcp map"}},
		{"PCP ADDRESS_MISMATCH", "nvr", pcp, "2001:db8:6::29", 32400, false,
			gateway.Answer{Kind: gateway.Refused, Refused: netmodel.AddressMismatch, Code: 12}, []string{"pcp map"}},
		{"IGDv2 606 below port 1024", "nas", igd2, "2001:db8:3::22", 80, false,
			gateway.Answer{Kind: gateway.Refused, Refused: netmodel.NotAuthorized, Code: 606}, []string{"upnp AddPinhole"}},
		{"an IGDv2 renewal after a restart opens the pinhole again", "mini", igd2, "2001:db8:7::2a", 32400, true,
			gateway.Answer{Kind: gateway.Granted, External: 32400, Lifetime: time.Hour, UniqueID: 1},
			[]string{"upnp AddPinhole", "upnp UpdatePinhole", "upnp AddPinhole", "upnp DeletePinhole", "upnp DeletePinhole"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			client, l := client(igd, t, c.origin)
			before := len(udp.Records(t))
			checkPinhole(t, client, udp, c)
			if got := writes(t, udp.Records(t)[before:]); !slices.Equal(got, c.writes) {
				t.Errorf("the router received %v, want %v", got, c.writes)
			}
			from := l.sources()
			if !slices.ContainsFunc(from, func(s source) bool { return s.tcp }) == (c.method == igd2) {
				t.Errorf("the pinhole's requests left over %+v, want SOAP only for IGDv2", from)
			}
			for _, s := range from {
				if s.addr.String() != c.addr {
					t.Errorf("a request for the pinhole left from %s, want %s", s.addr, c.addr)
				}
			}
		})
	}
}

// pinholeCase is a pinhole to addr on port, asked of origin's IPv6 router
// by method, whose first answer is want, and the writes the router
// receives as it is mapped, renewed (after a restart, with restart) and
// deleted twice.
type pinholeCase struct {
	name, origin string
	method       netmodel.MapProtocol
	addr         string
	port         uint16
	restart      bool
	want         gateway.Answer
	writes       []string
}

func checkPinhole(t *testing.T, client *gateway.Client, udp faketest.Served, c pinholeCase) {
	t.Helper()
	gw := gateway.At6(netip.AddrPortFrom(netip.MustParseAddr("fe80::1"), udp.Sockets[c.origin].Port()), netip.MustParseAddr(c.addr))
	ask := gateway.Ask{Method: c.method, Family: netmodel.IPv6, Addr: netip.MustParseAddr(c.addr), External: c.port, Internal: c.port, Lifetime: time.Hour, Nonce: [12]byte{7}}
	got, err := client.Map(t.Context(), gw, ask)
	if err != nil || !sameAnswer(got, c.want) || got.Epoch.At.IsZero() == (c.method == netmodel.MapPCP) {
		t.Fatalf("the router answers %+v, %v; want %+v, an epoch only from PCP", got, err, c.want)
	}
	if got.Kind != gateway.Granted {
		return
	}
	if c.restart {
		udp.Cue(t, "network", map[string]string{"site": "restart", "router": "restart"})
	}
	ask.Renew, ask.UniqueID = true, got.UniqueID
	renewed, err := client.Map(t.Context(), gw, ask)
	if err != nil || renewed.Kind != gateway.Granted || (renewed.UniqueID == got.UniqueID) == c.restart {
		t.Errorf("renewed, the router answers %+v, %v; want a grant of a new pinhole only after a restart", renewed, err)
	}
	ask.UniqueID = renewed.UniqueID
	for range 2 {
		if err := client.Unmap(t.Context(), gw, ask); err != nil {
			t.Errorf("unmap: %v", err)
		}
	}
}

// sameAnswer is whether got is want, but for the epoch, which is the
// router's clock.
func sameAnswer(got, want gateway.Answer) bool {
	got.Epoch = gateway.Epoch{}
	return got == want
}

// writes are the IPv6 requests in recs that change a mapping, as
// "<protocol> <op>".
func writes(t *testing.T, recs []events.Record) []string {
	t.Helper()
	var out []string
	for _, r := range recs {
		var req fakegateway.Request
		if err := json.Unmarshal(r.Data, &req); err != nil {
			t.Fatal(err)
		}
		if req.Write && req.Family == script.IPv6 {
			out = append(out, req.Protocol+" "+req.Op)
		}
	}
	return out
}

type mapCase struct {
	origin   string
	method   netmodel.MapProtocol
	lifetime time.Duration
	refused  netmodel.MapRefusal
	silent   bool
}

// checkMapping maps port 32400 on gw as c asks, renews it and deletes it
// twice, and reports each way the router's answer or its list misses c.
func checkMapping(t *testing.T, client *gateway.Client, gw gateway.Target, c mapCase) {
	t.Helper()
	ask := gateway.Ask{Method: c.method, External: 32400, Internal: 32400, Lifetime: time.Hour, Nonce: [12]byte{7}, Description: "SlipStream test"}
	m, err := client.Map(t.Context(), gw, ask)
	switch {
	case c.silent:
		if !errors.Is(err, gateway.ErrNoAnswer) {
			t.Errorf("%s: a mapping by a protocol its router doesn't speak answers %v, want no answer", c.origin, err)
		}
		return
	case err != nil || m.Refused != c.refused || (m.Kind == gateway.Granted) != (c.refused == netmodel.RefusedNone) || m.Kind == gateway.Granted && m.Lifetime != c.lifetime:
		t.Errorf("%s: the mapping is %+v, %v; want refused %v, lifetime %v", c.origin, m, err, c.refused, c.lifetime)
	case c.refused != netmodel.RefusedNone:
		if n := forwardsTo(t, client, gw); n != 0 {
			t.Errorf("%s: after a refusal the router lists %d forwards to the port, want none", c.origin, n)
		}
		return
	}
	if _, err := client.Map(t.Context(), gw, ask); err != nil {
		t.Errorf("%s: renew: %v", c.origin, err)
	}
	if n := forwardsTo(t, client, gw); n != 1 {
		t.Errorf("%s: mapped and renewed, the router lists %d forwards to the port, want one", c.origin, n)
	}
	for range 2 {
		if err := client.Unmap(t.Context(), gw, ask); err != nil {
			t.Errorf("%s: unmap: %v", c.origin, err)
		}
	}
	if n := forwardsTo(t, client, gw); n != 0 {
		t.Errorf("%s: unmapped, the router lists %d forwards to the port, want none", c.origin, n)
	}
}

// forwardsTo is how many forwards to port 32400 the router lists.
func forwardsTo(t *testing.T, client *gateway.Client, gw gateway.Target) int {
	t.Helper()
	g, _, err := client.Read(t.Context(), gw, nil)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, f := range g.Forwards {
		if f.Internal == 32400 {
			n++
		}
	}
	return n
}

// RFC 6887 section 8.5: a PCP server lost its state when its epoch went
// back by more than one second, or its clock and this Node's drifted
// apart by more than 2 s plus a sixteenth.
func TestEpochLoss(t *testing.T) {
	at := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	prev := gateway.Epoch{Server: 1000, At: at}
	for _, c := range []struct {
		name string
		prev gateway.Epoch
		next gateway.Epoch
		lost bool
	}{
		{"a first answer seeds", gateway.Epoch{}, gateway.Epoch{Server: 3, At: at}, false},
		{"steady", prev, gateway.Epoch{Server: 1060, At: at.Add(time.Minute)}, false},
		{"back by 1", prev, gateway.Epoch{Server: 999, At: at}, false},
		{"back by 2", prev, gateway.Epoch{Server: 998, At: at}, true},
		{"a restart counting from 0", prev, gateway.Epoch{Server: 3, At: at.Add(time.Minute)}, true},
		{"the server 6 s ahead in a minute", prev, gateway.Epoch{Server: 1066, At: at.Add(time.Minute)}, false},
		{"the server 7 s ahead in a minute", prev, gateway.Epoch{Server: 1067, At: at.Add(time.Minute)}, true},
		{"the server 5 s behind in a minute", prev, gateway.Epoch{Server: 1055, At: at.Add(time.Minute)}, false},
		{"the server 6 s behind in a minute", prev, gateway.Epoch{Server: 1054, At: at.Add(time.Minute)}, true},
	} {
		if got := c.prev.Lost(c.next); got != c.lost {
			t.Errorf("%s: lost is %v, want %v", c.name, got, c.lost)
		}
	}
}
