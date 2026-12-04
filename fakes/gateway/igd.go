package gateway

import (
	"encoding/xml"
	"errors"
	"fmt"
	"net/http"
	"net/netip"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jatassi/slipstream/fakes/fake"
	"github.com/jatassi/slipstream/fakes/internal/netsite"
	"github.com/jatassi/slipstream/fakes/scenario"
	"github.com/jatassi/slipstream/internal/netfacts/script"
	"github.com/jatassi/slipstream/internal/node"
)

// IGD is the router's UPnP Internet Gateway Device: its description and
// the WANIPConnection and WANPPPConnection services, which list the same
// forwards, as some routers do, or on a router whose pinholes are IGD:2's,
// only the IGD:2 description, with WANIPConnection:2 and
// WANIPv6FirewallControl:1, over either family. SSDP's answer names its
// front for the asking Node. It records into Fake's capture, so the world
// serves it after Fake.
var IGD = fake.Spec{
	Name:      igdName,
	Plays:     netsite.Plays,
	New:       newIGD,
	Endpoints: func(*node.EndpointsBlock, fake.Address) {},
	Online:    fake.NoOnlineRun(online),
}

const (
	descriptionPath  = "/rootDesc.xml"
	description2Path = "/rootDesc2.xml"
	ipService        = "urn:schemas-upnp-org:service:WANIPConnection:1"
	pppService       = "urn:schemas-upnp-org:service:WANPPPConnection:1"
	ip2Service       = "urn:schemas-upnp-org:service:WANIPConnection:2"
	firewallService  = "urn:schemas-upnp-org:service:WANIPv6FirewallControl:1"
)

type igd struct {
	site     *netsite.Model
	requests *fake.Capture
}

func newIGD(s scenario.Scenario, env fake.Env) (fake.Server, error) {
	requests, ok := env.Shared.Get(sharedRequests)
	if !ok {
		return nil, errors.New("gateway-igd answers fake-gateway's routers, and the world built no fake-gateway before it")
	}
	site, err := netsite.From(env, s)
	if err != nil {
		return nil, err
	}
	capture, _ := requests.(*fake.Capture)
	g := &igd{site: site, requests: capture}
	return fake.HTTP(env, fake.Routes{
		"description":    {Pattern: "GET " + descriptionPath, Handler: g.description},
		"description2":   {Pattern: "GET " + description2Path, Handler: g.description2},
		"ip-connection":  {Pattern: "POST /ctl/IPConn", Handler: g.control(ipService, igd1, g.act)},
		"ppp-connection": {Pattern: "POST /ctl/PPPConn", Handler: g.control(pppService, igd1, g.act)},
		"ip-connection2": {Pattern: "POST /ctl/IPConn2", Handler: g.control(ip2Service, upnp, g.act)},
		"ipv6-firewall":  {Pattern: "POST /ctl/IP6FCtl", Handler: g.control(firewallService, igd2, g.pinhole)},
	}), nil
}

// upnp is whether a router speaks UPnP, igd1 whether its description is
// IGD:1's, and igd2 whether it opens pinholes over IGD:2; a router that
// doesn't has no such IGD to answer.
func upnp(gw netsite.Gateway) bool { return gw.Speaks("upnp") }
func igd1(gw netsite.Gateway) bool { return upnp(gw) && !igd2(gw) }
func igd2(gw netsite.Gateway) bool { return gw.Router6.IsValid() && gw.Pinholes == "igd2" }

func (g *igd) speaks(r *http.Request, plays func(netsite.Gateway) bool) bool {
	gw, ok := g.site.Gateway(fake.OriginOf(r.Context()))
	return ok && plays(gw)
}

func (g *igd) description2(w http.ResponseWriter, r *http.Request) {
	if !g.speaks(r, igd2) {
		http.NotFound(w, r)
		return
	}
	g.requests.Record(r.Context(), Request{Protocol: "upnp", Op: "description", Family: familyOf(r)})
	w.Header().Set("Content-Type", `text/xml; charset="utf-8"`)
	_, _ = w.Write([]byte(xml.Header + `<root xmlns="urn:schemas-upnp-org:device-1-0"><specVersion><major>1</major><minor>0</minor></specVersion>
<device><deviceType>urn:schemas-upnp-org:device:InternetGatewayDevice:2</deviceType><friendlyName>fake-gateway</friendlyName><UDN>uuid:fake-gateway</UDN>
<deviceList><device><deviceType>urn:schemas-upnp-org:device:WANDevice:2</deviceType><UDN>uuid:fake-gateway-wan</UDN>
<deviceList><device><deviceType>urn:schemas-upnp-org:device:WANConnectionDevice:2</deviceType><UDN>uuid:fake-gateway-conn</UDN>
<serviceList>
<service><serviceType>` + ip2Service + `</serviceType><serviceId>urn:upnp-org:serviceId:WANIPConn1</serviceId><controlURL>/ctl/IPConn2</controlURL><eventSubURL>/evt/IPConn</eventSubURL><SCPDURL>/WANIPCn.xml</SCPDURL></service>
<service><serviceType>` + firewallService + `</serviceType><serviceId>urn:upnp-org:serviceId:WANIPv6Firewall1</serviceId><controlURL>/ctl/IP6FCtl</controlURL><eventSubURL>/evt/IP6FCtl</eventSubURL><SCPDURL>/WANIP6FC.xml</SCPDURL></service>
</serviceList></device></deviceList></device></deviceList></device></root>`))
}

