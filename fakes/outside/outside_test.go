package outside_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"slices"
	"strings"
	"testing"

	"github.com/pires/go-proxyproto"
	"golang.org/x/net/proxy"

	"github.com/jatassi/slipstream/fakes/events"
	"github.com/jatassi/slipstream/fakes/fake"
	"github.com/jatassi/slipstream/fakes/fake/faketest"
	"github.com/jatassi/slipstream/fakes/gateway"
	"github.com/jatassi/slipstream/fakes/internal/netsite"
	"github.com/jatassi/slipstream/fakes/outside"
	"github.com/jatassi/slipstream/fakes/scenario"
	"github.com/jatassi/slipstream/internal/netfacts/script"
	"github.com/jatassi/slipstream/internal/node"
)

var nodes = []string{"atlas", "den", "seedbox", "pi", "nas", "box", "mini"}

func world() scenario.Scenario {
	site := map[string]string{"atlas": "home", "den": "home", "seedbox": "ams", "pi": "cell", "nas": "open6", "box": "open6", "mini": "ula"}
	s := scenario.Scenario{Name: "outside", Network: &scenario.Network{
		Sites: []scenario.Site{
			{Name: "home", WAN: "public", Address: "203.0.113.9", Mapping: []string{"nat-pmp"}, Prefix6: "2001:db8:1::/64", Pinholes: "pcp", Forwards: []scenario.Forward{{Node: "atlas", Service: "http"}}},
			{Name: "ams", WAN: "none", Address: "192.0.2.44", Prefix6: "2001:db8:2::/64", Firewall6: "open"},
			{Name: "cell", WAN: "cgnat", Address: "203.0.113.50", Gateway: "100.64.12.7", Forwards: []scenario.Forward{{Node: "pi", Service: "http"}}},
			{Name: "open6", WAN: "public", Address: "203.0.113.70", Prefix6: "2001:db8:7::/64", Firewall6: "open"},
			{Name: "ula", WAN: "public", Address: "203.0.113.80", Prefix6: "fd00:5::/64", Translate6: "nptv6 2001:db8:5::/64", Pinholes: "pcp"},
		},
		Proxies: []scenario.Proxy{{Name: "the-vps", Address: "198.51.100.8", Routes: []scenario.ProxyRoute{{Host: "plex.proxy.fake.localhost", Node: "atlas", Service: "plex"}}}},
		DNS:     []scenario.Record{{Name: "relay.fake.localhost", A: []string{"192.0.2.44"}, AAAA: []string{"2001:db8:2::22"}}},
	}, Players: []scenario.Player{{Name: "phone", Address: "203.0.113.77"}, {Name: "laptop", Address: "2001:db8:77::7"}}}
	for _, n := range nodes {
		s.Nodes = append(s.Nodes, scenario.Node{Name: n, Setup: scenario.SetupJoin, Site: site[n]})
	}
	s.Nodes[0].Setup = scenario.SetupController
	s.Nodes[4].Firewall = []scenario.FirewallRule{{Service: "http", Family: "ipv6", Policy: "blocks"}}
	s.Nodes[5].Bind = "local"
	return s
}

// echo is a server that answers what it is and the X-Forwarded-For it saw.
func echo(t *testing.T, what string) netip.AddrPort {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, what+" xff="+r.Header.Get("X-Forwarded-For")) //nolint:gosec // G705: a test server answering a test client
	}))
	t.Cleanup(srv.Close)
	return netip.MustParseAddrPort(srv.Listener.Addr().String())
}

type served struct {
	dialer, gateway faketest.Served
	site            *netsite.Model
	http, plex      map[string]netip.AddrPort
	// relay is seedbox's relay listener for public port 443, over TCP and
	// UDP on the same port.
	relay    net.Listener
	relayUDP *net.UDPConn
}

