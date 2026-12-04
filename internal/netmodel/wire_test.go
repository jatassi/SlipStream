package netmodel_test

import (
	"net/netip"
	"reflect"
	"testing"
	"time"

	"github.com/jatassi/slipstream/internal/netmodel"
	netv1 "github.com/jatassi/slipstream/internal/pb/slipstream/network/v1"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/storage"
)

// Facts cross the wire unchanged, under the id of the Node the Controller
// asked whatever the Node is, and a summary keeps its revision.
func TestFactsCrossTheWire(t *testing.T) {
	r := netmodel.Rules{DocumentationGlobal: true}
	asked := role.NodeID{UUID: storage.NewUUID()}
	sent := netmodel.NetworkFacts{
		Node:       role.NodeID{UUID: storage.NewUUID()},
		At:         time.UnixMilli(1_700_000_000_000),
		Watched:    true,
		Interfaces: []netmodel.Iface{{Name: "eth0", Index: 2, Addrs: []netmodel.IfaceAddr{{Prefix: pfx("192.168.1.20/24"), Class: netmodel.Private}, {Prefix: pfx("2001:db8:1::20/64"), Class: netmodel.Global, Temporary: netmodel.No}, {Prefix: pfx("2001:db8:1::c1a7/64"), Class: netmodel.Global, Temporary: netmodel.No, Deprecated: netmodel.Yes, CLAT: true}}}, {Name: "wg0", Tunnel: true}},
		Egress:     netmodel.Egress{Iface: "eth0", Local: ip("192.168.1.20")},
		Gateway: netmodel.Gateway{
			Addr: ip("192.168.1.1"), WAN: ip("203.0.113.9"), Protocols: netmodel.Protocols{PCP: netmodel.No, NATPMP: netmodel.Yes, UPnP: netmodel.Yes},
			Forwards: []netmodel.Forward{{External: 32400, Client: ip("192.168.1.10"), Internal: 32400}},
			Addr6:    ip("fe80::1%eth0"), Protocols6: netmodel.Protocols6{PCP: netmodel.Yes, IGD2: netmodel.No},
		},
		STUN:      []netmodel.STUNAnswer{{Server: "stun.example:3478", Mapped: netip.MustParseAddrPort("203.0.113.9:50000")}, {Server: "stun2.example:3478", Err: netmodel.STUNTimeout}},
		Previous4: ip("203.0.113.8"),
		Listeners: []netmodel.Listener{{Port: 8484, Program: netmodel.Program{Name: "SlipStream", SlipStream: true}, V4: netmodel.Yes, V6: netmodel.Yes}, {Port: 32400, Docker: true, Loopback: true}},
		Firewall:  []netmodel.Rule{{Tool: netmodel.Firewalld, Port: 32400, Family: netmodel.IPv6, Policy: netmodel.Allows, Partial: true, Because: "public zone"}},
		Mappings: []netmodel.Mapping{
			{Family: netmodel.IPv4, Protocol: netmodel.MapPCP, External: 8484, Internal: 8484, ExternalAddr: ip("203.0.113.9"), Lifetime: time.Hour, Expires: time.UnixMilli(1_700_003_600_000)},
			{Family: netmodel.IPv4, Protocol: netmodel.MapUPnP, External: 32400, Refused: netmodel.NotAuthorized},
			{Family: netmodel.IPv6, Addr: ip("2001:db8:1::20"), Protocol: netmodel.MapIGD2Pinhole, External: 32400, Internal: 32400, Retry: time.UnixMilli(1_700_000_060_000)},
			{Family: netmodel.IPv6, Addr: ip("fd00:1::20"), Protocol: netmodel.MapPCP, External: 8484, Internal: 8484, ExternalAddr: ip("2001:db8:5::20"), Refused: netmodel.AddressMismatch},
		},
		Egress6: netmodel.Egress{Iface: "eth0", Local: ip("2001:db8:1::20")},
		STUN6: []netmodel.STUN6Answer{
			{Server: "[2001:db8:ffff::3478]:3478", Local: netip.MustParseAddrPort("[fd00:1::20]:50001"), Mapped: netip.MustParseAddrPort("[2001:db8:5::20]:50001")},
			{Server: "stun6.example:3478", Local: netip.MustParseAddrPort("[2001:db8:1::20]:50002"), Err: netmodel.STUNRefused},
		},
		Class6: netmodel.NAT66Upstream,
		Pick6:  ip("2001:db8:1::20"),
	}
	got, err := netmodel.ParseFacts(asked, netmodel.FactsOnWire(sent), r, sent.At)
	want := sent
	want.Node, want.Previous4 = asked, netmodel.NetworkFacts{}.Previous4
	want.Gateway.Addr6 = ip("fe80::1")
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("parsed %+v, %v; want %+v", got, err, want)
	}

	s := r.Summary(sent)
	back, err := netmodel.ParseSummary(netmodel.SummaryOnWire(s, sent.At))
	if err != nil || !reflect.DeepEqual(back, s) {
		t.Errorf("summary %+v, %v; want %+v", back, err, s)
	}

	for name, m := range map[string]*netv1.NetworkFacts{
		"a short address":                  {AtMs: sent.At.UnixMilli(), Egress: &netv1.Egress{Local: []byte{1, 2, 3}}},
		"a port past 16 bits":              {AtMs: sent.At.UnixMilli(), Listeners: []*netv1.Listener{{Port: 70000}}},
		"an unknown tri":                   {AtMs: sent.At.UnixMilli(), Listeners: []*netv1.Listener{{Port: 1, V4: 7}}},
		"no family":                        {AtMs: sent.At.UnixMilli(), Firewall: []*netv1.Rule{{Port: 1}}},
		"a class6 past NAT66Upstream":      {AtMs: sent.At.UnixMilli(), Class6: 7},
		"a protocol past IGDv2 pinholes":   {AtMs: sent.At.UnixMilli(), Mappings: []*netv1.Mapping{{Family: netv1.Family_FAMILY_IPV6, Protocol: 5}}},
		"a refusal past address mismatch":  {AtMs: sent.At.UnixMilli(), Mappings: []*netv1.Mapping{{Family: netv1.Family_FAMILY_IPV4, Refused: 5}}},
		"a mapping with no family":         {AtMs: sent.At.UnixMilli(), Mappings: []*netv1.Mapping{{Protocol: netv1.MapProtocol_MAP_PROTOCOL_PCP}}},
		"an IPv6 pinhole on an IPv4 addr":  {AtMs: sent.At.UnixMilli(), Mappings: []*netv1.Mapping{{Family: netv1.Family_FAMILY_IPV6, Addr: []byte{192, 0, 2, 1}}}},
		"an IPv4 mapping on an IPv6 addr":  {AtMs: sent.At.UnixMilli(), Mappings: []*netv1.Mapping{{Family: netv1.Family_FAMILY_IPV4, Addr: ip("2001:db8::1").AsSlice()}}},
		"no observed time":                 {},
		"an observed time two hours ahead": {AtMs: sent.At.Add(2 * time.Hour).UnixMilli()},
	} {
		if _, err := netmodel.ParseFacts(asked, m, r, sent.At); err == nil {
			t.Errorf("%s parsed", name)
		}
	}
}
