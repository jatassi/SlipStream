// Package dns is fake-dns: the public DNS a Node resolves an Exposure's
// name through, for S51 (Reachability diagnostic) and S52 (Relay Node).
// Fake serves miekg/dns on one UDP socket per origin, so it knows the
// asking Node's site and plays a split resolver's home answers there. It
// answers the Scenario's A, AAAA and CAA records, under .localhost, each
// with its record's TTL, with NXDOMAIN, SERVFAIL or a SERVFAIL for AAAA
// alone where a record says so, and NXDOMAIN for any other name. It holds
// no default answer, such as a ::1 AAAA. TCP is the resolver an ACME CA's
// validation asks over TCP, as Pebble's does.
package dns

import (
	"context"
	"errors"
	"net"
	"sync"

	"github.com/miekg/dns"

	"github.com/jatassi/slipstream/fakes/fake"
	"github.com/jatassi/slipstream/fakes/internal/netsite"
	"github.com/jatassi/slipstream/fakes/scenario"
	"github.com/jatassi/slipstream/internal/node"
	"github.com/jatassi/slipstream/internal/node/endpoint"
)

var Fake = fake.Spec{
	Name:   "dns",
	Scheme: "udp",
	Plays:  netsite.Plays,
	NewUDP: func(s scenario.Scenario, env fake.Env) (fake.UDPServer, error) {
		site, err := netsite.From(env, s)
		if err != nil {
			return nil, err
		}
		return &server{site: site}, nil
	},
	Endpoints: func(e *node.EndpointsBlock, at fake.Address) {
		e.Network.Resolver = endpoint.Optional{endpoint.MustParseHostPort(at.AddrPort.String())}
	},
	Online: fake.NoOnlineRun("the Fake world's public names are .localhost names on TEST-NET addresses, which no public resolver answers"),
}

// TCP answers each name whose public A record names a Node's own address
// with 127.0.0.1, where the CA's validation front forwards to that Node's
// relay, and answers no AAAA.
var TCP = fake.Spec{
	Name:      "dns-tcp",
	Scheme:    "tcp",
	Plays:     netsite.Plays,
	New:       newTCP,
	Endpoints: func(*node.EndpointsBlock, fake.Address) {},
	Online:    fake.NoOnlineRun("Let's Encrypt validates through its own resolvers, which no Fake world reaches"),
}

type server struct {
	site *netsite.Model
}

func (s *server) ServeUDP(ctx context.Context, sockets map[string]*net.UDPConn) error {
	servers := make([]*dns.Server, 0, len(sockets))
	for origin, conn := range sockets {
		servers = append(servers, &dns.Server{
			PacketConn: conn,
			Handler:    dns.HandlerFunc(func(w dns.ResponseWriter, q *dns.Msg) { s.answer(origin, w, q) }),
		})
	}
	return serve(ctx, servers)
}

func newTCP(s scenario.Scenario, env fake.Env) (fake.Server, error) {
	site, err := netsite.From(env, s)
	if err != nil {
		return nil, err
	}
	return tcp{site: site}, nil
}

type tcp struct {
	site *netsite.Model
}

func (t tcp) Serve(ctx context.Context, l net.Listener) error {
	return serve(ctx, []*dns.Server{{Listener: l, Handler: dns.HandlerFunc(t.answer)}})
}

// serve runs servers until ctx ends.
func serve(ctx context.Context, servers []*dns.Server) error {
	var wg, started sync.WaitGroup
	for _, srv := range servers {
		started.Add(1)
		srv.NotifyStartedFunc = started.Done
		wg.Go(func() { _ = srv.ActivateAndServe() })
	}
	started.Wait()
	<-ctx.Done()
	var errs []error
	for _, srv := range servers {
		errs = append(errs, srv.Shutdown())
	}
	wg.Wait()
	return errors.Join(errs...)
}

var (
	rcodes  = map[netsite.Answer]int{netsite.NoError: dns.RcodeSuccess, netsite.NXDomain: dns.RcodeNameError, netsite.ServFail: dns.RcodeServerFailure}
	queries = map[uint16]netsite.Query{dns.TypeA: netsite.QueryA, dns.TypeAAAA: netsite.QueryAAAA, dns.TypeCAA: netsite.QueryCAA}
)

func (s *server) answer(origin string, w dns.ResponseWriter, q *dns.Msg) {
	reply(w, q, func(question dns.Question) (netsite.Answered, bool) {
		query, ok := queries[question.Qtype]
		if !ok {
			return netsite.Answered{}, false
		}
		return s.site.Lookup(origin, question.Name, query), true
	})
}

func (t tcp) answer(w dns.ResponseWriter, q *dns.Msg) {
	reply(w, q, func(question dns.Question) (netsite.Answered, bool) {
		if question.Qtype != dns.TypeA {
			return netsite.Answered{}, false
		}
		return t.site.Validation(question.Name), true
	})
}

// reply answers each question of q that lookup answers.
func reply(w dns.ResponseWriter, q *dns.Msg, lookup func(dns.Question) (netsite.Answered, bool)) {
	res := new(dns.Msg).SetReply(q)
	res.Authoritative = true
	for _, question := range q.Question {
		got, ok := lookup(question)
		if !ok {
			continue
		}
		res.Rcode = rcodes[got.Answer]
		hdr := dns.RR_Header{Name: question.Name, Rrtype: question.Qtype, Class: dns.ClassINET, Ttl: got.TTL}
		for _, a := range got.Addrs {
			if a.Is4() {
				res.Answer = append(res.Answer, &dns.A{Hdr: hdr, A: a.AsSlice()})
			} else {
				res.Answer = append(res.Answer, &dns.AAAA{Hdr: hdr, AAAA: a.AsSlice()})
			}
		}
		for _, c := range got.CAA {
			res.Answer = append(res.Answer, &dns.CAA{Hdr: hdr, Tag: c.Tag, Value: c.Value})
		}
	}
	_ = w.WriteMsg(res)
}
