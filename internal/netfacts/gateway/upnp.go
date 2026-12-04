package gateway

import (
	"bufio"
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jatassi/slipstream/internal/netmodel"
)

const (
	igdDevice  = "urn:schemas-upnp-org:device:InternetGatewayDevice:1"
	igd2Device = "urn:schemas-upnp-org:device:InternetGatewayDevice:2"
	ipService  = "urn:schemas-upnp-org:service:WANIPConnection:1"
	ip2Service = "urn:schemas-upnp-org:service:WANIPConnection:2"
	pppService = "urn:schemas-upnp-org:service:WANPPPConnection:1"
	// descriptionLimit bounds a router's description and each SOAP answer,
	// far above any real router's few kilobytes.
	descriptionLimit = 1 << 20
)

// igdTypes are the search targets an answer may name to count as an IGD,
// and wanServices the services an IPv4 mapping goes to. An IGD:2-only
// router lists WANIPConnection:2 alone.
var (
	igdTypes    = []string{igdDevice, ipService, pppService, igd2Device, ip2Service}
	wanServices = []string{ipService, ip2Service, pppService}
)

type igdRead struct {
	speaks   netmodel.Tri
	wan      netip.Addr
	forwards []netmodel.Forward
}

// upnp searches for the router's IGD and reads its WAN address and its
// TCP forwards from every WAN connection service, deduped by external
// port, since WANIPConnection and WANPPPConnection often list the same.
func (c *Client) upnp(ctx context.Context, gw Target, wanted []uint16) (igdRead, error) {
	location, err := c.search(ctx, gw, netip.Addr{}, []string{igdDevice, igd2Device}, igdTypes)
	if err != nil || location == nil {
		return igdRead{speaks: netmodel.No}, err
	}
	services, err := c.services(ctx, c.HTTP, location, wanServices)
	if err != nil || len(services) == 0 {
		return igdRead{speaks: netmodel.No}, nil //nolint:nilerr // an IGD whose description won't load speaks nothing usable
	}
	out := igdRead{speaks: netmodel.Yes}
	seen := map[uint16]bool{}
	for _, s := range services {
		if !out.wan.IsValid() {
			out.wan = c.wan(ctx, s)
		}
		for _, f := range c.forwards(ctx, s, wanted) {
			if !seen[f.External] {
				seen[f.External] = true
				out.forwards = append(out.forwards, f)
			}
		}
	}
	return out, nil
}

// wan is the external address s answers, unset when it has none.
func (c *Client) wan(ctx context.Context, s service) netip.Addr {
	args, code := c.soap(ctx, s, "GetExternalIPAddress", nil)
	if code != 0 {
		return netip.Addr{}
	}
	a, err := netip.ParseAddr(args["NewExternalIPAddress"])
	if err != nil || a.IsUnspecified() {
		return netip.Addr{}
	}
	return a
}

// forwards is s's TCP forwards: its whole list, then each wanted port
// asked by name.
func (c *Client) forwards(ctx context.Context, s service, wanted []uint16) []netmodel.Forward {
	var out []netmodel.Forward
	// The list ends at the first error, 713 on a router that keeps to
	// the spec.
	for i := 0; ; i++ {
		args, code := c.soap(ctx, s, "GetGenericPortMappingEntry", [][2]string{{"NewPortMappingIndex", strconv.Itoa(i)}})
		if code != 0 {
			break
		}
		ext, err := strconv.ParseUint(args["NewExternalPort"], 10, 16)
		if err == nil && args["NewProtocol"] == "TCP" {
			out = append(out, forward(uint16(ext), args))
		}
	}
	for _, p := range wanted {
		args, code := c.soap(ctx, s, "GetSpecificPortMappingEntry", [][2]string{
			{"NewRemoteHost", ""}, {"NewExternalPort", strconv.Itoa(int(p))}, {"NewProtocol", "TCP"},
		})
		if code == 0 {
			out = append(out, forward(p, args))
		}
	}
	return out
}

func forward(external uint16, args map[string]string) netmodel.Forward {
	internal, _ := strconv.ParseUint(args["NewInternalPort"], 10, 16)
	client, _ := netip.ParseAddr(args["NewInternalClient"])
	return netmodel.Forward{External: external, Client: client, Internal: uint16(internal), Description: args["NewPortMappingDescription"]}
}

// search sends an M-SEARCH for each of sts, from from or unbound when it
// is zero, and answers the LOCATION of the first answer from the router
// whose ST is one of accept, nil when none comes. A link-local LOCATION
// with no zone takes the router's.
func (c *Client) search(ctx context.Context, gw Target, from netip.Addr, sts, accept []string) (*url.URL, error) {
	host := "239.255.255.250:1900"
	if gw.Family == netmodel.IPv6 {
		host = "[ff02::c]:1900"
	}
	var location *url.URL
	keep := func(p []byte) bool {
		res, err := http.ReadResponse(bufio.NewReader(bytes.NewReader(p)), nil)
		if err != nil {
			return false
		}
		_ = res.Body.Close()
		u, err := url.Parse(res.Header.Get("Location"))
		if err != nil || !slices.Contains(accept, res.Header.Get("St")) || (u.Scheme != "http" && u.Scheme != "https") {
			return false
		}
		location = withZone(u, gw.PCP.Addr().Zone())
		return true
	}
	if gw.Unicast {
		conn, err := c.socket(ctx, from, gw.SSDP)
		if err != nil {
			return nil, fmt.Errorf("open a socket for SSDP: %w", err)
		}
		defer func() { _ = conn.Close() }()
		for _, st := range sts {
			if _, err := conn.Write(mSearch(host, st)); err != nil {
				return nil, nil
			}
		}
		readConnected(conn, time.Now().Add(c.Timings.Exchange), keep)
		return location, nil
	}
	local := gw.Local
	if from.IsValid() {
		local = from
	}
	conn, err := c.Net.ListenUDP(ctx, netip.AddrPortFrom(local, 0))
	if err != nil {
		return nil, fmt.Errorf("open a socket for SSDP: %w", err)
	}
	defer func() { _ = conn.Close() }()
	for _, st := range sts {
		if _, err := conn.WriteTo(mSearch(host, st), net.UDPAddrFromAddrPort(gw.SSDP)); err != nil {
			return nil, nil
		}
	}
	readFrom(conn, gw.PCP.Addr(), time.Now().Add(c.Timings.SSDPWait), keep)
	return location, nil
}