// familyOf is the family r reached the router over: the scripted
// network's TCP to an IPv6 address lands on the IPv4 front, and only its
// Host names the router's IPv6 address.
func familyOf(r *http.Request) script.Family {
	if at, err := netip.ParseAddrPort(r.Host); err == nil && at.Addr().Is6() {
		return script.IPv6
	}
	return script.IPv4
}

func (g *igd) description(w http.ResponseWriter, r *http.Request) {
	if !g.speaks(r, igd1) {
		http.NotFound(w, r)
		return
	}
	g.requests.Record(r.Context(), Request{Protocol: "upnp", Op: "description", Family: script.IPv4})
	w.Header().Set("Content-Type", `text/xml; charset="utf-8"`)
	_, _ = w.Write([]byte(xml.Header + `<root xmlns="urn:schemas-upnp-org:device-1-0"><specVersion><major>1</major><minor>0</minor></specVersion>
<device><deviceType>urn:schemas-upnp-org:device:InternetGatewayDevice:1</deviceType><friendlyName>fake-gateway</friendlyName><UDN>uuid:fake-gateway</UDN>
<deviceList><device><deviceType>urn:schemas-upnp-org:device:WANDevice:1</deviceType><UDN>uuid:fake-gateway-wan</UDN>
<deviceList><device><deviceType>urn:schemas-upnp-org:device:WANConnectionDevice:1</deviceType><UDN>uuid:fake-gateway-conn</UDN>
<serviceList>
<service><serviceType>` + ipService + `</serviceType><serviceId>urn:upnp-org:serviceId:WANIPConn1</serviceId><controlURL>/ctl/IPConn</controlURL><eventSubURL>/evt/IPConn</eventSubURL><SCPDURL>/WANIPCn.xml</SCPDURL></service>
<service><serviceType>` + pppService + `</serviceType><serviceId>urn:upnp-org:serviceId:WANPPPConn1</serviceId><controlURL>/ctl/PPPConn</controlURL><eventSubURL>/evt/PPPConn</eventSubURL><SCPDURL>/WANPPPCn.xml</SCPDURL></service>
</serviceList></device></deviceList></device></deviceList></device></root>`))
}

// UPnP's error codes for WANIPConnection and WANIPv6FirewallControl.
const (
	errInvalidArgs           = 402
	errNotAuthorized         = 606
	errPinholeSpaceExhausted = 701
	errInboundNotAllowed     = 703
	errNoSuchPinhole         = 704
	errProtocolNotSupported  = 705
	errPortWildcard          = 706
	errSourceWildcard        = 708
	errArrayIndex            = 713
	errNoSuchEntry           = 714
	errConflict              = 718
	errPermanentOnly         = 725
)

type envelope struct {
	Body struct {
		Action struct {
			XMLName xml.Name
			Args    []struct {
				XMLName xml.Name
				Value   string `xml:",chardata"`
			} `xml:",any"`
		} `xml:",any"`
	} `xml:"Body"`
}

// control answers one SOAP action of service with act, for the asking
// Node's site when its router plays the service.
func (g *igd) control(service string, plays func(netsite.Gateway) bool, act func(origin, action string, args map[string]string) ([][2]string, int)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !g.speaks(r, plays) {
			http.NotFound(w, r)
			return
		}
		var env envelope
		if err := xml.NewDecoder(r.Body).Decode(&env); err != nil {
			http.Error(w, "not a SOAP envelope", http.StatusBadRequest)
			return
		}
		action := env.Body.Action.XMLName.Local
		args := map[string]string{}
		for _, a := range env.Body.Action.Args {
			args[a.XMLName.Local] = strings.TrimSpace(a.Value)
		}
		family := script.IPv4
		if service == firewallService {
			family = script.IPv6
		}
		g.requests.Record(r.Context(), Request{Protocol: "upnp", Op: action, Family: family, Write: slices.Contains(writes, action)})
		out, code := act(fake.OriginOf(r.Context()), action, args)
		if code != 0 {
			soapFault(w, code)
			return
		}
		soapAnswer(w, service, action, out)
	}
}

