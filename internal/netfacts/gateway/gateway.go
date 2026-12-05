// Package gateway is a Node's client of its routers, for S51 (Reachability
// diagnostic) and S60 (IPv6 direct reach): NAT-PMP (RFC 6886), PCP (RFC
// 6887) over both families, UPnP IGD, and IGD:2's IPv6 firewall. Read and
// Read6 learn what a router speaks and write nothing.
package gateway

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"net"
	"net/http"
	"net/netip"
	"time"

	"github.com/jatassi/slipstream/internal/netmodel"
)

// Net opens the sockets the client speaks over; only internal/node binds
// them.
type Net interface {
	// DialUDP is a socket connected to raddr.
	DialUDP(ctx context.Context, raddr netip.AddrPort) (net.Conn, error)
	// DialUDPFrom is a socket connected to raddr from local, as a pinhole
	// is asked from the address it opens.
	DialUDPFrom(ctx context.Context, local netip.Addr, raddr netip.AddrPort) (net.Conn, error)
	// ListenUDP is an unconnected socket, for SSDP's multicast search.
	ListenUDP(ctx context.Context, local netip.AddrPort) (net.PacketConn, error)
	// DialTCPFrom is a connection to raddr from local, for IGDv2's SOAP.
	DialTCPFrom(ctx context.Context, local netip.Addr, raddr netip.AddrPort) (net.Conn, error)
}

type Timings struct {
	// Exchange bounds one request and its answer.
	Exchange time.Duration
	// SSDPWait is how long a multicast search waits for answers.
	SSDPWait time.Duration
}

type Client struct {
	Net     Net
	HTTP    *http.Client
	Timings Timings
}

// Target is where one family's router is: PCP and NAT-PMP share one
// address, and SSDP goes to the multicast group or, Unicast, to that
// address. An answer counts only from the router's own address.
type Target struct {
	Family    netmodel.Family
	PCP, SSDP netip.AddrPort
	Unicast   bool
	// Local is this Node's address toward the router: the one PCP names
	// over IPv4, and the one an IPv6 read leaves from.
	Local netip.Addr
}

// Discovered is the IPv4 router at gw, found from the egress route.
func Discovered(gw, local netip.Addr) Target {
	return Target{Family: netmodel.IPv4, PCP: netip.AddrPortFrom(gw, pcpPort), SSDP: netip.MustParseAddrPort("239.255.255.250:1900"), Local: local}
}

// At is the IPv4 router at an address the Node's config names, which
// every protocol shares and SSDP reaches by unicast.
func At(at netip.AddrPort, local netip.Addr) Target {
	return Target{Family: netmodel.IPv4, PCP: at, SSDP: at, Unicast: true, Local: local}
}

// Discovered6 is the IPv6 default router gw, usually link-local with its
// interface's zone, which SSDP reaches through that link's multicast
// group.
func Discovered6(gw, local netip.Addr) Target {
	ssdp := netip.AddrPortFrom(netip.MustParseAddr("ff02::c").WithZone(gw.Zone()), 1900)
	return Target{Family: netmodel.IPv6, PCP: netip.AddrPortFrom(gw, pcpPort), SSDP: ssdp, Local: local}
}

// At6 is the IPv6 router at endpoints.network.gateway6, which every
// protocol shares and SSDP reaches by unicast.
func At6(at netip.AddrPort, local netip.Addr) Target {
	return Target{Family: netmodel.IPv6, PCP: at, SSDP: at, Unicast: true, Local: local}
}

const pcpPort = 5351

// Epoch is a PCP server's epoch and when this Node saw it (RFC 6887
// section 8.5).
type Epoch struct {
	Server uint32
	At     time.Time
}

// Lost is whether the server forgot its mappings between prev and next:
// its epoch went back by more than one second, or the time it counted
// and the time this Node counted differ by more than 2 s plus a
// sixteenth. A zero prev is a first answer, which seeds.
func (prev Epoch) Lost(next Epoch) bool {
	if prev.At.IsZero() {
		return false
	}
	if int64(next.Server)+1 < int64(prev.Server) {
		return true
	}
	client := next.At.Sub(prev.At)
	server := time.Duration(int64(next.Server)-int64(prev.Server)) * time.Second
	return client+2*time.Second < server-server/16 || server+2*time.Second < client-client/16
}

// Read asks the IPv4 router at gw what it speaks, its WAN address, its
// forwards, the wanted ports' among them, and its PCP epoch, zero when it
// doesn't speak PCP. Where the router is, Addr, is the caller's to say. A
// protocol that stays silent reads No; only a failure to send is an error.
func (c *Client) Read(ctx context.Context, gw Target, wanted []uint16) (netmodel.Gateway, Epoch, error) {
	var out netmodel.Gateway
	wan, speaks, err := c.natPMPAddress(ctx, gw)
	if err != nil {
		return out, Epoch{}, err
	}
	out.Protocols.NATPMP, out.WAN = speaks, wan
	var epoch Epoch
	if out.Protocols.PCP, epoch, err = c.pcpAnnounce(ctx, gw, netip.Addr{}); err != nil {
		return out, Epoch{}, err
	}
	igd, err := c.upnp(ctx, gw, wanted)
	if err != nil {
		return out, Epoch{}, err
	}
	out.Protocols.UPnP = igd.speaks
	if !out.WAN.IsValid() {
		out.WAN = igd.wan
	}
	out.Forwards = igd.forwards
	return out, epoch, nil
}

