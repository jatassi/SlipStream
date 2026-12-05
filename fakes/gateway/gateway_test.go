package gateway_test

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jatassi/slipstream/fakes/events"
	"github.com/jatassi/slipstream/fakes/fake"
	"github.com/jatassi/slipstream/fakes/fake/faketest"
	"github.com/jatassi/slipstream/fakes/gateway"
	"github.com/jatassi/slipstream/fakes/scenario"
	"github.com/jatassi/slipstream/internal/netfacts/script"
)

var nodes = []string{"atlas", "den", "nas", "pi", "box", "seedbox", "nuc", "mini", "tv", "pc", "mac", "nvr"}

func world() scenario.Scenario {
	site := map[string]string{
		"atlas": "home", "den": "cell", "nas": "double", "pi": "permanent", "box": "other", "seedbox": "vps",
		"nuc": "igd2", "mini": "nptv6", "tv": "deny6", "pc": "full6", "mac": "shut6", "nvr": "nat6",
	}
	s := scenario.Scenario{Name: "gateway", Network: &scenario.Network{Sites: []scenario.Site{
		{Name: "home", WAN: "public", Address: "203.0.113.9", Mapping: []string{"pcp", "nat-pmp", "upnp"}, Prefix6: "2001:db8:1::/64", Pinholes: "pcp", Forwards: []scenario.Forward{{Node: "atlas", Service: "plex", Listed: true}}},
		{Name: "cell", WAN: "cgnat", Address: "203.0.113.50", Gateway: "100.64.12.7", Mapping: []string{"pcp", "nat-pmp"}, Refuse: "refuse"},
		{Name: "double", WAN: "private", Address: "203.0.113.60", Gateway: "192.168.0.5", Mapping: []string{"upnp"}, Refuse: "606"},
		{Name: "permanent", WAN: "public", Address: "203.0.113.70", Mapping: []string{"nat-pmp", "upnp"}, Refuse: "725"},
		{Name: "other", WAN: "empty", Address: "203.0.113.80", Mapping: []string{"pcp", "nat-pmp", "upnp"}, Refuse: "other-port"},
		{Name: "vps", WAN: "none", Address: "192.0.2.44"},
		{Name: "igd2", WAN: "public", Address: "203.0.113.90", Mapping: []string{"upnp"}, Prefix6: "2001:db8:2::/64", Pinholes: "igd2"},
		{Name: "nptv6", WAN: "public", Address: "203.0.113.91", Prefix6: "fd00:5::/64", Translate6: "nptv6 2001:db8:5::/64", Pinholes: "pcp"},
		{Name: "deny6", WAN: "public", Address: "203.0.113.92", Prefix6: "2001:db8:3::/64", Pinholes: "pcp", PinholeRefuse: "not-authorized"},
		{Name: "full6", WAN: "public", Address: "203.0.113.93", Prefix6: "2001:db8:4::/64", Pinholes: "pcp", PinholeRefuse: "no-resources"},
		{Name: "shut6", WAN: "public", Address: "203.0.113.94", Mapping: []string{"upnp"}, Prefix6: "2001:db8:6::/64", Pinholes: "igd2", PinholeRefuse: "inbound-not-allowed"},
		{Name: "nat6", WAN: "public", Address: "203.0.113.95", Prefix6: "2001:db8:7::/64", Pinholes: "pcp", PinholeRefuse: "address-mismatch"},
	}}}
	for _, n := range nodes {
		s.Nodes = append(s.Nodes, scenario.Node{Name: n, Setup: scenario.SetupJoin, Site: site[n]})
	}
	s.Nodes[0].Setup = scenario.SetupController
	s.Nodes[0].Addresses = []scenario.NodeAddress{{Prefix: "192.168.1.10/24"}, {Prefix: "2001:db8:1::20/64"}, {Prefix: "2001:db8:1::abcd/64", Temporary: true}}
	return s
}

// atlas6 is atlas's stable IPv6 address, which its pinholes name.
var atlas6 = netip.MustParseAddr("2001:db8:1::20")

