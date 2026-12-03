package nodes

import (
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jatassi/slipstream/internal/health"
	"github.com/jatassi/slipstream/internal/role"
)

func fits(at time.Time, ps ...role.Probe) []role.ProbeResult {
	out := make([]role.ProbeResult, len(ps))
	for i, p := range ps {
		out[i] = role.ProbeResult{Probe: p, Fit: role.Fits, At: at}
	}
	return out
}

// everyFit is a verdict that fits for every probe, on both Nodes.
func everyFit() map[ID][]role.ProbeResult {
	return map[ID][]role.ProbeResult{
		home: fits(start, role.Probes()...),
		box:  fits(start, role.Probes()...),
	}
}

func with(probes map[ID][]role.ProbeResult, node ID, p role.ProbeResult) map[ID][]role.ProbeResult {
	out := maps.Clone(probes)
	out[node] = slices.Clone(out[node])
	for i := range out[node] {
		if out[node][i].Probe == p.Probe {
			out[node][i] = p
		}
	}
	return out
}

func key(parts ...string) health.Key { return health.KeyOf(parts...) }

func notUpdating(ID) UpdateStanding { return NotUpdating{} }

// awayAt is the cluster with seedbox last seen and gone an hour in, at
// the given time after it left.
func awayAt(after time.Duration) *Board {
	in := cluster()
	in.node(box).seen = start.Add(time.Hour)
	in.detach(box, start.Add(time.Hour))
	return in.at(start.Add(time.Hour + after))
}

// withCrate is awayAt with crate, which holds nothing, in step or gone
// since start.
func withCrate(crateOffline bool, after time.Duration) *Board {
	in := cluster()
	in.nodes = append(in.nodes, nodeIn{id: crate, name: "crate", attached: true, since: start, seen: start})
	in.node(box).seen = start.Add(time.Hour)
	in.detach(box, start.Add(time.Hour))
	if crateOffline {
		in.detach(crate, start)
	}
	return in.at(start.Add(time.Hour + after))
}

