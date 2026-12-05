package gateway

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"strconv"
	"time"

	"github.com/jatassi/slipstream/internal/netmodel"
)

// IGD:2's IPv6 firewall, WANIPv6FirewallControl:1. A router such as
// miniupnpd opens a pinhole only to the address the request came from, so
// every request to it leaves from the pinhole's address.
const firewallService = "urn:schemas-upnp-org:service:WANIPv6FirewallControl:1"

// WANIPv6FirewallControl:1's error codes.
const (
	igd2NotAuthorized    = 606
	igd2SpaceExhausted   = 701
	igd2InboundForbidden = 703
	igd2NoSuchEntry      = 704
)

// igd2Refusals are the errors that refuse a pinhole for good; any other
// is a refusal SlipStream can't act on.
var igd2Refusals = map[int]netmodel.MapRefusal{
	igd2NotAuthorized:    netmodel.NotAuthorized,
	igd2SpaceExhausted:   netmodel.NotAuthorized,
	igd2InboundForbidden: netmodel.NotAuthorized,
}

// maxLease is the longest pinhole lease IGD:2 takes, in seconds.
const maxLease = 86400

// firewall is the router's WANIPv6FirewallControl service, found by an
// SSDP search from from and reached through a client bound to it.
func (c *Client) firewall(ctx context.Context, gw Target, from netip.Addr) (service, error) {
	location, err := c.search(ctx, gw, from, []string{firewallService}, []string{firewallService, igd2Device})
	if err != nil {
		return service{}, err
	}
	if location == nil {
		return service{}, ErrNoAnswer
	}
	services, err := c.services(ctx, c.httpFrom(from), location, []string{firewallService})
	if err != nil || len(services) == 0 {
		return service{}, ErrNoAnswer
	}
	return services[0], nil
}

// httpFrom is a client whose connections leave from local, one per
// request.
func (c *Client) httpFrom(local netip.Addr) *http.Client {
	return &http.Client{Transport: &http.Transport{
		DisableKeepAlives: true,
		DialContext: func(ctx context.Context, _, addr string) (net.Conn, error) {
			at, err := netip.ParseAddrPort(addr)
			if err != nil {
				return nil, fmt.Errorf("read the router's address %s: %w", addr, err)
			}
			return c.Net.DialTCPFrom(ctx, local, at)
		},
	}}
}

// pinhole opens a's pinhole, or with Renew extends it; a router that
// forgot it (704) is asked to open it again.
func (c *Client) pinhole(ctx context.Context, gw Target, a Ask) (Answer, error) {
	s, err := c.firewall(ctx, gw, a.Addr)
	if err != nil {
		return Answer{}, err
	}
	lease := min(max(seconds(a.Lifetime), 1), maxLease)
	if a.Renew {
		_, code := c.soap(ctx, s, "UpdatePinhole", [][2]string{{"UniqueID", strconv.Itoa(int(a.UniqueID))}, {"NewLeaseTime", strconv.FormatUint(uint64(lease), 10)}})
		if code != igd2NoSuchEntry {
			return igd2Answer(code, a, a.UniqueID, lease)
		}
	}
	args, code := c.soap(ctx, s, "AddPinhole", [][2]string{
		{"RemoteHost", ""}, {"RemotePort", "0"}, {"InternalClient", a.Addr.String()},
		{"InternalPort", strconv.Itoa(int(a.Internal))}, {"Protocol", strconv.Itoa(pcpTCP)}, {"LeaseTime", strconv.FormatUint(uint64(lease), 10)},
	})
	if code != 0 {
		return igd2Answer(code, a, 0, lease)
	}
	id, err := strconv.ParseUint(args["UniqueID"], 10, 16)
	if err != nil {
		return Answer{}, ErrNoAnswer
	}
	return igd2Answer(0, a, uint16(id), lease)
}

// igd2Answer reads an IGD:2 action's code: 0 grants pinhole id for lease
// seconds, and a code that isn't SOAP is no answer.
func igd2Answer(code int, a Ask, id uint16, lease uint32) (Answer, error) {
	switch {
	case code < 0:
		return Answer{}, ErrNoAnswer
	case code == 0:
		return Answer{Kind: Granted, External: a.External, Lifetime: time.Duration(lease) * time.Second, UniqueID: id}, nil
	}
	refused, ok := igd2Refusals[code]
	if !ok {
		refused = netmodel.NoAnswer
	}
	return Answer{Kind: Refused, Refused: refused, Code: code}, nil
}

// unpinhole deletes a's pinhole. A router that has no such pinhole
// already holds what it wants.
func (c *Client) unpinhole(ctx context.Context, gw Target, a Ask) error {
	s, err := c.firewall(ctx, gw, a.Addr)
	if err != nil {
		return err
	}
	_, code := c.soap(ctx, s, "DeletePinhole", [][2]string{{"UniqueID", strconv.Itoa(int(a.UniqueID))}})
	switch code {
	case 0, igd2NoSuchEntry:
		return nil
	case -1:
		return ErrNoAnswer
	}
	return fmt.Errorf("the router refused to delete the pinhole for port %d with UPnP error %d", a.Internal, code)
}
