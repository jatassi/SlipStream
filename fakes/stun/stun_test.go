package stun_test

import (
	"encoding/json"
	"net"
	"net/netip"
	"slices"
	"testing"
	"time"

	"github.com/pion/stun/v4"

	"github.com/jatassi/slipstream/fakes/events"
	"github.com/jatassi/slipstream/fakes/fake"
	"github.com/jatassi/slipstream/fakes/fake/faketest"
	"github.com/jatassi/slipstream/fakes/scenario"
	fakestun "github.com/jatassi/slipstream/fakes/stun"
	"github.com/jatassi/slipstream/internal/netfacts/script"
)

func sites() scenario.Scenario {
	return scenario.Scenario{
		Name: "stun",
		Nodes: []scenario.Node{
			{Name: "atlas", Setup: scenario.SetupController, Site: "home"},
			{Name: "seedbox", Setup: scenario.SetupJoin, Site: "ams"},
			{Name: "den", Setup: scenario.SetupJoin, Site: "cell"},
			{Name: "ula", Setup: scenario.SetupJoin, Site: "nptv6"},
			{Name: "nat", Setup: scenario.SetupJoin, Site: "nat66"},
			{Name: "isp", Setup: scenario.SetupJoin, Site: "upstream"},
		},
		Network: &scenario.Network{Sites: []scenario.Site{
			{Name: "home", WAN: "public", Address: "203.0.113.9", Prefix6: "2001:db8:1::/64"},
			{Name: "nptv6", WAN: "public", Address: "203.0.113.20", Prefix6: "fd00:5::/64", Translate6: "nptv6 2001:db8:5::/64"},
			{Name: "nat66", WAN: "public", Address: "203.0.113.30", Prefix6: "fd00:6::/64", Translate6: "nat66"},
			{Name: "upstream", WAN: "public", Address: "203.0.113.40", Prefix6: "2001:db8:7::/64", Translate6: "nat66-upstream"},
			{Name: "ams", WAN: "none", Address: "192.0.2.44", STUN: "varying"},
			{Name: "cell", WAN: "cgnat", Address: "203.0.113.50", Gateway: "100.64.12.7", STUN: "timeout"},
		}},
	}
}

func TestEachServerAnswersTheAddressTheSiteShows(t *testing.T) {
	s := sites()
	shared := fake.NewShared()
	origins := faketest.WithOrigins("atlas", "seedbox", "den", "ula", "nat", "isp", events.World)
	first := faketest.UDP(t, fakestun.Fake, s, origins, faketest.WithShared(shared))
	second := faketest.UDP(t, fakestun.Second, s, origins, faketest.WithShared(shared))
	for _, c := range []struct {
		name   string
		origin string
		second bool
		// from is the IPv6 source an enveloped request names; empty sends
		// a plain IPv4 request.
		from string
		want string
	}{
		{"a public site", "atlas", false, "", "203.0.113.9:50000"},
		{"a public site to the second server", "atlas", true, "", "203.0.113.9:50000"},
		{"a varying mapping", "seedbox", false, "", "192.0.2.44:50001"},
		{"a varying mapping to the second server", "seedbox", true, "", "192.0.2.44:51001"},
		{"a timeout", "den", false, "", ""},
		{"the world", events.World, false, "", "198.51.100.254:50000"},
		{"Global6 answers the source", "atlas", false, "[2001:db8:1::20]:40000", "[2001:db8:1::20]:40000"},
		{"NPTv6 answers the source's external form", "ula", false, "[fd00:5::23]:40000", "[2001:db8:5::23]:40000"},
		{"NAT66 at home answers another address and port", "nat", false, "[fd00:6::24]:40000", nat66},
		{"NAT66 upstream answers another address and port", "isp", false, "[2001:db8:7::25]:40000", nat66},
		{"a timeout over IPv6", "den", false, "[2001:db8:3::22]:40000", ""},
	} {
		at := first.Sockets[c.origin]
		if c.second {
			at = second.Sockets[c.origin]
		}
		got := bind(t, at, c.from)
		if c.want == nat66 && got != "" {
			from, mapped := netip.MustParseAddrPort(c.from), netip.MustParseAddrPort(got)
			if mapped.Port() != from.Port() && mapped.Addr().Is6() && !netip.PrefixFrom(from.Addr(), 64).Masked().Contains(mapped.Addr()) {
				got = nat66
			}
		}
		if got != c.want {
			t.Errorf("%s: %s asking from %q got %q, want %q", c.name, c.origin, c.from, got, c.want)
		}
	}
	var families []string
	for _, r := range first.Records(t) {
		var b fakestun.Binding
		if err := json.Unmarshal(r.Data, &b); err != nil {
			t.Fatal(err)
		}
		families = append(families, string(b.Family))
	}
	want := []string{"ipv4", "ipv4", "ipv4", "ipv4", "ipv4", "ipv4", "ipv6", "ipv6", "ipv6", "ipv6", "ipv6"}
	if !slices.Equal(families, want) {
		t.Errorf("stun-requests holds families %v, want one record per request, %v", families, want)
	}
}

// nat66 is a row's want for an answer on another port at an address
// outside the source's /64.
const nat66 = "translated, on another port"

// bind sends one Binding request to at, in an envelope from the IPv6
// source from when it names one, and answers the mapped address, empty
// when no answer comes.
func bind(t *testing.T, at netip.AddrPort, from string) string {
	t.Helper()
	conn, err := net.DialUDP("udp", nil, net.UDPAddrFromAddrPort(at))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	req := stun.MustBuild(stun.TransactionID, stun.BindingRequest, stun.Fingerprint)
	datagram := req.Raw
	if from != "" {
		datagram = append(script.Envelope(netip.MustParseAddrPort(from), netip.MustParseAddrPort("[2001:db8:ffff::3478]:3478")), req.Raw...)
	}
	if _, err := conn.Write(datagram); err != nil {
		t.Fatal(err)
	}
	_ = conn.SetReadDeadline(time.Now().Add(300 * time.Millisecond))
	buf := make([]byte, 1500)
	n, err := conn.Read(buf)
	if err != nil {
		return ""
	}
	res := &stun.Message{Raw: buf[:n]}
	var mapped stun.XORMappedAddress
	if err := res.Decode(); err != nil || res.TransactionID != req.TransactionID {
		t.Fatalf("answer %x is no response to the request", buf[:n])
	}
	if err := mapped.GetFrom(res); err != nil {
		t.Fatal(err)
	}
	return mapped.String()
}
