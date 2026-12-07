// Package sim is the simulation tier: a Scenario's Nodes run whole, each
// through node.Start, on one in-memory fault.Network inside the caller's
// testing/synctest bubble, so partitions, re-dials and restarts take fake
// time. Node i is at 127.0.0.(i+2) as in the process world, and the world
// sets it up with the same config.yaml and setup steps.
package sim

import (
	"bytes"
	"context"
	"io"
	"net"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jatassi/slipstream/fakes/fault"
	"github.com/jatassi/slipstream/fakes/scenario"
	"github.com/jatassi/slipstream/fakes/site"
	"github.com/jatassi/slipstream/fakes/world"
	"github.com/jatassi/slipstream/fakes/world/internal/setup"
	"github.com/jatassi/slipstream/fakes/world/sim/simconv"
	"github.com/jatassi/slipstream/fakes/world/worldtest"
	"github.com/jatassi/slipstream/internal/contenttype"
	"github.com/jatassi/slipstream/internal/install"
	"github.com/jatassi/slipstream/internal/joincode"
	"github.com/jatassi/slipstream/internal/link"
	"github.com/jatassi/slipstream/internal/media/mediatest"
	"github.com/jatassi/slipstream/internal/media/speech/speechtest"
	"github.com/jatassi/slipstream/internal/netfacts"
	"github.com/jatassi/slipstream/internal/netmodel"
	"github.com/jatassi/slipstream/internal/node"
	"github.com/jatassi/slipstream/internal/notifying"
	"github.com/jatassi/slipstream/internal/pairing"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/role/roletest"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/storage/storagetest"
	"github.com/jatassi/slipstream/internal/storing"
	"github.com/jatassi/slipstream/internal/torrent/engine/enginetest"
)

// Version is every Node's build unless an Option or a restart says
// otherwise.
const Version = "0.0.0-sim"

const logLinesOnFailure = 50

type options struct {
	version  string
	probe    bool
	walk     bool
	metadata bool
	// firstSetup leaves the Controller's first setup open.
	firstSetup bool
	listed     func(*site.Release)
	edits      []func(name string, e *node.Env)
	// keepsLink reports whether the Node named name starts on the link
	// listener of its last start, as an installed Node's config fixes it.
	keepsLink []func(name string) bool
}

type Option func(*options)

func Build(version string) Option { return func(o *options) { o.version = version } }

// WithProbe serves and holds roletest's Probe on every Node, assigned to
// every Node beyond its Roles.
func WithProbe() Option { return func(o *options) { o.probe = true } }

// FirstSetupOpen leaves the Controller's first setup open once it is
// claimed, as the Admin who claimed it sees it.
func FirstSetupOpen() Option { return func(o *options) { o.firstSetup = true } }

// WithNames resolves each name to its address for every Node's dials, as
// DNS would.
func WithNames(names map[string]netip.Addr) Option {
	return Edit(func(_ string, e *node.Env) { e.Net = named{e.Net, names} })
}

type named struct {
	link.Network
	names map[string]netip.Addr
}

func (n named) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	if host, port, err := net.SplitHostPort(address); err == nil {
		if a, ok := n.names[host]; ok {
			address = net.JoinHostPort(a.String(), port)
		}
	}
	return n.Network.DialContext(ctx, network, address)
}

// World is a launched Scenario. The test's cleanup stops every Node.
type World struct {
	t        *testing.T
	scenario scenario.Scenario
	net      *fault.Network
	client   *http.Client
	opts     options
	nodes    []*Node
	claims   setup.Claims
	walk     *walk
	fakes    *servers
	cues     atomic.Int64
	// made answers every Node's probes, so a file one Node makes probes
	// on the Node whose root keeps it.
	made     *simconv.Made
	madeOnce sync.Once
	// hash is the scenario's, which takes seconds to compute for a
	// library of tens of thousands of files.
	hash string
}

type Node struct {
	w    *World
	spec scenario.Node
	addr netip.Addr
	host *fault.Host
	dir  node.DataDir
	disk *fault.Plan

	running *node.Node
	// ready and link are the ready record and link listener of the
	// Node's last start.
	ready        node.Ready
	link         netip.AddrPort
	syncs        atomic.Int64
	restartAsked atomic.Bool

	mu      sync.Mutex
	half    node.Half
	probe   *roletest.Probe
	control *roletest.Control
	swarm   *enginetest.World

	scripts scripts
}