func serve(t *testing.T) served {
	t.Helper()
	s := world()
	srv := served{http: map[string]netip.AddrPort{}, plex: map[string]netip.AddrPort{}}
	var err error
	var lc net.ListenConfig
	if srv.relay, err = lc.Listen(t.Context(), "tcp4", "127.0.0.1:0"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = srv.relay.Close() })
	at := netip.MustParseAddrPort(srv.relay.Addr().String())
	if srv.relayUDP, err = net.ListenUDP("udp4", net.UDPAddrFromAddrPort(at)); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = srv.relayUDP.Close() })
	var fronts fake.Fronts
	for _, n := range nodes {
		srv.http[n], srv.plex[n] = echo(t, "http@"+n), echo(t, "plex@"+n)
		fronts = append(fronts, fake.Front{Target: "plex", Node: n, Address: fake.Address{AddrPort: srv.plex[n]}})
	}
	for _, n := range append(slices.Clone(nodes), events.World) {
		fronts = append(fronts, fake.Front{Target: outside.ProxyTarget, Node: n, Address: fake.Address{AddrPort: echo(t, "proxy@"+n)}})
	}
	listeners := faketest.WithListeners(func(name string) (node.Listeners, error) { return node.Listeners{HTTP: srv.http[name]}, nil })
	world := fake.NewShared()
	world.Put(netsite.RelayOffsets, map[string]uint16{"seedbox": at.Port() - 443})
	shared, origins := faketest.WithShared(world), faketest.WithOrigins(append(slices.Clone(nodes), events.World)...)
	srv.gateway = faketest.UDP(t, gateway.Fake, s, origins, shared, listeners, faketest.WithFronts(fronts))
	srv.dialer = faketest.InMemory(t, outside.Fake, s, origins, shared, listeners, faketest.WithFronts(fronts))
	if srv.site, err = netsite.From(fake.Env{Shared: world}, s); err != nil {
		t.Fatal(err)
	}
	return srv
}

// via dials the outside dialer's front for origin.
type via struct {
	ctx    context.Context
	srv    faketest.Served
	origin string
}

func (v via) Dial(_, _ string) (net.Conn, error) { return v.srv.Dial(v.ctx, v.origin) }