// over6 is p as it reaches the router over IPv6 from src: enveloped, as
// the scripted network sends it.
func over6(src netip.Addr, p []byte) []byte {
	return append(script.Envelope(netip.AddrPortFrom(src, 50000), netip.MustParseAddrPort("[fe80::1]:5351")), p...)
}

// mapTCP is NAT-PMP's map of TCP port 8484 for an hour.
func mapTCP() []byte {
	p := binary.BigEndian.AppendUint16(binary.BigEndian.AppendUint16([]byte{0, 2, 0, 0}, 8484), 8484)
	return binary.BigEndian.AppendUint32(p, 3600)
}

// served is fake-gateway on a socket per Node, and its IGD reached as
// each Node reaches it, whose fronts are the ones SSDP names.
type served struct {
	udp, igd faketest.Served
}

func serve(t *testing.T) served {
	t.Helper()
	s := world()
	var fronts fake.Fronts
	for i, n := range append(slices.Clone(nodes), events.World) {
		fronts = append(fronts,
			fake.Front{Target: "plex", Node: n, Address: fake.Address{AddrPort: netip.AddrPortFrom(netip.MustParseAddr("127.0.0.1"), uint16(32400+i))}},
			fake.Front{Target: "gateway-igd", Node: n, Address: fake.Address{AddrPort: netip.AddrPortFrom(netip.MustParseAddr("127.0.0.1"), uint16(41000+i))}})
	}
	shared := fake.NewShared()
	origins := faketest.WithOrigins(append(slices.Clone(nodes), events.World)...)
	udp := faketest.UDP(t, gateway.Fake, s, origins, faketest.WithShared(shared), faketest.WithFronts(fronts))
	igd := faketest.InMemory(t, gateway.IGD, s, origins, faketest.WithShared(shared), faketest.WithFronts(fronts))
	return served{udp: udp, igd: igd}
}