// scripts runs a Node's Custom Scripts. A process can't run inside a
// synctest bubble, so it keeps each Script and answers a clean exit.
type scripts struct {
	mu  sync.Mutex
	ran []notifying.Script
}

func (s *scripts) Run(_ context.Context, sc notifying.Script) notifying.Ran {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ran = append(s.ran, sc)
	return notifying.Ran{}
}

// Scripts is every Custom Script the Node has run, in order.
func (n *Node) Scripts() []notifying.Script {
	n.scripts.mu.Lock()
	defer n.scripts.mu.Unlock()
	return slices.Clone(n.scripts.ran)
}

// Launch starts every Node of s inside the caller's synctest bubble and
// sets them up as the process world does: it returns once every Node is
// ready and claimed, joined and holding its Roles.
func Launch(t *testing.T, s scenario.Scenario, opts ...Option) *World {
	t.Helper()
	if err := s.Validate(); err != nil {
		t.Fatal(err)
	}
	network := fault.NewNetwork()
	local := network.Host(netip.MustParseAddr("127.0.0.1"))
	w := &World{
		t:        t,
		scenario: s,
		hash:     s.Hash(),
		net:      network,
		client:   &http.Client{Transport: &http.Transport{DialContext: local.DialContext, DisableKeepAlives: true}},
		opts:     options{version: Version},
	}
	for _, o := range opts {
		o(&w.opts)
	}
	endpoints := node.Defaults(contenttype.Set{}, install.Dev).Endpoints
	w.fakes = startServers(t)
	w.fakes.catalog(t, s, local, &endpoints)
	if w.opts.metadata {
		w.fakes.metadata(t, s, local, &endpoints)
	}
	if w.opts.walk {
		w.walk = startWalk(t, s, local, w.fakes, w.opts.listed, &endpoints)
	}
	listen := listenKeys(t)
	for i, spec := range s.Nodes {
		n := &Node{w: w, spec: spec, addr: setup.Address(i), disk: fault.NewDiskPlan()}
		n.host = network.Host(n.addr)
		n.dir = dataDir(t, s, i, listen, endpoints)
		w.nodes = append(w.nodes, n)
	}
	// Registered after the temp dirs so it runs before their removal,
	// while the Nodes' logs are still there to show.
	t.Cleanup(w.stop)
	if w.walk != nil {
		w.standVolumes()
	}
	for _, n := range w.nodes {
		n.Start()
	}
	ready := make([]node.Ready, len(w.nodes))
	for i, n := range w.nodes {
		ready[i] = n.Ready()
		if ready[i].Version != ready[0].Version {
			t.Fatalf("node %s starts on %s and node %s on %s, but the Nodes of a world set up on one build: start a Node on another after Launch",
				n.spec.Name, ready[i].Version, w.nodes[0].spec.Name, ready[0].Version)
		}
	}
	steps := setup.Steps
	if w.opts.firstSetup {
		steps = setup.StepsOpen
	}
	var err error
	if w.claims, err = steps(t.Context(), w.client, s, ready); err != nil {
		t.Fatal(err)
	}
	if w.walk != nil {
		w.walk.seed(w, ready)
	} else if err := setup.StorageLevels(t.Context(), w.client, s, ready, w.claims); err != nil {
		t.Fatal(err)
	}
	return w
}

// listenKeys reads the listen keys from the configuration a Node resolves,
// as the process world probes the binary.
func listenKeys(t *testing.T) []string {
	t.Helper()
	probe, err := node.ParseDataDir(shortTempDir(t))
	if err != nil {
		t.Fatal(err)
	}
	resolved, err := node.Resolve(node.Env{DataDir: probe})
	if err != nil {
		t.Fatal(err)
	}
	return setup.ListenKeys(resolved)
}

func dataDir(t *testing.T, s scenario.Scenario, i int, listen []string, endpoints node.EndpointsBlock) node.DataDir {
	t.Helper()
	dir, err := node.ParseDataDir(shortTempDir(t))
	if err != nil {
		t.Fatal(err)
	}
	config, err := setup.Config(s, i, listen, netip.AddrPort{}, "", endpoints)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir.Path(), "config.yaml"), config, 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func (w *World) stop() {
	for _, n := range slices.Backward(w.nodes) {
		if n.running != nil {
			n.Stop()
		}
	}
	w.fakes.stop(w.t)
	if w.t.Failed() {
		for _, n := range w.nodes {
			n.logTail()
		}
	}
}

