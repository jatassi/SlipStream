package netfacts_test

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/netip"
	"strings"
	"testing"

	"github.com/miekg/dns"

	fakedns "github.com/jatassi/slipstream/fakes/dns"
	"github.com/jatassi/slipstream/fakes/fake/faketest"
	"github.com/jatassi/slipstream/fakes/scenario"
	"github.com/jatassi/slipstream/internal/netfacts"
	"github.com/jatassi/slipstream/internal/node/endpoint"
	netv1 "github.com/jatassi/slipstream/internal/pb/slipstream/network/v1"
	"github.com/jatassi/slipstream/internal/storage/storagetest"
)

// A lookup keeps each record type's own answer, rcode and TTL, and on
// request the CAA set of the name or its closest parent, through the
// resolver entry, or as the OS resolver tells them with the entry empty.
// An IP literal is its own answer.
func TestResolveKeepsEachRecordsAnswer(t *testing.T) {
	s := scenario.Scenario{
		Name:  "dns",
		Nodes: []scenario.Node{{Name: "atlas", Setup: scenario.SetupController, Site: "home"}, {Name: "seedbox", Setup: scenario.SetupJoin, Site: "ams"}},
		Network: &scenario.Network{
			Sites: []scenario.Site{{Name: "home", WAN: "public", Address: "203.0.113.9", Resolver: "split"}, {Name: "ams", WAN: "none", Address: "192.0.2.44"}},
			DNS: []scenario.Record{
				{Name: "plex.home.localhost", A: []string{"203.0.113.9"}, AAAA: []string{"2001:db8:1::20"}, Home: []string{"192.168.1.10"}},
				{Name: "gone.home.localhost", A: []string{"203.0.113.9"}, Answer: "nxdomain"},
				{Name: "broken.home.localhost", A: []string{"203.0.113.9"}, Answer: "servfail"},
				{Name: "v4.home.localhost", A: []string{"203.0.113.9"}, AAAA: []string{"2001:db8:1::20"}, Answer: "aaaa-servfail"},
			},
		},
	}
	srv := faketest.UDP(t, fakedns.Fake, s, faketest.WithOrigins("atlas", "seedbox"))
	caa := caaServer(t, map[string][]dns.RR{
		"example.org.":      {&dns.CAA{Hdr: dns.RR_Header{Name: "example.org.", Rrtype: dns.TypeCAA, Class: dns.ClassINET}, Tag: "issue", Value: "letsencrypt.org"}},
		"www.example.org.":  {&dns.A{Hdr: dns.RR_Header{Name: "www.example.org.", Rrtype: dns.TypeA, Class: dns.ClassINET, Ttl: 300}, A: net.IPv4(198, 51, 100, 8)}},
		"self.example.net.": {&dns.CAA{Hdr: dns.RR_Header{Name: "self.example.net.", Rrtype: dns.TypeCAA, Class: dns.ClassINET}, Tag: "issue", Value: "digicert.com"}},
	})
	osLookup := func(_ context.Context, host string) ([]netip.Addr, error) {
		switch host {
		case "gone.example":
			return nil, &net.DNSError{Err: "no such host", Name: host, IsNotFound: true}
		case "slow.example":
			return nil, &net.DNSError{Err: "i/o timeout", Name: host, IsTimeout: true}
		case "broken.example":
			return nil, &net.DNSError{Err: "server misbehaving", Name: host}
		}
		return []netip.Addr{netip.MustParseAddr("203.0.113.9"), netip.MustParseAddr("2001:db8:1::20")}, nil
	}
	for _, c := range []struct {
		origin, host string
		caa          bool
		want         string
	}{
		{origin: "seedbox", host: "plex.home.localhost", want: "[203.0.113.9] [1] - [2001:db8:1::20] [1] -"},
		{origin: "atlas", host: "plex.home.localhost", want: "[192.168.1.10] [1] - [] [] -"},
		{origin: "seedbox", host: "gone.home.localhost", want: "[] [] nxdomain [] [] nxdomain"},
		{origin: "seedbox", host: "broken.home.localhost", want: "[] [] servfail [] [] servfail"},
		{origin: "seedbox", host: "v4.home.localhost", want: "[203.0.113.9] [1] - [] [] servfail"},
		{origin: "seedbox", host: "198.51.100.8", want: "[198.51.100.8] [] - [] [] -"},
		{origin: "seedbox", host: "2001:db8:8::8", want: "[] [] - [2001:db8:8::8] [] -"},
		{origin: "caa", host: "www.example.org", caa: true, want: "[198.51.100.8] [300] - [] [] - issue=letsencrypt.org"},
		{origin: "caa", host: "self.example.net", caa: true, want: "[] [] - [] [] - issue=digicert.com"},
		{origin: "caa", host: "www.example.org", want: "[198.51.100.8] [300] - [] [] -"},
		{host: "plex.example", want: "[203.0.113.9] [] - [2001:db8:1::20] [] - os"},
		{host: "gone.example", want: "[] [] nxdomain [] [] nxdomain os"},
		{host: "slow.example", want: "[] [] timeout [] [] timeout os"},
		{host: "broken.example", want: "[] [] servfail [] [] servfail os"},
		{host: "198.51.100.8", want: "[198.51.100.8] [] - [] [] -"},
	} {
		e := env()
		e.Lookup = osLookup
		var endpoints netfacts.Endpoints
		switch c.origin {
		case "caa":
			endpoints.Resolver = endpoint.Optional{endpoint.MustParseHostPort(caa.String())}
		case "":
		default:
			endpoints.Resolver = endpoint.Optional{endpoint.MustParseHostPort(srv.Sockets[c.origin].String())}
		}
		svc := netfacts.NewService(netfacts.New(netfacts.Config{Local: storagetest.Local(t, netfacts.Schema()), Env: e, Endpoints: endpoints, Timings: timings(), Log: slog.New(slog.DiscardHandler)}))
		res, err := svc.Resolve(t.Context(), &netv1.ResolveRequest{Host: c.host, WantCaa: c.caa})
		if err != nil {
			t.Fatal(err)
		}
		got := fmt.Sprintf("%v %v %s %v %v %s", addrs(res.GetA()), ttls(res.GetTtlA()), rcode(res.GetErrorA()), addrs(res.GetAaaa()), ttls(res.GetTtlAaaa()), rcode(res.GetErrorAaaa()))
		var b strings.Builder
		b.WriteString(got)
		for _, r := range res.GetCaa() {
			b.WriteString(" " + r.GetTag() + "=" + r.GetValue())
		}
		got = b.String()
		if res.GetOsResolver() {
			got += " os"
		}
		if got != c.want {
			t.Errorf("%s looking up %s = %s, want %s", c.origin, c.host, got, c.want)
		}
	}
}