func TestEachRouterPlaysItsSite(t *testing.T) {
	srv := serve(t)
	address := []byte{0, 0}
	announce := pcpRequest(0, 0, nil)
	ula := netip.MustParseAddr("fd00:5::20")
	in := func(prefix string) netip.Addr { return netip.MustParseAddr(prefix + "20") }
	for _, c := range []struct {
		name, origin string
		send         []byte
		want         string
		write        bool
	}{
		{"NAT-PMP reads a public WAN", "atlas", address, "nat-pmp result=0 wan=203.0.113.9", false},
		{"NAT-PMP reads a WAN in 100.64/10", "den", address, "nat-pmp result=0 wan=100.64.12.7", false},
		{"NAT-PMP reads an empty WAN", "box", address, "nat-pmp result=3 wan=0.0.0.0", false},
		{"NAT-PMP is silent on a router without it", "nas", address, "silent", false},
		{"no router answers nothing", "seedbox", address, "silent", false},
		{"the world's socket answers as a public router", events.World, address, "nat-pmp result=0 wan=198.51.100.254", false},
		{"NAT-PMP grants a mapping", "atlas", mapTCP(), "nat-pmp result=0 internal=8484 external=8484", true},
		{"NAT-PMP refuses on a refusing router", "den", mapTCP(), "nat-pmp result=2 internal=8484 external=0", true},
		{"NAT-PMP grants another port", "box", mapTCP(), "nat-pmp result=0 internal=8484 external=8485", true},
		{"PCP announces", "atlas", announce, "pcp result=0", false},
		{"PCP maps on the WAN", "atlas", pcpRequest(1, 3600, pcpMap()), "pcp result=0 lifetime=3600 external=203.0.113.9:32400", true},
		{"PCP refuses on a refusing router", "den", pcpRequest(1, 3600, pcpMap()), "pcp result=2 lifetime=0 external=[::]:32400", true},
		{"PCP to a NAT-PMP router answers unsupported version", "pi", announce, "nat-pmp result=1", false},
		{"PCP to a router with neither is silent", "nas", announce, "silent", false},
		{"PCP grants another port", "box", pcpRequest(1, 3600, pcpMap()), "pcp result=0 lifetime=3600 external=0.0.0.0:32401", true},
		{"SSDP names the origin's IGD", "atlas", search, "ssdp location=http://127.0.0.1:41000/rootDesc.xml", false},
		{"SSDP is silent on a router without UPnP", "den", search, "silent", false},
		{"SSDP names only IGD:2 on a router whose pinholes are IGD:2's", "nuc", search, "ssdp location=http://127.0.0.1:41006/rootDesc2.xml", false},
		{"PCP announces over IPv6", "atlas", over6(atlas6, pcpFrom(atlas6, 0, 0, nil)), "pcp result=0", false},
		{"PCP opens a pinhole to the client address", "atlas", over6(atlas6, pcpFrom(atlas6, 1, 3600, pcpMap())), "pcp result=0 lifetime=3600 external=[2001:db8:1::20]:32400", true},
		{"PCP closes it", "atlas", over6(atlas6, pcpFrom(atlas6, 1, 0, pcpMap())), "pcp result=0 lifetime=0 external=[::]:32400", true},
		{"PCP opens a pinhole at its NPTv6 form", "mini", over6(ula, pcpFrom(ula, 1, 3600, pcpMap())), "pcp result=0 lifetime=3600 external=[2001:db8:5::20]:32400", true},
		{"a client address other than the source is an address mismatch", "atlas", over6(netip.MustParseAddr("2001:db8:1::abcd"), pcpFrom(atlas6, 1, 3600, pcpMap())), "pcp result=12 lifetime=1800 external=[::]:32400", true},
		{"a router refusing pinholes", "tv", over6(in("2001:db8:3::"), pcpFrom(in("2001:db8:3::"), 1, 3600, pcpMap())), "pcp result=2 lifetime=1800 external=[::]:32400", true},
		{"a router without pinhole resources", "pc", over6(in("2001:db8:4::"), pcpFrom(in("2001:db8:4::"), 1, 3600, pcpMap())), "pcp result=8 lifetime=30 external=[::]:32400", true},
		{"a router that sees another source", "nvr", over6(in("2001:db8:7::"), pcpFrom(in("2001:db8:7::"), 1, 3600, pcpMap())), "pcp result=12 lifetime=1800 external=[::]:32400", true},
		{"PCP over IPv6 is silent on a router whose pinholes are IGD:2's", "nuc", over6(in("2001:db8:2::"), pcpFrom(in("2001:db8:2::"), 0, 0, nil)), "silent", false},
		{"PCP over IPv6 is silent at a site with no IPv6", "den", over6(atlas6, pcpFrom(atlas6, 0, 0, nil)), "silent", false},
		{"SSDP over IPv6 names IGD:2 at the router's IPv6 address", "nuc", over6(in("2001:db8:2::"), search2), "ssdp location=http://[fe80::1]:41006/rootDesc2.xml", false},
		{"SSDP over IPv6 is silent on a router whose pinholes are PCP's", "atlas", over6(atlas6, search2), "silent", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			before := len(srv.udp.Records(t))
			if got := exchange(t, srv.udp.Sockets[c.origin], c.send); got != c.want {
				t.Fatalf("got %s, want %s", got, c.want)
			}
			recs := srv.udp.Records(t)[before:]
			if c.want == "silent" || strings.HasPrefix(c.want, "nat-pmp result=1") {
				return
			}
			family := script.IPv4
			if _, _, _, six := script.Open(c.send); six {
				family = script.IPv6
			}
			var req gateway.Request
			if len(recs) != 1 || json.Unmarshal(recs[0].Data, &req) != nil || recs[0].Node != c.origin || req.Write != c.write || req.Family != family {
				t.Fatalf("records %v, want one from %s with write %t over %s", recs, c.origin, c.write, family)
			}
		})
	}
}

