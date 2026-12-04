// Package gateway is fake-gateway: each site's router, for S51
// (Reachability diagnostic). Fake answers PCP, NAT-PMP and SSDP on one UDP
// socket per origin, told apart by payload, and IGD answers UPnP's SOAP
// over HTTP. Both play the asking Node's site: its WAN address (public,
// in 100.64/10, private or none), the protocols it speaks, and how it
// refuses a mapping. A mapping granted becomes a forward the outside
// dialer follows. Fake writes each Node's scripted readers' file and
// plays the network cue, which rewrites them.
package gateway

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/jatassi/slipstream/fakes/fake"
	"github.com/jatassi/slipstream/fakes/internal/netsite"
	"github.com/jatassi/slipstream/fakes/scenario"
	"github.com/jatassi/slipstream/internal/netfacts/script"
	"github.com/jatassi/slipstream/internal/node"
	"github.com/jatassi/slipstream/internal/node/endpoint"
)

// Requests is the capture of every request to a router, in
// gateway.request records whose node is the asking origin.
var Requests = fake.CaptureSpec{Name: "gateway-requests", Kind: "gateway.request"}

// Request is one request as its record holds it. Write is a request that
// changes a mapping. A PCP or NAT-PMP map with lifetime 0 deletes one, so
// its Op is delete. Family is ipv6 for a request that reached the router
// over IPv6 or asks for a pinhole.
type Request struct {
	Protocol string        `json:"protocol"`
	Op       string        `json:"op"`
	Family   script.Family `json:"family"`
	Write    bool          `json:"write,omitempty"`
}

// Network is the cue that changes the network outside every Node: a
// site's public address or IPv6 prefix, its router restarting, or a
// Node's firewall, bind or temporary addresses, as netsite.Change says.
// Its result names the Nodes whose script changed.
var Network = fake.CueSpec{Name: "network"}

const (
	name    = "gateway"
	igdName = "gateway-igd"
	online  = "no test may send to a real router, so fake-gateway is built from RFC 6886, RFC 6887 and the UPnP IGD specs"
)

var Fake = fake.Spec{
	Name:   name,
	Scheme: "udp",
	Plays:  netsite.Plays,
	NewUDP: newServer,
	Endpoints: func(e *node.EndpointsBlock, at fake.Address) {
		e.Network.Gateway = endpoint.Optional{endpoint.MustParseHostPort(at.AddrPort.String())}
		e.Network.Gateway6 = endpoint.Optional{endpoint.MustParseHostPort(netip.AddrPortFrom(netsite.Router6, at.AddrPort.Port()).String())}
	},
	Online:   fake.NoOnlineRun(online),
	Captures: []fake.CaptureSpec{Requests},
	Cues:     []fake.CueSpec{Network},
}

const sharedRequests = "gateway-requests"

type server struct {
	site     *netsite.Model
	requests *fake.Capture
	fronts   fake.Fronts
	dir      string
}

func newServer(s scenario.Scenario, env fake.Env) (fake.UDPServer, error) {
	site, err := netsite.From(env, s)
	if err != nil {
		return nil, err
	}
	requests, err := env.Capture(Requests.Name)
	if err != nil {
		return nil, err
	}
	env.Shared.Put(sharedRequests, requests)
	srv := &server{site: site, requests: requests, fronts: env.Fronts, dir: env.Dir}
	if err := os.MkdirAll(env.Dir, 0o755); err != nil {
		return nil, fmt.Errorf("fake gateway: %w", err)
	}
	if err := srv.writeScripts(site.Nodes()); err != nil {
		return nil, err
	}
	err = fake.OnCue(env, Network.Name, func(_ context.Context, c netsite.Change) (any, error) {
		nodes, err := site.Apply(c)
		if err != nil {
			return nil, err
		}
		return map[string][]string{"nodes": nodes}, srv.writeScripts(nodes)
	})
	return srv, err
}