// Read6 is what the IPv6 router answers: the pinhole protocols it speaks,
// its PCP epoch, and whether its IGD:2 firewall lets programs open
// pinholes.
type Read6 struct {
	Protocols netmodel.Protocols6
	Epoch     Epoch
	Inbound   netmodel.Tri
}

// Read6 asks the IPv6 router at gw, from gw.Local, whether it opens
// pinholes by PCP or IGD:2's WANIPv6FirewallControl, and writes nothing.
// A protocol that stays silent reads No; only a failure to send is an
// error.
func (c *Client) Read6(ctx context.Context, gw Target) (Read6, error) {
	var out Read6
	var err error
	if out.Protocols.PCP, out.Epoch, err = c.pcpAnnounce(ctx, gw, gw.Local); err != nil {
		return out, err
	}
	out.Protocols.IGD2 = netmodel.No
	fw, err := c.firewall(ctx, gw, gw.Local)
	switch {
	case errors.Is(err, ErrNoAnswer):
		return out, nil
	case err != nil:
		return out, err
	}
	args, code := c.soap(ctx, fw, "GetFirewallStatus", nil)
	if code != 0 {
		return out, nil
	}
	out.Protocols.IGD2, out.Inbound = netmodel.Yes, netmodel.No
	if args["InboundPinholeAllowed"] == "1" {
		out.Inbound = netmodel.Yes
	}
	return out, nil
}

// exchange sends req to at and answers the first reply, nil when none
// comes inside the exchange bound.
func (c *Client) exchange(ctx context.Context, at netip.AddrPort, req []byte) ([]byte, error) {
	return c.exchangeFrom(ctx, at, netip.Addr{}, func(netip.Addr) []byte { return req })
}

const (
	natPMPVersion        = 0
	natPMPNetworkFailure = 3
	pcpVersion           = 2
)

// natPMPAddress asks NAT-PMP's opcode 0. A network failure answer is a
// router that speaks it with no WAN address.
func (c *Client) natPMPAddress(ctx context.Context, gw Target) (netip.Addr, netmodel.Tri, error) {
	reply, err := c.exchange(ctx, gw.PCP, []byte{natPMPVersion, 0})
	if err != nil || len(reply) < 8 || reply[0] != natPMPVersion || reply[1] != 128 {
		return netip.Addr{}, netmodel.No, err
	}
	switch binary.BigEndian.Uint16(reply[2:]) {
	case 0:
		if len(reply) < 12 {
			return netip.Addr{}, netmodel.No, nil
		}
		wan := netip.AddrFrom4([4]byte(reply[8:12]))
		if wan.IsUnspecified() {
			wan = netip.Addr{}
		}
		return wan, netmodel.Yes, nil
	case natPMPNetworkFailure:
		return netip.Addr{}, netmodel.Yes, nil
	}
	return netip.Addr{}, netmodel.No, nil
}

// pcpAnnounce sends PCP's ANNOUNCE from from, unbound when it is zero,
// which writes nothing, and answers the server's epoch. A NAT-PMP router
// answers it with its own unsupported version.
func (c *Client) pcpAnnounce(ctx context.Context, gw Target, from netip.Addr) (netmodel.Tri, Epoch, error) {
	reply, err := c.exchangeFrom(ctx, gw.PCP, from, func(local netip.Addr) []byte {
		req := make([]byte, pcpHeaderLen)
		req[0] = pcpVersion
		client := local.As16()
		copy(req[8:], client[:])
		return req
	})
	if err != nil || len(reply) < pcpHeaderLen || reply[0] != pcpVersion || reply[1] != 0x80 {
		return netmodel.No, Epoch{}, err
	}
	return netmodel.Yes, epochOf(reply), nil
}

// epochOf is the epoch a PCP answer's header carries, seen now.
func epochOf(reply []byte) Epoch {
	return Epoch{Server: binary.BigEndian.Uint32(reply[8:]), At: time.Now()}
}

// readFrom answers the first datagram on conn from the router, nil when
// none comes by deadline.
func readFrom(conn net.PacketConn, router netip.Addr, deadline time.Time, keep func([]byte) bool) []byte {
	_ = conn.SetReadDeadline(deadline)
	buf := make([]byte, 2048)
	for {
		n, from, err := conn.ReadFrom(buf)
		if err != nil {
			return nil
		}
		if addrOf(from) == router.WithZone("").Unmap() && keep(buf[:n]) {
			return bytes.Clone(buf[:n])
		}
	}
}

// readConnected answers the first datagram on conn, connected to the
// router, that keep takes, nil when none comes by deadline.
func readConnected(conn net.Conn, deadline time.Time, keep func([]byte) bool) []byte {
	_ = conn.SetReadDeadline(deadline)
	buf := make([]byte, 2048)
	for {
		n, err := conn.Read(buf)
		if err != nil {
			return nil
		}
		if keep(buf[:n]) {
			return bytes.Clone(buf[:n])
		}
	}
}

// addrOf is a's address with no zone, which an IPv6 router's answers and
// its configured address may differ by.
func addrOf(a net.Addr) netip.Addr {
	at, _ := netip.ParseAddrPort(a.String())
	return at.Addr().Unmap().WithZone("")
}