var (
	search  = []byte("M-SEARCH * HTTP/1.1\r\nHOST: 239.255.255.250:1900\r\nMAN: \"ssdp:discover\"\r\nMX: 1\r\nST: urn:schemas-upnp-org:device:InternetGatewayDevice:1\r\n\r\n")
	search2 = []byte("M-SEARCH * HTTP/1.1\r\nHOST: [ff02::c]:1900\r\nMAN: \"ssdp:discover\"\r\nMX: 1\r\nST: urn:schemas-upnp-org:service:WANIPv6FirewallControl:1\r\n\r\n")
)

func pcpRequest(op byte, lifetime uint32, data []byte) []byte {
	return pcpFrom(netip.MustParseAddr("::ffff:192.168.1.20"), op, lifetime, data)
}

func pcpFrom(client netip.Addr, op byte, lifetime uint32, data []byte) []byte {
	p := binary.BigEndian.AppendUint32([]byte{2, op, 0, 0}, lifetime)
	return append(append(p, client.AsSlice()...), data...)
}

// pcpMap is PCP's MAP data for TCP port 32400.
func pcpMap() []byte {
	p := append(make([]byte, 12), 6, 0, 0, 0)
	p = binary.BigEndian.AppendUint16(binary.BigEndian.AppendUint16(p, 32400), 32400)
	return append(p, make([]byte, 16)...)
}

// exchange sends p to at and describes the answer, silent when none comes.
func exchange(t *testing.T, at netip.AddrPort, p []byte) string {
	t.Helper()
	conn, err := net.DialUDP("udp", nil, net.UDPAddrFromAddrPort(at))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	if _, err := conn.Write(p); err != nil {
		t.Fatal(err)
	}
	_ = conn.SetReadDeadline(time.Now().Add(300 * time.Millisecond))
	buf := make([]byte, 2048)
	n, err := conn.Read(buf)
	if err != nil {
		return "silent"
	}
	r := buf[:n]
	switch {
	case strings.HasPrefix(string(r), "HTTP/1.1 200"):
		return "ssdp location=" + regexp.MustCompile(`LOCATION: (\S+)`).FindStringSubmatch(string(r))[1]
	case r[0] == 0 && n == 12:
		return fmt.Sprintf("nat-pmp result=%d wan=%s", r[3], netip.AddrFrom4([4]byte(r[8:12])))
	case r[0] == 0 && n == 16:
		return fmt.Sprintf("nat-pmp result=%d internal=%d external=%d", r[3], binary.BigEndian.Uint16(r[8:]), binary.BigEndian.Uint16(r[10:]))
	case r[0] == 0:
		return fmt.Sprintf("nat-pmp result=%d", r[3])
	case n >= 60:
		return fmt.Sprintf("pcp result=%d lifetime=%d external=%s", r[3], binary.BigEndian.Uint32(r[4:]), netip.AddrPortFrom(netip.AddrFrom16([16]byte(r[44:60])).Unmap(), binary.BigEndian.Uint16(r[42:])))
	}
	return fmt.Sprintf("pcp result=%d", r[3])
}

