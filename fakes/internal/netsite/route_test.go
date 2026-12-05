package netsite_test

import (
	"errors"
	"net/netip"
	"testing"

	"github.com/jatassi/slipstream/fakes/fake"
	"github.com/jatassi/slipstream/fakes/internal/netsite"
	"github.com/jatassi/slipstream/fakes/scenario"
	"github.com/jatassi/slipstream/internal/netfacts/script"
	"github.com/jatassi/slipstream/internal/node"
)

func TestARelayPortLandsOnTheRelayListenerForEachTransport(t *testing.T) {
	s := scenario.Scenario{
		Name: "relay",
		Nodes: []scenario.Node{
			{Name: "atlas", Setup: scenario.SetupController, Site: "home"},
			{Name: "relay-fra", Setup: scenario.SetupJoin, Site: "fra", Addresses: []scenario.NodeAddress{{Prefix: "198.51.100.8/24"}, {Prefix: "2001:db8:8::8/64"}}},
			{Name: "seedbox", Setup: scenario.SetupJoin, Site: "ams"},
		},
		Network: &scenario.Network{
			Sites: []scenario.Site{
				{Name: "home", WAN: "public", Address: "203.0.113.9", Mapping: []string{"upnp"}},
				{Name: "fra", WAN: "none", Address: "198.51.100.8", Prefix6: "2001:db8:8::/64", Firewall6: "open"},
				{Name: "ams", WAN: "none", Address: "192.0.2.44"},
			},
			Proxies: []scenario.Proxy{{Name: "the-vps", Address: "198.51.100.9", Routes: []scenario.ProxyRoute{{Host: "ui.own.localhost", Node: "atlas", Service: "http"}}}},
		},
	}
	env := fake.Env{
		Shared: fake.NewShared(),
		Listeners: func(name string) (node.Listeners, error) {
			return node.Listeners{HTTP: netip.MustParseAddrPort(map[string]string{"atlas": "127.0.0.2:8080", "relay-fra": "127.0.0.3:8080", "seedbox": "127.0.0.4:8080"}[name])}, nil
		},
	}
	env.Shared.Put(netsite.RelayOffsets, map[string]uint16{"atlas": 20000, "relay-fra": 30000})
	m, err := netsite.From(env, s)
	if err != nil {
		t.Fatal(err)
	}
	m.Grant("atlas", netsite.Mapping{Family: script.IPv4, Protocol: "upnp", Transport: netsite.UDP, External: 27015, Node: "atlas", Internal: 27015})
	m.Grant("atlas", netsite.Mapping{Family: script.IPv4, Protocol: "upnp", Transport: netsite.TCP, External: 8485, Node: "atlas", Internal: 8485})
	for _, c := range []struct {
		name      string
		to        string
		transport string
		want      netsite.Service
		source    string
		at        string
		err       error
	}{
		{"HTTPS on the relay's address", "198.51.100.8:443", netsite.TCP, netsite.Service{Node: "relay-fra", Kind: netsite.Relay, Port: 443}, "198.51.100.254", "127.0.0.1:30443", nil},
		{"a UDP named port", "198.51.100.8:27015", netsite.UDP, netsite.Service{Node: "relay-fra", Kind: netsite.Relay, Port: 27015}, "198.51.100.254", "127.0.0.1:57015", nil},
		{"a UDP named port over IPv6", "[2001:db8:8::8]:27015", netsite.UDP, netsite.Service{Node: "relay-fra", Kind: netsite.Relay, Port: 27015}, "2001:db8:ffff::254", "127.0.0.1:57015", nil},
		{"the relay's web listener", "198.51.100.8:8080", netsite.TCP, netsite.Service{Node: "relay-fra", Kind: netsite.HTTP}, "198.51.100.254", "127.0.0.3:8080", nil},
		{"UDP to the relay's web port", "198.51.100.8:8080", netsite.UDP, netsite.Service{Node: "relay-fra", Kind: netsite.Relay, Port: 8080}, "198.51.100.254", "127.0.0.1:38080", nil},
		{"a UDP mapping to a home relay", "203.0.113.9:27015", netsite.UDP, netsite.Service{Node: "atlas", Kind: netsite.Relay, Port: 27015}, "198.51.100.254", "127.0.0.1:47015", nil},
		{"UDP where the router maps only TCP", "203.0.113.9:8485", netsite.UDP, netsite.Service{}, "", "", netsite.ErrRefused},
		{"a Node with no relay", "192.0.2.44:443", netsite.TCP, netsite.Service{}, "", "", netsite.ErrRefused},
		{"UDP to a proxy", "198.51.100.9:443", netsite.UDP, netsite.Service{}, "", "", netsite.ErrRefused},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, err := m.Route(netsite.World, netip.MustParseAddrPort(c.to), c.transport)
			if !errors.Is(err, c.err) {
				t.Fatalf("Route = %v, want %v", err, c.err)
			}
			if err != nil {
				return
			}
			at, err := m.Where(got.Service)
			if err != nil {
				t.Fatal(err)
			}
			if got.Service != c.want || got.Source.String() != c.source || at.String() != c.at {
				t.Errorf("Route lands on %+v from %s at %s, want %+v from %s at %s", got.Service, got.Source, at, c.want, c.source, c.at)
			}
		})
	}
}
