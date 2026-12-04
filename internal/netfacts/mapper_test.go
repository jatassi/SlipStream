package netfacts_test

import (
	"context"
	"encoding/json"
	"log/slog"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"testing/synctest"
	"time"

	"github.com/jatassi/slipstream/fakes/events"
	"github.com/jatassi/slipstream/fakes/fake"
	"github.com/jatassi/slipstream/fakes/fake/faketest"
	fakegateway "github.com/jatassi/slipstream/fakes/gateway"
	"github.com/jatassi/slipstream/fakes/scenario"
	fakestun "github.com/jatassi/slipstream/fakes/stun"
	"github.com/jatassi/slipstream/internal/netfacts"
	"github.com/jatassi/slipstream/internal/netfacts/gateway"
	"github.com/jatassi/slipstream/internal/netmodel"
	"github.com/jatassi/slipstream/internal/node"
	netv1 "github.com/jatassi/slipstream/internal/pb/slipstream/network/v1"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/storage/storagetest"
)

// routers serves fake-gateway's routers and fake-stun, one site per
// origin, each origin named after its site.
type routers struct {
	udp, igd, stun faketest.Served
}

func newRouters(t *testing.T, sites ...scenario.Site) routers {
	t.Helper()
	s := scenario.Scenario{Name: "mapping", Network: &scenario.Network{Sites: sites}}
	var origins []string
	for _, st := range sites {
		s.Nodes = append(s.Nodes, scenario.Node{Name: st.Name, Setup: scenario.SetupJoin, Site: st.Name})
		origins = append(origins, st.Name)
	}
	s.Nodes[0].Setup = scenario.SetupController
	var fronts fake.Fronts
	for i, n := range append(slices.Clone(origins), events.World) {
		fronts = append(fronts, fake.Front{Target: "gateway-igd", Node: n, Address: fake.Address{AddrPort: netip.AddrPortFrom(netip.MustParseAddr("127.0.0.1"), uint16(43000+i))}})
	}
	shared := fake.NewShared()
	opts := faketest.WithOrigins(append(slices.Clone(origins), events.World)...)
	return routers{
		udp:  faketest.UDP(t, fakegateway.Fake, s, opts, faketest.WithShared(shared), faketest.WithFronts(fronts)),
		igd:  faketest.InMemory(t, fakegateway.IGD, s, opts, faketest.WithShared(shared), faketest.WithFronts(fronts)),
		stun: faketest.UDP(t, fakestun.Fake, s, opts, faketest.WithShared(shared)),
	}
}

// routed is loopback with TCP to an IPv6 address arriving at origin's IGD
// front, as the scripted network's does.
type routed struct {
	loopback
	igd    faketest.Served
	origin string
}

func (r routed) DialTCPFrom(ctx context.Context, local netip.Addr, raddr netip.AddrPort) (net.Conn, error) {
	if raddr.Addr().Is6() {
		return r.igd.Dial(ctx, r.origin)
	}
	return r.loopback.DialTCPFrom(ctx, local, raddr)
}

func (r routers) client(t *testing.T, origin string) *gateway.Client {
	return &gateway.Client{Net: routed{igd: r.igd, origin: origin}, HTTP: r.igd.From(t, origin), Timings: gateway.Timings{Exchange: 200 * time.Millisecond, SSDPWait: 200 * time.Millisecond}}
}

// endpoints is origin's endpoints.network, as fake-gateway and fake-stun
// write them.
func (r routers) endpoints(origin string) netfacts.Endpoints {
	var e node.EndpointsBlock
	fakegateway.Fake.Endpoints(&e, fake.Address{AddrPort: r.udp.Sockets[origin]})
	fakestun.Fake.Endpoints(&e, fake.Address{AddrPort: r.stun.Sockets[origin]})
	return e.Network
}

// netfacts is origin's Node with ifaces and timings tm, holding its
// mappings in local.
func (r routers) netfacts(t *testing.T, origin string, ifaces []netmodel.Iface, tm netfacts.Timings, local *storage.DB[storage.Local], id role.NodeID) *netfacts.Netfacts {
	e := env()
	e.Net = routed{igd: r.igd, origin: origin}
	e.Interfaces = func(context.Context) ([]netmodel.Iface, error) {
		out := slices.Clone(ifaces)
		for i := range out {
			out[i].Addrs = slices.Clone(out[i].Addrs)
		}
		return out, nil
	}
	return netfacts.New(netfacts.Config{
		Local: local, Node: id, Env: e, Timings: tm, Rules: netmodel.Rules{DocumentationGlobal: true},
		HTTP: r.igd.From(t, origin), Log: slog.New(slog.DiscardHandler), Endpoints: r.endpoints(origin),
	})
}

