package gateway

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"strconv"
	"time"

	"github.com/jatassi/slipstream/internal/netmodel"
)

// ErrNoAnswer is a router that stayed silent, or answered what isn't the
// protocol: whether it took the request is unknown.
var ErrNoAnswer = errors.New("the router didn't respond")

// Ask is one TCP mapping asked of the router, from External on its
// internet side to Internal on this Node, by Method. An IPv6 one is a
// pinhole to Addr, asked from Addr.
type Ask struct {
	Method   netmodel.MapProtocol
	Family   netmodel.Family
	Addr     netip.Addr
	External uint16
	Internal uint16
	Lifetime time.Duration
	// Nonce is PCP's mapping nonce: a renewal or a delete names the
	// mapping by it.
	Nonce [12]byte
	// UniqueID is the IGD:2 pinhole a renewal or a delete names.
	UniqueID uint16
	// Renew asks IGD:2 to extend the pinhole UniqueID names.
	Renew bool
	// Description names a UPnP entry, which is how a Node knows its own
	// entries when it lost its record of them.
	Description string
}

// AnswerKind is how a router answered a mapping: it granted it, refused
// it, or asked to be asked again later.
type AnswerKind uint8

const (
	Granted AnswerKind = iota + 1
	Refused
	Retry
)

// Answer is a router's answer to Map, read from its protocol's codes.
type Answer struct {
	Kind     AnswerKind
	External uint16
	// ExternalAddr is the address a PCP grant assigned.
	ExternalAddr netip.Addr
	// Lifetime is the grant's; 0 is a permanent lease (UPnP 725).
	Lifetime time.Duration
	Refused  netmodel.MapRefusal
	// After is how long a Retry asks SlipStream to wait.
	After    time.Duration
	UniqueID uint16
	// Epoch is the PCP server's, zero for another protocol.
	Epoch Epoch
	// Code is the router's own code, for the log.
	Code int
}

// Toward is the IPv4 router at its PCP and NAT-PMP address at, with this
// Node's address toward it: reached by unicast, as At, or else as
// Discovered.
func (c *Client) Toward(ctx context.Context, at netip.AddrPort, unicast bool) (Target, error) {
	conn, err := c.Net.DialUDP(ctx, at)
	if err != nil {
		return Target{}, fmt.Errorf("open a socket to the router: %w", err)
	}
	local := addrOf(conn.LocalAddr())
	_ = conn.Close()
	if unicast {
		return At(at, local), nil
	}
	return Discovered(at.Addr(), local), nil
}

// Map asks the router for a. A grant on another external port is deleted
// at once and answers a refusal, OtherPort. A UPnP router that takes only
// permanent entries (725) is asked again for one, which answers a
// Lifetime of 0, and an IGD:2 renewal of a pinhole the router forgot
// (704) asks for it again. ErrNoAnswer leaves whether the router took it
// unknown.
func (c *Client) Map(ctx context.Context, gw Target, a Ask) (Answer, error) {
	var got Answer
	var err error
	switch a.Method {
	case netmodel.MapPCP:
		got, err = c.pcpMap(ctx, gw, a, seconds(a.Lifetime))
	case netmodel.MapNATPMP:
		got, err = c.natPMPMap(ctx, gw, a, seconds(a.Lifetime))
	case netmodel.MapUPnP:
		got, err = c.upnpMap(ctx, gw, a)
	case netmodel.MapIGD2Pinhole:
		return c.pinhole(ctx, gw, a)
	}
	if err != nil || got.Kind != Granted || got.External == a.External {
		return got, err
	}
	if err := c.Unmap(ctx, gw, a); err != nil {
		return Answer{}, err
	}
	return Answer{Kind: Refused, Refused: netmodel.OtherPort, Epoch: got.Epoch, Code: got.Code}, nil
}

// Unmap deletes the mapping a asked for. A router with no such mapping
// already holds what Unmap wants.
func (c *Client) Unmap(ctx context.Context, gw Target, a Ask) error {
	var got Answer
	var err error
	switch a.Method {
	case netmodel.MapPCP:
		got, err = c.pcpMap(ctx, gw, Ask{Method: a.Method, Family: a.Family, Addr: a.Addr, Internal: a.Internal, Nonce: a.Nonce}, 0)
	case netmodel.MapNATPMP:
		got, err = c.natPMPMap(ctx, gw, Ask{Method: a.Method, Internal: a.Internal}, 0)
	case netmodel.MapUPnP:
		return c.upnpUnmap(ctx, gw, a)
	case netmodel.MapIGD2Pinhole:
		return c.unpinhole(ctx, gw, a)
	}
	if err != nil {
		return err
	}
	if got.Kind != Granted {
		return fmt.Errorf("the router refused to delete port %d's mapping with code %d", a.External, got.Code)
	}
	return nil
}

