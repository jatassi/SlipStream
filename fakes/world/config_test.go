package world

import (
	"log/slog"
	"net/netip"
	"reflect"
	"slices"
	"testing"

	"go.yaml.in/yaml/v3"

	"github.com/jatassi/slipstream/fakes/events"
	"github.com/jatassi/slipstream/fakes/fake"
	"github.com/jatassi/slipstream/fakes/fault"
	"github.com/jatassi/slipstream/fakes/internal/nodeenv"
	"github.com/jatassi/slipstream/fakes/internal/releases"
	"github.com/jatassi/slipstream/fakes/scenario"
	"github.com/jatassi/slipstream/fakes/world/internal/setup"
	"github.com/jatassi/slipstream/internal/contenttype"
	"github.com/jatassi/slipstream/internal/install"
	"github.com/jatassi/slipstream/internal/node"
)

func TestAdmitRefuses(t *testing.T) {
	seed := node.Key{Key: "seed", Value: "first-run/home", Default: "", Source: "config.yaml"}
	for _, c := range []struct {
		name string
		key  node.Key
		want string
	}{
		{"a key no divergence names", node.Key{Key: "torrent.dht", Value: "true", Default: "false", Source: "config.yaml"}, "node home sets torrent.dht, which the divergences list in fakes/world does not name"},
		{"an empty gateway", node.Key{Key: "endpoints.network.gateway", Value: "", Default: ""}, "node home: endpoints.network.gateway is empty, which means the real gateway; add fake-gateway or the world's sink"},
		{"an empty resolver", node.Key{Key: "endpoints.network.resolver", Value: "", Default: ""}, "node home: endpoints.network.resolver is empty, which means the OS resolver; add fake-dns or the world's sink"},
		{"an empty outside dialer", node.Key{Key: "endpoints.network.outside_dialer", Value: "", Default: ""}, "node home: endpoints.network.outside_dialer is empty, which means connecting directly; add fake-outside or the world's sink"},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := &Run{used: map[string]bool{}}
			err := r.admit("home", node.Resolved{Keys: []node.Key{seed, c.key}, Census: []string{}}, nodeenv.World("/runs/r1/ca.pem", ""))
			if err == nil || err.Error() != c.want {
				t.Fatalf("err = %v, want %s", err, c.want)
			}
		})
	}
}

func TestEveryDivergenceIsUsedByTheCatalog(t *testing.T) {
	var defaults yaml.Node
	if err := defaults.Encode(node.Defaults(contenttype.Set{}, install.Dev)); err != nil {
		t.Fatal(err)
	}
	var probe node.Resolved
	for _, key := range flatten(&defaults, "") {
		probe.Keys = append(probe.Keys, node.Key{Key: key})
	}
	listen := setup.ListenKeys(probe)
	if want := []string{"torrent.listen", "http.listen", "link.listen"}; !slices.Equal(listen, want) {
		t.Fatalf("listen keys = %v, want %v", listen, want)
	}
	used := map[string]bool{}
	for _, name := range scenario.Catalog() {
		s, err := scenario.Load(name)
		if err != nil {
			t.Fatal(err)
		}
		endpoints := fakeEndpoints(s)
		for i := range s.Nodes {
			home := ""
			if s.V1 != nil && s.V1.Node == s.Nodes[i].Name {
				home = "v1-home"
			}
			use(t, used, "catalog "+name+" node "+s.Nodes[i].Name, settings(configKeys(t, s, i, listen, endpoints), nodeenv.World("ca.pem", home)))
		}
		if slices.ContainsFunc(s.Nodes, func(n scenario.Node) bool { return n.Setup == scenario.SetupController }) {
			use(t, used, "catalog "+name, databaseSettings(setup.TCPPeers))
		}
	}
	network, err := networkHome()
	if err != nil {
		t.Fatal(err)
	}
	endpoints := fakeEndpoints(network)
	for i := range network.Nodes {
		use(t, used, "the network home node "+network.Nodes[i].Name, settings(configKeys(t, network, i, listen, endpoints), nodeenv.World("ca.pem", "")))
	}
	var all []string
	for _, d := range divergences {
		all = append(all, d.id)
	}
	if got := usedIDs(used); !reflect.DeepEqual(got, all) {
		t.Fatalf("the catalog uses divergences %v of %v; delete the rest", got, all)
	}
}

// networkHome is home with a network block, the Go-built Scenario that
// plays every network fake until the catalog's remote Scenarios land: the
// Controller behind a public router that forwards its web listener, and
// seedbox on a VPS with no router.
func networkHome() (scenario.Scenario, error) {
	s, err := scenario.Load("home")
	if err != nil {
		return scenario.Scenario{}, err
	}
	s.Network = &scenario.Network{
		Sites: []scenario.Site{
			{Name: "lan", WAN: "public", Address: "203.0.113.9", Mapping: []string{"pcp", "nat-pmp", "upnp"}, Forwards: []scenario.Forward{{Node: "home", Service: "http"}}},
			{Name: "vps", WAN: "none", Address: "192.0.2.44"},
		},
		DNS: []scenario.Record{{Name: "slipstream.home.localhost", A: []string{"203.0.113.9"}}},
	}
	s.Nodes[0].Site, s.Nodes[1].Site = "lan", "vps"
	return s, nil
}

