package sim_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"google.golang.org/protobuf/proto"

	"github.com/jatassi/slipstream/fakes/fault"
	"github.com/jatassi/slipstream/fakes/scenario"
	"github.com/jatassi/slipstream/fakes/site"
	"github.com/jatassi/slipstream/fakes/world/sim"
	"github.com/jatassi/slipstream/fakes/world/sim/simtest"
	"github.com/jatassi/slipstream/internal/handover"
	"github.com/jatassi/slipstream/internal/joincode"
	"github.com/jatassi/slipstream/internal/lifecycle"
	"github.com/jatassi/slipstream/internal/link"
	"github.com/jatassi/slipstream/internal/node"
	"github.com/jatassi/slipstream/internal/nodes"
	"github.com/jatassi/slipstream/internal/pairing"
	handoverv1 "github.com/jatassi/slipstream/internal/pb/slipstream/handover/v1"
	"github.com/jatassi/slipstream/internal/pb/slipstream/handover/v1/handoverv1connect"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/storage"
)

// errCrash is a crash before a step: the step never runs in that process.
var errCrash = errors.New("crashed before this step")

const (
	// stopDeadline is the handover Scenario's timings.node.stop_deadline.
	stopDeadline = 15 * time.Second
	// stall is timings.handover.stall, which the Scenario keeps.
	stall = time.Minute
	// converged bounds every wait of these tests in fake time: past the
	// Scenario's abandon_after, a stall and a redial many times over.
	converged = 30 * time.Minute
)

// rig is the handover Scenario launched with every Node on the link
// listener of its first start, as an installed Node's config fixes it, so
// each machine finds the other again across the change's restarts. It
// plays cues at S50 (Handover) steps, starts each Node again after a
// restart or a crash, and samples who runs a control half.
type rig struct {
	t     *testing.T
	w     *sim.World
	names []string
	ids   map[string]role.NodeID
	keys  map[string]link.Key

	mu    sync.Mutex
	cues  []*cue
	procs map[string]*proc
	// passes are the one-time passphrases every ShipBegin carried.
	passes []string

	// seen and logs count each Node's stops from its log; off are the
	// Nodes a test stopped. The test's goroutine alone touches them.
	seen map[string]int
	logs map[string]*stops
	off  map[string]bool

	// allowTwo is set once an Admin confirmed an Abandon on each side.
	allowTwo atomic.Bool
	sampled  func()
}

// proc is one start of a Node: dead from the crash a cue played in it
// until the rig starts the Node again.
type proc struct {
	dead bool
	at   time.Time
}

// cue plays once, at step on node: a crash of node or of the Node kill
// names, or do with the step then running.
type cue struct {
	node    string
	step    handover.Step
	crash   bool
	kill    string
	do      func()
	reached chan struct{}
}

func launchHandover(t *testing.T, opts ...sim.Option) *rig {
	t.Helper()
	s, err := scenario.Load("handover")
	if err != nil {
		t.Fatal(err)
	}
	r := &rig{
		t: t, ids: map[string]role.NodeID{}, keys: map[string]link.Key{}, procs: map[string]*proc{},
		seen: map[string]int{}, logs: map[string]*stops{}, off: map[string]bool{},
	}
	links := map[string]string{}
	edit := sim.Edit(func(name string, e *node.Env) {
		if addr, ok := links[name]; ok {
			e.Environ = append(e.Environ, "SLIPSTREAM_LINK_LISTEN="+addr)
		}
		p := &proc{}
		r.mu.Lock()
		r.procs[name] = p
		r.mu.Unlock()
		e.Test.BeforeHandoverStep = func(s handover.Step) error { return r.before(name, p, s) }
		inner := e.Test.Lockstep
		e.Test.Lockstep = func(h http.Handler) http.Handler { return r.capture(inner(h)) }
	})
	r.w = sim.Launch(t, s, append([]sim.Option{edit}, opts...)...)
	for _, n := range s.Nodes {
		r.names = append(r.names, n.Name)
		links[n.Name] = r.w.Node(n.Name).Ready().Listeners.Link.String()
		r.ids[n.Name], r.keys[n.Name] = nodeID(t, r.w, n.Name), key(t, r.w, n.Name)
		r.logs[n.Name] = &stops{path: filepath.Join(r.w.Node(n.Name).DataDir().LogsDir(), "slipstream.log")}
		r.seen[n.Name] = r.logs[n.Name].count(t)
	}
	r.sampled = r.neverTwoControllers()
	t.Cleanup(r.sampled)
	return r
}

// before is every Node's BeforeHandoverStep: a dead process takes no step,
// and a cue at the step plays once.
func (r *rig) before(name string, p *proc, s handover.Step) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if p.dead {
		return errCrash
	}
	for _, c := range r.cues {
		if c.node != name || c.step != s || isClosed(c.reached) {
			continue
		}
		close(c.reached)
		if c.crash {
			p.dead, p.at = true, time.Now()
			return errCrash
		}
		if c.kill != "" {
			other := r.procs[c.kill]
			other.dead, other.at = true, time.Now()
			continue
		}
		c.do()
	}
	return nil
}

func isClosed(c chan struct{}) bool {
	select {
	case <-c:
		return true
	default:
		return false
	}
}

func (r *rig) crashAt(name string, s handover.Step) *cue {
	return r.cue(&cue{node: name, step: s, crash: true})
}

// killAt crashes other when name reaches s, which name's step survives.
func (r *rig) killAt(name string, s handover.Step, other string) *cue {
	return r.cue(&cue{node: name, step: s, kill: other})
}

// at plays do at s on name. do runs inside the step, so it may only
// change the world, never call into a Node.
func (r *rig) at(name string, s handover.Step, do func()) *cue {
	return r.cue(&cue{node: name, step: s, do: do})
}