func seconds(d time.Duration) uint32 { return uint32(d / time.Second) } //nolint:gosec // G115: a lifetime asked is hours, far below 136 years

// socket is a UDP socket to at from from, unbound when from is zero.
func (c *Client) socket(ctx context.Context, from netip.Addr, at netip.AddrPort) (net.Conn, error) {
	if from.IsValid() {
		return c.Net.DialUDPFrom(ctx, from, at)
	}
	return c.Net.DialUDP(ctx, at)
}

// exchangeFrom is exchange from from, unbound when it is zero, with a
// request that names the socket's address, as PCP's does.
func (c *Client) exchangeFrom(ctx context.Context, at netip.AddrPort, from netip.Addr, build func(local netip.Addr) []byte) ([]byte, error) {
	conn, err := c.socket(ctx, from, at)
	if err != nil {
		return nil, fmt.Errorf("open a socket to the router: %w", err)
	}
	defer func() { _ = conn.Close() }()
	if _, err := conn.Write(build(addrOf(conn.LocalAddr()))); err != nil {
		return nil, nil
	}
	deadline := time.Now().Add(c.Timings.Exchange)
	if d, ok := ctx.Deadline(); ok && d.Before(deadline) {
		deadline = d
	}
	_ = conn.SetReadDeadline(deadline)
	buf := make([]byte, 1100)
	n, err := conn.Read(buf)
	if err != nil {
		return nil, nil
	}
	return buf[:n], nil
}

// PCP's MAP, RFC 6887 section 11.
const (
	pcpMapOp     = 1
	pcpTCP       = 6
	pcpHeaderLen = 24
	pcpMapLen    = 36
)

// PCP's result codes, RFC 6887 section 7.4.
const (
	pcpSuccess         = 0
	pcpNotAuthorized   = 2
	pcpNetworkFailure  = 7
	pcpNoResources     = 8
	pcpAddressMismatch = 12
)

// pcpAnswers is what each PCP result code answers. A code it lacks is a
// refusal SlipStream can't act on.
var pcpAnswers = map[byte]Answer{
	pcpSuccess:         {Kind: Granted},
	pcpNotAuthorized:   {Kind: Refused, Refused: netmodel.NotAuthorized},
	pcpNetworkFailure:  {Kind: Retry},
	pcpNoResources:     {Kind: Retry},
	pcpAddressMismatch: {Kind: Refused, Refused: netmodel.AddressMismatch},
}

// pcpAnswer reads a MAP answer's result code and lifetime: a grant's
// lifetime, or for a Retry how long to wait.
func pcpAnswer(code byte, lifetime time.Duration) Answer {
	out, ok := pcpAnswers[code]
	if !ok {
		out = Answer{Kind: Refused, Refused: netmodel.NoAnswer}
	}
	out.Code = int(code)
	switch out.Kind {
	case Granted:
		out.Lifetime = lifetime
	case Retry:
		out.After = lifetime
	case Refused:
	}
	return out
}

// pcpMap sends MAP for a, from a.Addr over IPv6, suggesting any external
// address of a's family.
func (c *Client) pcpMap(ctx context.Context, gw Target, a Ask, lifetime uint32) (Answer, error) {
	suggested := netip.IPv4Unspecified().As16()
	if a.Family == netmodel.IPv6 {
		suggested = netip.IPv6Unspecified().As16()
	}
	reply, err := c.exchangeFrom(ctx, gw.PCP, a.Addr, func(local netip.Addr) []byte {
		req := make([]byte, pcpHeaderLen+pcpMapLen)
		req[0], req[1] = pcpVersion, pcpMapOp
		binary.BigEndian.PutUint32(req[4:], lifetime)
		client := local.As16()
		copy(req[8:], client[:])
		data := req[pcpHeaderLen:]
		copy(data, a.Nonce[:])
		data[12] = pcpTCP
		binary.BigEndian.PutUint16(data[16:], a.Internal)
		binary.BigEndian.PutUint16(data[18:], a.External)
		copy(data[20:], suggested[:])
		return req
	})
	if err != nil {
		return Answer{}, err
	}
	if len(reply) < pcpHeaderLen+pcpMapLen || reply[0] != pcpVersion || reply[1] != 0x80|pcpMapOp || [12]byte(reply[pcpHeaderLen:]) != a.Nonce {
		return Answer{}, ErrNoAnswer
	}
	out := pcpAnswer(reply[3], time.Duration(binary.BigEndian.Uint32(reply[4:]))*time.Second)
	out.Epoch = epochOf(reply)
	if out.Kind == Granted {
		data := reply[pcpHeaderLen:]
		out.External = binary.BigEndian.Uint16(data[18:])
		if ext := netip.AddrFrom16([16]byte(data[20:36])).Unmap(); !ext.IsUnspecified() {
			out.ExternalAddr = ext
		}
	}
	return out, nil
}