func use(t *testing.T, used map[string]bool, who string, s []setting) {
	t.Helper()
	ids, uncovered := diverge(s)
	if uncovered != nil {
		t.Fatalf("%s sets %v, which no divergence names", who, uncovered)
	}
	for id := range ids {
		used[id] = true
	}
}

func fakeEndpoints(s scenario.Scenario) node.EndpointsBlock {
	e := node.Defaults(contenttype.Set{}, install.Dev).Endpoints
	at := fake.Address{AddrPort: netip.MustParseAddrPort("127.0.0.1:1"), TLS: true}
	for _, spec := range fakes {
		if plays(spec, s) {
			spec.Endpoints(&e, at)
		}
	}
	return e
}

func plays(spec fake.Spec, s scenario.Scenario) bool {
	return (spec.ContentType == "" || slices.Contains(s.ContentTypes(), spec.ContentType)) && (spec.Plays == nil || spec.Plays(s))
}

func configKeys(t *testing.T, s scenario.Scenario, i int, listen []string, endpoints node.EndpointsBlock) []node.Key {
	t.Helper()
	data, err := setup.Config(s, i, listen, netip.MustParseAddrPort("127.0.0.1:2"), "", endpoints)
	if err != nil {
		t.Fatal(err)
	}
	var config yaml.Node
	if err := yaml.Unmarshal(data, &config); err != nil {
		t.Fatal(err)
	}
	var keys []node.Key
	for _, key := range flatten(config.Content[0], "") {
		keys = append(keys, node.Key{Key: key})
	}
	if s.Network != nil {
		keys = append(keys, node.Key{Key: "relaying.port_offset"}, node.Key{Key: "relaying.proxy_from"})
	}
	return keys
}

func flatten(n *yaml.Node, prefix string) []string {
	var keys []string
	for i := 0; i < len(n.Content); i += 2 {
		key, value := prefix+n.Content[i].Value, n.Content[i+1]
		if value.Kind == yaml.MappingNode {
			keys = append(keys, flatten(value, key+".")...)
			continue
		}
		keys = append(keys, key)
	}
	return keys
}

// discard is an event log that keeps nothing, for fakes built with no IO.
type discard struct{}

func (discard) Append(rec events.Record) (events.Record, error) { return rec, nil }

// catalogPlan builds every fake s plays into one plan, sharing what a
// world's fakes share, with each front and Node listening at a stand-in
// address.
func catalogPlan(t *testing.T, s scenario.Scenario) *fault.Plan {
	t.Helper()
	names := make([]string, len(s.Nodes))
	for i, n := range s.Nodes {
		names[i] = n.Name
	}
	planned := planFronts(fakes, names, s.Releases, s.Leecher)
	plan := fault.NewPlan(planned, nil)
	table := make(fake.Fronts, len(planned))
	for i, p := range planned {
		table[i] = fake.Front{Target: p.Target, Node: p.Origin, Address: fake.Address{AddrPort: netip.AddrPortFrom(netip.MustParseAddr("127.0.0.1"), uint16(1024+i))}}
	}
	shared, files := fake.NewShared(), t.TempDir()
	for _, spec := range fakes {
		if !plays(spec, s) {
			continue
		}
		env := fake.NewEnv(s, spec, slog.New(slog.DiscardHandler), plan, discard{})
		env.Shared, env.Releases, env.Fronts, env.Files, env.Dir = shared, &releases.Catalog{}, table, files, t.TempDir()
		env.Listeners = func(string) (node.Listeners, error) {
			return node.Listeners{HTTP: netip.MustParseAddrPort("127.0.0.1:8484")}, nil
		}
		var err error
		if spec.NewUDP != nil {
			_, err = spec.NewUDP(s, env)
		} else {
			_, err = spec.New(s, env)
		}
		if err != nil {
			t.Fatalf("catalog %s: %v", s.Name, err)
		}
	}
	return plan
}

func TestCatalogFaultsResolve(t *testing.T) {
	for _, name := range scenario.Catalog() {
		s, err := scenario.Load(name)
		if err != nil {
			t.Fatal(err)
		}
		plan := catalogPlan(t, s)
		for _, r := range s.Faults {
			if _, err := plan.Set(r); err != nil {
				t.Errorf("catalog %s fault %s: %v", name, r.ID, err)
			}
		}
	}
	s, err := scenario.Load("music")
	if err != nil {
		t.Fatal(err)
	}
	plan := catalogPlan(t, s)
	for _, c := range []struct {
		rule fault.Rule
		want string
	}{
		{fault.Rule{ID: "x", Target: "music-meta", Route: "artists", Fault: fault.Hang{}}, "music-meta serves no route artists"},
		{fault.Rule{ID: "x", Target: "music-meta", Route: "artist", Params: map[string]string{"id": "1"}, Fault: fault.Hang{}}, "route artist of music-meta has no path value id"},
		{fault.Rule{ID: "x", Target: "music-meta", Route: "artist", Fault: fault.Throttle(1024)}, "throttle=1KiB/s is a connection fault and takes no route or params"},
		{fault.Rule{ID: "x", Target: "musicmeta", Fault: fault.Hang{}}, "no target musicmeta"},
	} {
		if _, err := plan.Set(c.rule); err == nil || err.Error() != c.want {
			t.Errorf("Set(%+v) = %v, want %s", c.rule, err, c.want)
		}
	}
}