func TestTheIGDAnswersEachSiteOverBothServices(t *testing.T) {
	srv := serve(t)
	for _, c := range []struct {
		name, origin, action, args, want string
		service                          string
	}{
		{"the WAN", "atlas", "GetExternalIPAddress", "", "NewExternalIPAddress=203.0.113.9", ""},
		{"an empty WAN", "box", "GetExternalIPAddress", "", "NewExternalIPAddress=", ""},
		{"the listed forward", "atlas", "GetGenericPortMappingEntry", "<NewPortMappingIndex>0</NewPortMappingIndex>",
			"NewRemoteHost= NewExternalPort=32400 NewProtocol=TCP NewInternalPort=32400 NewInternalClient=192.168.1.10 NewEnabled=1 NewPortMappingDescription=plex NewLeaseDuration=0", ""},
		{"past the last entry", "atlas", "GetGenericPortMappingEntry", "<NewPortMappingIndex>1</NewPortMappingIndex>", "error 713", ""},
		{"a port with no entry", "atlas", "GetSpecificPortMappingEntry", "<NewRemoteHost></NewRemoteHost><NewExternalPort>8484</NewExternalPort><NewProtocol>TCP</NewProtocol>", "error 714", ""},
		{"a refused mapping", "nas", "AddPortMapping", add(3600), "error 606", ""},
		{"a lease on a permanent-only router", "pi", "AddPortMapping", add(3600), "error 725", ""},
		{"a permanent lease", "pi", "AddPortMapping", add(0), "", ""},
		{"a port another mapping holds", "box", "AddPortMapping", add(3600), "error 718", ""},
		{"another port", "box", "AddAnyPortMapping", add(3600), "NewReservedPort=8485", ""},
		{"a delete of nothing", "atlas", "DeletePortMapping", "<NewRemoteHost></NewRemoteHost><NewExternalPort>8484</NewExternalPort><NewProtocol>TCP</NewProtocol>", "error 714", ""},
		{"a granted mapping", "atlas", "AddPortMapping", add(3600), "", ""},
		{"the granted mapping listed", "atlas", "GetSpecificPortMappingEntry", "<NewRemoteHost></NewRemoteHost><NewExternalPort>8484</NewExternalPort><NewProtocol>TCP</NewProtocol>",
			"NewInternalPort=8484 NewInternalClient=192.168.1.10 NewEnabled=1 NewPortMappingDescription=SlipStream atlas NewLeaseDuration=3600", ""},
		{"its delete", "atlas", "DeletePortMapping", "<NewRemoteHost></NewRemoteHost><NewExternalPort>8484</NewExternalPort><NewProtocol>TCP</NewProtocol>", "", ""},
		{"IGD:2's WAN", "nuc", "GetExternalIPAddress", "", "NewExternalIPAddress=203.0.113.90", "IPConn2"},
		{"the IPv6 firewall", "nuc", "GetFirewallStatus", "", "FirewallEnabled=1 InboundPinholeAllowed=1", "IP6FCtl"},
		{"an IPv6 firewall that lets no pinhole in", "mac", "GetFirewallStatus", "", "FirewallEnabled=1 InboundPinholeAllowed=0", "IP6FCtl"},
		{"a pinhole where none may open", "mac", "AddPinhole", pinhole("2001:db8:6::20", 32400), "error 703", "IP6FCtl"},
		{"a pinhole below port 1024", "nuc", "AddPinhole", pinhole("2001:db8:2::20", 80), "error 606", "IP6FCtl"},
		{"a pinhole", "nuc", "AddPinhole", pinhole("2001:db8:2::20", 32400), "UniqueID=1", "IP6FCtl"},
		{"the same pinhole again", "nuc", "AddPinhole", pinhole("2001:db8:2::20", 32400), "UniqueID=1", "IP6FCtl"},
		{"a pinhole isn't a forward", "nuc", "GetGenericPortMappingEntry", "<NewPortMappingIndex>0</NewPortMappingIndex>", "error 713", "IPConn2"},
		{"its renewal", "nuc", "UpdatePinhole", "<UniqueID>1</UniqueID><NewLeaseTime>7200</NewLeaseTime>", "", "IP6FCtl"},
		{"its delete", "nuc", "DeletePinhole", "<UniqueID>1</UniqueID>", "", "IP6FCtl"},
		{"a renewal of a pinhole the router doesn't hold", "nuc", "UpdatePinhole", "<UniqueID>1</UniqueID><NewLeaseTime>7200</NewLeaseTime>", "error 704", "IP6FCtl"},
	} {
		services := []string{"IPConn", "PPPConn"}
		if c.service != "" {
			services = []string{c.service}
		}
		for _, service := range services {
			listing := strings.HasPrefix(c.action, "GetGeneric") || strings.HasPrefix(c.action, "GetSpecific")
			if service == "PPPConn" && !listing {
				continue
			}
			if got := soap(t, srv.igd.From(t, c.origin), service, c.action, c.args); got != c.want {
				t.Errorf("%s: %s %s from %s = %q, want %q", c.name, service, c.action, c.origin, got, c.want)
			}
		}
	}
	for _, c := range []struct {
		origin, path string
		want         int
	}{
		{"den", "/rootDesc.xml", http.StatusNotFound},
		{"atlas", "/rootDesc2.xml", http.StatusNotFound},
		{"nuc", "/rootDesc.xml", http.StatusNotFound},
		{"nuc", "/rootDesc2.xml", http.StatusOK},
	} {
		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://gateway-igd"+c.path, http.NoBody)
		if err != nil {
			t.Fatal(err)
		}
		res, err := srv.igd.From(t, c.origin).Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = res.Body.Close()
		if res.StatusCode != c.want {
			t.Errorf("%s's router serves %s with %d, want %d", c.origin, c.path, res.StatusCode, c.want)
		}
	}
}

