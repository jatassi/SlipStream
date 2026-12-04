package netfacts

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"strconv"
	"syscall"
	"time"

	"github.com/miekg/dns"
	"github.com/pion/stun/v4"

	"github.com/jatassi/slipstream/internal/netmodel"
	netv1 "github.com/jatassi/slipstream/internal/pb/slipstream/network/v1"
)

// askSTUN sends one Binding request to each server that serves IPv4. A
// literal of the other family serves only that family, so it is skipped.
// The first socket's local address is the egress.
func (n *Netfacts) askSTUN(ctx context.Context, servers []string) ([]netmodel.STUNAnswer, netip.Addr) {
	var local netip.Addr
	out := make([]netmodel.STUNAnswer, 0, len(servers))
	for _, s := range servers {
		at, other := n.stunAt(ctx, s, netmodel.IPv4)
		if other {
			continue
		}
		a := netmodel.STUNAnswer{Server: s, Err: netmodel.STUNNoAnswer}
		if at.IsValid() {
			conn, err := n.cfg.Env.Net.DialUDP(ctx, at)
			if err == nil {
				var from netip.AddrPort
				a.Mapped, from, a.Err = n.bind(ctx, conn)
				if !local.IsValid() {
					local = from.Addr().Unmap()
				}
			}
		}
		out = append(out, a)
	}
	return out, local
}

// askSTUN6 sends one Binding request to each server that serves IPv6 from
// each of sources, or one unbound while sources is nil. A server with no
// IPv6 address is skipped.
func (n *Netfacts) askSTUN6(ctx context.Context, servers []string, sources []netip.Addr) []netmodel.STUN6Answer {
	from := sources
	if from == nil {
		from = []netip.Addr{{}}
	}
	var out []netmodel.STUN6Answer
	for _, s := range servers {
		at, _ := n.stunAt(ctx, s, netmodel.IPv6)
		if !at.IsValid() {
			continue
		}
		for _, src := range from {
			a := netmodel.STUN6Answer{Server: s, Local: netip.AddrPortFrom(src, 0), Err: netmodel.STUNNoAnswer}
			var conn net.Conn
			var err error
			if src.IsValid() {
				conn, err = n.cfg.Env.Net.DialUDPFrom(ctx, src, at)
			} else {
				conn, err = n.cfg.Env.Net.DialUDP(ctx, at)
			}
			if err == nil {
				a.Mapped, a.Local, a.Err = n.bind(ctx, conn)
			}
			out = append(out, a)
		}
	}
	return out
}

// stunAt is server's address in fam: its literal, or the first record of
// its name, zero when it has none. other is true for a literal of the
// other family.
func (n *Netfacts) stunAt(ctx context.Context, server string, fam netmodel.Family) (at netip.AddrPort, other bool) {
	host, p, err := net.SplitHostPort(server)
	if err != nil {
		return netip.AddrPort{}, false
	}
	port, err := strconv.ParseUint(p, 10, 16)
	if err != nil {
		return netip.AddrPort{}, false
	}
	if a, err := netip.ParseAddr(host); err == nil {
		if familyOf(a) != fam {
			return netip.AddrPort{}, true
		}
		return netip.AddrPortFrom(a.Unmap(), uint16(port)), false
	}
	addrs, err := n.lookup(ctx, host, fam)
	if err != nil || len(addrs) == 0 {
		return netip.AddrPort{}, false
	}
	return netip.AddrPortFrom(addrs[0], uint16(port)), false
}

// lookup is host's addresses in fam, through the resolver entry, or the
// OS resolver while the entry is empty.
func (n *Netfacts) lookup(ctx context.Context, host string, fam netmodel.Family) ([]netip.Addr, error) {
	ctx, cancel := context.WithTimeout(ctx, n.cfg.Timings.Resolve)
	defer cancel()
	if len(n.cfg.Endpoints.Resolver) == 0 {
		all, err := n.cfg.Env.Lookup(ctx, host)
		var out []netip.Addr
		for _, a := range all {
			if familyOf(a) == fam {
				out = append(out, a.Unmap())
			}
		}
		return out, err
	}
	at, err := netip.ParseAddrPort(n.cfg.Endpoints.Resolver[0].String())
	if err != nil {
		return nil, fmt.Errorf("the resolver entry: %w", err)
	}
	rrs, e := n.query(ctx, at, host, map[netmodel.Family]uint16{netmodel.IPv4: dns.TypeA, netmodel.IPv6: dns.TypeAAAA}[fam])
	if e != netv1.DNSError_DNS_ERROR_UNSPECIFIED {
		return nil, fmt.Errorf("look up %s: %v", host, e)
	}
	var out []netip.Addr
	for _, rr := range rrs {
		var ip net.IP
		switch rr := rr.(type) {
		case *dns.A:
			ip = rr.A
		case *dns.AAAA:
			ip = rr.AAAA
		}
		if a, ok := netip.AddrFromSlice(ip); ok && familyOf(a) == fam {
			out = append(out, a.Unmap())
		}
	}
	return out, nil
}

func familyOf(a netip.Addr) netmodel.Family {
	if a.Unmap().Is4() {
		return netmodel.IPv4
	}
	return netmodel.IPv6
}

// bind sends one Binding request on conn and answers the mapped address,
// conn's local address, and why there is no answer. It closes conn.
func (n *Netfacts) bind(ctx context.Context, conn net.Conn) (mapped, local netip.AddrPort, _ netmodel.STUNError) {
	defer func() { _ = conn.Close() }()
	local = netip.MustParseAddrPort(conn.LocalAddr().String())
	req, err := stun.Build(stun.TransactionID, stun.BindingRequest, stun.Fingerprint)
	if err != nil {
		return netip.AddrPort{}, local, netmodel.STUNNoAnswer
	}
	if _, err := conn.Write(req.Raw); err != nil {
		return netip.AddrPort{}, local, stunError(err)
	}
	deadline := time.Now().Add(n.cfg.Timings.STUN)
	if d, ok := ctx.Deadline(); ok && d.Before(deadline) {
		deadline = d
	}
	_ = conn.SetReadDeadline(deadline)
	buf := make([]byte, 1500)
	for {
		size, err := conn.Read(buf)
		if err != nil {
			return netip.AddrPort{}, local, stunError(err)
		}
		res := &stun.Message{Raw: buf[:size]}
		if res.Decode() != nil || res.TransactionID != req.TransactionID || res.Type != stun.BindingSuccess {
			continue
		}
		var xor stun.XORMappedAddress
		if xor.GetFrom(res) != nil {
			return netip.AddrPort{}, local, netmodel.STUNNoAnswer
		}
		addr, _ := netip.AddrFromSlice(xor.IP)
		return netip.AddrPortFrom(addr.Unmap(), uint16(xor.Port)), local, netmodel.STUNNone //nolint:gosec // G115: a STUN port is 16 bits
	}
}

func stunError(err error) netmodel.STUNError {
	var timeout interface{ Timeout() bool }
	switch {
	case errors.Is(err, syscall.ECONNREFUSED):
		return netmodel.STUNRefused
	case errors.As(err, &timeout) && timeout.Timeout():
		return netmodel.STUNTimeout
	}
	return netmodel.STUNNoAnswer
}