// ScriptPath is the scripted readers' file of the Node named name in
// fake-gateway's dir.
func ScriptPath(dir, name string) string { return filepath.Join(dir, name+".json") }

func (s *server) writeScripts(nodes []string) error {
	for _, n := range nodes {
		f, err := s.site.Script(n)
		if err != nil {
			return err
		}
		if err := script.Write(ScriptPath(s.dir, n), f); err != nil {
			return err
		}
	}
	return nil
}

func (s *server) ServeUDP(ctx context.Context, sockets map[string]*net.UDPConn) error {
	var wg sync.WaitGroup
	for origin, conn := range sockets {
		wg.Go(func() { s.serve(fake.WithOrigin(ctx, origin), origin, conn) })
	}
	<-ctx.Done()
	var errs []error
	for _, conn := range sockets {
		errs = append(errs, conn.Close())
	}
	wg.Wait()
	return errors.Join(errs...)
}

func (s *server) serve(ctx context.Context, origin string, conn *net.UDPConn) {
	buf := make([]byte, 2048)
	for {
		n, from, err := conn.ReadFromUDPAddrPort(buf)
		if err != nil {
			return
		}
		gw, ok := s.site.Gateway(origin)
		if !ok || n == 0 {
			continue
		}
		var reply []byte
		if src, _, p, six := script.Open(buf[:n]); six {
			reply = s.serve6(ctx, origin, gw, src.Addr(), p)
		} else {
			reply = s.serve4(ctx, origin, gw, buf[:n])
		}
		if reply != nil {
			_, _ = conn.WriteToUDPAddrPort(reply, from)
		}
	}
}

func (s *server) serve4(ctx context.Context, origin string, gw netsite.Gateway, p []byte) []byte {
	switch {
	case p[0] == natPMPVersion:
		return s.natPMP(ctx, origin, gw, p)
	case p[0] == pcpVersion:
		return s.pcp(ctx, origin, gw, p)
	case strings.HasPrefix(string(p), "M-SEARCH"):
		return s.search(ctx, origin, gw, string(p))
	}
	return nil
}

// serve6 answers a datagram that reached the router over IPv6 from src:
// PCP when its pinholes are PCP's, SSDP when they are IGD:2's.
func (s *server) serve6(ctx context.Context, origin string, gw netsite.Gateway, src netip.Addr, p []byte) []byte {
	switch {
	case len(p) == 0 || !gw.Router6.IsValid():
		return nil
	case p[0] == pcpVersion && gw.Pinholes == "pcp":
		return s.pcp6(ctx, origin, gw, src, p)
	case strings.HasPrefix(string(p), "M-SEARCH") && gw.Pinholes == "igd2":
		return s.search6(ctx, origin, gw, string(p))
	}
	return nil
}

func epoch(gw netsite.Gateway) uint32 { return uint32(time.Since(gw.Epoch) / time.Second) } //nolint:gosec // G115: a run lasts far less than 136 years

const (
	natPMPVersion = 0
	pcpVersion    = 2
)

// NAT-PMP's result codes, RFC 6886 section 3.5.
const (
	natPMPSuccess        = 0
	natPMPUnsupported    = 1
	natPMPNotAuthorized  = 2
	natPMPNetworkFailure = 3
	natPMPBadOpcode      = 5
)