func (r *rig) cue(c *cue) *cue {
	c.reached = make(chan struct{})
	r.mu.Lock()
	defer r.mu.Unlock()
	r.cues = append(r.cues, c)
	return c
}

// partitionAt stalls the path between home and nas when name reaches s.
func (r *rig) partitionAt(name string, s handover.Step) *cue {
	path := r.w.Path("home", "nas")
	return r.at(name, s, func() {
		if _, err := path.Set(fault.Rule{Fault: fault.Stall{}}); err != nil {
			r.t.Error(err)
		}
	})
}

func (r *rig) heal() { r.w.Path("home", "nas").Clear("") }

// capture records the passphrase of each ShipBegin the Node receives.
func (r *rig) capture(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.URL.Path == handoverv1connect.HandoverServiceShipProcedure {
			body, err := io.ReadAll(req.Body)
			var m handoverv1.ShipRequest
			if err == nil {
				err = proto.Unmarshal(body, &m)
			}
			if b := m.GetBegin(); err == nil && b != nil {
				r.mu.Lock()
				r.passes = append(r.passes, b.GetPassphrase())
				r.mu.Unlock()
			}
			req.Body = io.NopCloser(bytes.NewReader(body))
		}
		next.ServeHTTP(w, req)
	})
}

// neverTwoControllers samples every Node's half each second until the
// returned stop runs, and fails the test at a tick two Nodes run a
// control half, unless an Admin confirmed an Abandon on each side.
func (r *rig) neverTwoControllers() (stop func()) {
	done := make(chan struct{})
	var wg sync.WaitGroup
	wg.Go(func() {
		tick := time.NewTicker(time.Second)
		defer tick.Stop()
		for {
			select {
			case <-done:
				return
			case <-tick.C:
			}
			var controlling []string
			for _, name := range r.names {
				if r.w.Node(name).Half().Controls != nil {
					controlling = append(controlling, name)
				}
			}
			if len(controlling) > 1 && !r.allowTwo.Load() {
				r.t.Errorf("%v run a control half at once", controlling)
			}
		}
	})
	var once sync.Once
	return func() {
		once.Do(func() {
			close(done)
			wg.Wait()
		})
	}
}

// stops counts the "stopped" records a Node's log gained across its
// starts, reading on from where it last stopped.
type stops struct {
	path string
	at   int64
	rest []byte
	n    int
}

func (s *stops) count(t *testing.T) int {
	t.Helper()
	f, err := os.Open(s.path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	if _, err := f.Seek(s.at, io.SeekStart); err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(f)
	if err != nil {
		t.Fatal(err)
	}
	s.at += int64(len(data))
	data = append(s.rest, data...)
	last := bytes.LastIndexByte(data, '\n')
	s.rest = slices.Clone(data[last+1:])
	sc := bufio.NewScanner(bytes.NewReader(data[:last+1]))
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		if !bytes.Contains(sc.Bytes(), []byte(`"stopped"`)) {
			continue
		}
		var rec struct{ Msg, Subsystem string }
		if json.Unmarshal(sc.Bytes(), &rec) == nil && rec.Msg == "stopped" && rec.Subsystem == "node" {
			s.n++
		}
	}
	return s.n
}

// revive starts again each Node that stopped since the last look, and
// follows a start that crashes or restarts before it is ready. A Node
// whose crash came inside a call it answers keeps running dead until its
// stop deadline passes, as a hung process would, then stops.
func (r *rig) revive() {
	t := r.t
	t.Helper()
	for _, name := range r.names {
		if r.off[name] {
			continue
		}
		n := r.w.Node(name)
		r.mu.Lock()
		p := *r.procs[name]
		r.mu.Unlock()
		hung := p.dead && time.Since(p.at) > stopDeadline+time.Second
		if r.logs[name].count(t) == r.seen[name] && !hung {
			continue
		}
		n.Revive()
		// A start that ends before it is ready logs a stop of its own,
		// which Revive has already followed.
		r.seen[name] = r.logs[name].count(t)
	}
}

// until starts Nodes again as they stop, each second, until ok.
func (r *rig) until(what string, ok func() bool) {
	r.t.Helper()
	for range converged / time.Second {
		r.revive()
		if ok() {
			return
		}
		time.Sleep(time.Second)
	}
	r.t.Fatalf("not within %s: %s", converged, what)
}

// bounce stops the running Node and starts it again, as the start route
// does once it answers.
func (r *rig) bounce(name string) {
	n := r.w.Node(name)
	n.Stop()
	r.seen[name] = r.logs[name].count(r.t)
	n.Start()
}

func (r *rig) stop(name string) {
	r.w.Node(name).Stop()
	r.seen[name] = r.logs[name].count(r.t)
	r.off[name] = true
}

func (r *rig) start(name string) {
	r.w.Node(name).Revive()
	r.off[name] = false
}

// change makes to the Controller from from's running half with the
// Workers asks names continued without, and restarts from.
func (r *rig) change(from, to string, without ...string) {
	r.t.Helper()
	svc := r.w.Node(from).Half().Handover
	p, err := svc.Preview(r.t.Context(), r.ids[to])
	if err != nil || p.Case == handover.CaseRefused || p.Tells.TimeZone {
		r.t.Fatalf("preview making %s the Controller = %+v, %v", to, p, err)
	}
	req := handover.StartRequest{By: "Ada Okafor"}
	for _, name := range without {
		req.ContinueWithout = append(req.ContinueWithout, r.ids[name])
	}
	if _, err := svc.Start(r.t.Context(), r.ids[to], req); err != nil {
		r.t.Fatalf("start making %s the Controller: %v", to, err)
	}
	r.bounce(from)
}