// NAT-PMP's TCP mapping, RFC 6886 section 3.3.
const (
	natPMPMapTCP        = 2
	natPMPNotAuthorized = 2
)

func (c *Client) natPMPMap(ctx context.Context, gw Target, a Ask, lifetime uint32) (Answer, error) {
	req := make([]byte, 12)
	req[1] = natPMPMapTCP
	binary.BigEndian.PutUint16(req[4:], a.Internal)
	binary.BigEndian.PutUint16(req[6:], a.External)
	binary.BigEndian.PutUint32(req[8:], lifetime)
	reply, err := c.exchange(ctx, gw.PCP, req)
	if err != nil {
		return Answer{}, err
	}
	if len(reply) < 16 || reply[0] != natPMPVersion || reply[1] != 128+natPMPMapTCP || binary.BigEndian.Uint16(reply[8:]) != a.Internal {
		return Answer{}, ErrNoAnswer
	}
	code := binary.BigEndian.Uint16(reply[2:])
	switch code {
	case 0:
		return Answer{Kind: Granted, External: binary.BigEndian.Uint16(reply[10:]), Lifetime: time.Duration(binary.BigEndian.Uint32(reply[12:])) * time.Second}, nil
	case natPMPNotAuthorized:
		return Answer{Kind: Refused, Refused: netmodel.NotAuthorized, Code: int(code)}, nil
	}
	return Answer{Kind: Refused, Refused: netmodel.NoAnswer, Code: int(code)}, nil
}

// UPnP's error codes, WANIPConnection:1 section 2.4.
const (
	upnpNotAuthorized = 606
	upnpNoSuchEntry   = 714
	upnpConflict      = 718
	upnpPermanentOnly = 725
)

// control is the router's WAN connection service a mapping goes to: the
// first that answers an external address, as a router listing both
// WANIPConnection and WANPPPConnection keeps one set of entries.
func (c *Client) control(ctx context.Context, gw Target) (service, error) {
	location, err := c.search(ctx, gw, netip.Addr{}, []string{igdDevice, igd2Device}, igdTypes)
	if err != nil {
		return service{}, err
	}
	if location == nil {
		return service{}, ErrNoAnswer
	}
	services, err := c.services(ctx, c.HTTP, location, wanServices)
	if err != nil {
		return service{}, err
	}
	if len(services) == 0 {
		return service{}, ErrNoAnswer
	}
	for _, s := range services {
		if c.wan(ctx, s).IsValid() {
			return s, nil
		}
	}
	return services[0], nil
}

func (c *Client) upnpMap(ctx context.Context, gw Target, a Ask) (Answer, error) {
	s, err := c.control(ctx, gw)
	if err != nil {
		return Answer{}, err
	}
	lease := seconds(a.Lifetime)
	for {
		_, code := c.soap(ctx, s, "AddPortMapping", [][2]string{
			{"NewRemoteHost", ""}, {"NewExternalPort", strconv.Itoa(int(a.External))}, {"NewProtocol", "TCP"},
			{"NewInternalPort", strconv.Itoa(int(a.Internal))}, {"NewInternalClient", gw.Local.String()}, {"NewEnabled", "1"},
			{"NewPortMappingDescription", a.Description}, {"NewLeaseDuration", strconv.FormatUint(uint64(lease), 10)},
		})
		switch {
		case code == 0:
			return Answer{Kind: Granted, External: a.External, Lifetime: time.Duration(lease) * time.Second}, nil
		case code == upnpPermanentOnly && lease != 0:
			lease = 0
		case code == upnpNotAuthorized:
			return Answer{Kind: Refused, Refused: netmodel.NotAuthorized, Code: code}, nil
		case code == upnpConflict:
			return Answer{Kind: Refused, Refused: netmodel.OtherPort, Code: code}, nil
		case code < 0:
			return Answer{}, ErrNoAnswer
		default:
			return Answer{Kind: Refused, Refused: netmodel.NoAnswer, Code: code}, nil
		}
	}
}

func (c *Client) upnpUnmap(ctx context.Context, gw Target, a Ask) error {
	s, err := c.control(ctx, gw)
	if err != nil {
		return err
	}
	_, code := c.soap(ctx, s, "DeletePortMapping", [][2]string{
		{"NewRemoteHost", ""}, {"NewExternalPort", strconv.Itoa(int(a.External))}, {"NewProtocol", "TCP"},
	})
	switch code {
	case 0, upnpNoSuchEntry:
		return nil
	case -1:
		return ErrNoAnswer
	}
	return fmt.Errorf("the router refused to delete port %d's mapping with UPnP error %d", a.External, code)
}