// pinhole is AddPinhole's arguments for TCP to addr on port.
func pinhole(addr string, port int) string {
	return fmt.Sprintf("<RemoteHost></RemoteHost><RemotePort>0</RemotePort><InternalClient>%s</InternalClient><InternalPort>%d</InternalPort><Protocol>6</Protocol><LeaseTime>7200</LeaseTime>", addr, port)
}

// add is AddPortMapping's arguments for port 8484 with lease.
func add(lease int) string {
	return fmt.Sprintf("<NewRemoteHost></NewRemoteHost><NewExternalPort>8484</NewExternalPort><NewProtocol>TCP</NewProtocol><NewInternalPort>8484</NewInternalPort>"+
		"<NewInternalClient>192.168.1.10</NewInternalClient><NewEnabled>1</NewEnabled><NewPortMappingDescription>SlipStream atlas</NewPortMappingDescription><NewLeaseDuration>%d</NewLeaseDuration>", lease)
}

var (
	outArg = regexp.MustCompile(`<(\w+)>([^<]*)</\w+>`)
	code   = regexp.MustCompile(`<errorCode>(\d+)</errorCode>`)
)

// soap posts action to the IGD's service and describes the answer: its out
// arguments in order, or the UPnP error code.
func soap(t *testing.T, client *http.Client, service, action, args string) string {
	t.Helper()
	urn := map[string]string{
		"IPConn": "urn:schemas-upnp-org:service:WANIPConnection:1", "PPPConn": "urn:schemas-upnp-org:service:WANPPPConnection:1",
		"IPConn2": "urn:schemas-upnp-org:service:WANIPConnection:2", "IP6FCtl": "urn:schemas-upnp-org:service:WANIPv6FirewallControl:1",
	}[service]
	body := `<?xml version="1.0"?><s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/"><s:Body><u:` + action + ` xmlns:u="` + urn + `">` + args + `</u:` + action + `></s:Body></s:Envelope>`
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, "http://gateway-igd/ctl/"+service, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("SOAPAction", `"`+urn+"#"+action+`"`)
	res, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	out, _ := io.ReadAll(res.Body)
	if m := code.FindSubmatch(out); m != nil {
		return "error " + string(m[1])
	}
	var parts []string
	for _, m := range outArg.FindAllSubmatch(out, -1) {
		parts = append(parts, string(m[1])+"="+string(m[2]))
	}
	return strings.Join(parts, " ")
}

