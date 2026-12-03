package requestsapi_test

import (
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

const aDay = 24 * time.Hour

// read is what the walk checks of a Request as the Admin reads it.
type read struct {
	stage      string
	levels     []string
	why        []string
	gone       bool
	available  bool
	unreleased bool
	releaseDay string
}

type done struct {
	Done int64 `json:"done"`
}

type staged struct {
	Stage  string `json:"stage"`
	Levels []struct {
		Stage    string `json:"stage"`
		Progress *done  `json:"progress"`
	} `json:"levels"`
	DelayedWhy  []string   `json:"delayedWhy"`
	Gone        bool       `json:"gone"`
	Unreleased  bool       `json:"unreleased"`
	ReleaseDay  *string    `json:"releaseDay"`
	AvailableAt *time.Time `json:"availableAt"`
	WorkID      *string    `json:"workId"`
	Progress    *done      `json:"progress"`
}

func (s staged) read() read {
	r := read{stage: s.Stage, why: s.DelayedWhy, gone: s.Gone, available: s.AvailableAt != nil, unreleased: s.Unreleased}
	for _, l := range s.Levels {
		r.levels = append(r.levels, l.Stage)
	}
	if s.ReleaseDay != nil {
		r.releaseDay = *s.ReleaseDay
	}
	return r
}

func (r read) is(o read) bool {
	return r.stage == o.stage && slices.Equal(r.levels, o.levels) && slices.Equal(r.why, o.why) && r.gone == o.gone && r.available == o.available && r.unreleased == o.unreleased && r.releaseDay == o.releaseDay
}

// walker is one walk's World: Sam asked for the Request, Lin follows it
// and Ada decides. levels are the keys of the levels Sam picked.
type walker struct {
	w             *requeststest.World
	ada, sam, lin requeststest.Person
	id            string
	levels        []string
}

func (e *walker) staged(t *testing.T) staged {
	t.Helper()
	return requeststest.Decode[staged](t, e.w.Call(t, e.ada, http.MethodGet, "/api/v1/requests/"+e.id, nil), http.StatusOK)
}

func (e *walker) approve(t *testing.T) {
	t.Helper()
	if a := e.w.Call(t, e.ada, http.MethodPost, "/api/v1/requests/"+e.id+"/approve", map[string]any{}); a.Status != http.StatusOK {
		t.Fatalf("approving = %d %s, want 200", a.Status, a.Body)
	}
}

func (e *walker) remove(t *testing.T) { e.w.Remove(t, *e.staged(t).WorkID) }

// delayAfter sets the Delayed time to d, and the longest gap to gap when
// one is given.
func delayAfter(d time.Duration, gap ...time.Duration) func(t *testing.T, e *walker) {
	return func(t *testing.T, e *walker) {
		values := map[string]int64{"requests.delayedAfter": int64(d / time.Second)}
		for _, g := range gap {
			values["requests.longestGap"] = int64(g / time.Second)
		}
		body := map[string]any{"values": values}
		if a := e.w.Call(t, e.ada, http.MethodPut, "/api/v1/requests/settings", body); a.Status != http.StatusOK {
			t.Fatalf("setting the Delayed time to %s = %d %s", d, a.Status, a.Body)
		}
	}
}

// landed waits, with no pass, until the Request's file is imported.
func (e *walker) landed(t *testing.T) {
	t.Helper()
	e.w.Until(t, "the file is imported", 2*time.Minute, func() bool { return slices.Contains(e.w.Kinds(t, e.ada), "imported") })
}

// orchard is the one release of The Quiet Orchard the walk downloads.
const orchard = "The.Quiet.Orchard.2021.1080p.WEB-DL.H264-FKW"

// rarOnly leaves The Quiet Orchard three releases of only rar parts,
// which no import can read, so its third failed Grab stops the cell.
func rarOnly(s *scenario.Scenario) {
	s.Releases = nil
	for _, group := range []string{"RAR", "SFV", "PAR"} {
		name := "The.Quiet.Orchard.2021.1080p.WEB-DL.H264-" + group
		parts := []scenario.ReleaseFile{{Path: name + ".rar", Size: 1 << 20}, {Path: name + ".r00", Size: 1 << 20}}
		s.Releases = append(s.Releases, scenario.Release{Name: name, TMDBID: 9000001, Files: parts, Seeders: 30, Seeded: true, AdvertisedSize: 8 << 30})
	}
	s.Leecher = nil
}

// carrierWave is the one release of The Tin Signal's season 1 the walk
// downloads, which leaves its first episode searching.
const carrierWave = "The.Tin.Signal.S01E02.1080p.WEB-DL.H264-FKW"

func tinSignalRelease(s *scenario.Scenario) {
	var r scenario.Release
	if err := yaml.Unmarshal([]byte(tinSignalYAML), &r); err != nil {
		panic(err)
	}
	s.Releases = append(s.Releases, r)
}

// tinSignalYAML is carrierWave as a Scenario's catalog lists it, since core
// code names no Content Type.
const tinSignalYAML = `
name: ` + carrierWave + `
tvdb: {series: 9100201, season: 1, episode: 2}
video: {width: 1920, height: 1080, seconds: 6}
seeders: 12
seeded: true
advertised_size: 2GiB
`

// ticks waits until each progress of reads past what it read before.
func ticks(of ...func(staged) *done) func(t *testing.T, e *walker) {
	return func(t *testing.T, e *walker) {
		before := e.staged(t)
		e.w.Until(t, "the progress moves", time.Minute, func() bool {
			now := e.staged(t)
			for _, p := range of {
				b, n := p(before), p(now)
				if n == nil || (b != nil && n.Done <= b.Done) {
					return false
				}
			}
			return true
		})
	}
}

func requestProgress(s staged) *done { return s.Progress }

func levelProgress(i int) func(staged) *done {
	return func(s staged) *done { return s.Levels[i].Progress }
}

// requestsOpen turns Requests on or off.
func requestsOpen(on bool) func(t *testing.T, e *walker) {
	return func(t *testing.T, e *walker) {
		body := map[string]any{"values": map[string]bool{"requests.open": on}}
		if a := e.w.Call(t, e.ada, http.MethodPut, "/api/v1/requests/settings", body); a.Status != http.StatusOK {
			t.Fatalf("turning Requests %v = %d %s", on, a.Status, a.Body)
		}
	}
}

// paperComet adds a film out the day after the World starts.
func paperComet(s *scenario.Scenario) {
	s.TMDB.Movies = append(s.TMDB.Movies, scenario.Feature(9000106, "Paper Comet", "2026-01-02", 95*time.Minute))
}

type walkStep struct {
	name string
	do   func(t *testing.T, e *walker)
	// within is how long the World may take to read want, past one
	// Settle window.
	within time.Duration
	want   read
	// kinds are the Requests History kinds the step records, sorted.
	kinds []string
	// progressed: only the download's progress moves.
	progressed bool
	// gate: the step moves the request gate, so every Member hears
	// requests.listed.
	gate bool
	// restarts: the step restarts the Controller, whose new streams miss
	// what its start pass sends.
	restarts bool
}

type walk struct {
	name string
	opts []requeststest.Option
	// title is the one-Item Work Sam asks for, or with levels the first
	// levels of The Tin Signal.
	title  string
	levels int
	auto   bool
	steps  []walkStep
}

func adaApproves(t *testing.T, e *walker) { e.approve(t) }

func advance(d time.Duration) func(t *testing.T, e *walker) {
	return func(_ *testing.T, e *walker) { e.w.Advance(d) }
}

var searching = read{stage: "searching"}

// Each walk takes one Request through steps on the World, checking after
// each its stage and per-level stages as the Admin reads them, the
// History it recorded, and the events its Watcher and the Admin received.
func TestStageWalk(t *testing.T) {
	remove := func(t *testing.T, e *walker) { e.remove(t) }
	landed := func(t *testing.T, e *walker) { e.landed(t) }
	reconciling := func(on bool, then time.Duration) func(t *testing.T, e *walker) {
		return func(t *testing.T, e *walker) {
			e.w.Reconciling(t, on)
			e.w.Advance(then)
		}
	}
	available := read{stage: "available", available: true}
	for _, wk := range []walk{
		{name: "an auto-approved Request whose file lands, then its Work goes", title: "The Quiet Orchard", auto: true, steps: []walkStep{
			{name: "the file lands through a sending import", within: 2 * time.Minute, want: available, kinds: []string{"request_ready"}},
			{name: "the Work is removed", do: remove, want: available},
		}},
		{name: "a download that reports progress", title: "The Quiet Orchard", steps: []walkStep{
			{name: "approved and downloading", do: func(t *testing.T, e *walker) {
				e.w.Pace(t, orchard, sim.PayloadSize/120)
				e.approve(t)
			}, within: time.Minute, want: read{stage: "downloading"}, kinds: []string{"request_approved"}},
			{name: "its progress ticks", do: ticks(requestProgress), want: read{stage: "downloading"}, progressed: true},
		}},
		{name: "a season downloading while the rest searches", opts: []requeststest.Option{tinSignalRelease}, levels: 2, steps: []walkStep{
			{name: "approved and downloading", do: func(t *testing.T, e *walker) {
				e.w.Pace(t, carrierWave, sim.PayloadSize/120)
				e.approve(t)
			}, within: time.Minute, want: read{stage: "searching", levels: []string{"searching", "searching"}}, kinds: []string{"request_approved"}},
			{name: "the Request's and its season's progress tick", do: ticks(requestProgress, levelProgress(0)), want: read{stage: "searching", levels: []string{"searching", "searching"}}, progressed: true},
			{name: "the searching season has none", do: func(t *testing.T, e *walker) {
				if p := e.staged(t).Levels[1].Progress; p != nil {
					t.Errorf("the second season's progress = %+v, want null", *p)
				}
			}, want: read{stage: "searching", levels: []string{"searching", "searching"}}},
		}},
		{name: "Requests turned off and on", title: "Copper Kettle", steps: []walkStep{
			{name: "off", do: requestsOpen(false), want: read{stage: "pending"}, gate: true},
			{name: "on", do: requestsOpen(true), want: read{stage: "pending"}, gate: true},
		}},
		{name: "a Grab that fails and waits on the Admin", opts: []requeststest.Option{rarOnly}, title: "The Quiet Orchard", steps: []walkStep{
			{name: "approved", do: adaApproves, within: 5 * time.Minute, want: read{stage: "searching", why: []string{"failed"}}, kinds: []string{"request_approved", "request_delayed"}},
		}},
		{name: "Reconciling on and off", title: "Copper Kettle", steps: []walkStep{
			{name: "approved", do: adaApproves, want: searching, kinds: []string{"request_approved"}},
			{name: "Reconciling", do: reconciling(true, requeststest.Settle), want: read{stage: "approved"}},
			{name: "Reconciling finished", do: reconciling(false, requeststest.Settle), want: searching},
		}},
		{name: "a season that stops being monitored", levels: 2, steps: []walkStep{
			{name: "asked", want: read{stage: "pending", levels: []string{"pending", "pending"}}},
			{name: "approved", do: adaApproves, want: read{stage: "searching", levels: []string{"searching", "searching"}}, kinds: []string{"request_approved"}},
			{name: "the second season unmonitored", do: func(t *testing.T, e *walker) { e.w.Unmonitor(t, *e.staged(t).WorkID, e.levels[1]) }, want: read{stage: "approved", levels: []string{"searching", "approved"}, why: []string{"unmonitored"}}, kinds: []string{"request_delayed"}},
		}},
		{name: "a Work removed from the library", title: "Copper Kettle", steps: []walkStep{
			{name: "approved", do: adaApproves, want: searching, kinds: []string{"request_approved"}},
			{name: "the Work is removed", do: remove, want: read{stage: "approved", gone: true}},
		}},
		{name: "a restart between the landing and the pass", opts: []requeststest.Option{requeststest.SettleEvery(time.Hour)}, title: "The Quiet Orchard", auto: true, steps: []walkStep{
			{name: "the file lands", do: landed, want: searching},
			{name: "the Controller restarts", do: func(t *testing.T, e *walker) { e.w.Restart(t) }, want: available, kinds: []string{"request_ready"}, restarts: true},
			{name: "the window passes", do: advance(time.Hour + time.Minute), want: available},
		}},
		{name: "a file that lands while Reconciling", opts: []requeststest.Option{requeststest.SettleEvery(time.Hour)}, title: "The Quiet Orchard", auto: true, steps: []walkStep{
			{name: "the file lands", do: landed, want: searching},
			{name: "Reconciling", do: reconciling(true, time.Hour+time.Minute), want: read{stage: "available"}},
			{name: "Reconciling finished", do: reconciling(false, time.Hour+time.Minute), want: available, kinds: []string{"request_ready"}},
		}},
	} {
		t.Run(wk.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) { wk.run(t) })
		})
	}
}