// copying starts a change to nas with the path stalled from the
// snapshot on, and returns once home is shipping: its first chunk waits
// on the path.
func (r *rig) copying() {
	r.t.Helper()
	r.partitionAt("home", handover.Step{Side: "sender", Stage: "freezing", Do: "snapshotted"})
	r.change("home", "nas")
	r.until("home copies the library", func() bool { return r.progress("home").Stage == string(lifecycle.SendShipping) })
}

func (r *rig) progress(name string) handover.Progress {
	p, _ := r.w.Node(name).Half().Handover.Progress()
	return p
}

// recordsGone is no record on home or nas and every Node running.
func (r *rig) recordsGone(names ...string) func() bool {
	return func() bool {
		r.mu.Lock()
		defer r.mu.Unlock()
		for _, name := range names {
			if _, ok, err := lifecycleOf(r.w.Node(name)).Read(); ok || err != nil || r.procs[name].dead {
				return false
			}
		}
		return true
	}
}

// pinning is every named Node a Worker that pins want.
func (r *rig) pinning(want string, names ...string) func() bool {
	return func() bool {
		for _, name := range names {
			worker, err := pairing.IsWorker(r.w.Node(name).DataDir().Path())
			if !worker || err != nil || pairingOf(r.t, r.w.Node(name)).Controller.Key != r.keys[want] {
				return false
			}
		}
		return true
	}
}

func (r *rig) others(but ...string) []string {
	var out []string
	for _, name := range r.names {
		if !slices.Contains(but, name) {
			out = append(out, name)
		}
	}
	return out
}

// settle runs the change to its end with want the Controller: both
// records gone and every running Node but want a Worker pinning it.
func (r *rig) settle(want string) {
	r.t.Helper()
	r.until("both records go", r.recordsGone("home", "nas"))
	var workers []string
	for _, name := range r.others(want) {
		if !r.off[name] {
			workers = append(workers, name)
		}
	}
	r.until("every Worker pins "+want, r.pinning(want, workers...))
}

// assertEnd checks the rules every scenario ends on: want alone runs a
// control half, no Worker keeps library material, and no disk holds a
// one-time passphrase.
func (r *rig) assertEnd(want string) {
	t := r.t
	t.Helper()
	r.sampled()
	for _, name := range r.names {
		if r.off[name] {
			continue
		}
		n := r.w.Node(name)
		controls := n.Half().Controls != nil
		if controls != (name == want) {
			t.Errorf("%s runs a control half: %t, want %t", name, controls, name == want)
		}
		if name == want {
			if got := n.Ready().Claim.String(); got != "controller" {
				t.Errorf("%s claims %s, want controller", name, got)
			}
			continue
		}
		assertNoLibrary(t, name, n.DataDir().Path())
	}
	r.mu.Lock()
	passes := slices.Clone(r.passes)
	r.mu.Unlock()
	for _, name := range []string{"home", "nas"} {
		for _, pass := range passes {
			if file := passIn(t, r.w.Node(name).DataDir().Path(), pass); file != "" {
				t.Errorf("%s holds the one-time passphrase in %s", name, file)
			}
		}
	}
}

// assertNoLibrary checks a Worker's data dir holds no library material.
func assertNoLibrary(t *testing.T, name, dir string) {
	t.Helper()
	for _, file := range []string{"library.db", "library.key", "backup.key", "backups.json", "library.snapshot.db", "pairing.json.pre-handover"} {
		if _, err := os.Stat(filepath.Join(dir, file)); err == nil {
			t.Errorf("%s keeps %s as a Worker", name, file)
		}
	}
	if matches, _ := filepath.Glob(filepath.Join(dir, "*.restore")); len(matches) > 0 {
		t.Errorf("%s keeps %v as a Worker", name, matches)
	}
}

