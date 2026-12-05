package requestsapi_test

import (
	"fmt"
	"math/rand/v2"
	"net/http"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/jatassi/slipstream/fakes/scenario"
	"github.com/jatassi/slipstream/fakes/world/sim"
	"github.com/jatassi/slipstream/internal/requests/requeststest"
	"go.yaml.in/yaml/v3"
)

// readyWait has Ada set how long Ready to watch waits.
func readyWait(t *testing.T, w *requeststest.World, ada requeststest.Person, d time.Duration) {
	t.Helper()
	body := map[string]any{"values": map[string]int64{"requests.readyWait": int64(d / time.Second)}}
	if a := w.Call(t, ada, http.MethodPut, "/api/v1/requests/settings", body); a.Status != http.StatusOK {
		t.Fatalf("setting Ready to watch's wait to %s = %d %s, want 200", d, a.Status, a.Body)
	}
}

// seasonsOf is how many levels each of landingTitles has: one Item each,
// with a release of its own.
const seasonsOf = 4

// landingTitles are the Works the schedules request, one each.
var landingTitles = []string{
	"The Lantern Keepers", "Harbor Nights", "Copper Lighthouse", "Saltwind", "Fennel Road", "Owl Ledger",
	"Tidewater Choir", "Glass Orchard", "Rookery Lane", "Pebble Index", "Morrow Signal", "Cinder Bay",
}

// releaseOf is the release of title's level n.
func releaseOf(title string, n int) string {
	return strings.ReplaceAll(title, " ", ".") + fmt.Sprintf(".S%02dE01.1080p.WEB-DL.H264-FKW", n)
}

// landingCatalog lists each of landingTitles with its levels and their
// releases, as a Scenario's catalog lists them, since core code names no
// Content Type.
func landingCatalog(s *scenario.Scenario) {
	var catalog, releases strings.Builder
	catalog.WriteString("series:\n")
	for i, title := range landingTitles {
		id := 9100301 + i
		fmt.Fprintf(&catalog, "  - {id: %d, name: %s, status: ended, seasons: [", id, title)
		for n := 1; n <= seasonsOf; n++ {
			fmt.Fprintf(&catalog, "{number: %d, episodes: [{id: %d, number: 1, name: Part %d, aired: 2019-0%d-07}]}, ", n, 9130000+100*i+n, n, n)
			fmt.Fprintf(&releases, "- {name: %s, tvdb: {series: %d, season: %d, episode: 1}, video: {width: 1920, height: 1080, seconds: 6}, seeders: 12, seeded: true, advertised_size: 2GiB}\n",
				releaseOf(title, n), id, n)
		}
		catalog.WriteString("]}\n")
	}
	if err := yaml.Unmarshal([]byte(catalog.String()), &s.TVDB); err != nil {
		panic(err)
	}
	var rs []scenario.Release
	if err := yaml.Unmarshal([]byte(releases.String()), &rs); err != nil {
		panic(err)
	}
	s.Releases = append(s.Releases, rs...)
}

// landings is the World every schedule runs on: Sam requests, with a
// Webhook with every switch on, Lin follows, and the seedbox downloads
// every release at once and never stalls one.
type landings struct {
	w             *requeststest.World
	sink          *requeststest.Sink
	ada, sam, lin requeststest.Person
	ct            requeststest.Type
}

func newLandings(t *testing.T) *landings {
	t.Helper()
	w := requeststest.New(t, quiet, landingCatalog)
	e := &landings{w: w, sink: w.ServeSink(t), ada: w.Admin(t, "Ada Okafor"), sam: w.Member(t, "Sam Reed", nil), lin: w.Member(t, "Lin Park", nil)}
	_, e.ct = w.Types(t, e.ada)
	w.Connect(t, e.sam, hook(e.sink, "/sam", nil))
	w.AutoApprove(t, e.ada, e.sam, map[string]int{e.ct.ID: 100})
	cards := requeststest.Decode[struct {
		Cards []struct {
			NodeID   string `json:"nodeId"`
			NodeName string `json:"nodeName"`
		} `json:"cards"`
	}](t, w.Keyed(t, http.MethodGet, "/api/v1/download-clients", nil), http.StatusOK).Cards
	for _, c := range cards {
		unbounded := map[string]int64{"activeDownloads": 0, "stalledAfter": int64(aDay / time.Second)}
		if a := w.Keyed(t, http.MethodPatch, "/api/v1/download-clients/"+c.NodeID+"/settings", unbounded); a.Status != http.StatusOK {
			t.Fatalf("unbounding %s's downloads = %d %s, want 200", c.NodeName, a.Status, a.Body)
		}
	}
	return e
}

// landing is one Request of a schedule: its Work's title and the levels
// it touches, in tree order, by number.
type landing struct {
	*landings
	title   string
	id      string
	touches []int
}

