package nodes_test

import (
	"strings"
	"testing"

	"github.com/jatassi/slipstream/internal/nodes"
	"github.com/jatassi/slipstream/internal/role"
)

// TestEveryEffectNamesItsFacts renders each kind of Effect, and a drain for
// each mix of torrents with and without a seeding goal: its words name the
// Nodes, the Role and the counts it carries.
func TestEveryEffectNamesItsFacts(t *testing.T) {
	torrent := nodes.Noun{One: "torrent", Many: "torrents"}
	root := nodes.Noun{One: "root", Many: "roots"}
	routes := nodes.Held{Units: 1, Noun: nodes.Noun{One: "route", Many: "routes"}}
	drains := func(r role.Name, h nodes.Held) nodes.Effect { return nodes.Drains{Node: seedbox, Role: r, Held: h} }
	for _, c := range []struct {
		effect nodes.Effect
		facts  []string
		// unsaid is facts the words leave out.
		unsaid []string
	}{
		{nodes.Gains{Node: seedbox, Role: role.Relaying}, []string{"seedbox", "Relaying"}, nil},
		{nodes.LetsGo{Node: seedbox, Role: role.Subtitles}, []string{"seedbox", "Subtitles"}, nil},
		{drains(role.Downloading, nodes.Held{Units: 12, Noun: torrent, Bytes: 41 << 30}), []string{"seedbox", "Downloading", "12 torrents (41 GB)"}, nil},
		{drains(role.Downloading, nodes.Held{Units: 12, Noun: torrent, Bytes: 41 << 30, EndlessUnits: 12}), []string{"12 torrents"}, nil},
		{drains(role.Downloading, nodes.Held{Units: 12, Noun: torrent, Bytes: 41 << 30, EndlessUnits: 4}), []string{"8 torrents", "4 torrents"}, nil},
		{drains(role.Storage, nodes.Held{Units: 2, Noun: root, EndlessUnits: 2}), []string{"Storage", "2 roots"}, nil},
		{nodes.HandedBack{Role: role.Downloading, From: []nodes.Named{seedbox}, To: home}, []string{"home", "Downloading"}, nil},
		{nodes.Pinned{Node: home, Role: role.Serving}, []string{"home", "Serving"}, nil},
		{nodes.Moves{Role: role.Searching, From: seedbox, To: home, Held: indexers}, []string{"3 Indexers", "home"}, nil},
		{nodes.WritesOff{Node: seedbox, Role: role.Downloading, Held: torrents}, []string{"seedbox", "Downloading", "3 torrents (41 GB)"}, nil},
		{drains(role.Relaying, routes), []string{"seedbox", "Stop the old relay"}, []string{"1 route"}},
		{nodes.WritesOff{Node: seedbox, Role: role.Relaying, Held: routes}, []string{"seedbox"}, []string{"1 route"}},
		{nodes.Leaves{Node: seedbox}, []string{"seedbox"}, nil},
	} {
		words := c.effect.Words()
		wantFacts(t, words, c.facts...)
		for _, f := range c.unsaid {
			if strings.Contains(words, f) {
				t.Errorf("%q names %q", words, f)
			}
		}
	}
}