func TestTheNetworkCueRewritesTheScriptsItChanges(t *testing.T) {
	srv := serve(t)
	read := func(node string) script.File {
		f, err := script.Read(gateway.ScriptPath(srv.udp.Dir, node))
		if err != nil {
			t.Fatal(err)
		}
		return f
	}
	if f := read("atlas"); f.Egress != "eth0" || f.Gateway != netip.MustParseAddr("192.168.1.1") || f.Gateway6 != netip.MustParseAddr("fe80::1") || len(f.Links) != len(nodes)-1 {
		t.Fatalf("atlas's script = %+v, want eth0 by 192.168.1.1 and fe80::1 with a link per other Node", f)
	}
	if f := read("seedbox"); f.Gateway.IsValid() || f.Gateway6.IsValid() || f.Interfaces[0].Addresses[0].Prefix != netip.MustParsePrefix("192.0.2.44/24") {
		t.Fatalf("seedbox's script = %+v, want its site's address and no router", f)
	}
	for _, c := range []struct {
		change map[string]string
		nodes  string
		check  func(script.File) bool
	}{
		{map[string]string{"node": "atlas", "rotate": "temporary"}, "[atlas]", func(f script.File) bool {
			stable, temporary := f.Interfaces[0].Addresses[1], f.Interfaces[0].Addresses[2]
			return stable.Prefix.Addr() == atlas6 && temporary.Temporary && temporary.Prefix.Addr() != netip.MustParseAddr("2001:db8:1::abcd") &&
				netip.MustParsePrefix("2001:db8:1::/64").Contains(temporary.Prefix.Addr())
		}},
		{map[string]string{"site": "home", "prefix6": "2001:db8:8::/64"}, "[atlas]", func(f script.File) bool {
			return f.Interfaces[0].Addresses[1].Prefix == netip.MustParsePrefix("2001:db8:8::20/64")
		}},
		{map[string]string{"site": "home", "prefix6": "none"}, "[atlas]", func(f script.File) bool {
			return len(f.Interfaces[0].Addresses) == 1 && !f.Gateway6.IsValid()
		}},
		{map[string]string{"node": "atlas", "service": "plex", "family": "ipv6", "firewall": "blocks"}, "[atlas]", func(f script.File) bool {
			return slices.Equal(f.Firewall, []script.Rule{{Port: 32400, Family: script.IPv6, Policy: script.Blocks}})
		}},
		{map[string]string{"node": "atlas", "bind": "local"}, "[atlas]", func(f script.File) bool { return f.Bind == script.BindLocal }},
		{map[string]string{"site": "home", "wan": "203.0.113.10"}, "[]", func(script.File) bool { return true }},
	} {
		got := srv.udp.Cue(t, gateway.Network.Name, c.change)
		nodes, _ := got.(map[string][]string)
		if fmt.Sprint(nodes["nodes"]) != c.nodes || !c.check(read("atlas")) {
			t.Errorf("cue %v changed %v and left atlas's script %+v", c.change, got, read("atlas"))
		}
	}
	if got := exchange(t, srv.udp.Sockets["atlas"], []byte{0, 0}); got != "nat-pmp result=0 wan=203.0.113.10" {
		t.Errorf("after a WAN change the router reads %s, want the new WAN", got)
	}

	exchange(t, srv.udp.Sockets["atlas"], mapTCP())
	soap(t, srv.igd.From(t, "nuc"), "IP6FCtl", "AddPinhole", pinhole("2001:db8:2::20", 32400))
	for _, site := range []string{"home", "igd2"} {
		if got := srv.udp.Cue(t, gateway.Network.Name, map[string]string{"site": site, "router": "restart"}); fmt.Sprint(got) != "map[nodes:[]]" {
			t.Errorf("restarting %s's router changed %v, want no script", site, got)
		}
	}
	if got := soap(t, srv.igd.From(t, "atlas"), "IPConn", "GetSpecificPortMappingEntry", "<NewRemoteHost></NewRemoteHost><NewExternalPort>8484</NewExternalPort><NewProtocol>TCP</NewProtocol>"); got != "error 714" {
		t.Errorf("after a router restart the IPv4 grant answers %q, want error 714", got)
	}
	if got := soap(t, srv.igd.From(t, "nuc"), "IP6FCtl", "UpdatePinhole", "<UniqueID>1</UniqueID><NewLeaseTime>7200</NewLeaseTime>"); got != "error 704" {
		t.Errorf("after a router restart the pinhole answers %q, want error 704", got)
	}
}