// Manifest is the world as the process world's manifest describes it,
// read from each Node's readiness now, so a restarted Node's new
// listeners show.
func (w *World) Manifest() world.Manifest {
	w.t.Helper()
	m := world.Manifest{
		Scenario: world.ScenarioRef{Name: w.scenario.Name, SHA256: w.hash, Seed: w.scenario.Seed},
		Binary:   world.Binary{Version: w.opts.version},
		Nodes:    []world.Node{},
		Fakes:    []world.Fake{},
		Members:  []world.Member{},
		APIKey:   w.claims.APIKey,
	}
	if w.walk != nil {
		m.MediaDir = w.walk.mediaDir
		for _, rel := range w.walk.catalog.Releases {
			m.Releases = append(m.Releases, setup.ReleaseEntry(rel))
		}
	}
	if a := w.scenario.Admin; a != nil {
		m.Admin = &world.Admin{Email: a.Email, DisplayName: a.DisplayName, PIN: a.PIN}
	}
	for i, n := range w.nodes {
		state, ready := world.NodeStopped, n.ready
		if n.running != nil {
			state, ready = world.NodeRunning, n.Ready()
		}
		entry, err := setup.Entry(setup.Ran{Spec: n.spec, Address: n.addr, State: state, Ready: ready, DataDir: n.dir.Path(), Log: n.logFile()}, w.claims.Members[i])
		if err != nil {
			w.t.Fatal(err)
		}
		m.Nodes = append(m.Nodes, entry)
	}
	return m
}

// API calls the world's Nodes as they run now.
func (w *World) API() *worldtest.API {
	return worldtest.NewAPI(w.t.Context(), w.t, w.client, w.Manifest())
}

func (w *World) Node(name string) *Node {
	w.t.Helper()
	i := slices.IndexFunc(w.nodes, func(n *Node) bool { return n.spec.Name == name })
	if i < 0 {
		w.t.Fatalf("the world has no node %s", name)
	}
	return w.nodes[i]
}

// Path is the Plan of the path between the Nodes named a and b.
func (w *World) Path(a, b string) *fault.Plan {
	return w.net.Path(w.Node(a).addr, w.Node(b).addr)
}

// Disk plays f on every call the Node named name makes on folder, a path
// in its own style, or beneath it, until lift runs.
func (w *World) Disk(name, folder string, f fault.Fault) (lift func()) {
	w.t.Helper()
	id := "disk-" + strconv.FormatInt(w.cues.Add(1), 10)
	plan := w.Node(name).disk
	if _, err := plan.Set(fault.Rule{ID: id, Target: fault.Target(folder), Fault: f}); err != nil {
		w.t.Fatal(err)
	}
	return func() { plan.Clear(id) }
}

func (w *World) standVolumes() {
	for _, r := range w.scenario.Library.Roots {
		if v := r.Volume; v != nil {
			w.Disk(w.scenario.RootNode(r), filepath.Join(w.walk.mediaDir, r.Folder), fault.Volume{Total: gib(v.TotalGiB), Free: gib(v.FreeGiB)})
		}
	}
}

func gib(n float64) int64 { return int64(n * (1 << 30)) }

// Listen listens at addr on the world's network, as a server beside the
// Nodes would.
func (w *World) Listen(addr netip.AddrPort) (net.Listener, error) {
	return w.net.Host(addr.Addr()).Listen("tcp", addr.String())
}

// Client calls the world's Nodes from 127.0.0.1 on its network.
func (w *World) Client() *http.Client { return w.client }

// Start starts the Node on its data dir, after edit changes its Env. The
// test's end does not stop it: the world's cleanup does, one Node at a
// time, because Windows SQLite closes each WAL index under one
// process-wide mutex and may sleep holding it, and in the bubble that
// sleep's fake time never passes while another Node waits on the mutex.
func (n *Node) Start(edit ...func(*node.Env)) {
	t := n.w.t
	t.Helper()
	env := n.env()
	for _, e := range edit {
		e(&env)
	}
	running, err := node.Start(context.WithoutCancel(t.Context()), env)
	if err != nil {
		t.Fatalf("start node %s: %v", n.spec.Name, err)
	}
	n.running = running
	n.ready = running.Ready()
	n.link = n.ready.Listeners.Link
}