// A walk through a day costs the World minutes of CPU, so each of the two
// is a test of its own that the e2e tier's plan can put on its own shard.
func TestStageWalkAReleaseDayPassing(t *testing.T) {
	synctest.Test(t, walk{opts: []requeststest.Option{paperComet}, title: "Paper Comet", steps: []walkStep{
		{name: "approved", do: adaApproves, want: read{stage: "approved", unreleased: true, releaseDay: "2026-01-02"}, kinds: []string{"request_approved"}},
		{name: "the day comes", do: advance(aDay + time.Hour), want: searching},
	}}.run)
}

func TestStageWalkTheDelayedTimePassingWithNoEvent(t *testing.T) {
	synctest.Test(t, walk{title: "Copper Kettle", steps: []walkStep{
		{name: "the shortest Delayed time", do: delayAfter(aDay, 12*time.Hour), want: read{stage: "pending"}},
		{name: "approved", do: adaApproves, want: searching, kinds: []string{"request_approved"}},
		{name: "the Delayed time passes", do: advance(aDay + time.Minute), want: read{stage: "searching", why: []string{"no_file"}}, kinds: []string{"request_delayed"}},
		{name: "a longer Delayed time clears it", do: delayAfter(2 * aDay), want: searching},
		{name: "the Delayed time back", do: delayAfter(aDay), want: read{stage: "searching", why: []string{"no_file"}}},
	}}.run)
}