// passIn is a file beneath dir that contains pass, "" for none.
func passIn(t *testing.T, dir, pass string) string {
	t.Helper()
	var found string
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || found != "" {
			return err
		}
		data, err := os.ReadFile(path)
		if errors.Is(err, fs.ErrNotExist) {
			// The running Node removed it during the walk, as a probe file goes.
			return nil
		}
		if err != nil {
			return fmt.Errorf("read %s: %w", path, err)
		}
		if bytes.Contains(data, []byte(pass)) {
			found = path
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return found
}

// rows is the library's Nodes, Roles, roots and torrents, which a change
// carries whole and an abort leaves as they were.
func rows(t *testing.T, n *sim.Node) []string {
	t.Helper()
	var out []string
	err := n.Half().Library.Read(t.Context(), func(ctx context.Context, r storage.Reader[storage.Library]) error {
		for _, q := range []string{
			"SELECT hex(id) || public_key || name || paired_at FROM nodes_node ORDER BY id",
			"SELECT hex(node_id) || role || assigned_at FROM nodes_role ORDER BY node_id, role",
			"SELECT hex(id) || content_type || hex(node_id) || path FROM roots_root ORDER BY id",
			"SELECT hex(id) || hex(node_id) || hex(info_hash) || wanted || coalesce(removed_at, '') FROM downloadclients_torrent ORDER BY id",
		} {
			rs, err := r.QueryContext(ctx, q)
			if err != nil {
				return err
			}
			for rs.Next() {
				var s string
				if err := rs.Scan(&s); err != nil {
					return errors.Join(err, rs.Close())
				}
				out = append(out, s)
			}
			if err := errors.Join(rs.Err(), rs.Close()); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestAHandoverWalksToNas(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		// The releases list at a film's size, which the quality profile accepts.
		r := launchHandover(t, sim.WithWalk(), sim.Listed(func(rel *site.Release) { rel.Size = 8 << 30 }))
		home := r.w.Node("home")
		// home's downloads stall until it restarts into the pause, so they
		// finish while the change runs and their results wait for nas.
		for _, rel := range walked {
			home.Swarm().Transfer(r.w.InfoHash(rel), 0, 0)
		}
		for _, movie := range []string{"9000001", "9000002"} {
			added := simtest.Decode[struct {
				Work struct {
					ID string `json:"id"`
				} `json:"work"`
			}](t, "addWork", r.w.API().Admin("home", http.MethodPost, "/api/v1/works", `{"contentType":"movie","key":"`+movie+`","preset":"all"}`))
			simtest.Search(t, r.w, added.Work.ID)
		}
		r.until("both releases download", func() bool { return len(holdersOf(t, home)) == len(walked) })
		if n := seeding(t, home.Half()); n != 0 {
			t.Fatalf("%d downloads finished before the change, want none", n)
		}
		holders := holdersOf(t, home)
		frozen := rows(t, home)
		// A cut after the commit only holds the pause, which then outlasts
		// each torrent's wait to start again after home's restart.
		r.partitionAt("home", handover.Step{Side: "sender", Stage: "committed", Do: "commit-send"})
		r.change("home", "nas")
		r.seedsThroughPause()
		r.heal()
		r.settle("nas")
		r.until("home stops redirecting once every Worker followed", func() bool { return pairingOf(t, home).Redirecting == nil })
		r.assertEnd("nas")
		got := rows(t, r.w.Node("nas"))
		if missing := slices.DeleteFunc(frozen, func(row string) bool { return slices.Contains(got, row) }); len(missing) > 0 {
			t.Errorf("nas's library lacks home's frozen rows %q", missing)
		}
		if got := holdersOf(t, r.w.Node("nas")); !maps.Equal(got, holders) {
			t.Errorf("nas records the torrents on %v, want each once on %v", got, holders)
		}
		var grabs []simtest.GrabView
		r.until("nas imports both releases", func() bool {
			grabs = simtest.Decode[struct {
				Grabs []simtest.GrabView `json:"grabs"`
			}](t, "listGrabs", r.w.API().Admin("nas", http.MethodGet, "/api/v1/grabs", "")).Grabs
			return len(grabs) == len(walked) && !slices.ContainsFunc(grabs, func(g simtest.GrabView) bool { return g.Stage != "imported" && g.Stage != "failed" })
		})
		for _, g := range grabs {
			simtest.ExpectImported(t, g)
		}
	})
}

// seedsThroughPause holds home's pause for pauseHeld, failing at any tick
// home stops a walked torrent, and checks each ends the pause seeding on
// home.
func (r *rig) seedsThroughPause() {
	t := r.t
	t.Helper()
	paused := time.Now()
	r.until("the pause is held", func() bool {
		for _, rel := range walked {
			if a := lastFrom("home", r.w.Announces(r.w.InfoHash(rel)), paused); a != nil && a.Event == "stopped" {
				t.Fatalf("home stopped %s %v into the pause", rel, a.At.Sub(paused))
			}
		}
		return time.Since(paused) >= pauseHeld
	})
	if _, held, err := lifecycleOf(r.w.Node("home")).Read(); !held || err != nil {
		t.Fatalf("home's record is gone (%v) before the cut heals", err)
	}
	for _, rel := range walked {
		if a := lastFrom("home", r.w.Announces(r.w.InfoHash(rel)), paused); a == nil || a.Event != "" || a.Left != 0 || !a.Accepted {
			t.Errorf("home's last announce of %s in the pause is %+v, want an accepted regular one, seeding", rel, a)
		}
	}
}

// pauseHeld is how long the walk holds home's pause: past a torrent's
// wait to start again after a restart and a regular announce after it.
const pauseHeld = 10 * time.Minute

// lastFrom is the last announce the Node named name sent after since,
// nil for none.
func lastFrom(name string, heard []sim.Announced, since time.Time) *sim.Announced {
	for i := len(heard) - 1; i >= 0; i-- {
		if heard[i].Node == name && heard[i].At.After(since) {
			return &heard[i]
		}
	}
	return nil
}

// walked are the Scenario's two seeded releases.
var walked = []string{"The.Quiet.Orchard.2021.1080p.WEB-DL.H264-FKW", "Harbor.Lights.2019.1080p.WEB-DL.H264-FKW"}

// holdersOf is the Node holding each torrent the library records, by
// info hash, failing on a hash recorded twice.
func holdersOf(t *testing.T, n *sim.Node) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := n.Half().Library.Read(t.Context(), func(ctx context.Context, r storage.Reader[storage.Library]) error {
		rs, err := r.QueryContext(ctx, `SELECT lower(hex(t.info_hash)), n.name FROM downloadclients_torrent t
			JOIN nodes_node n ON n.id = t.node_id WHERE t.removed_at IS NULL`)
		if err != nil {
			return err
		}
		for rs.Next() {
			var h, name string
			if err := rs.Scan(&h, &name); err != nil {
				return errors.Join(err, rs.Close())
			}
			if _, twice := out[h]; twice {
				t.Errorf("%s records %s twice", n.DataDir().Path(), h)
			}
			out[h] = name
		}
		return errors.Join(rs.Err(), rs.Close())
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// driver runs a change from launch until both records go and every
// Worker pins the Controller.
type driver struct {
	name string
	run  func(r *rig, want string)
}

var (
	walk = driver{"walk", func(r *rig, want string) {
		r.change("home", "nas")
		r.settle(want)
	}}
	cancel = driver{"cancel", func(r *rig, want string) {
		r.copying()
		if err := r.w.Node("home").Half().Handover.Cancel(r.t.Context(), "Ada Okafor"); err != nil && !errors.Is(err, errCrash) {
			r.t.Fatalf("cancel = %v", err)
		}
		r.heal()
		r.settle(want)
	}}
	stallCopy = driver{"stall", func(r *rig, want string) {
		r.copying()
		r.until("home's record goes", r.recordsGone("home"))
		r.heal()
		r.settle(want)
	}}
	abandonSwapped = abandonDriver("abandon at swapped", "nas", stagedCommitted, true, false)
	abandonStaged  = abandonDriver("abandon at staged", "home", shippingStaged, true, false)
	takeOver       = abandonDriver("take over", "nas", stagedCommitted, false, true)
)

var (
	shippingStaged  = handover.Step{Side: "sender", Stage: "shipping", Do: "staged"}
	swappingWritten = handover.Step{Side: "receiver", Stage: "swapping", Do: "written"}
	// stagedCommitted cuts the path as nas takes the Commit, before its
	// answer or any Status reaches home.
	stagedCommitted = handover.Step{Side: "receiver", Stage: "staged", Do: "committed"}
)

// abandonDriver partitions home and nas when name reaches at, has the
// Admin confirm home's Abandon, nas's take-over or both once each is
// offered, then heals the path.
func abandonDriver(label, name string, at handover.Step, onHome, onNas bool) driver {
	return driver{label, func(r *rig, want string) {
		cut := r.partitionAt(name, at)
		r.change("home", "nas")
		r.until("the path is cut at "+at.Stage, func() bool { return isClosed(cut.reached) })
		r.confirm(onHome, onNas)
		r.heal()
		r.settle(want)
	}}
}

// confirm has the Admin confirm home's Abandon, nas's take-over or both,
// each once it is offered. A crash cue may stop the confirmation itself.
func (r *rig) confirm(onHome, onNas bool) {
	r.t.Helper()
	for _, c := range []struct {
		on    bool
		name  string
		typed string
	}{{onHome, "home", "nas is off"}, {onNas, "nas", "home is off"}} {
		if !c.on {
			continue
		}
		r.until(c.name+" offers its Abandon", func() bool { return r.progress(c.name).Abandon.Offered })
		if err := r.w.Node(c.name).Half().Handover.Abandon(r.t.Context(), "Ada Okafor", c.typed); err != nil && !errors.Is(err, errCrash) {
			r.t.Fatalf("abandon on %s = %v", c.name, err)
		}
	}
}

// crashes is each runner step's crash: the driver that reaches it and the
// Node that runs the control half once both records go, from design.md's
// tables. A crash before the commit ends with home, after it with nas,
// unless an Abandon or an abort has decided first.
var crashes = map[handover.Step]struct {
	drive driver
	want  string
}{
	{Side: "sender", Stage: "freezing", Do: "snapshotted"}:       {walk, "home"},
	{Side: "sender", Stage: "shipping", Do: "staged"}:            {walk, "home"},
	{Side: "sender", Stage: "shipping", Do: "failed"}:            {stallCopy, "home"},
	{Side: "sender", Stage: "shipping", Do: "canceled"}:          {cancel, "home"},
	{Side: "sender", Stage: "committed", Do: "commit-send"}:      {walk, "nas"},
	{Side: "sender", Stage: "committed", Do: "swapped"}:          {walk, "nas"},
	{Side: "sender", Stage: "committed", Do: "took-over"}:        {takeOver, "nas"},
	{Side: "sender", Stage: "committed", Do: "abandon"}:          {abandonSwapped, "nas"},
	{Side: "sender", Stage: "aborted", Do: "announced"}:          {cancel, "home"},
	{Side: "sender", Stage: "abandoned", Do: "announced"}:        {abandonSwapped, "home"},
	{Side: "receiver", Stage: "receiving", Do: "stream-checked"}: {walk, "home"},
	{Side: "receiver", Stage: "staged", Do: "committed"}:         {walk, "nas"},
	{Side: "receiver", Stage: "staged", Do: "sender-controls"}:   {abandonStaged, "home"},
	{Side: "receiver", Stage: "swapping", Do: "write"}:           {walk, "nas"},
	{Side: "receiver", Stage: "swapping", Do: "written"}:         {walk, "nas"},
	{Side: "receiver", Stage: "swapped", Do: "take-over"}:        {takeOver, "nas"},
	{Side: "receiver", Stage: "swapped", Do: "sender-controls"}:  {abandonSwapped, "home"},
	{Side: "receiver", Stage: "swapped", Do: "go"}:               {walk, "nas"},
}

// unreached are the runner steps no run in the simulation reaches, and
// why.
var unreached = map[handover.Step]string{
	{Side: "sender", Stage: "pausing", Do: "canceled"}:            "the paused start leaves pausing before the Sender runs",
	{Side: "sender", Stage: "freezing", Do: "failed"}:             "no fault fails the snapshot, which reads library.db directly",
	{Side: "sender", Stage: "freezing", Do: "canceled"}:           "the snapshot takes no fake time",
	{Side: "receiver", Stage: "receiving", Do: "stream-failed"}:   "the Scenario's library ships in one request, so nas is receiving only while it is in flight",
	{Side: "receiver", Stage: "receiving", Do: "sender-controls"}: "the Scenario's library ships in one request, so nas is receiving only while it is in flight",
	{Side: "receiver", Stage: "swapping", Do: "take-over"}:        "nas's paused start runs the Write at once",
	{Side: "receiver", Stage: "swapping", Do: "sender-controls"}:  "nas's paused start runs the Write at once",
}

// resumeStep is a step a start's resume takes before library.db opens,
// which node.TestAHandoverResumesAtEveryStage crashes on real files.
var resumeStep = map[string]bool{
	"restarted": true, "pairing": true, "wipe": true, "snapshot": true, "artwork": true, "leftovers": true,
	"swap": true, "aside-pairing": true, "drop-aside": true, "restore-pairing": true, "aside": true, "finish": true,
}

func machineOf(s handover.Step) string {
	if s.Side == "sender" {
		return "home"
	}
	return "nas"
}

func TestEveryCrashPointConverges(t *testing.T) {
	t.Parallel()
	for _, point := range handover.CrashPoints() {
		if resumeStep[point.Do] {
			continue
		}
		name := point.Side + "/" + point.Stage + "/" + point.Do
		if why, ok := unreached[point]; ok {
			t.Logf("%s: not reached in the simulation: %s", name, why)
			continue
		}
		c, ok := crashes[point]
		if !ok {
			t.Errorf("%s has no driver and no outcome", name)
			continue
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				r := launchHandover(t)
				crash := r.crashAt(machineOf(point), point)
				before := rows(t, r.w.Node("home"))
				c.drive.run(r, c.want)
				if !isClosed(crash.reached) {
					t.Fatalf("the %s run never reached %s", c.drive.name, name)
				}
				r.assertEnd(c.want)
				if c.want == "home" {
					assertHomeUnchanged(t, r, before)
				}
			})
		})
	}
}

// TestEveryCrashOfTheOtherMachineConverges crashes the machine that
// isn't taking the step, at each step a walk reaches: the change ends with
// one Controller every Worker pins, and a change that ends on home leaves
// its library as it was.
func TestEveryCrashOfTheOtherMachineConverges(t *testing.T) {
	t.Parallel()
	for point, c := range crashes {
		if c.drive.name != walk.name {
			continue
		}
		t.Run(point.Side+"/"+point.Stage+"/"+point.Do, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				r := launchHandover(t)
				other := map[string]string{"home": "nas", "nas": "home"}[machineOf(point)]
				kill := r.killAt(machineOf(point), point, other)
				before := rows(t, r.w.Node("home"))
				r.change("home", "nas")
				r.until("both records go", r.recordsGone("home", "nas"))
				if !isClosed(kill.reached) {
					t.Fatalf("the walk never reached %+v", point)
				}
				want := "nas"
				if r.w.Node("home").Half().Controls != nil {
					want = "home"
				}
				r.settle(want)
				r.assertEnd(want)
				if want == "home" {
					assertHomeUnchanged(t, r, before)
				}
			})
		})
	}
}