// Join runs slipstream join on the stopped Node's data dir, as an
// operator pairs a Node with no service running, with --node-port
// nodePort unless it is 0. awaiting is called once if the Join awaits its
// Controller's dial.
func (n *Node) Join(ctx context.Context, code joincode.Code, nodePort uint16, awaiting func(pairing.Pending)) (pairing.Joined, error) {
	return node.Join(ctx, n.env(), code, nodePort, awaiting)
}

// JoinOp sends the join op to the running Node over its control socket,
// as slipstream join does while a Node holds the data dir.
func (n *Node) JoinOp(ctx context.Context, code joincode.Code) (pairing.JoinReply, error) {
	return node.Call(ctx, n.host, n.dir, pairing.JoinOp, pairing.JoinRequest{Code: code.String()})
}

// Backup takes a manual Backup on the running Controller, as slipstream
// backup does, and answers its path.
func (n *Node) Backup(ctx context.Context) string {
	t := n.w.t
	t.Helper()
	r, err := node.Call(ctx, n.host, n.dir, node.BackupOp, node.BackupRequest{})
	if err != nil {
		t.Fatalf("back up node %s: %v", n.spec.Name, err)
	}
	return r.Path
}

// Restore restores the Backup at file in place on the running Node, as
// slipstream restore does, and starts it again once it stops to finish.
func (n *Node) Restore(ctx context.Context, file, passphrase string) {
	t := n.w.t
	t.Helper()
	if _, err := node.Call(ctx, n.host, n.dir, node.RestoreOp, node.RestoreRequest{File: file, Passphrase: passphrase}); err != nil {
		t.Fatalf("restore node %s: %v", n.spec.Name, err)
	}
	n.AwaitRestart()
}

func (n *Node) env() node.Env {
	env := node.Env{
		DataDir: n.dir,
		Environ: []string{},
		Stderr:  io.Discard,
		Version: n.w.opts.version,
		Net:     n.host,
		Engine:  enginetest.Open,
		OpenLog: node.OpenFileLog,
		Media:   mediatest.Prober{},
		Speech:  talk,
		Scripts: &n.scripts,
		Disk: func(data string) (storing.Disk, error) {
			d, err := node.OSDisk(data)
			if err != nil {
				return nil, err
			}
			return n.disk.Disk(d), nil
		},
		Restart: func(string) error {
			n.restartAsked.Store(true)
			return nil
		},
		Test: n.test(),
		Network: netfacts.Env{
			Interfaces: func(context.Context) ([]netmodel.Iface, error) { return nil, nil },
			Router6:    func(context.Context) (netip.Addr, error) { return netip.Addr{}, nil },
		},
	}
	if n.w.walk != nil {
		n.w.walk.env(n, &env)
	}
	n.w.madeOnce.Do(func() { n.w.made = simconv.NewMade(env.Media) })
	env.Media, env.Converting = n.w.made, n.w.made.Converting
	for _, edit := range n.w.opts.edits {
		edit(n.spec.Name, &env)
	}
	env.Probe = simconv.Deep{Media: env.Media}
	for _, keeps := range n.w.opts.keepsLink {
		if keeps(n.spec.Name) && n.link.IsValid() {
			env.Environ = append(env.Environ, "SLIPSTREAM_LINK_LISTEN="+n.link.String())
		}
	}
	return env
}

// test is what the world adds to the Node: a view of each half, and the
// Probe when the world runs it. Each start serves a fresh Probe control.
func (n *Node) test() node.Test {
	t := node.Test{
		SeedLibrary: storagetest.SeedLibrary,
		Today:       func() time.Time { return time.Now().AddDate(26, 0, 0) },
		Started: func(h node.Half) {
			n.mu.Lock()
			defer n.mu.Unlock()
			n.half = h
		},
		Lockstep: func(h http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if strings.HasPrefix(r.URL.Path, "/slipstream.node.v1.SyncService/") {
					n.syncs.Add(1)
				}
				h.ServeHTTP(w, r)
			})
		},
	}
	if !n.w.opts.probe {
		return t
	}
	control := roletest.Serve()
	n.mu.Lock()
	n.control = control
	n.mu.Unlock()
	t.Library = []storage.Schema[storage.Library]{roletest.Schema()}
	t.Served = []role.Served{control}
	t.Always = []role.Name{roletest.Name}
	t.Held = func(local *storage.DB[storage.Local]) []role.Held {
		p := roletest.NewProbe(local)
		n.mu.Lock()
		defer n.mu.Unlock()
		n.probe = p
		return []role.Held{p.Held()}
	}
	return t
}