// natPMP answers the NAT-PMP request p, nil on a router that doesn't
// speak it.
func (s *server) natPMP(ctx context.Context, origin string, gw netsite.Gateway, p []byte) []byte {
	if !gw.Speaks("nat-pmp") || len(p) < 2 {
		return nil
	}
	op := p[1]
	head := binary.BigEndian.AppendUint32([]byte{natPMPVersion, 128 + op, 0, 0}, epoch(gw))
	switch {
	case op == 0:
		s.requests.Record(ctx, Request{Protocol: "nat-pmp", Op: "address", Family: script.IPv4})
		if !gw.WAN.IsValid() {
			head[3] = natPMPNetworkFailure
			return append(head, 0, 0, 0, 0)
		}
		return append(head, gw.WAN.AsSlice()...)
	case (op == 1 || op == 2) && len(p) >= 12:
		transport := map[byte]string{1: "UDP", 2: "TCP"}[op]
		internal, external, lifetime := binary.BigEndian.Uint16(p[4:]), binary.BigEndian.Uint16(p[6:]), binary.BigEndian.Uint32(p[8:])
		s.requests.Record(ctx, Request{Protocol: "nat-pmp", Op: mapOp(lifetime), Family: script.IPv4, Write: true})
		if lifetime == 0 {
			s.site.Release(origin, func(m netsite.Mapping) bool {
				return m.Family == script.IPv4 && m.Node == origin && m.Transport == transport && m.Internal == internal
			})
			external = 0
		} else {
			granted, ok := s.grant(origin, gw, netsite.Mapping{Protocol: "nat-pmp", Transport: transport, Internal: internal, External: external, Lifetime: time.Duration(lifetime) * time.Second})
			if !ok {
				head[3] = natPMPNotAuthorized
			}
			external = granted
		}
		out := binary.BigEndian.AppendUint16(binary.BigEndian.AppendUint16(head, internal), external)
		return binary.BigEndian.AppendUint32(out, lifetime)
	}
	head[3] = natPMPBadOpcode
	return head
}

// grant grants m on origin's site as gw refuses or grants it, and
// returns the external port granted.
func (s *server) grant(origin string, gw netsite.Gateway, m netsite.Mapping) (uint16, bool) {
	if gw.Refuse == "refuse" {
		return 0, false
	}
	if m.External == 0 {
		m.External = m.Internal
	}
	if gw.Refuse == "other-port" {
		m.External++
	}
	m.Family, m.Node = script.IPv4, origin
	s.site.Grant(origin, m)
	return m.External, true
}

// PCP's result codes, RFC 6887 section 7.4.
const (
	pcpSuccess         = 0
	pcpNotAuthorized   = 2
	pcpBadOpcode       = 4
	pcpNoResources     = 8
	pcpAddressMismatch = 12
)

// pcpReply builds gw's answers to opcode op: the result, the lifetime and
// the opcode's data.
func pcpReply(gw netsite.Gateway, op byte) func(result byte, lifetime uint32, data []byte) []byte {
	return func(result byte, lifetime uint32, data []byte) []byte {
		out := binary.BigEndian.AppendUint32([]byte{pcpVersion, 0x80 | op, 0, result}, lifetime)
		out = binary.BigEndian.AppendUint32(out, epoch(gw))
		return append(append(out, make([]byte, 12)...), data...)
	}
}

// The lifetimes miniupnpd's createPCPResponse (pcpserver.c) gives its
// refusals: a long one for a refusal that holds, a short one for a lack
// of resources.
const (
	pcpLongRefusal  = 1800
	pcpShortRefusal = 30
)

// pcpRefusals are the answers each pinhole_refuse plays to every IPv6 MAP.
var pcpRefusals = map[string]struct {
	result   byte
	lifetime uint32
}{
	"not-authorized":   {pcpNotAuthorized, pcpLongRefusal},
	"no-resources":     {pcpNoResources, pcpShortRefusal},
	"address-mismatch": {pcpAddressMismatch, pcpLongRefusal},
}

