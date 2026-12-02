package dns_test

import (
	"fmt"
	"testing"

	"github.com/miekg/dns"

	fakedns "github.com/jatassi/slipstream/fakes/dns"
	"github.com/jatassi/slipstream/fakes/fake/faketest"
	"github.com/jatassi/slipstream/fakes/scenario"
)

func dnsScenario() scenario.Scenario {
	return scenario.Scenario{
		Name: "dns",
		Nodes: []scenario.Node{
			{Name: "atlas", Setup: scenario.SetupController, Site: "home"},
			{Name: "seedbox", Setup: scenario.SetupJoin, Site: "ams"},
		},
		Network: &scenario.Network{
			Sites: []scenario.Site{
				{Name: "home", WAN: "public", Address: "203.0.113.9", Resolver: "split"},
				{Name: "ams", WAN: "none", Address: "192.0.2.44"},
			},
			DNS: []scenario.Record{
				{Name: "plex.home.localhost", A: []string{"203.0.113.9"}, AAAA: []string{"2001:db8:1::20"}, Home: []string{"192.168.1.10"}},
				{Name: "stale.home.localhost", A: []string{"203.0.113.200"}, AAAA: []string{"2001:db8:9::20"}},
				{Name: "private.home.localhost", A: []string{"192.168.1.20"}, AAAA: []string{"fd72::20"}},
				{Name: "gone.home.localhost", A: []string{"203.0.113.9"}, Answer: "nxdomain"},
				{Name: "broken.home.localhost", A: []string{"203.0.113.9"}, Answer: "servfail"},
				{Name: "v4.home.localhost", A: []string{"203.0.113.9"}, AAAA: []string{"2001:db8:1::20"}, Answer: "aaaa-servfail"},
				{Name: "relay.home.localhost", A: []string{"192.0.2.44"}, TTL: 300},
				{Name: "home.localhost", CAA: []scenario.CAA{{Tag: "issue", Value: "letsencrypt.org"}, {Tag: "iodef", Value: "mailto:admin@home.localhost"}}},
			},
		},
	}
}

func TestEachSiteResolvesTheScenarioRecords(t *testing.T) {
	srv := faketest.UDP(t, fakedns.Fake, dnsScenario(), faketest.WithOrigins("atlas", "seedbox"))
	for _, c := range []struct {
		origin, name string
		qtype        uint16
		want         string
	}{
		{"seedbox", "plex.home.localhost.", dns.TypeA, "NOERROR [203.0.113.9/1]"},
		{"seedbox", "plex.home.localhost.", dns.TypeAAAA, "NOERROR [2001:db8:1::20/1]"},
		{"atlas", "plex.home.localhost.", dns.TypeA, "NOERROR [192.168.1.10/1]"},
		{"atlas", "plex.home.localhost.", dns.TypeAAAA, "NOERROR []"},
		{"seedbox", "stale.home.localhost.", dns.TypeA, "NOERROR [203.0.113.200/1]"},
		{"seedbox", "stale.home.localhost.", dns.TypeAAAA, "NOERROR [2001:db8:9::20/1]"},
		{"seedbox", "private.home.localhost.", dns.TypeA, "NOERROR [192.168.1.20/1]"},
		{"seedbox", "private.home.localhost.", dns.TypeAAAA, "NOERROR [fd72::20/1]"},
		{"seedbox", "gone.home.localhost.", dns.TypeA, "NXDOMAIN []"},
		{"seedbox", "broken.home.localhost.", dns.TypeA, "SERVFAIL []"},
		{"seedbox", "v4.home.localhost.", dns.TypeA, "NOERROR [203.0.113.9/1]"},
		{"seedbox", "v4.home.localhost.", dns.TypeAAAA, "SERVFAIL []"},
		{"seedbox", "localhost.", dns.TypeAAAA, "NXDOMAIN []"},
		{"seedbox", "relay.home.localhost.", dns.TypeA, "NOERROR [192.0.2.44/300]"},
		{"seedbox", "home.localhost.", dns.TypeCAA, "NOERROR [issue letsencrypt.org/1 iodef mailto:admin@home.localhost/1]"},
		{"seedbox", "plex.home.localhost.", dns.TypeCAA, "NOERROR []"},
		{"seedbox", "gone.home.localhost.", dns.TypeCAA, "NXDOMAIN []"},
	} {
		if got := exchange(t, "udp", srv.Sockets[c.origin].String(), c.name, c.qtype); got != c.want {
			t.Errorf("%s asking %s %s = %s, want %s", c.origin, dns.TypeToString[c.qtype], c.name, got, c.want)
		}
	}
}

// Pebble's VA asks over TCP and connects where the A answer points, so
// a name on a Node's own address answers the loopback, where the CA's
// validation front reaches that Node's relay.
func TestTheValidationResolverAnswersEachNodesNameWithTheLoopback(t *testing.T) {
	srv := faketest.Loopback(t, fakedns.TCP, dnsScenario())
	for _, c := range []struct {
		name  string
		qtype uint16
		want  string
	}{
		{"relay.home.localhost.", dns.TypeA, "NOERROR [127.0.0.1/300]"},
		{"relay.home.localhost.", dns.TypeAAAA, "NOERROR []"},
		{"plex.home.localhost.", dns.TypeA, "NOERROR [203.0.113.9/1]"},
		{"plex.home.localhost.", dns.TypeAAAA, "NOERROR []"},
		{"gone.home.localhost.", dns.TypeA, "NXDOMAIN []"},
	} {
		if got := exchange(t, "tcp", srv.Address.AddrPort.String(), c.name, c.qtype); got != c.want {
			t.Errorf("asking %s %s over TCP = %s, want %s", dns.TypeToString[c.qtype], c.name, got, c.want)
		}
	}
}

// exchange asks at over network and answers the rcode and each answer's
// value and TTL.
func exchange(t *testing.T, network, at, name string, qtype uint16) string {
	t.Helper()
	res, _, err := (&dns.Client{Net: network}).Exchange(new(dns.Msg).SetQuestion(name, qtype), at)
	if err != nil {
		t.Fatal(err)
	}
	var answers []string
	for _, rr := range res.Answer {
		var v string
		switch rr := rr.(type) {
		case *dns.A:
			v = rr.A.String()
		case *dns.AAAA:
			v = rr.AAAA.String()
		case *dns.CAA:
			v = rr.Tag + " " + rr.Value
		}
		answers = append(answers, fmt.Sprintf("%s/%d", v, rr.Header().Ttl))
	}
	return fmt.Sprintf("%s %v", dns.RcodeToString[res.Rcode], answers)
}