var writes = []string{"AddPortMapping", "AddAnyPortMapping", "DeletePortMapping", "AddPinhole", "UpdatePinhole", "DeletePinhole"}

// act plays action with args on origin's router, answering its out
// arguments or a UPnP error code.
func (g *igd) act(origin, action string, args map[string]string) (out [][2]string, code int) {
	gw, _ := g.site.Gateway(origin)
	forwards := g.site.Forwards(origin)
	switch action {
	case "GetExternalIPAddress":
		wan := ""
		if gw.WAN.IsValid() {
			wan = gw.WAN.String()
		}
		return [][2]string{{"NewExternalIPAddress", wan}}, 0
	case "GetGenericPortMappingEntry":
		i, err := strconv.Atoi(args["NewPortMappingIndex"])
		if err != nil || i < 0 || i >= len(forwards) {
			return nil, errArrayIndex
		}
		return g.entry(forwards[i], true), 0
	case "GetSpecificPortMappingEntry":
		for _, f := range forwards {
			if strconv.Itoa(int(f.External)) == args["NewExternalPort"] && f.Transport == args["NewProtocol"] {
				return g.entry(f, false), 0
			}
		}
		return nil, errNoSuchEntry
	case "AddPortMapping", "AddAnyPortMapping":
		return g.add(origin, gw, action, args)
	case "DeletePortMapping":
		external, err := port(args["NewExternalPort"])
		if err != nil {
			return nil, errInvalidArgs
		}
		if !g.site.Release(origin, func(m netsite.Mapping) bool {
			return m.Family == script.IPv4 && m.External == external && m.Transport == args["NewProtocol"]
		}) {
			return nil, errNoSuchEntry
		}
		return nil, 0
	}
	return nil, errInvalidArgs
}

func (g *igd) add(origin string, gw netsite.Gateway, action string, args map[string]string) (out [][2]string, code int) {
	external, err1 := port(args["NewExternalPort"])
	internal, err2 := port(args["NewInternalPort"])
	lease, err3 := strconv.ParseUint(args["NewLeaseDuration"], 10, 32)
	if err := errors.Join(err1, err2, err3); err != nil {
		return nil, errInvalidArgs
	}
	switch {
	case gw.Refuse == "606":
		return nil, errNotAuthorized
	case gw.Refuse == "725" && lease != 0:
		return nil, errPermanentOnly
	case gw.Refuse == "refuse", gw.Refuse == "other-port" && action == "AddPortMapping":
		return nil, errConflict
	}
	if gw.Refuse == "other-port" {
		external++
	}
	g.site.Grant(origin, netsite.Mapping{
		Family: script.IPv4, Protocol: "upnp", Transport: args["NewProtocol"], External: external, Node: origin, Internal: internal,
		Lifetime: time.Duration(lease) * time.Second, Description: args["NewPortMappingDescription"],
	})
	if action == "AddAnyPortMapping" {
		return [][2]string{{"NewReservedPort", strconv.Itoa(int(external))}}, 0
	}
	return nil, 0
}

// pinhole plays a WANIPv6FirewallControl action with args on origin's
// router, checked in the order miniupnpd's AddPinhole, UpdatePinhole,
// DeletePinhole, CheckStatus and PinholeVerification (upnpsoap.c) check
// them, except that the Fake world carries no TCP source, so
// InternalClient is never compared with the caller's address.
func (g *igd) pinhole(origin, action string, args map[string]string) (out [][2]string, code int) {
	gw, _ := g.site.Gateway(origin)
	inbound := gw.PinholeRefuse != "inbound-not-allowed"
	if action == "GetFirewallStatus" {
		return [][2]string{{"FirewallEnabled", "1"}, {"InboundPinholeAllowed", map[bool]string{true: "1", false: "0"}[inbound]}}, 0
	}
	if !inbound {
		return nil, errInboundNotAllowed
	}
	switch action {
	case "AddPinhole":
		return g.addPinhole(origin, gw, args)
	case "UpdatePinhole", "DeletePinhole":
		id, err := strconv.ParseUint(args["UniqueID"], 10, 16)
		lease, lerr := strconv.ParseUint(args["NewLeaseTime"], 10, 32)
		if err != nil || action == "UpdatePinhole" && (lerr != nil || lease < 1 || lease > maxLease) {
			return nil, errInvalidArgs
		}
		p, ok := g.site.Pinhole(origin, uint16(id))
		if !ok {
			return nil, errNoSuchPinhole
		}
		if action == "DeletePinhole" {
			g.site.Release(origin, func(m netsite.Mapping) bool { return m.Family == script.IPv6 && m.UniqueID == p.UniqueID })
			return nil, 0
		}
		p.Lifetime = time.Duration(lease) * time.Second
		g.site.Grant(origin, p)
		return nil, 0
	}
	return nil, errInvalidArgs
}