// forwards is the router's forwards to port, as it lists them.
func (r routers) forwards(t *testing.T, origin string, port uint16) int {
	t.Helper()
	c := r.client(t, origin)
	gw, err := c.Toward(t.Context(), r.udp.Sockets[origin], true)
	if err != nil {
		t.Fatal(err)
	}
	g, _, err := c.Read(t.Context(), gw, nil)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, f := range g.Forwards {
		if f.External == port {
			n++
		}
	}
	return n
}

// writes is each request origin's router received that changes a mapping,
// as "<protocol> <op> <family>", in the order it received them.
func (r routers) writes(t *testing.T, origin string) []string {
	t.Helper()
	var out []string
	for _, rec := range r.udp.Records(t) {
		var req fakegateway.Request
		if err := json.Unmarshal(rec.Data, &req); err != nil {
			t.Fatal(err)
		}
		if rec.Node == origin && req.Write {
			out = append(out, req.Protocol+" "+req.Op+" "+string(req.Family))
		}
	}
	return out
}

// seed is what a crash left behind before a Node starts: its row's state
// (empty for none), the protocol, and whether the router granted it. A
// pinhole is to seed6.
type seed struct {
	row    string
	method netmodel.MapProtocol
	router bool
}

const mappedPort = 32400

var seed6 = netip.MustParseAddr("2001:db8:3::22")

func (s seed) family() netmodel.Family {
	if s.method == netmodel.MapIGD2Pinhole {
		return netmodel.IPv6
	}
	return netmodel.IPv4
}

// ifaces are the interfaces of the Node s is planted for.
func (s seed) ifaces() []netmodel.Iface {
	if s.family() == netmodel.IPv6 {
		return withIPv6(netmodel.No, seed6.String())
	}
	return home
}

// want is the intent's want of what s holds.
func (s seed) want() *netv1.MapWant {
	if s.family() == netmodel.IPv6 {
		return pinhole(seed6)
	}
	return forward()
}