// assertHomeUnchanged checks an abort's end: home's change stamped failed
// and its library rows as they were before the change.
func assertHomeUnchanged(t *testing.T, r *rig, before []string) {
	t.Helper()
	home := r.w.Node("home")
	if stamp := handoverStamp(t, home); stamp.Outcome != string(handover.OutcomeFailed) {
		t.Errorf("home's stamp is %+v, want failed", stamp)
	}
	if got := rows(t, home); !slices.Equal(got, before) {
		t.Errorf("home's library rows changed:\n got %q\nwant %q", got, before)
	}
}

func TestCancelAndStallPutHomeBack(t *testing.T) {
	t.Parallel()
	for _, d := range []driver{cancel, stallCopy} {
		t.Run(d.name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				r := launchHandover(t)
				before := rows(t, r.w.Node("home"))
				d.run(r, "home")
				r.assertEnd("home")
				assertHomeUnchanged(t, r, before)
			})
		})
	}
}

func TestAPartitionAtEachStage(t *testing.T) {
	t.Parallel()
	// hold is past the stall and short of abandon_after: a cut before the
	// commit ends the copy, one after it only waits.
	const hold = stall + 30*time.Second
	for _, c := range []struct {
		name string
		step handover.Step
		want string
	}{
		{"home", handover.Step{Side: "sender", Stage: "freezing", Do: "snapshotted"}, "home"},
		{"nas", handover.Step{Side: "receiver", Stage: "receiving", Do: "stream-checked"}, "home"},
		{"home", shippingStaged, "nas"},
		{"home", handover.Step{Side: "sender", Stage: "committed", Do: "commit-send"}, "nas"},
		{"nas", handover.Step{Side: "receiver", Stage: "staged", Do: "committed"}, "nas"},
		{"nas", swappingWritten, "nas"},
		{"nas", handover.Step{Side: "receiver", Stage: "swapped", Do: "go"}, "nas"},
	} {
		t.Run(c.step.Side+"/"+c.step.Stage+"/"+c.step.Do, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				r := launchHandover(t)
				before := rows(t, r.w.Node("home"))
				var cutAt time.Time
				cut := r.at(c.name, c.step, func() {
					cutAt = time.Now()
					if _, err := r.w.Path("home", "nas").Set(fault.Rule{Fault: fault.Stall{}}); err != nil {
						r.t.Error(err)
					}
				})
				r.change("home", "nas")
				r.until("the path is cut", func() bool { return isClosed(cut.reached) })
				r.until("the cut holds", func() bool { return time.Since(cutAt) >= hold })
				r.heal()
				r.settle(c.want)
				r.assertEnd(c.want)
				if c.want == "home" {
					assertHomeUnchanged(t, r, before)
				}
			})
		})
	}
	t.Run("seedbox and nas", func(t *testing.T) {
		t.Parallel()
		synctest.Test(t, func(t *testing.T) {
			r := launchHandover(t)
			path := r.w.Path("seedbox", "nas")
			if _, err := path.Set(fault.Rule{Fault: fault.Stall{}}); err != nil {
				t.Fatal(err)
			}
			r.change("home", "nas", "seedbox")
			r.until("both records go", r.recordsGone("home", "nas"))
			r.until("seedbox follows home's redirect", r.pinning("nas", "seedbox"))
			time.Sleep(hold)
			path.Clear("")
			r.settle("nas")
			r.until("home stops redirecting once seedbox connects to nas", func() bool { return pairingOf(t, r.w.Node("home")).Redirecting == nil })
			r.assertEnd("nas")
		})
	})
}