// Stop stops the Node and waits until it has, failing the test unless it
// stopped cleanly.
func (n *Node) Stop() {
	t := n.w.t
	t.Helper()
	n.running.Stop()
	<-n.running.Done()
	if err := n.running.Err(); err != nil {
		t.Errorf("node %s stopped with %v", n.spec.Name, err)
	}
	n.running = nil
}

// AwaitRestart waits until the Node stopped for a restart it asked for,
// then starts it again on its data dir, as its successor process would.
func (n *Node) AwaitRestart() {
	t := n.w.t
	t.Helper()
	<-n.running.Done()
	if err := n.running.Err(); err != nil || !n.restartAsked.Swap(false) {
		t.Fatalf("node %s stopped with %v, want a restart it asked for", n.spec.Name, err)
	}
	n.Start()
}

// Revive stops the Node if it still runs, waits until it has stopped,
// however it stopped, then starts it on its data dir as a supervisor
// that restarts on every exit would: a start that fails, or that ends in
// a restart it asked for before it was ready, is followed by the next,
// until one is ready.
func (n *Node) Revive() {
	t := n.w.t
	t.Helper()
	if n.running != nil {
		n.running.Stop()
		<-n.running.Done()
	}
	var last error
	for range 5 {
		n.restartAsked.Store(false)
		running, err := node.Start(context.WithoutCancel(t.Context()), n.env())
		if err == nil {
			n.running = running
			n.ready = running.Ready()
			n.link = n.ready.Listeners.Link
			return
		}
		last = err
	}
	t.Fatalf("node %s wasn't ready after five starts: %v", n.spec.Name, last)
}

// SyncStreams is how many Sync streams reached the Node's lockstep handler
// across its starts.
func (n *Node) SyncStreams() int64 { return n.syncs.Load() }

func (n *Node) Ready() node.Ready { return n.running.Ready() }

func (n *Node) DataDir() node.DataDir { return n.dir }

// Half is the Node's half as it last started.
func (n *Node) Half() node.Half {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.half
}

// Probe is the Probe the Node's holder half last started with.
func (n *Node) Probe() *roletest.Probe {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.probe
}

// Swarm is the World the Node's engine last opened in under the walk:
// its payloads, peers and trackers.
func (n *Node) Swarm() *enginetest.World {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.swarm
}

// Control is the Probe's control half on a Controller.
func (n *Node) Control() *roletest.Control {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.control
}

func (n *Node) logFile() string { return filepath.Join(n.dir.LogsDir(), "slipstream.log") }

// Log is every record in the Node's log so far, one line each.
func (n *Node) Log() []string {
	t := n.w.t
	t.Helper()
	data, err := os.ReadFile(n.logFile())
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(string(bytes.TrimSuffix(data, []byte("\n"))), "\n")
}

// logTail logs the end of the Node's log, or why there is none, without
// stopping the test, so a failed test's cleanup reaches every Node.
func (n *Node) logTail() {
	data, err := os.ReadFile(n.logFile())
	if err != nil {
		n.w.t.Logf("node %s has no log to show: %v", n.spec.Name, err)
		return
	}
	lines := strings.Split(string(bytes.TrimSuffix(data, []byte("\n"))), "\n")
	lines = lines[max(0, len(lines)-logLinesOnFailure):]
	n.w.t.Logf("last %d lines of node %s's log:\n%s", len(lines), n.spec.Name, strings.Join(lines, "\n"))
}

// shortTempDir keeps a data dir's control socket path under macOS's 103-byte
// limit, which t.TempDir's path can exceed.
func shortTempDir(t *testing.T) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "ss") //nolint:usetesting // t.TempDir's path is too long for the socket limit on macOS
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	return dir
}

// talk is every simulated file's speech: two seconds in every five, for
// an hour.
var talk = func() speechtest.Fixed {
	f := speechtest.Fixed{Length: time.Hour}
	for at := time.Duration(0); at < f.Length; at += 5 * time.Second {
		f.Runs = append(f.Runs, speechtest.Run{Start: at, End: at + 2*time.Second})
	}
	return f
}()
