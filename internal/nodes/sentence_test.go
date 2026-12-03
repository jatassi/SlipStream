package nodes

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jatassi/slipstream/internal/role"
)

// TestTheSentenceSaysWhatStandsOut checks the Nodes page's sentence names
// the Nodes that stand out, and only those, with the state each is in.
func TestTheSentenceSaysWhatStandsOut(t *testing.T) {
	crateIn := nodeIn{id: crate, name: "crate", assigned: role.Of(role.Searching), attached: true, since: start, seen: start}
	for _, tc := range []struct {
		name  string
		edit  func(in *inputs)
		at    time.Duration
		names []string
		state string
		// following is seedbox yet to connect through crate.
		following bool
	}{
		{"one Node", func(in *inputs) { in.nodes = in.nodes[:1] }, 0, []string{"home"}, "only", false},
		{"two in step", func(*inputs) {}, 0, nil, "online", false},
		{"three in step", func(in *inputs) { in.nodes = append(in.nodes, crateIn) }, 0, nil, "3", false},
		{"a blip", func(in *inputs) { in.detach(box, start) }, 30 * time.Second, []string{"seedbox"}, "reconnecting", false},
		{"offline within the grace", func(in *inputs) { in.detach(box, start) }, 5 * time.Minute, []string{"seedbox"}, "offline", false},
		{"lapsed and covered", func(in *inputs) { in.detach(box, start) }, 15 * time.Minute, []string{"home", "seedbox"}, "searching", false},
		{"two lapsed and covered", func(in *inputs) {
			in.nodes = append(in.nodes, crateIn)
			in.detach(box, start)
			in.detach(crate, start)
		}, 15 * time.Minute, []string{"crate", "home", "seedbox"}, "searching", false},
		{"back and settling", func(in *inputs) {
			in.detach(box, start)
			in.attach(box, start.Add(20*time.Minute))
		}, 20 * time.Minute, []string{"home", "seedbox"}, "back online", false},
		{"mismatched", func(in *inputs) {
			in.detach(box, start)
			in.node(box).mismatched = true
		}, 5 * time.Minute, []string{"seedbox"}, "version", false},
		{"draining", func(in *inputs) {
			b := in.node(box)
			b.assigned, b.work = role.Of(role.Searching), role.Of(role.Downloading)
		}, 0, []string{"seedbox"}, "finishing", false},
		{"writing off", func(in *inputs) {
			b := in.node(box)
			b.assigned, b.work, b.forfeit = role.Of(role.Searching), role.Of(role.Downloading), role.Of(role.Downloading)
		}, 0, []string{"seedbox"}, "giving up", false},
		{"yet to connect, its redirector running", func(in *inputs) {
			in.nodes = append(in.nodes, crateIn)
			in.detach(box, start)
		}, 5 * time.Minute, []string{"crate", "home", "seedbox"}, "1 of 2", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := cluster()
			tc.edit(in)
			var following []Following
			if tc.following {
				following = []Following{{Node: box, Redirector: crate, Generation: 1}}
			}
			got := sentence(in.at(start.Add(tc.at)), following)
			var named []string
			for _, n := range []string{"crate", "home", "seedbox"} {
				if strings.Contains(got, n) {
					named = append(named, n)
				}
			}
			if !slices.Equal(named, tc.names) || !strings.Contains(got, tc.state) {
				t.Errorf("sentence = %q, want it to name %v and say %q", got, tc.names, tc.state)
			}
		})
	}
}