func TestBothAbandons(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name           string
		onHome, onNas  bool
		want           string
		twoControllers bool
	}{
		{"on home", true, false, "home", false},
		{"on nas", false, true, "nas", false},
		{"on both", true, true, "", true},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				r := launchHandover(t)
				cut := r.partitionAt("nas", stagedCommitted)
				r.change("home", "nas")
				r.until("the path is cut at swapping", func() bool { return isClosed(cut.reached) })
				r.confirm(c.onHome, c.onNas)
				if c.twoControllers {
					r.allowTwo.Store(true)
				}
				r.heal()
				if !c.twoControllers {
					r.settle(c.want)
					r.assertEnd(c.want)
					return
				}
				r.until("both records go", r.recordsGone("home", "nas"))
				r.sampled()
				for _, name := range []string{"home", "nas"} {
					if r.w.Node(name).Half().Controls == nil {
						t.Errorf("%s runs no control half after both Abandons", name)
					}
				}
			})
		})
	}
}

func TestARemovedNasWipes(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name string
		at   string
		step handover.Step
	}{
		{"staged", "home", shippingStaged},
		{"swapped", "nas", stagedCommitted},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				r := launchHandover(t)
				cut := r.partitionAt(c.at, c.step)
				r.change("home", "nas")
				r.until("the path is cut", func() bool { return isClosed(cut.reached) })
				r.confirm(true, false)
				r.until("home runs the library again", r.recordsGone("home"))
				r.until("home is a running Controller", func() bool { return r.w.Node("home").Half().Controls != nil })
				if got := r.w.API().Admin("home", http.MethodDelete, "/api/v1/nodes/"+r.ids["nas"].String()+"?writeOff=true", ""); got.Status != http.StatusNoContent {
					t.Fatalf("remove nas = %d %s", got.Status, got.Body)
				}
				r.heal()
				nas := r.w.Node("nas")
				r.until("nas's record goes and it stands removed", func() bool {
					worker, err := pairing.IsWorker(nas.DataDir().Path())
					return r.recordsGone("nas")() && !worker && err == nil && nas.Ready().Claim.String() == "unclaimed"
				})
				r.assertEnd("home")
				for _, file := range []string{"library.db", "library.key", "backup.key", "backups.json"} {
					if _, err := os.Stat(filepath.Join(nas.DataDir().Path(), file)); err == nil {
						t.Errorf("the removed nas keeps %s", file)
					}
				}
			})
		})
	}
}