// ask has Sam request title's levels, by number, picked whole or, with
// items, by their one Item each, with every release held, and Lin
// follow it.
func (e *landings) ask(t *testing.T, title string, levels []int, items bool) *landing {
	t.Helper()
	w := e.w
	for n := 1; n <= seasonsOf; n++ {
		w.Pace(t, releaseOf(title, n), 0)
	}
	key := w.Key(t, e.ct, title)
	rec := w.Record(t, e.ct.ID, key)
	a := asked{ContentType: e.ct.ID, Key: key}
	for _, n := range levels {
		l := rec.Levels[n-1]
		if items {
			a.Items = append(a.Items, rec.Items[l.Key][0].Key)
		} else {
			a.Levels = append(a.Levels, l.Key)
		}
	}
	id := requeststest.Decode[struct {
		Request memberRequest `json:"request"`
	}](t, w.Call(t, e.sam, http.MethodPost, mine, a), http.StatusCreated).Request.ID
	w.FollowAs(t, e.lin, id)
	return &landing{landings: e, title: title, id: id, touches: levels}
}

// land lets level n's release download, and waits until the Admin reads
// the level ready to watch.
func (l *landing) land(t *testing.T, n int) {
	t.Helper()
	l.w.Pace(t, releaseOf(l.title, n), sim.PayloadSize)
	at := slices.Index(l.touches, n)
	l.w.Until(t, fmt.Sprintf("level %d of %s is ready to watch", n, l.title), 3*time.Minute, func() bool {
		s := requeststest.Decode[staged](t, l.w.Call(t, l.ada, http.MethodGet, "/api/v1/requests/"+l.id, nil), http.StatusOK)
		return len(s.Levels) > at && s.Levels[at].Stage == "available"
	})
}

// ready is the ready to watch rows as reads of l, oldest first.
func (l *landing) ready(t *testing.T, as requeststest.Person) []heardRow {
	t.Helper()
	var out []heardRow
	for _, r := range slices.Backward(l.w.Notifications(t, as)) {
		if (r.Event == "request_ready" || r.Event == "request_level_ready") && strings.Contains(r.Title, l.title) {
			out = append(out, heardRow{r.Event, r.Title, r.Line})
		}
	}
	return out
}

// posts is how many posts Sam's Webhook received about l.
func (l *landing) posts() int {
	n := 0
	for _, p := range l.sink.Received() {
		if strings.Contains(p.Title, l.title) {
			n++
		}
	}
	return n
}