func mSearch(host, st string) []byte {
	return []byte("M-SEARCH * HTTP/1.1\r\nHOST: " + host + "\r\nMAN: \"ssdp:discover\"\r\nMX: 1\r\nST: " + st + "\r\n\r\n")
}

// withZone is u with zone on a link-local IPv6 host that names none, as
// a router names its own link-local address with no zone.
func withZone(u *url.URL, zone string) *url.URL {
	at, err := netip.ParseAddrPort(u.Host)
	if err != nil || zone == "" || at.Addr().Zone() != "" || !at.Addr().IsLinkLocalUnicast() {
		return u
	}
	u.Host = netip.AddrPortFrom(at.Addr().WithZone(zone), at.Port()).String()
	return u
}

// service is a UPnP service of the router, reached through http.
type service struct {
	kind    string
	control *url.URL
	http    *http.Client
}

type description struct {
	Base   string    `xml:"URLBase"`
	Device xmlDevice `xml:"device"`
}

type xmlDevice struct {
	Services []struct {
		Type    string `xml:"serviceType"`
		Control string `xml:"controlURL"`
	} `xml:"serviceList>service"`
	Devices []xmlDevice `xml:"deviceList>device"`
}

// services are the services of kinds the description at location lists,
// at any depth, each reached through hc.
func (c *Client) services(ctx context.Context, hc *http.Client, location *url.URL, kinds []string) ([]service, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, location.String(), http.NoBody)
	if err != nil {
		return nil, fmt.Errorf("ask for the router's description: %w", err)
	}
	body, err := c.do(hc, req)
	if err != nil {
		return nil, err
	}
	var d description
	if err := xml.Unmarshal(body, &d); err != nil {
		return nil, fmt.Errorf("read the router's description: %w", err)
	}
	base := location
	if b, err := url.Parse(d.Base); d.Base != "" && err == nil {
		base = b
	}
	var out []service
	var walk func(xmlDevice)
	walk = func(dev xmlDevice) {
		for _, s := range dev.Services {
			if !slices.Contains(kinds, s.Type) {
				continue
			}
			if u, err := base.Parse(s.Control); err == nil {
				out = append(out, service{kind: s.Type, control: u, http: hc})
			}
		}
		for _, sub := range dev.Devices {
			walk(sub)
		}
	}
	walk(d.Device)
	return out, nil
}

func (c *Client) do(hc *http.Client, req *http.Request) ([]byte, error) {
	ctx, cancel := context.WithTimeout(req.Context(), c.Timings.Exchange)
	defer cancel()
	res, err := hc.Do(req.WithContext(ctx))
	if err != nil {
		return nil, fmt.Errorf("ask the router: %w", err)
	}
	defer func() { _ = res.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(res.Body, descriptionLimit))
	if err != nil {
		return nil, fmt.Errorf("read the router's response: %w", err)
	}
	if res.StatusCode != http.StatusOK && res.StatusCode != http.StatusInternalServerError {
		return nil, fmt.Errorf("the router responded with %s", res.Status)
	}
	return body, nil
}

type soapAnswer struct {
	Body struct {
		Inner struct {
			Args []struct {
				XMLName xml.Name
				Value   string `xml:",chardata"`
			} `xml:",any"`
		} `xml:",any"`
		Fault struct {
			Code int `xml:"detail>UPnPError>errorCode"`
		} `xml:"Fault"`
	} `xml:"Body"`
}

// soap calls action on s and answers its out arguments, or the UPnP error
// code: -1 for an answer that isn't SOAP.
func (c *Client) soap(ctx context.Context, s service, action string, args [][2]string) (out map[string]string, code int) {
	var b strings.Builder
	for _, a := range args {
		b.WriteString("<" + a[0] + ">")
		_ = xml.EscapeText(&b, []byte(a[1]))
		b.WriteString("</" + a[0] + ">")
	}
	body := `<?xml version="1.0"?><s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/" s:encodingStyle="http://schemas.xmlsoap.org/soap/encoding/"><s:Body><u:` +
		action + ` xmlns:u="` + s.kind + `">` + b.String() + `</u:` + action + `></s:Body></s:Envelope>`
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.control.String(), strings.NewReader(body))
	if err != nil {
		return nil, -1
	}
	req.Header.Set("Content-Type", `text/xml; charset="utf-8"`)
	req.Header.Set("SOAPAction", `"`+s.kind+"#"+action+`"`)
	raw, err := c.do(s.http, req)
	if err != nil {
		return nil, -1
	}
	var ans soapAnswer
	if err := xml.Unmarshal(raw, &ans); err != nil {
		return nil, -1
	}
	if ans.Body.Fault.Code != 0 {
		return nil, ans.Body.Fault.Code
	}
	out = map[string]string{}
	for _, a := range ans.Body.Inner.Args {
		out[a.XMLName.Local] = strings.TrimSpace(a.Value)
	}
	return out, 0
}