// TestAPausePastTheOfflineGraceLapsesNoWorker holds home's pause past the
// offline grace with late stopped: once nas runs the control half no
// Worker reads lapsed, and late, still away, lapses only a grace after
// nas started.
func TestAPausePastTheOfflineGraceLapsesNoWorker(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		r := launchHandover(t)
		r.stop("late")
		r.partitionAt("home", handover.Step{Side: "sender", Stage: "committed", Do: "commit-send"})
		r.change("home", "nas")
		paused := time.Now()
		r.until("the pause outlasts the offline grace", func() bool { return time.Since(paused) > nodes.OfflineGrace.Default+time.Minute })
		r.heal()
		nas := r.w.Node("nas")
		r.until("nas runs the control half", func() bool { return nas.Half().Controls != nil })
		started := time.Now()
		for name, standing := range standings(t, r) {
			if standing == "lapsed" {
				t.Errorf("%s reads lapsed as nas starts after a pause of %v", name, started.Sub(paused))
			}
		}
		r.until("late lapses", func() bool { return standings(t, r)["late"] == "lapsed" })
		if away := time.Since(started); away < nodes.OfflineGrace.Default {
			t.Errorf("late lapsed %v after nas started, want the offline grace of %v", away, nodes.OfflineGrace.Default)
		}
		r.start("late")
		r.settle("nas")
		r.assertEnd("nas")
	})
}

// standings is each Node's standing as nas's Admin reads it.
func standings(t *testing.T, r *rig) map[string]string {
	t.Helper()
	list := simtest.Decode[struct {
		Nodes []struct {
			Name     string `json:"name"`
			Standing string `json:"standing"`
		} `json:"nodes"`
	}](t, "listNodes", r.w.API().Admin("nas", http.MethodGet, "/api/v1/nodes", ""))
	out := map[string]string{}
	for _, n := range list.Nodes {
		out[n.Name] = n.Standing
	}
	return out
}

func TestEveryWorkerFollows(t *testing.T) {
	t.Parallel()
	t.Run("whichever side dials", func(t *testing.T) {
		t.Parallel()
		synctest.Test(t, func(t *testing.T) {
			r := launchHandover(t)
			homeDialsEdge(t, r)
			r.stop("late")
			r.change("home", "nas")
			r.settle("nas")
			r.start("late")
			r.until("late follows once it starts", r.pinning("nas", "late"))
			r.until("home stops redirecting once every Worker followed", func() bool { return pairingOf(t, r.w.Node("home")).Redirecting == nil })
			r.assertEnd("nas")
		})
	})
	t.Run("an island both ways", func(t *testing.T) {
		t.Parallel()
		synctest.Test(t, func(t *testing.T) {
			r := launchHandover(t)
			island := r.w.Path("seedbox", "nas")
			if _, err := island.Set(fault.Rule{Fault: fault.Refuse{}}); err != nil {
				t.Fatal(err)
			}
			p, err := r.w.Node("home").Half().Handover.Preview(t.Context(), r.ids["nas"])
			if err != nil || !slices.Equal(askedOf(p), []string{"seedbox"}) {
				t.Fatalf("the preview asks %v (%v), want to continue without seedbox", askedOf(p), err)
			}
			if _, err := r.w.Node("home").Half().Handover.Start(t.Context(), r.ids["nas"], handover.StartRequest{By: "Ada Okafor"}); !refusedUnanswered(err) {
				t.Fatalf("a start that doesn't answer the ask = %v, want refused unanswered", err)
			}
			r.change("home", "nas", "seedbox")
			r.settle("nas")
			if pairingOf(t, r.w.Node("home")).Redirecting == nil {
				t.Error("home stopped redirecting before seedbox connected to nas")
			}
			island.Clear("")
			r.until("home stops redirecting once seedbox connects to nas", func() bool { return pairingOf(t, r.w.Node("home")).Redirecting == nil })
			r.assertEnd("nas")
		})
	})
}