// pcp6 answers the PCP request p from src over IPv6, as miniupnpd's
// processPCPRequest and CreatePCPMap_FW do: a client address other than
// the source is an address mismatch, and a MAP opens a pinhole to the
// client address on the internal port, whose external form is the
// address itself or its NPTv6 form.
func (s *server) pcp6(ctx context.Context, origin string, gw netsite.Gateway, src netip.Addr, p []byte) []byte {
	if len(p) < pcpHeader {
		return nil
	}
	op, lifetime := p[1]&0x7f, binary.BigEndian.Uint32(p[4:])
	reply := pcpReply(gw, op)
	client := netip.AddrFrom16([16]byte(p[8:24]))
	switch {
	case op == pcpAnnounce:
		s.requests.Record(ctx, Request{Protocol: "pcp", Op: "announce", Family: script.IPv6})
		if client != src {
			return reply(pcpAddressMismatch, pcpLongRefusal, nil)
		}
		return reply(pcpSuccess, 0, nil)
	case op != pcpMap || len(p) < pcpHeader+pcpMapData:
		return reply(pcpBadOpcode, 0, nil)
	}
	s.requests.Record(ctx, Request{Protocol: "pcp", Op: mapOp(lifetime), Family: script.IPv6, Write: true})
	data := append([]byte(nil), p[pcpHeader:pcpHeader+pcpMapData]...)
	transport, internal := map[byte]string{6: "TCP", 17: "UDP"}[data[12]], binary.BigEndian.Uint16(data[16:])
	if client != src {
		return reply(pcpAddressMismatch, pcpLongRefusal, data)
	}
	if refusal, ok := pcpRefusals[gw.PinholeRefuse]; ok {
		return reply(refusal.result, refusal.lifetime, data)
	}
	if lifetime == 0 {
		s.site.Release(origin, func(m netsite.Mapping) bool {
			return m.Family == script.IPv6 && m.Addr == client && m.Transport == transport && m.Internal == internal
		})
		return reply(pcpSuccess, 0, data)
	}
	s.site.Grant(origin, netsite.Mapping{Family: script.IPv6, Addr: client, Protocol: "pcp", Transport: transport, External: internal, Node: origin, Internal: internal, Lifetime: time.Duration(lifetime) * time.Second})
	binary.BigEndian.PutUint16(data[18:], internal)
	copy(data[20:], s.site.External6(origin, client).AsSlice())
	return reply(pcpSuccess, lifetime, data)
}

const (
	pcpAnnounce = 0
	pcpMap      = 1
	pcpHeader   = 24
	pcpMapData  = 36
)

// pcp answers the PCP request p. A router that speaks NAT-PMP and not PCP
// answers NAT-PMP's unsupported version, as RFC 6887 section 9 has it,
// and one that speaks neither, nothing.
func (s *server) pcp(ctx context.Context, origin string, gw netsite.Gateway, p []byte) []byte {
	if !gw.Speaks("pcp") {
		if gw.Speaks("nat-pmp") && len(p) >= 2 {
			return binary.BigEndian.AppendUint32([]byte{natPMPVersion, 128 + p[1]&0x7f, 0, natPMPUnsupported}, epoch(gw))
		}
		return nil
	}
	if len(p) < pcpHeader {
		return nil
	}
	op, lifetime := p[1]&0x7f, binary.BigEndian.Uint32(p[4:])
	reply := pcpReply(gw, op)
	switch {
	case op == pcpAnnounce:
		s.requests.Record(ctx, Request{Protocol: "pcp", Op: "announce", Family: script.IPv4})
		return reply(pcpSuccess, 0, nil)
	case op == pcpMap && len(p) >= pcpHeader+pcpMapData:
		s.requests.Record(ctx, Request{Protocol: "pcp", Op: mapOp(lifetime), Family: script.IPv4, Write: true})
		data := append([]byte(nil), p[pcpHeader:pcpHeader+pcpMapData]...)
		transport := map[byte]string{6: "TCP", 17: "UDP"}[data[12]]
		internal, external := binary.BigEndian.Uint16(data[16:]), binary.BigEndian.Uint16(data[18:])
		if lifetime == 0 {
			s.site.Release(origin, func(m netsite.Mapping) bool {
				return m.Family == script.IPv4 && m.Node == origin && m.Transport == transport && m.Internal == internal
			})
			return reply(pcpSuccess, 0, data)
		}
		granted, ok := s.grant(origin, gw, netsite.Mapping{Protocol: "pcp", Transport: transport, Internal: internal, External: external, Lifetime: time.Duration(lifetime) * time.Second})
		if !ok {
			return reply(pcpNotAuthorized, 0, data)
		}
		binary.BigEndian.PutUint16(data[18:], granted)
		wan := netip.IPv4Unspecified()
		if gw.WAN.IsValid() {
			wan = gw.WAN
		}
		copy(data[20:], netip.AddrFrom16(wan.As16()).AsSlice())
		return reply(pcpSuccess, lifetime, data)
	}
	return reply(pcpBadOpcode, 0, nil)
}