func TestTheNodesItemsFollowTheBoardAndTheProbes(t *testing.T) {
	failing := role.ProbeResult{Probe: role.EngineStarts, Fit: role.Fails, Reason: role.DownloadsNotWritable, At: start}
	weak := role.ProbeResult{Probe: role.EngineStarts, Fit: role.Weak, Reason: role.DownloadsOnNetworkShare, At: start}
	mismatched := cluster()
	mismatched.node(box).attached, mismatched.node(box).mismatched = false, true
	for _, c := range []struct {
		name   string
		board  *Board
		probes map[ID][]role.ProbeResult
		// update is seedbox's update standing, NotUpdating when nil.
		update UpdateStanding
		// following is the Nodes yet to connect after a Controller change.
		following []Following
		items     map[health.Key]health.Level
		unsure    []health.Key
		// redirectorOffline is whether a following item says its
		// redirector is offline.
		redirectorOffline bool
	}{
		{
			name:  "every Node in step with fitting probes",
			board: cluster().at(start), probes: everyFit(),
		},
		{
			name:  "no verdicts since the Controller started",
			board: cluster().at(start), probes: map[ID][]role.ProbeResult{home: fits(start, role.DataWritable)},
			unsure: []health.Key{key(home.String(), "ffmpeg-runs"), key(home.String(), "listener-up"), key(box.String(), "engine-starts")},
		},
		{
			name:  "a failing probe for a Role the Node holds",
			board: cluster().at(start), probes: with(everyFit(), box, failing),
			items: map[health.Key]health.Level{key(box.String(), "engine-starts"): health.Fail},
		},
		{
			name:  "an engine that can't listen, which Download Clients reports",
			board: cluster().at(start), probes: with(everyFit(), box, role.ProbeResult{Probe: role.EngineStarts, Fit: role.Fails, Reason: role.EngineNotListening, At: start}),
		},
		{
			name:  "a weak probe for a Role the Node holds",
			board: cluster().at(start), probes: with(everyFit(), box, weak),
			items: map[health.Key]health.Level{key(box.String(), "engine-starts"): health.Warn},
		},
		{
			name:  "ffmpeg that fails its test run",
			board: cluster().at(start), probes: with(everyFit(), home, role.ProbeResult{Probe: role.FFmpegRuns, Fit: role.Fails, Reason: role.FFmpegFails, At: start}),
			items: map[health.Key]health.Level{key(home.String(), "ffmpeg-runs"): health.Fail},
		},
		{
			name:  "ffmpeg that converts on the processor alone",
			board: cluster().at(start), probes: with(everyFit(), home, role.ProbeResult{Probe: role.FFmpegRuns, Fit: role.Weak, Reason: role.NoGPU, At: start}),
		},
		{
			name:  "ffmpeg before its first test run answers",
			board: cluster().at(start), probes: with(everyFit(), home, role.ProbeResult{Probe: role.FFmpegRuns, Fit: role.Weak, Reason: role.FFmpegTesting, At: start}),
			unsure: []health.Key{key(home.String(), "ffmpeg-runs")},
		},
		{
			name:  "a failing probe for a Role the Node doesn't hold",
			board: cluster().at(start), probes: with(everyFit(), home, failing),
		},
		{
			name:  "a Node reconnecting",
			board: awayAt(30 * time.Second), probes: with(everyFit(), box, failing),
			unsure: []health.Key{key(box.String()), key(box.String(), "engine-starts")},
		},
		{
			name:  "a Node offline inside its grace",
			board: awayAt(2 * time.Minute), probes: everyFit(),
			unsure: []health.Key{key(box.String()), key(box.String(), "engine-starts")},
		},
		{
			name:  "a Node offline past its grace",
			board: awayAt(15 * time.Minute), probes: everyFit(),
			items:  map[health.Key]health.Level{key(box.String()): health.Fail, key("covering", "searching"): health.Warn},
			unsure: []health.Key{key(box.String(), "engine-starts")},
		},
		{
			name:  "a Node on another version",
			board: mismatched.at(start), probes: everyFit(),
			items:  map[health.Key]health.Level{key(box.String()): health.Fail},
			unsure: []health.Key{key(box.String(), "engine-starts")},
		},
		{
			name:  "a Node on another version while it updates",
			board: mismatched.at(start), probes: everyFit(), update: Updating{},
			unsure: []health.Key{key(box.String()), key(box.String(), "engine-starts")},
		},
		{
			name:  "a Node that couldn't update",
			board: mismatched.at(start), probes: everyFit(), update: UpdateFailed{Version: "2.5.1", Still: "2.5.0"},
			items:  map[health.Key]health.Level{key(box.String()): health.Fail},
			unsure: []health.Key{key(box.String(), "engine-starts")},
		},
		{
			name:  "a Docker Node to pull",
			board: mismatched.at(start), probes: everyFit(), update: ManualUpdate{Version: "2.5.1", Still: "2.5.0", Pull: "ghcr.io/jatassi/slipstream:2.5.1"},
			items:  map[health.Key]health.Level{key(box.String()): health.Fail},
			unsure: []health.Key{key(box.String(), "engine-starts")},
		},
		{
			name:  "a Node yet to connect while its redirector runs",
			board: withCrate(false, 2*time.Minute), probes: everyFit(), following: []Following{{Node: box, Redirector: crate, Generation: 1}},
			items:  map[health.Key]health.Level{key(box.String()): health.Warn},
			unsure: []health.Key{key(box.String(), "engine-starts")},
		},
		{
			name:  "a Node yet to connect past its grace",
			board: withCrate(false, 15*time.Minute), probes: everyFit(), following: []Following{{Node: box, Redirector: crate, Generation: 1}},
			items:  map[health.Key]health.Level{key(box.String()): health.Warn, key("covering", "searching"): health.Warn},
			unsure: []health.Key{key(box.String(), "engine-starts")},
		},
		{
			name:  "a Node yet to connect while its redirector is offline",
			board: withCrate(true, 15*time.Minute), probes: everyFit(), following: []Following{{Node: box, Redirector: crate, Generation: 1}},
			items:             map[health.Key]health.Level{key(box.String()): health.Warn, key(crate.String()): health.Fail, key("covering", "searching"): health.Warn},
			unsure:            []health.Key{key(box.String(), "engine-starts")},
			redirectorOffline: true,
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			update := c.update
			if update == nil {
				update = NotUpdating{}
			}
			a := itemsOf(c.board, c.probes, nil, func(node ID) UpdateStanding {
				if node == box {
					return update
				}
				return NotUpdating{}
			}, nil, c.following)
			if items, unsure := keysOf(a); !maps.Equal(items, c.items) || !slices.Equal(unsure, c.unsure) {
				t.Errorf("items %v and unsure %v, want %v and %v", items, unsure, c.items, c.unsure)
			}
			if len(c.following) > 0 {
				wantRedirector(t, a, c.redirectorOffline)
			}
			wantNoIDs(t, a)
		})
	}
}

func wantNoIDs(t *testing.T, a health.Answer) {
	t.Helper()
	for _, s := range says(a) {
		if strings.Contains(s.Subject+s.Text, box.String()) || strings.Contains(s.Subject+s.Text, home.String()) {
			t.Errorf("%q: %q names a Node by its id", s.Subject, s.Text)
		}
	}
}

// wantRedirector checks seedbox's following item names crate, and that it
// is offline only when it is.
func wantRedirector(t *testing.T, a health.Answer, offline bool) {
	t.Helper()
	for _, it := range a.Items {
		if it.Key == key(box.String()) && (!strings.Contains(it.Text, "crate") || strings.Contains(it.Text, "offline") != offline) {
			t.Errorf("seedbox's item says %q, want it to name crate, offline %v", it.Text, offline)
		}
	}
}

func keysOf(a health.Answer) (items map[health.Key]health.Level, unsure []health.Key) {
	items = map[health.Key]health.Level{}
	for _, it := range a.Items {
		items[it.Key] = it.Level
	}
	for _, u := range a.Unsure {
		unsure = append(unsure, u.Key)
	}
	return items, unsure
}