// homeDialsEdge has home dial edge, whose own dials to home are refused,
// as when home sits behind CGNAT.
func homeDialsEdge(t *testing.T, r *rig) {
	t.Helper()
	edge := r.w.Node("edge").Ready().Listeners.Link
	edgeKey := r.keys["edge"]
	addr, err := joincode.NewNodeAddress(edgeKey[:], []netip.AddrPort{edge})
	if err != nil {
		t.Fatal(err)
	}
	body := fmt.Sprintf(`{"nodeAddress":%q}`, addr.String())
	if got := r.w.API().Admin("home", http.MethodPut, "/api/v1/nodes/"+r.ids["edge"].String()+"/dial", body); got.Status != http.StatusOK {
		t.Fatalf("have home dial edge = %d %s", got.Status, got.Body)
	}
	if _, err := r.w.Path("edge", "home").Set(fault.Rule{Origin: edge.Addr().String(), Fault: fault.Refuse{}}); err != nil {
		t.Fatal(err)
	}
	r.bounce("edge")
	r.until("home reaches edge by dialing it", func() bool {
		_, live := r.w.Node("home").Half().Link.State(r.keys["edge"]).(link.Live)
		return live
	})
}

func askedOf(p handover.Preview) []string {
	var out []string
	for _, a := range p.Asks {
		out = append(out, a.Name)
	}
	return out
}

func refusedUnanswered(err error) bool {
	refused, ok := errors.AsType[*handover.RefusedError](err)
	return ok && refused.Refusal.Reason == handover.RefuseUnanswered
}

func TestASecondChangeDropsStragglers(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		r := launchHandover(t)
		r.stop("late")
		r.change("home", "nas")
		r.settle("nas")
		if pairingOf(t, r.w.Node("home")).Redirecting == nil {
			t.Fatal("home stopped redirecting before late followed")
		}
		// home is off for the second change, so no push reaches it.
		r.stop("home")
		nas := r.w.Node("nas").Half().Handover
		p, err := nas.Preview(t.Context(), r.ids["edge"])
		if err != nil || !slices.Equal(askedOf(p), []string{"late"}) || p.Asks[0].Kind != handover.AskStraggler {
			t.Fatalf("the second preview asks %+v (%v), want to continue without late", p.Asks, err)
		}
		if _, err := nas.Start(t.Context(), r.ids["edge"], handover.StartRequest{By: "Ada Okafor"}); !refusedUnanswered(err) {
			t.Fatalf("a start that doesn't answer the straggler = %v, want refused unanswered", err)
		}
		r.change("nas", "edge", "late")
		r.until("nas's record goes", r.recordsGone("nas"))
		r.start("home")
		r.until("home stops redirecting late", func() bool { return pairingOf(t, r.w.Node("home")).Redirecting == nil })
		r.until("every running Worker pins edge", r.pinning("edge", "home", "nas", "seedbox"))
		if n := following(t, r.w.Node("edge"), r.ids["late"]); n != 0 {
			t.Errorf("edge's following list names late %d times, want never", n)
		}
		r.start("late")
		time.Sleep(converged)
		if got := pairingOf(t, r.w.Node("late")).Controller.Key; got != r.keys["home"] {
			t.Errorf("late pins %s, want home's key still", got.Fingerprint())
		}
		r.assertEnd("edge")
	})
}

// following is how many rows of the Node's nodes_following name id.
func following(t *testing.T, n *sim.Node, id role.NodeID) int {
	t.Helper()
	var count int
	err := n.Half().Library.Read(t.Context(), func(ctx context.Context, r storage.Reader[storage.Library]) error {
		return r.QueryRowContext(ctx, "SELECT count(*) FROM nodes_following WHERE node_id = ?", id.Bytes()).Scan(&count)
	})
	if err != nil {
		t.Fatal(err)
	}
	return count
}

// pinned is the part of a Worker's pairing.json these tests read.
type pinned struct {
	Controller struct {
		Key link.Key `json:"key"`
	} `json:"controller"`
	Redirecting *struct{} `json:"redirecting"`
}

func pairingOf(t *testing.T, n *sim.Node) pinned {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(n.DataDir().Path(), pairing.RecordFile))
	if err != nil {
		t.Fatal(err)
	}
	var p pinned
	if err := json.Unmarshal(data, &p); err != nil {
		t.Fatal(err)
	}
	return p
}

func handoverStamp(t *testing.T, n *sim.Node) nodes.Stamp {
	t.Helper()
	var s nodes.Stamp
	err := n.Half().Library.Read(t.Context(), func(ctx context.Context, r storage.Reader[storage.Library]) error {
		var err error
		_, s, err = nodes.ReadStamp(ctx, r)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func lifecycleOf(n *sim.Node) lifecycle.Dir { return lifecycle.Dir{Path: n.DataDir().Path()} }