// mapOp is what a map request with lifetime asks.
func mapOp(lifetime uint32) string {
	if lifetime == 0 {
		return "delete"
	}
	return "map"
}

// igdTypes are the search targets an IGD answers, and igd2Types the type
// IGD:2 answers each search target with. IGD:2 is miniupnpd built with
// IGD_V2 (minissdp.c, ProcessSSDPData): it matches a type of any version
// and answers with the version it implements, over either family.
var (
	igdTypes  = []string{"ssdp:all", "upnp:rootdevice", "urn:schemas-upnp-org:device:InternetGatewayDevice:1", ipService, pppService}
	igd2Types = map[string]string{
		"ssdp:all": "ssdp:all", "upnp:rootdevice": "upnp:rootdevice",
		"urn:schemas-upnp-org:device:InternetGatewayDevice:1": "urn:schemas-upnp-org:device:InternetGatewayDevice:2",
		"urn:schemas-upnp-org:device:InternetGatewayDevice:2": "urn:schemas-upnp-org:device:InternetGatewayDevice:2",
		ipService: ip2Service, ip2Service: ip2Service, firewallService: firewallService,
	}
)

// search answers an SSDP M-SEARCH, sent by unicast in the Fake world, with
// the IGD front the origin reaches: IGD:2's description on a router whose
// pinholes are IGD:2's, the only description it has.
func (s *server) search(ctx context.Context, origin string, gw netsite.Gateway, msg string) []byte {
	if !gw.Speaks("upnp") {
		return nil
	}
	s.requests.Record(ctx, Request{Protocol: "ssdp", Op: "search", Family: script.IPv4})
	at, ok := s.fronts.Find(igdName, origin)
	st := searchTarget(msg)
	switch {
	case !ok:
		return nil
	case igd2(gw):
		if answered, ok := igd2Types[st]; ok {
			return ssdpAnswer(answered, at.URL(description2Path))
		}
	case slices.Contains(igdTypes, st):
		return ssdpAnswer(st, at.URL(descriptionPath))
	}
	return nil
}

// search6 answers an M-SEARCH over IPv6 with IGD:2's description at the
// router's IPv6 address, on the port of the IGD front the origin reaches,
// where the scripted network's TCP to an IPv6 address lands.
func (s *server) search6(ctx context.Context, origin string, gw netsite.Gateway, msg string) []byte {
	s.requests.Record(ctx, Request{Protocol: "ssdp", Op: "search", Family: script.IPv6})
	at, ok := s.fronts.Find(igdName, origin)
	if answered, known := igd2Types[searchTarget(msg)]; ok && known {
		return ssdpAnswer(answered, "http://"+netip.AddrPortFrom(gw.Router6, at.AddrPort.Port()).String()+description2Path)
	}
	return nil
}

func searchTarget(msg string) string {
	for line := range strings.SplitSeq(msg, "\r\n") {
		if k, v, ok := strings.Cut(line, ":"); ok && strings.EqualFold(strings.TrimSpace(k), "ST") {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func ssdpAnswer(st, location string) []byte {
	return []byte("HTTP/1.1 200 OK\r\nCACHE-CONTROL: max-age=120\r\nST: " + st + "\r\nUSN: uuid:fake-gateway::" + st +
		"\r\nLOCATION: " + location + "\r\nSERVER: fake-gateway UPnP/1.1\r\n\r\n")
}