func addrs(raw [][]byte) []netip.Addr {
	out := []netip.Addr{}
	for _, b := range raw {
		a, _ := netip.AddrFromSlice(b)
		out = append(out, a)
	}
	return out
}

func ttls(ts []uint32) []uint32 {
	if ts == nil {
		return []uint32{}
	}
	return ts
}

// caaServer answers each name's records of the asked type, and nothing
// else.
func caaServer(t *testing.T, records map[string][]dns.RR) net.Addr {
	t.Helper()
	conn, err := new(net.ListenConfig).ListenPacket(t.Context(), "udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv := &dns.Server{PacketConn: conn, Handler: dns.HandlerFunc(func(w dns.ResponseWriter, q *dns.Msg) {
		res := new(dns.Msg).SetReply(q)
		for _, rr := range records[q.Question[0].Name] {
			if rr.Header().Rrtype == q.Question[0].Qtype {
				res.Answer = append(res.Answer, rr)
			}
		}
		_ = w.WriteMsg(res)
	})}
	started := make(chan struct{})
	srv.NotifyStartedFunc = func() { close(started) }
	go func() { _ = srv.ActivateAndServe() }()
	<-started
	t.Cleanup(func() { _ = srv.Shutdown() })
	return conn.LocalAddr()
}

func rcode(e netv1.DNSError) string {
	if e == netv1.DNSError_DNS_ERROR_UNSPECIFIED {
		return "-"
	}
	return strings.ToLower(strings.TrimPrefix(e.String(), "DNS_ERROR_"))
}