func (wk walk) run(t *testing.T) {
	w := requeststest.New(t, append([]requeststest.Option{quiet}, wk.opts...)...)
	e := &walker{w: w, ada: w.Admin(t, "Ada Okafor"), sam: w.Member(t, "Sam Reed", nil), lin: w.Member(t, "Lin Park", nil)}
	one, many := w.Types(t, e.ada)
	ask := asked{ContentType: one.ID}
	if wk.levels > 0 {
		ask = asked{ContentType: many.ID, Key: w.Key(t, many, "The Tin Signal")}
		for _, l := range w.Record(t, many.ID, ask.Key).Levels[:wk.levels] {
			ask.Levels = append(ask.Levels, l.Key)
		}
		e.levels = ask.Levels
	} else {
		ask.Key = w.Key(t, one, wk.title)
	}
	if wk.auto {
		w.AutoApprove(t, e.ada, e.sam, map[string]int{one.ID: 5})
	}
	e.id = requeststest.Decode[struct {
		Request memberRequest `json:"request"`
	}](t, w.Call(t, e.sam, http.MethodPost, mine, ask), http.StatusCreated).Request.ID
	if a := w.Call(t, e.lin, http.MethodPut, mine+"/"+e.id+"/following", nil); a.Status != http.StatusNoContent {
		t.Fatalf("Lin following = %d %s, want 204", a.Status, a.Body)
	}
	for _, s := range wk.steps {
		e.step(t, s)
	}
}