// plant leaves s on origin's router and in local, as id.
func (r routers) plant(t *testing.T, origin string, local *storage.DB[storage.Local], id role.NodeID, s seed) {
	t.Helper()
	ask := gateway.Ask{Method: s.method, Family: s.family(), External: mappedPort, Internal: mappedPort, Lifetime: time.Hour, Nonce: [12]byte{7}, Description: "SlipStream " + id.String()}
	addr, gw := make([]byte, 16), gateway.At(r.udp.Sockets[origin], netip.Addr{})
	if s.family() == netmodel.IPv6 {
		ask.Addr, addr = seed6, seed6.AsSlice()
		gw = gateway.At6(netip.AddrPortFrom(netip.MustParseAddr("fe80::1"), r.udp.Sockets[origin].Port()), seed6)
	}
	if s.router {
		if s.family() == netmodel.IPv4 {
			var err error
			if gw, err = r.client(t, origin).Toward(t.Context(), r.udp.Sockets[origin], true); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := r.client(t, origin).Map(t.Context(), gw, ask); err != nil {
			t.Fatal(err)
		}
	}
	if s.row == "" {
		return
	}
	method := map[netmodel.MapProtocol]string{netmodel.MapPCP: "pcp", netmodel.MapNATPMP: "nat-pmp", netmodel.MapUPnP: "upnp", netmodel.MapIGD2Pinhole: "igd2-pinhole"}[s.method]
	var nonce []byte
	if s.method == netmodel.MapPCP {
		nonce = ask.Nonce[:]
	}
	var granted, expires any
	if s.row == "granted" {
		granted, expires = time.Now().UnixMicro(), time.Now().Add(time.Hour).UnixMicro()
	}
	err := local.Write(t.Context(), func(ctx context.Context, tx *storage.Tx[storage.Local]) error {
		_, err := tx.ExecContext(ctx, `INSERT INTO netfacts_mapping (family, addr, port, protocol, method, gateway, external_port, nonce, asked_at, granted_at, expires_at)
			VALUES (?, ?, ?, 'tcp', ?, ?, ?, ?, ?, ?, ?)`, int(s.family()), addr, mappedPort, method, gw.PCP.String(), mappedPort, nonce, time.Now().UnixMicro(), granted, expires)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

// intent is a watch of origin every interval that maps each of maps.
func (r routers) intent(origin string, interval time.Duration, maps ...*netv1.MapWant) *netv1.Intent {
	return &netv1.Intent{Watch: true, IntervalMs: interval.Milliseconds(), Stun: &netv1.StunList{Servers: []string{r.stun.Sockets[origin].String()}}, Map: maps}
}

func forward() *netv1.MapWant {
	return &netv1.MapWant{Family: netv1.Family_FAMILY_IPV4, External: mappedPort, Internal: mappedPort}
}

func pinhole(addr netip.Addr) *netv1.MapWant {
	return &netv1.MapWant{Family: netv1.Family_FAMILY_IPV6, Addr: addr.AsSlice(), External: mappedPort, Internal: mappedPort}
}

// settle watches n told intent until it published once.
func settle(t *testing.T, n *netfacts.Netfacts, intent *netv1.Intent) {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	h := newHolder()
	done := make(chan error, 1)
	go func() { done <- n.Watch(ctx, h) }()
	h.intents <- intent
	awaitFacts(t, h)
	cancel()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

// The mapper converges from every point a crash can leave it at: a row
// asking with or without the router's grant, a granted row no longer
// wanted, a UPnP entry of this Node's with no row, and an IGDv2 pinhole
// the router opened before its row learned the UniqueID, which only a
// lease ends. Each takes one watch, and Release after a restart deletes
// every mapping.
func TestTheMapperConvergesFromEachCrashPoint(t *testing.T) {
	cases := []struct {
		name    string
		seed    seed
		want    bool
		restart bool
		// writes6 is what the IPv6 router receives, the seed's among them.
		writes6 []string
	}{
		{name: "asking, granted, wanted", seed: seed{row: "asking", method: netmodel.MapPCP, router: true}, want: true},
		{name: "asking, never granted, wanted", seed: seed{row: "asking", method: netmodel.MapNATPMP}, want: true},
		{name: "nothing yet, wanted", want: true},
		{name: "asking, granted, no longer wanted", seed: seed{row: "asking", method: netmodel.MapPCP, router: true}},
		{name: "granted, no longer wanted", seed: seed{row: "granted", method: netmodel.MapUPnP, router: true}},
		{name: "a UPnP entry with no row", seed: seed{method: netmodel.MapUPnP, router: true}},
		{name: "granted, released after a restart", seed: seed{row: "granted", method: netmodel.MapNATPMP, router: true}, restart: true},
		{
			name: "an IGDv2 pinhole asking, opened, wanted", seed: seed{row: "asking", method: netmodel.MapIGD2Pinhole, router: true}, want: true,
			writes6: []string{"upnp AddPinhole ipv6", "upnp AddPinhole ipv6"},
		},
		{
			name: "an IGDv2 pinhole asking, opened, no longer wanted", seed: seed{row: "asking", method: netmodel.MapIGD2Pinhole, router: true},
			writes6: []string{"upnp AddPinhole ipv6"},
		},
	}
	sites := make([]scenario.Site, len(cases))
	for i, c := range cases {
		sites[i] = scenario.Site{Name: string(rune('a'+i)) + "-node", WAN: "public", Address: netip.AddrFrom4([4]byte{203, 0, 113, byte(10 + i)}).String(), Mapping: []string{"pcp", "nat-pmp", "upnp"}}
		if c.seed.family() == netmodel.IPv6 {
			sites[i].Prefix6, sites[i].Pinholes = "2001:db8:3::/64", "igd2"
		}
	}
	r := newRouters(t, sites...)
	for i, c := range cases {
		origin, id, local := sites[i].Name, role.NodeID{UUID: storage.NewUUID()}, storagetest.Local(t, netfacts.Schema())
		r.plant(t, origin, local, id, c.seed)
		n := r.netfacts(t, origin, c.seed.ifaces(), timings(), local, id)
		switch {
		case c.restart:
			if err := n.Release(t.Context()); err != nil {
				t.Fatalf("%s: release: %v", c.name, err)
			}
		case c.want:
			settle(t, n, r.intent(origin, time.Hour, c.seed.want()))
		default:
			settle(t, n, r.intent(origin, time.Hour))
		}
		f, err := n.Facts(t.Context(), nil, 0, true)
		if err != nil {
			t.Fatal(err)
		}
		live := slices.ContainsFunc(f.Mappings, func(m netmodel.Mapping) bool {
			return m.Family == c.seed.family() && m.External == mappedPort && m.Live()
		})
		forwards := r.forwards(t, origin, mappedPort)
		if live != c.want || !c.want && len(f.Mappings) != 0 || c.seed.family() == netmodel.IPv4 && forwards != map[bool]int{true: 1, false: 0}[c.want] {
			t.Errorf("%s: the router lists %d forwards to the port and the Node holds %+v; want mapped %t", c.name, forwards, f.Mappings, c.want)
		}
		writes6 := slices.DeleteFunc(r.writes(t, origin), func(w string) bool { return !strings.HasSuffix(w, " ipv6") })
		if !slices.Equal(writes6, c.writes6) {
			t.Errorf("%s: the IPv6 router received %v, want %v", c.name, writes6, c.writes6)
		}
	}
}

// step is one moment of a play: at it the intent's wants become maps,
// when set, and the router restarts, when restart; writes are the
// router's writes since the step before, and held each mapping's family
// and state after it.
type step struct {
	at           time.Duration
	maps         []*netv1.MapWant
	restart      bool
	writes, held []string
}

// A pass keeps each family's grants on that family's router and never
// deletes the other family's: a pinhole the router asks to be asked again
// for leaves the IPv4 mapping as it is, and a router restart has both
// asked again in the next pass. Three answers in a row asking again
// refuse the pinhole, and nothing is asked until the refusal's retry.
func TestAPassKeepsTheOtherFamilysGrants(t *testing.T) {
	r := newRouters(t,
		scenario.Site{Name: "home", WAN: "public", Address: "203.0.113.9", Mapping: []string{"pcp", "nat-pmp"}, Prefix6: "2001:db8:1::/64", Pinholes: "pcp"},
		scenario.Site{Name: "restart", WAN: "public", Address: "203.0.113.10", Mapping: []string{"pcp", "nat-pmp"}, Prefix6: "2001:db8:2::/64", Pinholes: "pcp"},
		scenario.Site{Name: "full", WAN: "public", Address: "203.0.113.11", Mapping: []string{"nat-pmp"}, Prefix6: "2001:db8:5::/64", Pinholes: "pcp", PinholeRefuse: "no-resources"},
	)
	addr := map[string]netip.Addr{"home": netip.MustParseAddr("2001:db8:1::20"), "restart": netip.MustParseAddr("2001:db8:2::20"), "full": netip.MustParseAddr("2001:db8:5::20")}
	tm := timings()
	tm.Mapping = 10 * time.Minute
	map4, map6, both := []string{"pcp map ipv4"}, []string{"pcp map ipv6"}, []string{"pcp map ipv4", "pcp map ipv6"}
	for _, c := range []struct {
		name, origin string
		interval     time.Duration
		steps        []step
	}{
		{"one family's wants change", "home", time.Hour, []step{
			{at: 0, maps: []*netv1.MapWant{forward(), pinhole(addr["home"])}, writes: both, held: []string{"IPv4 live", "IPv6 live"}},
			{at: time.Second, maps: []*netv1.MapWant{forward()}, writes: []string{"pcp delete ipv6"}, held: []string{"IPv4 live"}},
			{at: 2 * time.Second, maps: []*netv1.MapWant{pinhole(addr["home"])}, writes: []string{"pcp delete ipv4", "pcp map ipv6"}, held: []string{"IPv6 live"}},
			{at: 3 * time.Second, maps: []*netv1.MapWant{forward(), pinhole(addr["home"])}, writes: map4, held: []string{"IPv4 live", "IPv6 live"}},
		}},
		// fake-gateway counts its epoch in real seconds, so a minute on the
		// bubble's clock reads as a lost epoch by the clock rule; the
		// restart is what makes the router forget both grants.
		{"the router restarts", "restart", time.Minute, []step{
			{at: 0, maps: []*netv1.MapWant{forward(), pinhole(addr["restart"])}, writes: both, held: []string{"IPv4 live", "IPv6 live"}},
			{at: 30 * time.Second, restart: true, held: []string{"IPv4 live", "IPv6 live"}},
			{at: time.Minute, writes: both, held: []string{"IPv4 live", "IPv6 live"}},
		}},
		{"the router has no room for a pinhole", "full", 31 * time.Second, []step{
			{at: 0, maps: []*netv1.MapWant{forward(), pinhole(addr["full"])}, writes: []string{"nat-pmp map ipv4", "pcp map ipv6"}, held: []string{"IPv4 live", "IPv6 retry"}},
			{at: 31 * time.Second, writes: map6, held: []string{"IPv4 live", "IPv6 retry"}},
			{at: 62 * time.Second, writes: map6, held: []string{"IPv4 live", "IPv6 refused"}},
			{at: 341 * time.Second, writes: []string{"nat-pmp map ipv4"}, held: []string{"IPv4 live", "IPv6 refused"}},
			{at: 372 * time.Second, writes: map6, held: []string{"IPv4 live", "IPv6 retry"}},
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				n := r.netfacts(t, c.origin, withIPv6(netmodel.No, addr[c.origin].String()), tm, storagetest.Local(t, netfacts.Schema()), role.NodeID{UUID: storage.NewUUID()})
				r.play(t, n, c.origin, c.interval, c.steps)
			})
		})
	}
}

// play watches n, origin's Node, every interval through steps.
func (r routers) play(t *testing.T, n *netfacts.Netfacts, origin string, interval time.Duration, steps []step) {
	t.Helper()
	h, start, seen := watch(t, n), time.Now(), len(r.writes(t, origin))
	for _, s := range steps {
		time.Sleep(time.Until(start.Add(s.at)))
		if s.restart {
			r.udp.Cue(t, fakegateway.Network.Name, map[string]string{"site": origin, "router": "restart"})
		}
		if s.maps != nil {
			h.intents <- r.intent(origin, interval, s.maps...)
		}
		synctest.Wait()
		all := r.writes(t, origin)
		writes := slices.Sorted(slices.Values(all[seen:]))
		seen = len(all)
		if got := held(t, n); !slices.Equal(writes, s.writes) || !slices.Equal(got, s.held) {
			t.Fatalf("at %v the router received %v and the Node holds %v; want %v and %v", s.at, writes, got, s.writes, s.held)
		}
	}
}

// held is each mapping n holds, as its family and whether it is live,
// waiting to be asked again or refused.
func held(t *testing.T, n *netfacts.Netfacts) []string {
	t.Helper()
	f, err := n.Facts(t.Context(), nil, 0, true)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, m := range f.Mappings {
		state := "live"
		switch {
		case !m.Retry.IsZero():
			state = "retry"
		case m.Refused != netmodel.RefusedNone:
			state = "refused"
		}
		out = append(out, m.Family.String()+" "+state)
	}
	slices.Sort(out)
	return out
}

// The mapping table holds only the shapes the mapper writes.
func TestTheMappingTableRefusesEachMisshapenRow(t *testing.T) {
	local := storagetest.Local(t, netfacts.Schema())
	const pinholeAddr = `x'20010db8000000000000000000000001'`
	// v4 is an IPv4 row of cols, from port to refused, never retrying.
	v4 := func(cols string) string { return "4, zeroblob(16), " + cols + ", NULL, 0, NULL" }
	for _, c := range []struct {
		name string
		cols string
		ok   bool
	}{
		{"an asking PCP row", v4(`32400, 'tcp', 'pcp', 'r', 32400, x'000000000000000000000000', 1, NULL, NULL, NULL`), true},
		{"a permanent UPnP grant", v4(`8484, 'tcp', 'upnp', 'r', 443, NULL, 1, 2, NULL, NULL`), true},
		{"a refused NAT-PMP row", v4(`9000, 'tcp', 'nat-pmp', 'r', 9000, NULL, 1, NULL, NULL, 'not-authorized'`), true},
		{"a granted IGDv2 pinhole", `6, ` + pinholeAddr + `, 32400, 'tcp', 'igd2-pinhole', 'r', 32400, NULL, 1, 2, 3, NULL, 7, 0, NULL`, true},
		{"a PCP pinhole asking again", `6, ` + pinholeAddr + `, 8096, 'tcp', 'pcp', 'r', 8096, x'000000000000000000000000', 1, NULL, NULL, NULL, NULL, 1, 5`, true},
		{"port 0", v4(`0, 'tcp', 'upnp', 'r', 1, NULL, 1, NULL, NULL, NULL`), false},
		{"UDP", v4(`1, 'udp', 'upnp', 'r', 1, NULL, 1, NULL, NULL, NULL`), false},
		{"an unknown method", v4(`2, 'tcp', 'igd', 'r', 1, NULL, 1, NULL, NULL, NULL`), false},
		{"external port 70000", v4(`3, 'tcp', 'upnp', 'r', 70000, NULL, 1, NULL, NULL, NULL`), false},
		{"a short nonce", v4(`4, 'tcp', 'pcp', 'r', 4, x'00', 1, NULL, NULL, NULL`), false},
		{"PCP with no nonce", v4(`5, 'tcp', 'pcp', 'r', 5, NULL, 1, NULL, NULL, NULL`), false},
		{"an expiry with no grant", v4(`6, 'tcp', 'upnp', 'r', 6, NULL, 1, NULL, 3, NULL`), false},
		{"a grant and a refusal", v4(`7, 'tcp', 'upnp', 'r', 7, NULL, 1, 2, 3, 'refused'`), false},
		{"an unknown refusal", v4(`8, 'tcp', 'upnp', 'r', 8, NULL, 1, NULL, NULL, 'busy'`), false},
		{"an IPv4 row with an address", `4, ` + pinholeAddr + `, 10, 'tcp', 'upnp', 'r', 10, NULL, 1, NULL, NULL, NULL, NULL, 0, NULL`, false},
		{"an IGDv2 pinhole of family 4", v4(`11, 'tcp', 'igd2-pinhole', 'r', 11, NULL, 1, NULL, NULL, NULL`), false},
		{"a pinhole on another external port", `6, ` + pinholeAddr + `, 12, 'tcp', 'igd2-pinhole', 'r', 13, NULL, 1, NULL, NULL, NULL, NULL, 0, NULL`, false},
		{"a retry with no tries", `4, zeroblob(16), 14, 'tcp', 'upnp', 'r', 14, NULL, 1, NULL, NULL, NULL, NULL, 0, 5`, false},
	} {
		err := local.Write(t.Context(), func(ctx context.Context, tx *storage.Tx[storage.Local]) error {
			_, err := tx.ExecContext(ctx, `INSERT INTO netfacts_mapping (family, addr, port, protocol, method, gateway, external_port, nonce,
				asked_at, granted_at, expires_at, refused, unique_id, tries, retry_at) VALUES (`+c.cols+`)`)
			return err
		})
		if (err == nil) != c.ok {
			t.Errorf("%s: inserted %v, want ok %t", c.name, err, c.ok)
		}
	}
}

// A mapping held before pinholes is still held after the upgrade, as an
// IPv4 mapping.
func TestAMappingFromBeforePinholesIsStillHeld(t *testing.T) {
	path := filepath.Join(t.TempDir(), storage.LocalFile)
	v1, err := os.ReadFile("schema/00001_netfacts.sql")
	if err != nil {
		t.Fatal(err)
	}
	open := func(schema storage.Schema[storage.Local]) *storage.DB[storage.Local] {
		db, err := storage.OpenLocal(t.Context(), path, []storage.Schema[storage.Local]{schema}, storage.DefaultTimings(), slog.New(slog.DiscardHandler))
		if err != nil {
			t.Fatal(err)
		}
		return db
	}
	before := open(storage.NewSchema[storage.Local]("netfacts", fstest.MapFS{"schema/00001_netfacts.sql": {Data: v1}}))
	err = before.Write(t.Context(), func(ctx context.Context, tx *storage.Tx[storage.Local]) error {
		_, err := tx.ExecContext(ctx, `INSERT INTO netfacts_mapping (port, protocol, method, gateway, external_port, asked_at, granted_at)
			VALUES (8484, 'tcp', 'upnp', '192.168.1.1:5351', 443, 1, 2)`)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := before.Close(); err != nil {
		t.Fatal(err)
	}
	local := open(netfacts.Schema())
	t.Cleanup(func() { _ = local.Close() })
	n := netfacts.New(netfacts.Config{Local: local, Env: env(), Timings: timings(), Log: slog.New(slog.DiscardHandler)})
	f, err := n.Facts(t.Context(), nil, 0, true)
	if err != nil {
		t.Fatal(err)
	}
	want := []netmodel.Mapping{{Family: netmodel.IPv4, Protocol: netmodel.MapUPnP, External: 443, Internal: 8484}}
	if !slices.Equal(f.Mappings, want) {
		t.Errorf("after the upgrade the Node holds %+v, want %+v", f.Mappings, want)
	}
}
