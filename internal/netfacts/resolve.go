package netfacts

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"strings"

	"github.com/miekg/dns"

	netv1 "github.com/jatassi/slipstream/internal/pb/slipstream/network/v1"
)

// resolve looks up host's A and AAAA records, with want_caa its CAA set,
// through the resolver entry, keeping each answer's rcode and TTL, or
// through the OS resolver with the entry empty, which tells only NXDOMAIN
// and a timeout apart from a failure and reports no TTL or CAA. An IP
// literal is its own answer.
func (n *Netfacts) resolve(ctx context.Context, req *netv1.ResolveRequest) *netv1.ResolveResponse {
	host := req.GetHost()
	if a, err := netip.ParseAddr(host); err == nil {
		if a = a.Unmap(); a.Is4() {
			return &netv1.ResolveResponse{A: [][]byte{a.AsSlice()}}
		}
		return &netv1.ResolveResponse{Aaaa: [][]byte{a.AsSlice()}}
	}
	ctx, cancel := context.WithTimeout(ctx, n.cfg.Timings.Resolve)
	defer cancel()
	if len(n.cfg.Endpoints.Resolver) == 0 {
		return n.resolveOS(ctx, host)
	}
	at, err := netip.ParseAddrPort(n.cfg.Endpoints.Resolver[0].String())
	if err != nil {
		return &netv1.ResolveResponse{ErrorA: netv1.DNSError_DNS_ERROR_NO_RESOLVER, ErrorAaaa: netv1.DNSError_DNS_ERROR_NO_RESOLVER}
	}
	out := &netv1.ResolveResponse{}
	var rrs []dns.RR
	rrs, out.ErrorA = n.query(ctx, at, host, dns.TypeA)
	for _, rr := range rrs {
		if rr, ok := rr.(*dns.A); ok {
			out.A, out.TtlA = append(out.A, rr.A.To4()), append(out.TtlA, rr.Hdr.Ttl)
		}
	}
	rrs, out.ErrorAaaa = n.query(ctx, at, host, dns.TypeAAAA)
	for _, rr := range rrs {
		if rr, ok := rr.(*dns.AAAA); ok {
			out.Aaaa, out.TtlAaaa = append(out.Aaaa, rr.AAAA.To16()), append(out.TtlAaaa, rr.Hdr.Ttl)
		}
	}
	if req.GetWantCaa() {
		out.Caa = n.caa(ctx, at, host)
	}
	return out
}

// caa is the CAA set of name or of its closest parent that has one.
func (n *Netfacts) caa(ctx context.Context, at netip.AddrPort, name string) []*netv1.Caa {
	for name = strings.TrimSuffix(name, "."); strings.Contains(name, "."); _, name, _ = strings.Cut(name, ".") {
		rrs, _ := n.query(ctx, at, name, dns.TypeCAA)
		var out []*netv1.Caa
		for _, rr := range rrs {
			if rr, ok := rr.(*dns.CAA); ok {
				out = append(out, &netv1.Caa{Tag: rr.Tag, Value: rr.Value})
			}
		}
		if len(out) > 0 {
			return out
		}
	}
	return nil
}

func (n *Netfacts) query(ctx context.Context, at netip.AddrPort, host string, qtype uint16) ([]dns.RR, netv1.DNSError) {
	conn, err := n.cfg.Env.Packets.DialUDP(ctx, at)
	if err != nil {
		return nil, netv1.DNSError_DNS_ERROR_NO_RESOLVER
	}
	defer func() { _ = conn.Close() }()
	q := new(dns.Msg).SetQuestion(dns.Fqdn(host), qtype)
	res, _, err := (&dns.Client{Timeout: n.cfg.Timings.Resolve}).ExchangeWithConnContext(ctx, q, &dns.Conn{Conn: conn})
	switch {
	case err != nil:
		return nil, netv1.DNSError_DNS_ERROR_TIMEOUT
	case res.Rcode == dns.RcodeNameError:
		return nil, netv1.DNSError_DNS_ERROR_NXDOMAIN
	case res.Rcode != dns.RcodeSuccess:
		return nil, netv1.DNSError_DNS_ERROR_SERVFAIL
	}
	return res.Answer, netv1.DNSError_DNS_ERROR_UNSPECIFIED
}

func (n *Netfacts) resolveOS(ctx context.Context, host string) *netv1.ResolveResponse {
	out := &netv1.ResolveResponse{OsResolver: true}
	addrs, err := n.cfg.Env.Lookup(ctx, host)
	if err != nil {
		e := netv1.DNSError_DNS_ERROR_SERVFAIL
		var dnsErr *net.DNSError
		switch {
		case errors.As(err, &dnsErr) && dnsErr.IsNotFound:
			e = netv1.DNSError_DNS_ERROR_NXDOMAIN
		case errors.As(err, &dnsErr) && dnsErr.IsTimeout, errors.Is(err, context.DeadlineExceeded):
			e = netv1.DNSError_DNS_ERROR_TIMEOUT
		}
		out.ErrorA, out.ErrorAaaa = e, e
		return out
	}
	for _, a := range addrs {
		if a = a.Unmap(); a.Is4() {
			out.A = append(out.A, a.AsSlice())
		} else {
			out.Aaaa = append(out.Aaaa, a.AsSlice())
		}
	}
	return out
}