// levelStamps is how many level ready History entries the library holds.
func (e *landings) levelStamps(t *testing.T) int {
	t.Helper()
	var n int
	if err := e.w.Lib().QueryRowContext(t.Context(), "SELECT count(*) FROM history_event WHERE kind = 'request_level_ready'").Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// check reads, past every window, Sam's and Lin's rows and the posts
// about l against sam, and the level ready entries recorded since stamps
// were counted against want.
func (l *landing) check(t *testing.T, name string, wait time.Duration, stamps, want int, sam []heardRow) {
	t.Helper()
	l.w.Advance(wait + time.Minute)
	if got := l.ready(t, l.sam); !slices.Equal(got, sam) {
		t.Errorf("%s: Sam reads %+v, want %+v", name, got, sam)
	}
	if got, lin := l.ready(t, l.lin), lins(sam); !slices.Equal(got, lin) {
		t.Errorf("%s: Lin reads %+v, want %+v", name, got, lin)
	}
	if got := l.posts(); got != len(sam) {
		t.Errorf("%s: Sam's Webhook heard %d posts, want %d", name, got, len(sam))
	}
	if got := l.levelStamps(t) - stamps; got != want {
		t.Errorf("%s: %d level ready entries recorded, want %d", name, got, want)
	}
}

// levelsReady is the title naming levels of title ready to watch, a run
// of consecutive numbers.
func levelsReady(title string, levels ...int) heardRow {
	first, last := levels[0], levels[len(levels)-1]
	words := fmt.Sprintf("Season %d of %s is ready to watch", first, title)
	switch {
	case len(levels) == 2:
		words = fmt.Sprintf("Seasons %d and %d of %s are ready to watch", first, last, title)
	case len(levels) > 2:
		words = fmt.Sprintf("Seasons %d to %d of %s are ready to watch", first, last, title)
	}
	return heardRow{"request_level_ready", words, ""}
}

func wholeReady(title, line string) heardRow {
	return heardRow{"request_ready", title + " is ready to watch", line}
}

// schedule is one Request's landings: the levels it picks, by number,
// whole or by their Items, the wait, and what happens in order.
type schedule struct {
	name   string
	levels []int
	items  bool
	wait   time.Duration
	// steps are level numbers to land and funcs to run, in order.
	steps []any
	// stamps is how many level ready entries History records.
	stamps int
	// rows are Sam's ready rows, oldest first, given the title.
	rows func(title string) []heardRow
}

func (c schedule) run(t *testing.T, e *landings, title string) {
	t.Helper()
	readyWait(t, e.w, e.ada, c.wait)
	stamps := e.levelStamps(t)
	l := e.ask(t, title, c.levels, c.items)
	for _, s := range c.steps {
		switch s := s.(type) {
		case int:
			l.land(t, s)
		case func(*testing.T, *requeststest.World):
			s(t, e.w)
		}
	}
	l.check(t, c.name, c.wait, stamps, c.stamps, c.rows(title))
}

func after(by string) string { return "That's everything " + by + " requested." }

// lins is sam's rows as Lin, who follows, reads them.
func lins(sam []heardRow) []heardRow {
	out := slices.Clone(sam)
	for i, r := range out {
		if r.line == after("you") {
			out[i].line = after("Sam Reed")
		}
	}
	return out
}

func later(d time.Duration) func(*testing.T, *requeststest.World) {
	return func(_ *testing.T, w *requeststest.World) { w.Advance(d) }
}

// randomLandings lands three of four levels picked whole, each a random
// gap after the last, well inside the open window or past it, under a
// random wait, and holds the fourth so the Request is never whole: each
// window's levels are one notice.
func randomLandings(r *rand.Rand, title string) schedule {
	wait := time.Duration(2+r.IntN(5)) * time.Minute
	steps, windows := []any{1}, [][]int{{1}}
	for n := 2; n <= 3; n++ {
		gap := wait / 4
		if r.IntN(2) == 0 {
			gap = wait + time.Minute
			windows = append(windows, nil)
		}
		windows[len(windows)-1] = append(windows[len(windows)-1], n)
		steps = append(steps, later(gap), n)
	}
	return schedule{
		name: fmt.Sprintf("%s under a %s wait", title, wait), levels: []int{1, 2, 3, 4}, wait: wait, steps: steps, stamps: 3,
		rows: func(title string) []heardRow {
			var out []heardRow
			for _, w := range windows {
				out = append(out, levelsReady(title, w...))
			}
			return out
		},
	}
}

// Ready to watch notices for one Request inside the wait reach each
// target once, as the newest: seasons that land inside the wait are one
// notice, a later one names only itself, the whole Request after an
// earlier notice says that's everything, and inside the only window
// replaces the level notice. A Request picking fewer than two levels
// whole is never stamped by level, and a restart after the stamp
// delivers once. Over random gaps and waits, every stamped level is named exactly
// once. Time moves only through the World's clock.
func TestSeasonsReadyToWatch(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		e := newLandings(t)
		restart := func(t *testing.T, w *requeststest.World) { w.Restart(t) }
		failNext := func(t *testing.T, w *requeststest.World) { w.FailNextRead(t) }
		cases := []schedule{
			{
				name: "two seasons 5 minutes apart inside the wait, then the whole Request", levels: []int{1, 2, 3}, wait: 10 * time.Minute,
				steps: []any{1, later(5 * time.Minute), 2, later(10 * time.Minute), 3}, stamps: 2,
				rows: func(title string) []heardRow {
					return []heardRow{levelsReady(title, 1, 2), wholeReady(title, after("you"))}
				},
			},
			{
				name: "a season after the release names only itself", levels: []int{1, 2, 3}, wait: 5 * time.Minute,
				steps: []any{1, later(6 * time.Minute), 2}, stamps: 2,
				rows: func(title string) []heardRow { return []heardRow{levelsReady(title, 1), levelsReady(title, 2)} },
			},
			{
				name: "a pass that fails as a season lands after the window closed", levels: []int{1, 2, 3}, wait: 2 * time.Minute,
				steps: []any{1, later(3 * time.Minute), failNext, 2}, stamps: 2,
				rows: func(title string) []heardRow { return []heardRow{levelsReady(title, 1), levelsReady(title, 2)} },
			},
			{
				name: "the whole Request inside the only window", levels: []int{1, 2, 3}, wait: 10 * time.Minute,
				steps: []any{1, later(time.Minute), 2, later(time.Minute), 3}, stamps: 2,
				rows: func(title string) []heardRow { return []heardRow{wholeReady(title, "")} },
			},
			{
				name: "a two-level Request: one level notice, then the whole", levels: []int{1, 2}, wait: 3 * time.Minute,
				steps: []any{1, later(4 * time.Minute), 2}, stamps: 1,
				rows: func(title string) []heardRow {
					return []heardRow{levelsReady(title, 1), wholeReady(title, after("you"))}
				},
			},
			{
				name: "a one-level Request is never stamped by level", levels: []int{1}, wait: 3 * time.Minute,
				steps: []any{1}, rows: func(title string) []heardRow { return []heardRow{wholeReady(title, "")} },
			},
			{
				name: "an Item-picks Request is never stamped by level", levels: []int{1, 2}, items: true, wait: 3 * time.Minute,
				steps: []any{1, later(4 * time.Minute), 2}, rows: func(title string) []heardRow { return []heardRow{wholeReady(title, "")} },
			},
		}
		r := rand.New(rand.NewPCG(42, 0)) //nolint:gosec // a fixed draw the test replays
		for i := len(cases); i < len(landingTitles)-1; i++ {
			cases = append(cases, randomLandings(r, landingTitles[i]))
		}
		cases = append(cases, schedule{
			name: "a restart after the stamp's commit delivers once", levels: []int{1, 2, 3}, wait: 3 * time.Minute,
			steps: []any{1, restart}, stamps: 1,
			rows: func(title string) []heardRow { return []heardRow{levelsReady(title, 1)} },
		})
		for i, c := range cases {
			c.run(t, e, landingTitles[i])
		}
	})
}