// maxLease is the longest pinhole lease IGD:2 allows, in seconds.
const maxLease = 86400

// igd2Refusals are the errors each pinhole_refuse plays to every
// AddPinhole that passes the checks before it.
var igd2Refusals = map[string]int{"not-authorized": errNotAuthorized, "no-resources": errPinholeSpaceExhausted}

func (g *igd) addPinhole(origin string, gw netsite.Gateway, args map[string]string) (out [][2]string, code int) {
	internal, err := port(args["InternalPort"])
	if err != nil {
		return nil, errInvalidArgs
	}
	protocol, perr := strconv.ParseUint(args["Protocol"], 10, 16)
	lease, lerr := strconv.ParseUint(args["LeaseTime"], 10, 32)
	client, cerr := netip.ParseAddr(args["InternalClient"])
	transport, known := map[uint64]string{6: "TCP", 17: "UDP"}[protocol]
	switch {
	case perr != nil:
		return nil, errInvalidArgs
	case internal == 0:
		return nil, errPortWildcard
	case args["InternalClient"] == "" || args["InternalClient"] == "*":
		return nil, errSourceWildcard
	case !known:
		return nil, errProtocolNotSupported
	case lerr != nil || lease < 1 || lease > maxLease || cerr != nil || !client.Is6():
		return nil, errInvalidArgs
	case internal < 1024:
		return nil, errNotAuthorized
	}
	if code, ok := igd2Refusals[gw.PinholeRefuse]; ok {
		return nil, code
	}
	p := g.site.Grant(origin, netsite.Mapping{
		Family: script.IPv6, Addr: client, Protocol: "igd2", Transport: transport, External: internal, Node: origin, Internal: internal,
		Lifetime: time.Duration(lease) * time.Second,
	})
	return [][2]string{{"UniqueID", strconv.Itoa(int(p.UniqueID))}}, 0
}

func port(arg string) (uint16, error) {
	p, err := strconv.ParseUint(arg, 10, 16)
	return uint16(p), err
}

func (g *igd) entry(f netsite.Mapping, generic bool) [][2]string {
	var out [][2]string
	if generic {
		out = append(out, [2]string{"NewRemoteHost", ""}, [2]string{"NewExternalPort", strconv.Itoa(int(f.External))}, [2]string{"NewProtocol", f.Transport})
	}
	return append(out,
		[2]string{"NewInternalPort", strconv.Itoa(int(f.Internal))},
		[2]string{"NewInternalClient", g.site.LAN(f.Node).String()},
		[2]string{"NewEnabled", "1"},
		[2]string{"NewPortMappingDescription", f.Description},
		[2]string{"NewLeaseDuration", strconv.Itoa(int(f.Lifetime / time.Second))},
	)
}

func soapAnswer(w http.ResponseWriter, service, action string, out [][2]string) {
	var b strings.Builder
	for _, a := range out {
		b.WriteString("<" + a[0] + ">")
		_ = xml.EscapeText(&b, []byte(a[1]))
		b.WriteString("</" + a[0] + ">")
	}
	w.Header().Set("Content-Type", `text/xml; charset="utf-8"`)
	_, _ = fmt.Fprintf(w, `%s<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/" s:encodingStyle="http://schemas.xmlsoap.org/soap/encoding/"><s:Body><u:%sResponse xmlns:u="%s">%s</u:%sResponse></s:Body></s:Envelope>`,
		xml.Header, action, service, b.String(), action)
}

func soapFault(w http.ResponseWriter, code int) {
	w.Header().Set("Content-Type", `text/xml; charset="utf-8"`)
	w.WriteHeader(http.StatusInternalServerError)
	_, _ = fmt.Fprintf(w, `%s<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/" s:encodingStyle="http://schemas.xmlsoap.org/soap/encoding/"><s:Body><s:Fault><faultcode>s:Client</faultcode><faultstring>UPnPError</faultstring><detail><UPnPError xmlns="urn:schemas-upnp-org:control-1-0"><errorCode>%d</errorCode><errorDescription>fake-gateway</errorDescription></UPnPError></detail></s:Fault></s:Body></s:Envelope>`,
		xml.Header, code)
}