func (e *walker) step(t *testing.T, s walkStep) {
	t.Helper()
	w := e.w
	before, kinds := e.staged(t).read(), w.Kinds(t, e.ada)
	heard, admin := w.Events(t, e.lin), w.Events(t, e.ada)
	if s.do != nil {
		s.do(t, e)
	}
	got := e.staged(t).read()
	for waited := time.Duration(0); waited < s.within+requeststest.Settle && !got.is(s.want); waited += time.Second {
		w.Advance(time.Second)
		got = e.staged(t).read()
	}
	if !got.is(s.want) {
		t.Errorf("%s: reads %+v, want %+v", s.name, got, s.want)
	}
	if added := requestKinds(newKinds(t, w, e.ada, kinds)); !slices.Equal(added, s.kinds) {
		t.Errorf("%s: recorded %v, want %v", s.name, added, s.kinds)
	}
	if s.restarts {
		return
	}
	heardNow, adminNow := w.Events(t, e.lin), w.Events(t, e.ada)
	if listed := count(heardNow, "requests.listed") > count(heard, "requests.listed"); listed != (before.stage != got.stage || s.gate) {
		t.Errorf("%s: from %s to %s Lin heard requests.listed %v", s.name, before.stage, got.stage, listed)
	}
	moved := !before.is(got) || s.progressed
	if moved && (count(heardNow, "requests.my-changed") == count(heard, "requests.my-changed") || count(adminNow, "requests.changed") == count(admin, "requests.changed")) {
		t.Errorf("%s: moved, but Lin heard %v and Ada %v", s.name, heardNow[len(heard):], adminNow[len(admin):])
	}
}

func requestKinds(kinds []string) []string {
	return slices.DeleteFunc(kinds, func(k string) bool { return !strings.HasPrefix(k, "request_") })
}

func count(names []string, name string) int {
	n := 0
	for _, s := range names {
		if s == name {
			n++
		}
	}
	return n
}

// A pass whose read fails settles one Settle window later, and a command
// waiting on it answers then.
func TestAFailedReadSettlesAtTheNextWindow(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := requeststest.New(t, quiet)
		ada := w.Admin(t, "Ada Okafor")
		one, _ := w.Types(t, ada)
		sam, lin := w.Member(t, "Sam Reed", nil), w.Member(t, "Lin Park", nil)
		id := requeststest.Decode[struct {
			Request memberRequest `json:"request"`
		}](t, w.Call(t, sam, http.MethodPost, mine, asked{ContentType: one.ID, Key: w.Key(t, one, "Copper Kettle")}), http.StatusCreated).Request.ID
		w.FailNextRead(t)
		answered := make(chan requeststest.Answer, 1)
		go func() { answered <- w.Call(t, lin, http.MethodPut, mine+"/"+id+"/following", nil) }()
		synctest.Wait()
		select {
		case a := <-answered:
			t.Fatalf("following answered %d %s before the next window", a.Status, a.Body)
		default:
		}
		w.Settled(t)
		select {
		case a := <-answered:
			if a.Status != http.StatusNoContent {
				t.Fatalf("following answered %d %s, want 204", a.Status, a.Body)
			}
		default:
			t.Fatal("following hadn't answered one window after the failed read")
		}
		holds(t, w, ada, id, &sam, 1)
	})
}
