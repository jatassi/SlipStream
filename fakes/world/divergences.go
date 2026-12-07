package world

import (
	"path"
	"slices"
	"strings"

	"github.com/jatassi/slipstream/fakes/world/internal/setup"
	"github.com/jatassi/slipstream/internal/node"
)

type divergence struct {
	id          string
	keyPatterns []string
	env         []string
	// settings are database setting keys the world sets through the API.
	settings []string
	reason   string
	spec     string
}

var divergences = []divergence{
	{
		id:          "loopback-listen",
		keyPatterns: []string{"*.listen"},
		reason:      "Every listener binds its Node's own 127.0.0.N on port 0, the torrent client's on a port the world picked, since port 0 makes it draw from the seed concurrent runs share.",
		spec:        "#130",
	},
	{
		id:          "loopback-peers",
		keyPatterns: []string{"torrent.loopback_peers"},
		reason:      "Every peer in the world is on loopback, so a loopback peer that connects in proves a Node's listen port, and a Node keeps a connection to each peer on 127.0.0.1.",
		spec:        "#153",
	},
	{
		id:          "seed",
		keyPatterns: []string{"seed"},
		reason:      "Each Node's seed is <scenario seed>/<node>, so runs replay. Production draws a random one.",
		spec:        "#127",
	},
	{
		id:          "node-name",
		keyPatterns: []string{"name"},
		reason:      "Each Node is named as in its Scenario, since every Node of a run shares the host name.",
		spec:        "#132",
	},
	{
		id:          "relay-ports",
		keyPatterns: []string{"relaying.port_offset"},
		reason:      "In a Scenario with a network, each Node's relay binds every public port at an offset the world draws for that Node, so a relay runs without root and several share one host.",
		spec:        "#177",
	},
	{
		id:          "relay-source",
		keyPatterns: []string{"relaying.proxy_from"},
		reason:      "In a Scenario with a network, each Node's relay reads a PROXY v2 header on every connection from 127.0.0.1, where the outside dialer and the CA's validation front name the player or validator they carry.",
		spec:        "#177",
	},
	{
		id:          "timings",
		keyPatterns: []string{"timings.*"},
		reason:      "Protocol durations are shortened for the wall-clock tier (boundary 42).",
		spec:        "#130",
	},
	{
		id:     "test-ca",
		env:    []string{"SSL_CERT_FILE"},
		reason: "Nodes trust the run's CA and fake-acme's roots, so fakes serve real TLS with no product trust setting and a certificate fake-acme issues verifies as one from Let's Encrypt does.",
		spec:   "#130",
	},
	{
		id:     "v1-home",
		env:    []string{"HOME", "XDG_CONFIG_HOME", "LOCALAPPDATA"},
		reason: "In a Scenario with a v1 block, its Node's per-user folders lie inside the world, so the Node finds the SlipStream v1 database the world wrote where v1 keeps it by default, and never reads the host's own.",
		spec:   "#179",
	},
	{
		id:          "link-front",
		keyPatterns: []string{"link.advertise"},
		reason:      "Each Node advertises its link front, so the Node link crosses a front the fault rules play on.",
		spec:        "#135",
	},
	{
		id:       "tcp-peers",
		settings: setup.TCPPeers,
		reason:   "Nodes dial and accept peers over TCP only, since seeder fronts carry no uTP and a uTP attempt at one costs a leecher about 4 s before it falls back.",
		spec:     "#135",
	},
	{
		id:          "path-limit",
		keyPatterns: []string{"storage.path_limit"},
		reason:      "A Node may write paths no longer than Windows' 259 bytes, so a run on any OS plays the rename plan's path length rules.",
		spec:        "#149",
	},
	{
		id:          "backups-folder",
		keyPatterns: []string{"backups.folder"},
		reason:      "A Scenario can give the Controller's Backups folder a folder of its own in the data dir, so a run can mount a small volume there and prove the space refusal.",
		spec:        "#174",
	},
	{
		id:          "scripted-network",
		keyPatterns: []string{"network.script"},
		reason:      "In a Scenario with a network, each Node reads its interfaces, route, own listener's scope and firewall from fake-gateway's script, so it sits on its site's TEST-NET addresses, which it classes as global. Each UDP datagram to an IPv6 address goes to 127.0.0.1 on the same port behind a PROXY v2 header naming its source and destination, and a TCP connection to an IPv6 address goes to 127.0.0.1 on the same port with no header.",
		spec:        "#176",
	},
	{
		id:          "outside-dialer",
		keyPatterns: []string{"http.trusted_proxies"},
		reason:      "In a Scenario with a network, Nodes trust 127.0.0.1 as a proxy, so the X-Forwarded-For the outside dialer adds gives a Node the tester's scripted address.",
		spec:        "#176",
	},
	{
		id:          "release-extra-key",
		keyPatterns: []string{"updates.extra_key"},
		reason:      "In a Scenario with an updates block, each Node trusts the harness's release key beside the built-in ones, so fake-releasefeed's releases verify and their trial cues play.",
		spec:        "#182",
	},
	{
		id:          "fake-endpoints",
		keyPatterns: []string{"endpoints.*"},
		reason:      "Each boundary's endpoints point at its fake.",
		spec:        "#133",
	},
}

type setting struct {
	name     string
	env      bool
	database bool
}

func settings(overrides []node.Key, worldEnv []string) []setting {
	var out []setting
	for _, k := range overrides {
		out = append(out, setting{name: k.Key})
	}
	for _, kv := range worldEnv {
		name, _, _ := strings.Cut(kv, "=")
		out = append(out, setting{name: name, env: true})
	}
	return out
}

func databaseSettings(keys []string) []setting {
	out := make([]setting, len(keys))
	for i, k := range keys {
		out[i] = setting{name: k, database: true}
	}
	return out
}

func (d divergence) covers(s setting) bool {
	switch {
	case s.env:
		return slices.Contains(d.env, s.name)
	case s.database:
		return slices.Contains(d.settings, s.name)
	}
	return slices.ContainsFunc(d.keyPatterns, func(pattern string) bool {
		ok, _ := path.Match(pattern, s.name)
		return ok
	})
}

func diverge(settings []setting) (used map[string]bool, uncovered []string) {
	used = map[string]bool{}
	for _, s := range settings {
		i := slices.IndexFunc(divergences, func(d divergence) bool { return d.covers(s) })
		if i < 0 {
			uncovered = append(uncovered, s.name)
			continue
		}
		used[divergences[i].id] = true
	}
	return used, uncovered
}

func usedIDs(used map[string]bool) []string {
	ids := []string{}
	for _, d := range divergences {
		if used[d.id] {
			ids = append(ids, d.id)
		}
	}
	return ids
}