// get asks the outside dialer, as origin, to connect to addr, and answers
// the body of a GET there or the SOCKS5 refusal.
func (srv served) get(t *testing.T, origin, addr string) string {
	t.Helper()
	d, err := proxy.SOCKS5("tcp", "outside", nil, via{ctx: t.Context(), srv: srv.dialer, origin: origin})
	if err != nil {
		t.Fatal(err)
	}
	conn, err := d.Dial("tcp", addr)
	if err != nil {
		for _, refusal := range []string{"host unreachable", "connection refused", "address type not supported"} {
			if strings.Contains(err.Error(), refusal) {
				return refusal
			}
		}
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	if _, err := io.WriteString(conn, "GET / HTTP/1.1\r\nHost: plex.proxy.fake.localhost\r\nX-Forwarded-For: 10.9.9.9\r\nConnection: close\r\n\r\n"); err != nil {
		t.Fatal(err)
	}
	res, err := http.ReadResponse(bufio.NewReader(conn), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}

func TestEachConnectionTakesItsSitesPath(t *testing.T) {
	srv := serve(t)
	srv.pinhole("den", "2001:db8:1::21", srv.plex["den"].Port())
	at := func(addr, svc, n string) string {
		port := srv.http[n].Port()
		if svc == "plex" {
			port = srv.plex[n].Port()
		}
		return netip.AddrPortFrom(netip.MustParseAddr(addr), port).String()
	}
	for _, c := range []struct {
		name, origin, to, want string
	}{
		{"a forward lets HTTP in, with the source in X-Forwarded-For", "seedbox", at("203.0.113.9", "http", "atlas"), "http@atlas xff=192.0.2.44"},
		{"a port with no forward refuses", "seedbox", at("203.0.113.9", "plex", "atlas"), "connection refused"},
		{"hairpin NAT turns a same-site connection back in", "den", at("203.0.113.9", "http", "atlas"), "http@atlas xff=203.0.113.9"},
		{"a CGNAT site has no inbound path", "seedbox", at("203.0.113.50", "http", "pi"), "host unreachable"},
		{"a closed IPv6 firewall refuses", "seedbox", at("2001:db8:1::20", "http", "atlas"), "connection refused"},
		{"a tester behind NPTv6 comes from its external form", "mini", at("2001:db8:2::22", "http", "seedbox"), "http@seedbox xff=2001:db8:5::26"},
		{"a pinhole for another port refuses", "seedbox", at("2001:db8:1::21", "http", "den"), "connection refused"},
		{"an open IPv6 firewall lets a Media Server in", "seedbox", at("2001:db8:7::24", "plex", "nas"), "plex@nas xff=10.9.9.9"},
		{"a Node's firewall refuses its family", "seedbox", at("2001:db8:7::24", "http", "nas"), "connection refused"},
		{"a local bind refuses", "seedbox", at("2001:db8:7::25", "http", "box"), "connection refused"},
		{"an address no site holds is unreachable", "seedbox", at("203.0.113.200", "http", "atlas"), "host unreachable"},
		{"a proxy's address goes to fake-proxy's front for the origin", "seedbox", "198.51.100.8:443", "proxy@seedbox xff=10.9.9.9"},
		{"a name is refused, since a tester resolves it", "seedbox", "plex.home.localhost:80", "address type not supported"},
	} {
		if got := srv.get(t, c.origin, c.to); got != c.want {
			t.Errorf("%s: %s connecting to %s = %q, want %q", c.name, c.origin, c.to, got, c.want)
		}
	}
	var hairpin []string
	for _, r := range srv.dialer.Records(t) {
		var rec outside.Connect
		if err := json.Unmarshal(r.Data, &rec); err != nil {
			t.Fatal(err)
		}
		if rec.Hairpin {
			hairpin = append(hairpin, r.Node+"->"+rec.Node)
		}
	}
	if !slices.Equal(hairpin, []string{"den->atlas"}) {
		t.Errorf("hairpin records = %v, want [den->atlas]", hairpin)
	}
}

func TestAGrantedMappingLetsATesterIn(t *testing.T) {
	srv := serve(t)
	to := netip.AddrPortFrom(netip.MustParseAddr("203.0.113.9"), 40000).String()
	if got := srv.get(t, "seedbox", to); got != "connection refused" {
		t.Fatalf("before the mapping, seedbox connecting to %s = %q, want connection refused", to, got)
	}
	conn, err := net.DialUDP("udp", nil, net.UDPAddrFromAddrPort(srv.gateway.Sockets["atlas"]))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	req := binary.BigEndian.AppendUint32(binary.BigEndian.AppendUint16(binary.BigEndian.AppendUint16([]byte{0, 2, 0, 0}, srv.plex["atlas"].Port()), 40000), 3600)
	if _, err := conn.Write(req); err != nil {
		t.Fatal(err)
	}
	res := make([]byte, 16)
	if _, err := conn.Read(res); err != nil || binary.BigEndian.Uint16(res[2:]) != 0 {
		t.Fatalf("NAT-PMP map answered %x, %v", res, err)
	}
	if got := srv.get(t, "seedbox", to); got != "plex@atlas xff=10.9.9.9" {
		t.Errorf("after the mapping, seedbox connecting to %s = %q, want plex@atlas", to, got)
	}
	for _, c := range []struct {
		name, node, holds, dialed string
	}{
		{"a PCP pinhole", "atlas", "2001:db8:1::20", "2001:db8:1::20"},
		{"a pinhole behind NPTv6, dialed at its external form", "mini", "fd00:5::26", "2001:db8:5::26"},
	} {
		to := netip.AddrPortFrom(netip.MustParseAddr(c.dialed), srv.plex[c.node].Port()).String()
		if got := srv.get(t, "seedbox", to); got != "connection refused" {
			t.Fatalf("%s: before the pinhole, seedbox connecting to %s = %q, want connection refused", c.name, to, got)
		}
		srv.pinhole(c.node, c.holds, srv.plex[c.node].Port())
		if got, want := srv.get(t, "seedbox", to), "plex@"+c.node+" xff=10.9.9.9"; got != want {
			t.Errorf("%s: after the pinhole, seedbox connecting to %s = %q, want %q", c.name, to, got, want)
		}
	}
}

// pinhole has name's router grant a TCP pinhole to port on its address
// addr, as fake-gateway does for a PCP MAP over IPv6.
func (srv served) pinhole(name, addr string, port uint16) {
	srv.site.Grant(name, netsite.Mapping{Family: script.IPv6, Addr: netip.MustParseAddr(addr), Protocol: "pcp", Transport: netsite.TCP, External: port, Node: name, Internal: port})
}

func (srv served) records(t *testing.T) []outside.Connect {
	t.Helper()
	var out []outside.Connect
	for _, rec := range srv.dialer.Records(t) {
		var c outside.Connect
		if err := json.Unmarshal(rec.Data, &c); err != nil {
			t.Fatal(err)
		}
		out = append(out, c)
	}
	return out
}

// socks is a SOCKS5 client of the outside dialer as origin, signed in as
// player when it names one.
func (srv served) socks(t *testing.T, origin, player string) proxy.Dialer {
	t.Helper()
	var auth *proxy.Auth
	if player != "" {
		auth = &proxy.Auth{User: player}
	}
	d, err := proxy.SOCKS5("tcp", "outside", auth, via{ctx: t.Context(), srv: srv.dialer, origin: origin})
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestARelayListenerReadsTheSourceInAPROXYHeader(t *testing.T) {
	srv := serve(t)
	for _, c := range []struct {
		name, origin, player, to string
		source, dest             string
	}{
		{"a tester's own address", "atlas", "", "192.0.2.44:443", "203.0.113.9", "192.0.2.44:443"},
		{"a player's scripted address, by the name it resolves", "world", "phone", "relay.fake.localhost:443", "203.0.113.77", "192.0.2.44:443"},
		{"a player over IPv6", "world", "laptop", "relay.fake.localhost:443", "2001:db8:77::7", "[2001:db8:2::22]:443"},
	} {
		conn, err := srv.socks(t, c.origin, c.player).Dial("tcp", c.to)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if _, err := io.WriteString(conn, "hello"); err != nil {
			t.Fatal(err)
		}
		in, err := srv.relay.Accept()
		if err != nil {
			t.Fatal(err)
		}
		r := bufio.NewReader(in)
		h, err := proxyproto.Read(r)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		src, _ := netip.ParseAddrPort(h.SourceAddr.String())
		if h.Version != 2 || src.Addr().String() != c.source || h.DestinationAddr.String() != c.dest {
			t.Errorf("%s: the header is version %d from %s to %s, want 2 from %s to %s", c.name, h.Version, h.SourceAddr, h.DestinationAddr, c.source, c.dest)
		}
		if rest, _ := r.Peek(5); string(rest) != "hello" {
			t.Errorf("%s: the stream after the header reads %q, want hello", c.name, rest)
		}
		_ = conn.Close()
		_ = in.Close()
	}
	if _, err := srv.socks(t, "world", "stranger").Dial("tcp", "192.0.2.44:443"); err == nil {
		t.Error("a username naming no player signed in")
	}
}

func TestAUDPAssociationReachesARelayListenerAndBack(t *testing.T) {
	srv := serve(t)
	ctrl, err := srv.dialer.Dial(t.Context(), "world")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ctrl.Close() }()
	r := bufio.NewReader(ctrl)
	exchange := func(send []byte, n int) []byte {
		t.Helper()
		if _, err := ctrl.Write(send); err != nil {
			t.Fatal(err)
		}
		got := make([]byte, n)
		if _, err := io.ReadFull(r, got); err != nil {
			t.Fatal(err)
		}
		return got
	}
	exchange([]byte{5, 1, 2}, 2)
	if got := exchange(append([]byte{1, 5}, "phone\x00"...), 2); got[1] != 0 {
		t.Fatalf("signing in as phone answered %v", got)
	}
	got := exchange([]byte{5, 3, 0, 1, 0, 0, 0, 0, 0, 0}, 10)
	if got[1] != 0 {
		t.Fatalf("UDP ASSOCIATE answered %v", got)
	}
	bound := netip.AddrPortFrom(netip.AddrFrom4([4]byte(got[4:8])), binary.BigEndian.Uint16(got[8:]))
	client, err := net.DialUDP("udp4", nil, net.UDPAddrFromAddrPort(bound))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = client.Close() }()
	header := []byte{0, 0, 0, 3, byte(len("relay.fake.localhost"))}
	header = binary.BigEndian.AppendUint16(append(header, "relay.fake.localhost"...), 443)
	if _, err := client.Write(append(header, "ping"...)); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 512)
	n, from, err := srv.relayUDP.ReadFromUDPAddrPort(buf)
	if err != nil || string(buf[:n]) != "ping" {
		t.Fatalf("the relay listener read %q, %v, want ping", buf[:n], err)
	}
	if _, err := srv.relayUDP.WriteToUDPAddrPort([]byte("pong"), from); err != nil {
		t.Fatal(err)
	}
	n, err = client.Read(buf)
	if err != nil {
		t.Fatal(err)
	}
	want := binary.BigEndian.AppendUint16([]byte{0, 0, 0, 1, 192, 0, 2, 44}, 443)
	if !bytes.Equal(buf[:n], append(want, "pong"...)) {
		t.Errorf("the client read %v, want the answer headed from 192.0.2.44:443", buf[:n])
	}
	udp := slices.DeleteFunc(srv.records(t), func(c outside.Connect) bool { return !c.UDP })
	if len(udp) != 1 || udp[0].Player != "phone" || udp[0].Source != "203.0.113.77" || udp[0].Service != netsite.Relay {
		t.Errorf("UDP records = %+v, want phone's one datagram flow to seedbox's relay", udp)
	}
}