func says(a health.Answer) []health.Says {
	var out []health.Says
	for _, it := range a.Items {
		out = append(out, it.Says)
	}
	for _, u := range a.Unsure {
		out = append(out, u.Says)
	}
	return out
}

func TestTheNodesItemsLinkToWhatToDo(t *testing.T) {
	lapsed := itemsOf(awayAt(15*time.Minute), everyFit(), nil, notUpdating, nil, nil)
	want := []health.Item{
		{Key: key(box.String()), Level: health.Fail, Says: health.Says{
			Subject: "seedbox",
			Detail:  []health.Fact{{Label: "Offline since", At: start.Add(time.Hour)}},
			Action:  health.LinkAction("/nodes/"+box.String(), "Open seedbox"),
		}},
		{Key: key("covering", "searching"), Level: health.Warn, Says: health.Says{
			Subject: "Searching on home",
			Action:  health.LinkAction("/nodes/"+box.String(), "Open seedbox"),
		}},
	}
	if !slices.EqualFunc(lapsed.Items, want, sameItem) {
		t.Errorf("past the grace the items are %+v, want %+v", lapsed.Items, want)
	}
	relay := cluster()
	relay.node(box).assigned = role.Of(role.Relaying)
	relay.node(box).seen = start.Add(time.Hour)
	relay.detach(box, start.Add(time.Hour))
	relayLapsed := itemsOf(relay.at(start.Add(time.Hour+15*time.Minute)), everyFit(), nil, notUpdating, func(ID) int { return 3 }, nil)
	if got, want := relayLapsed.Items, []health.Item{{Key: key(box.String()), Level: health.Fail, Says: health.Says{
		Subject: "seedbox",
		Detail:  []health.Fact{{Label: "Offline since", At: start.Add(time.Hour)}},
		Action:  health.LinkAction("/nodes/"+box.String()+"/relay", "Replace relay"),
	}}}; !slices.EqualFunc(got, want, sameItem) || !strings.Contains(got[0].Text, "3 routes") {
		t.Errorf("past the grace a Relay Node's items are %+v, want %+v naming its 3 routes", got, want)
	}
	failing := role.ProbeResult{Probe: role.EngineStarts, Fit: role.Fails, Reason: role.DownloadsNotWritable, At: start}
	probed := itemsOf(cluster().at(start), with(everyFit(), box, failing), nil, notUpdating, nil, nil)
	if got, want := probed.Items, []health.Item{{Key: key(box.String(), "engine-starts"), Level: health.Fail, Says: health.Says{
		Subject: "Downloading on seedbox",
		Detail:  []health.Fact{{Label: "Probed", At: start}},
		Action:  health.CheckAction(),
	}}}; !slices.EqualFunc(got, want, sameItem) {
		t.Errorf("a failing probe's items are %+v, want %+v", got, want)
	}
	skipped := itemsOf(cluster().at(start), everyFit(), map[ID]role.Rejected{box: {Count: 1, Last: start}}, notUpdating, nil, nil)
	if got, want := skipped.Items, []health.Item{{Key: key(box.String(), "rejected"), Level: health.Warn, Says: health.Says{
		Subject: "seedbox",
		Detail:  []health.Fact{{Label: "Last skipped", At: start}},
		Action:  health.CheckAction(),
	}}}; !slices.EqualFunc(got, want, sameItem) {
		t.Errorf("a skipped report's items are %+v, want %+v", got, want)
	}
}

// sameItem compares every fact of item a with want b, and holds that a
// says something, whatever its words.
func sameItem(a, b health.Item) bool {
	return a.Key == b.Key && a.Level == b.Level && a.Subject == b.Subject && a.Text != "" && a.Action == b.Action &&
		slices.EqualFunc(a.Detail, b.Detail, func(x, y health.Fact) bool { return x.Label == y.Label && x.Text == y.Text && x.At.Equal(y.At) })
}

func TestEveryProbeReasonSaysWhatToDo(t *testing.T) {
	for _, r := range role.ProbeReasons() {
		if probeFixes[r] == "" {
			t.Errorf("probe reason %s has no fix", r)
		}
	}
}

// TestAPendingNodesHealthIsOneReconcilingLink has seedbox wait to be
// adopted: its one item warns with the Keeping line and opens Reconciling,
// and home, not pending, has none.
func TestAPendingNodesHealthIsOneReconcilingLink(t *testing.T) {
	in := cluster()
	b := in.node(box)
	b.assigned, b.work, b.pending = role.Of(role.Searching), role.Of(role.Downloading), true
	got := itemsOf(in.at(start), everyFit(), nil, notUpdating, nil, nil)
	want := []health.Item{{Key: key(box.String(), "pending"), Level: health.Warn, Says: health.Says{
		Subject: "seedbox",
		Action:  health.LinkAction("/reconciling", "Open Reconciling"),
	}}}
	if !slices.EqualFunc(got.Items, want, sameItem) || len(got.Unsure) != 0 {
		t.Errorf("a pending Node's items are %+v and unsure %+v, want %+v alone", got.Items, got.Unsure, want)
	}
}
