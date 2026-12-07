// Package world launches a Fake world: every fake in the world's list, and
// every Node of a Scenario on its own loopback address, set up as the
// Scenario says. Launch is the only launch path; fakeworld's supervisor and
// the end-to-end tier both call it.
package world

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"encoding/base32"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"maps"
	mathrand "math/rand/v2"
	"net"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/jatassi/slipstream/fakes/challengesolver"
	"github.com/jatassi/slipstream/fakes/events"
	"github.com/jatassi/slipstream/fakes/fake"
	"github.com/jatassi/slipstream/fakes/fault"
	"github.com/jatassi/slipstream/fakes/gateway"
	"github.com/jatassi/slipstream/fakes/internal/ca"
	"github.com/jatassi/slipstream/fakes/internal/clientfake"
	"github.com/jatassi/slipstream/fakes/internal/front"
	"github.com/jatassi/slipstream/fakes/internal/mediafix"
	"github.com/jatassi/slipstream/fakes/internal/netsite"
	"github.com/jatassi/slipstream/fakes/internal/nodeenv"
	"github.com/jatassi/slipstream/fakes/internal/releases"
	"github.com/jatassi/slipstream/fakes/internal/seeders"
	"github.com/jatassi/slipstream/fakes/releasefeed"
	"github.com/jatassi/slipstream/fakes/scenario"
	"github.com/jatassi/slipstream/fakes/smtp"
	"github.com/jatassi/slipstream/fakes/tracker"
	"github.com/jatassi/slipstream/fakes/world/internal/control"
	"github.com/jatassi/slipstream/fakes/world/internal/lifecycle"
	"github.com/jatassi/slipstream/fakes/world/internal/proc"
	"github.com/jatassi/slipstream/fakes/world/internal/setup"
	"github.com/jatassi/slipstream/internal/node"
	"github.com/jatassi/slipstream/web"
)

type Options struct {
	// Binary is the slipstream binary under test. The run copies it into
	// its run dir and runs the copy.
	Binary   string
	Scenario scenario.Scenario
	// RunDir keeps the run's evidence. It must not exist.
	RunDir string
	// RunDirCreated says the caller already made RunDir with CreateRunDir,
	// as fakeworld start does before it spawns its supervisor there.
	RunDirCreated bool
	Origin        Origin
}

// Run is a launched world. It lives until Stop.
type Run struct {
	scenario   scenario.Scenario
	id         string
	runDir     string
	scratchDir string
	socket     string
	life       context.Context
	log        *slog.Logger
	logFile    *os.File
	events     *events.Log

	binary    Binary
	ca        *ca.CA
	caFile    string
	probe     node.Resolved
	fakes     []*fakeRun
	faults    *fault.Plan
	fronts    *front.Set
	listeners []*front.Front
	table     fake.Fronts
	sink      *sink
	releases  *releases.Catalog
	feed      []releasefeed.Release
	seeders   *seeders.Seeders
	nodes     []*nodeRun
	// relayOffsets is each Node's relaying.port_offset in a Scenario with
	// a network.
	relayOffsets map[string]uint16
	used         map[string]bool
	claims       setup.Claims
	accounts     []setup.Account
	control      *control.Server
	captures     *captures
	leecher      atomic.Pointer[leeching]

	// manifestMu guards the manifest and whether manifest.json holds it.
	manifestMu sync.Mutex
	manifest   Manifest
	published  bool

	// lastStep and openSteps change only under the event log's lock.
	lastStep  int
	openSteps map[int]bool

	stopOnce sync.Once
	report   StopReport
}

type nodeRun struct {
	spec    scenario.Node
	addr    netip.Addr
	dataDir node.DataDir
	exe     string
	env     []string
	log     string
	life    *lifecycle.Node
}

// fakeRun is a fake the world hosts: the address of its world front, and
// the inbox each of its fronts pushes connections into, or for a UDP fake
// the address of its world socket and every origin's socket.
type fakeRun struct {
	spec    fake.Spec
	env     fake.Env
	at      fake.Address
	inbox   *front.Inbox
	sockets map[string]*net.UDPConn
	cancel  context.CancelFunc
	done    chan error
}

type unwind []func()

func (u *unwind) push(f func()) { *u = append(*u, f) }

func (u *unwind) run() {
	for _, f := range slices.Backward(*u) {
		f()
	}
}

// CreateRunDir makes a run dir and its bin/, refusing one that exists.
func CreateRunDir(dir string) error {
	if err := os.MkdirAll(filepath.Dir(dir), 0o755); err != nil {
		return fmt.Errorf("run dir: %w", err)
	}
	if err := os.Mkdir(dir, 0o755); err != nil {
		if errors.Is(err, os.ErrExist) {
			return fmt.Errorf("run dir %s already exists", dir)
		}
		return fmt.Errorf("run dir: %w", err)
	}
	if err := os.Mkdir(filepath.Join(dir, "bin"), 0o755); err != nil {
		return fmt.Errorf("run dir: %w", err)
	}
	return nil
}

// Launch starts the world opts describes and returns once it is ready and
// its manifest is written. ctx bounds only the launch. A failed launch
// leaves no process running and writes no manifest; the event log, ending
// in a run.stopped that names the failure, world.log and the Node logs
// stay as evidence.
func Launch(ctx context.Context, opts Options) (*Run, error) {
	return launch(ctx, opts, fakes)
}

func launch(ctx context.Context, opts Options, fakes []fake.Spec) (_ *Run, err error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("%w", err)
	}
	if err := checkOptions(opts, fakes); err != nil {
		return nil, err
	}
	addrs, err := CheckAddresses(ctx, len(opts.Scenario.Nodes))
	if err != nil {
		return nil, err
	}
	runDir, err := filepath.Abs(opts.RunDir)
	if err != nil {
		return nil, fmt.Errorf("run dir: %w", err)
	}
	if !opts.RunDirCreated {
		if err := CreateRunDir(runDir); err != nil {
			return nil, err
		}
	}
	r := &Run{scenario: opts.Scenario, id: newRunID(), runDir: runDir, life: context.WithoutCancel(ctx), used: map[string]bool{}, openSteps: map[int]bool{}}
	r.captures = newCaptures(r.life)
	for i, n := range opts.Scenario.Nodes {
		r.nodes = append(r.nodes, &nodeRun{spec: n, addr: addrs[i]})
	}
	scratchRoot := filepath.Join(os.TempDir(), "ssfw")
	r.scratchDir = filepath.Join(scratchRoot, r.id)
	r.socket = filepath.Join(scratchRoot, r.id+".sock")
	if r.log, r.logFile, err = openWorldLog(runDir); err != nil {
		return nil, err
	}
	if r.events, err = events.Create(runDir, r.observe); err != nil {
		_ = r.logFile.Close()
		return nil, err
	}
	r.record(events.RunLaunched, launched{RunID: r.id, PID: os.Getpid(), Control: r.socket, ScratchDir: r.scratchDir, Scenario: opts.Scenario.Name, Origin: opts.Origin})

	var undo unwind
	defer func() {
		if err != nil {
			undo.run()
			r.record(events.RunStopped, stopped{Error: err.Error()})
			_ = r.events.Close()
			_ = r.logFile.Close()
		}
	}()
	if err := os.WriteFile(filepath.Join(runDir, "scenario.yaml"), opts.Scenario.YAML(), 0o644); err != nil {
		return nil, fmt.Errorf("write scenario.yaml: %w", err)
	}
	if err := os.MkdirAll(scratchRoot, 0o700); err != nil {
		return nil, fmt.Errorf("scratch dir: %w", err)
	}
	if err := os.Mkdir(r.scratchDir, 0o700); err != nil {
		return nil, fmt.Errorf("scratch dir: %w", err)
	}
	undo.push(r.removeScratch)

	steps := []func(context.Context, *unwind) error{
		func(context.Context, *unwind) error { return r.copyBinary(opts.Binary) },
		r.mintCA,
		r.probeBinary,
		r.placePrograms,
		func(ctx context.Context, undo *unwind) error { return r.bindFronts(ctx, undo, fakes) },
		r.bindSink,
		r.buildReleases,
		r.writeFolders,
		r.writeV1,
		r.drawRelayOffsets,
		r.serveFakes,
		r.setFaults,
		r.startSeeders,
		r.prepareNodes,
		r.startNodes,
		r.checkListeners,
		r.pinPorts,
		r.setUp,
		r.seedAccounts,
		r.seedLibrary,
		r.seedPlays,
		r.seedSubtitles,
		r.seedNotify,
		r.disableMembers,
		r.publish,
	}
	for _, step := range steps {
		if err := step(ctx, &undo); err != nil {
			return nil, err
		}
	}
	r.record(events.RunReady, struct {
		Manifest string `json:"manifest"`
	}{manifestFile})
	return r, nil
}

func checkOptions(opts Options, fakes []fake.Spec) error {
	if err := opts.Scenario.Validate(); err != nil {
		return err
	}
	if lib := opts.Scenario.Library; lib != nil {
		for _, r := range lib.Roots {
			if r.Volume != nil {
				return fmt.Errorf("scenario %s: library root %s: volume figures play only in the simulation tier", opts.Scenario.Name, r.Folder)
			}
		}
	}
	for _, n := range opts.Scenario.Nodes {
		if n.Install == "docker" && runtime.GOOS != "linux" {
			return fmt.Errorf("scenario %s: node %s installs as docker, which runs only on linux", opts.Scenario.Name, n.Name)
		}
	}
	if opts.Origin.Kind != FromSteps && opts.Origin.Kind != FromTest {
		return fmt.Errorf("launch %s: the options name no origin", opts.Scenario.Name)
	}
	for _, spec := range fakes {
		if err := spec.Check(); err != nil {
			return err
		}
	}
	return nil
}

func newRunID() string {
	b := make([]byte, 5)
	_, _ = rand.Read(b)
	return base32.NewEncoding("0123456789abcdefghjkmnpqrstvwxyz").WithPadding(base32.NoPadding).EncodeToString(b)
}

func (r *Run) Manifest() Manifest {
	r.manifestMu.Lock()
	defer r.manifestMu.Unlock()
	return r.manifest
}

func (r *Run) removeScratch() {
	if err := os.RemoveAll(r.scratchDir); err != nil {
		r.log.Error("remove scratch dir", "err", err.Error())
	}
}

func (r *Run) copyBinary(source string) error {
	src, err := filepath.Abs(source)
	if err != nil {
		return fmt.Errorf("binary: %w", err)
	}
	dst := filepath.Join(r.runDir, "bin", "slipstream"+filepath.Ext(src))
	sum, err := CopyExecutable(src, dst)
	if err != nil {
		return err
	}
	r.binary = Binary{Source: src, Path: dst, SHA256: sum}
	r.log.Info("binary copied", "source", src, "path", dst, "sha256", sum)
	for _, tool := range []string{"ffmpeg", "ffprobe", "dovi_tool"} {
		name := tool + filepath.Ext(src)
		if err := linkTool(filepath.Join(filepath.Dir(src), name), filepath.Join(r.runDir, "bin", name)); err != nil {
			return fmt.Errorf("%s beside the binary: %w", tool, err)
		}
	}
	return nil
}

// linkTool places a bundled tool beside the run's binary. A symbolic link
// spares each run a copy of some 100 MB, which on Windows Defender also
// scans before the first exec, and unlike a hard link it can be removed
// while another run's process executes the tool. Where links need a
// privilege the user lacks, as on Windows outside Developer Mode, the run
// gets a copy.
func linkTool(src, dst string) error {
	if _, err := os.Stat(src); err != nil {
		return err //nolint:wrapcheck // the caller names the tool
	}
	if os.Symlink(src, dst) == nil {
		return nil
	}
	_, err := CopyExecutable(src, dst)
	return err
}

// CopyExecutable copies src to dst and returns its hex SHA-256. It holds
// syscall.ForkLock while dst is open for writing: a child forked in that
// window would inherit the descriptor and make exec of dst fail with "text
// file busy" until it execs.
func CopyExecutable(src, dst string) (string, error) {
	in, err := os.Open(src)
	if err != nil {
		return "", fmt.Errorf("binary: %w", err)
	}
	defer func() { _ = in.Close() }()
	syscall.ForkLock.RLock()
	defer syscall.ForkLock.RUnlock()
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o755) //nolint:gosec // the run's copy of the binary must be executable
	if err != nil {
		return "", fmt.Errorf("binary: %w", err)
	}
	h := sha256.New()
	_, cerr := io.Copy(io.MultiWriter(out, h), in)
	if err := firstErr(cerr, out.Close()); err != nil {
		return "", fmt.Errorf("binary %s: %w", dst, err)
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func (r *Run) mintCA(context.Context, *unwind) error {
	authority, err := ca.New(r.id)
	if err != nil {
		return err
	}
	r.ca = authority
	r.caFile = filepath.Join(r.runDir, "ca.pem")
	if err := os.WriteFile(r.caFile, authority.PEM(), 0o644); err != nil {
		return fmt.Errorf("write ca.pem: %w", err)
	}
	return nil
}

// trust adds roots to ca.pem, the trust every Node starts with.
func (r *Run) trust(roots []byte) error {
	f, err := os.OpenFile(r.caFile, os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		return fmt.Errorf("open ca.pem: %w", err)
	}
	_, err = f.Write(roots)
	if err := errors.Join(err, f.Close()); err != nil {
		return fmt.Errorf("add to ca.pem: %w", err)
	}
	return nil
}

func (r *Run) probeBinary(ctx context.Context, _ *unwind) error {
	var err error
	if r.probe, err = r.resolve(ctx, r.binary.Path, "", filepath.Join(r.scratchDir, ".probe"), nodeenv.Environ(r.caFile, "")); err != nil {
		return err
	}
	for _, id := range r.scenario.ContentTypes() {
		if !slices.Contains(r.probe.ContentTypes, id) {
			return fmt.Errorf("scenario %s needs Content Type %s, which %s does not register; launch it with worldtest.LaunchE2E", r.scenario.Name, id, filepath.Base(r.binary.Source))
		}
	}
	return nil
}

func (r *Run) buildReleases(ctx context.Context, _ *unwind) error {
	cache, err := releases.CacheDir()
	if err != nil {
		return err
	}
	cfg := releases.Config{
		Tools: mediafix.ToolsIn(filepath.Join(r.runDir, "bin"), filepath.Ext(r.binary.Path)),
		Cache: cache,
		Dir:   filepath.Join(r.scratchDir, "releases"),
	}
	if len(r.scenario.Releases) > 0 {
		i := slices.IndexFunc(r.fakes, func(f *fakeRun) bool { return f.spec.Name == tracker.Fake.Name })
		if i < 0 {
			return fmt.Errorf("scenario %s lists releases, and the world runs no fake-tracker", r.scenario.Name)
		}
		cfg.Tracker = r.fakes[i].at.AddrPort
	}
	if r.releases, err = releases.Build(ctx, r.scenario, cfg); err != nil {
		return err
	}
	for _, rel := range r.releases.Releases {
		r.log.Info("release built", "release", rel.Name, "info_hash", rel.InfoHash.String(), "size", rel.Size)
	}
	return nil
}

// writeFolders encodes the files of the Scenario's library folders and
// v1 roots with the bundled tools, once per machine, and copies them into
// the media dir before any root exists.
func (r *Run) writeFolders(ctx context.Context, _ *unwind) error {
	var folders []scenario.LibraryFolder
	if r.scenario.Library != nil {
		folders = r.scenario.Library.Folders
	}
	if r.scenario.V1 != nil {
		for _, root := range r.scenario.V1.Roots {
			folders = append(folders, scenario.LibraryFolder{Folder: root.Folder, Files: root.Files})
		}
	}
	if len(folders) == 0 {
		return nil
	}
	cache, err := releases.CacheDir()
	if err != nil {
		return err
	}
	b, err := mediafix.NewBuilder(ctx, mediafix.ToolsIn(filepath.Join(r.runDir, "bin"), filepath.Ext(r.binary.Path)), cache)
	if err != nil {
		return err
	}
	for _, f := range folders {
		if err := os.MkdirAll(filepath.Join(r.mediaDir(), f.Folder), 0o750); err != nil {
			return fmt.Errorf("library folder %s: %w", f.Folder, err)
		}
		for _, m := range f.Files {
			if err := b.Write(ctx, m, filepath.Join(r.mediaDir(), f.Folder, filepath.FromSlash(m.Path))); err != nil {
				return fmt.Errorf("library folder %s: %w", f.Folder, err)
			}
		}
		r.log.Info("library folder written", "folder", f.Folder, "files", len(f.Files))
	}
	return nil
}

func (r *Run) serveFakes(_ context.Context, undo *unwind) error {
	shared := fake.NewShared()
	releasefeed.Publish(shared, r.feed)
	if r.relayOffsets != nil {
		shared.Put(netsite.RelayOffsets, r.relayOffsets)
	}
	for _, f := range r.fakes {
		f.env = fake.NewEnv(r.scenario, f.spec, r.log, r.faults, r.events)
		f.env.Releases, f.env.Fronts, f.env.Files, f.env.Dir, f.env.Media, f.env.Shared = r.releases, r.table, r.runDir, r.fakeDir(f.spec.Name), r.mediaDir(), shared
		f.env.Listeners = r.listening
		if f.spec.TLS == fake.OwnTLS {
			leaf, err := r.leaf(f.spec)
			if err != nil {
				return fmt.Errorf("fake %s: %w", f.spec.Name, err)
			}
			f.env.Leaf = &tls.Config{Certificates: []tls.Certificate{leaf}, MinVersion: tls.VersionTLS12}
		}
		serve, err := r.server(f)
		if err != nil {
			return err
		}
		fctx, cancel := context.WithCancel(r.life)
		f.cancel, f.done = cancel, make(chan error, 1)
		go func() { f.done <- serve(fctx) }()
		r.log.Info("fake started", "fake", f.spec.Name, "url", f.spec.URL(f.at))
		undo.push(func() {
			if err := f.stop(); err != nil {
				r.log.Error("fake stopped", "fake", f.spec.Name, "err", err.Error())
			}
		})
	}
	return nil
}

// listening is where the Node named name listens as it runs now.
func (r *Run) listening(name string) (node.Listeners, error) {
	i := slices.IndexFunc(r.nodes, func(n *nodeRun) bool { return n.spec.Name == name })
	if i < 0 {
		return node.Listeners{}, fmt.Errorf("no node %s", name)
	}
	ready, err := r.nodes[i].life.Live()
	return ready.Listeners, err
}

// server builds f and serves its fronts, or hands it its sockets.
func (r *Run) server(f *fakeRun) (func(context.Context) error, error) {
	if f.spec.NewUDP != nil {
		server, err := f.spec.NewUDP(r.scenario, f.env)
		if err != nil {
			return nil, fmt.Errorf("fake %s: %w", f.spec.Name, err)
		}
		return func(ctx context.Context) error { return server.ServeUDP(ctx, f.sockets) }, nil
	}
	server, err := f.spec.New(r.scenario, f.env)
	if err != nil {
		return nil, fmt.Errorf("fake %s: %w", f.spec.Name, err)
	}
	if issuer, ok := server.(fake.Issuer); ok {
		if err := r.trust(issuer.Roots()); err != nil {
			return nil, fmt.Errorf("fake %s: %w", f.spec.Name, err)
		}
	}
	if err := r.serveFronts(f); err != nil {
		return nil, err
	}
	return func(ctx context.Context) error { return server.Serve(ctx, f.inbox) }, nil
}

// startSeeders seeds each seeded release once fake-tracker serves, and
// returns once the tracker heard each seeder start.
func (r *Run) startSeeders(ctx context.Context, undo *unwind) error {
	var err error
	if r.seeders, err = seeders.Start(ctx, r.releases, r.caFile); err != nil {
		return err
	}
	undo.push(func() {
		if err := r.seeders.Close(); err != nil {
			r.log.Error("seeders stopped", "err", err.Error())
		}
	})
	r.serveSeederFronts()
	return nil
}

func (f *fakeRun) stop() error {
	f.cancel()
	if err := <-f.done; err != nil {
		return fmt.Errorf("fake %s: %w", f.spec.Name, err)
	}
	return nil
}

func (r *Run) prepareNodes(ctx context.Context, _ *unwind) error {
	listen := setup.ListenKeys(r.probe)
	for i, n := range r.nodes {
		name := n.spec.Name
		env := nodeenv.Environ(r.caFile, r.v1Home(name))
		if offset, ok := r.relayOffsets[name]; ok {
			env = append(env, relayEnv(offset)...)
		}
		var err error
		n.dataDir, err = node.ParseDataDir(filepath.Join(r.scratchDir, name))
		if err != nil {
			return fmt.Errorf("node %s: %w", name, err)
		}
		if err := os.Mkdir(n.dataDir.Path(), 0o700); err != nil {
			return fmt.Errorf("node %s: %w", name, err)
		}
		endpoints, err := r.endpoints(name)
		if err != nil {
			return err
		}
		config, err := setup.Config(r.scenario, i, listen, r.linkFront(name).Addr(), gateway.ScriptPath(r.fakeDir(gateway.Fake.Name), name), endpoints)
		if err != nil {
			return fmt.Errorf("node %s: %w", name, err)
		}
		if err := n.pinTorrent(ctx, config); err != nil {
			return err
		}
		n.env = env
		n.log = filepath.Join(r.runDir, "nodes", name+".log")
		n.life = lifecycle.New(lifecycle.Config{Name: name, Binary: n.exe, DataDir: n.dataDir, Env: env, Log: n.log, Record: r.recordFor, Append: r.appendRecord, Changed: func() { r.nodeChanged(i) }})
		resolved, err := r.resolve(ctx, n.exe, name, n.dataDir.Path(), env)
		if err != nil {
			return err
		}
		if err := r.admit(name, resolved, nodeenv.World(r.caFile, r.v1Home(name))); err != nil {
			return err
		}
	}
	return nil
}

// The bounds of a drawn relaying.port_offset: 443 plus it stays below the
// torrent ports' range, and 32400 plus it stays a port.
const (
	relayOffsetLow   = 1024
	relayOffsetHigh  = 19000
	relayOffsetTries = 32
)

// drawRelayOffsets draws, in a Scenario with a network, each Node's
// relaying.port_offset, one at which 443 and 32400 are free on every
// IPv4 address. A Scenario with an IPv6 player needs the relays' IPv6
// listeners, so it refuses to start on a host without ::1.
func (r *Run) drawRelayOffsets(ctx context.Context, _ *unwind) error {
	if r.scenario.Network == nil {
		return nil
	}
	if slices.ContainsFunc(r.scenario.Players, func(p scenario.Player) bool { return netip.MustParseAddr(p.Address).Is6() }) {
		var lc net.ListenConfig
		l, err := lc.Listen(ctx, "tcp6", "[::1]:0")
		if err != nil {
			return fmt.Errorf("scenario %s has a player on IPv6, and this host has no ::1: %w", r.scenario.Name, err)
		}
		_ = l.Close()
	}
	r.relayOffsets = map[string]uint16{}
	for _, n := range r.nodes {
		offset, err := freeOffset(ctx, slices.Collect(maps.Values(r.relayOffsets)))
		if err != nil {
			return fmt.Errorf("node %s: %w", n.spec.Name, err)
		}
		r.relayOffsets[n.spec.Name] = offset
	}
	return nil
}

func freeOffset(ctx context.Context, taken []uint16) (uint16, error) {
	var lc net.ListenConfig
	var err error
	for range relayOffsetTries {
		offset := uint16(relayOffsetLow + mathrand.IntN(relayOffsetHigh-relayOffsetLow)) //nolint:gosec // a port to try, not a secret
		if slices.Contains(taken, offset) {
			err = fmt.Errorf("offset %d is another Node's", offset)
			continue
		}
		var held []net.Listener
		for _, public := range []uint16{443, 32400} {
			var l net.Listener
			if l, err = lc.Listen(ctx, "tcp4", netip.AddrPortFrom(netip.IPv4Unspecified(), offset+public).String()); err != nil {
				break
			}
			held = append(held, l)
		}
		for _, l := range held {
			_ = l.Close()
		}
		if err == nil {
			return offset, nil
		}
	}
	return 0, fmt.Errorf("relay port offset: %w", err)
}

// relayEnv sets the relay-ports and relay-source divergences' keys on a
// Node whose relay binds at offset.
func relayEnv(offset uint16) []string {
	return []string{
		"SLIPSTREAM_RELAYING_PORT_OFFSET=" + strconv.Itoa(int(offset)),
		"SLIPSTREAM_RELAYING_PROXY_FROM=" + netip.MustParseAddrPort(netsite.Dialer.LocalAddr.String()).Addr().String(),
	}
}

func (r *Run) resolve(ctx context.Context, exe, name, dir string, env []string) (node.Resolved, error) {
	res, err := proc.Run(ctx, exe, []string{"config", "--data-dir", dir}, env)
	if err != nil {
		return node.Resolved{}, err
	}
	prefix := "node " + name + ": "
	if name == "" {
		prefix = "probe the binary's config: "
	}
	if res.Code == node.ExitUsage {
		return node.Resolved{}, errors.New(prefix + strings.TrimPrefix(strings.TrimSpace(string(res.Stderr)), "slipstream config: "))
	}
	if res.Code != node.ExitOK {
		return node.Resolved{}, fmt.Errorf("%sslipstream config exited with code %d: %s", prefix, res.Code, strings.TrimSpace(string(res.Stderr)))
	}
	var resolved node.Resolved
	if err := json.Unmarshal(res.Stdout, &resolved); err != nil {
		return node.Resolved{}, fmt.Errorf("%sslipstream config: %w", prefix, err)
	}
	return resolved, nil
}

func (r *Run) admit(name string, resolved node.Resolved, worldEnv []string) error {
	for _, k := range resolved.Keys {
		if i := slices.IndexFunc(emptyIsReal, func(e emptyEntry) bool { return e.key == k.Key }); i >= 0 && k.Value == "" {
			e := emptyIsReal[i]
			return fmt.Errorf("node %s: %s is empty, which means %s; add fake-%s or the world's sink", name, e.key, e.means, e.fake)
		}
	}
	if len(resolved.Census) > 0 {
		values := map[string]string{}
		for _, k := range resolved.Keys {
			values[k.Key] = k.Value
		}
		entries := make([]string, len(resolved.Census))
		for i, key := range resolved.Census {
			entries[i] = key + " (" + values[key] + ")"
		}
		return fmt.Errorf("node %s: endpoints still at real hosts: %s; add its fake to fakes/world", name, strings.Join(entries, ", "))
	}
	used, uncovered := diverge(settings(overrides(resolved.Keys), worldEnv))
	if len(uncovered) > 0 {
		lines := make([]string, len(uncovered))
		for i, s := range uncovered {
			lines[i] = "node " + name + " sets " + s + ", which the divergences list in fakes/world does not name"
		}
		return errors.New(strings.Join(lines, "\n"))
	}
	for id := range used {
		r.used[id] = true
	}
	return nil
}

// divergeDatabase records the divergences the database settings keys
// fall under, refusing one no divergence names.
func (r *Run) divergeDatabase(keys []string) error {
	used, uncovered := diverge(databaseSettings(keys))
	if len(uncovered) > 0 {
		return fmt.Errorf("the world sets database settings %v, which the divergences list in fakes/world does not name", uncovered)
	}
	for id := range used {
		r.used[id] = true
	}
	return nil
}

func overrides(keys []node.Key) []node.Key {
	var out []node.Key
	for _, k := range keys {
		if k.Value != k.Default && k.Source != "random" {
			out = append(out, k)
		}
	}
	return out
}

func (r *Run) startNodes(ctx context.Context, undo *unwind) error {
	if err := os.MkdirAll(filepath.Join(r.runDir, "nodes"), 0o755); err != nil {
		return fmt.Errorf("node logs: %w", err)
	}
	r.serveLinkFronts()
	r.armLeecher()
	undo.push(r.stopLeecher)
	for _, n := range r.nodes {
		if err := r.startNode(ctx, undo, n); err != nil {
			return err
		}
	}
	return nil
}

// pinTorrent writes config as n's config.yaml with its torrent listener on
// a port free on its address.
func (n *nodeRun) pinTorrent(ctx context.Context, config []byte) error {
	torrent, err := torrentPort(ctx, n.addr)
	if err != nil {
		return fmt.Errorf("node %s: %w", n.spec.Name, err)
	}
	if config, err = setup.Pin(config, map[string]string{"torrent": torrent.String()}); err != nil {
		return fmt.Errorf("node %s: %w", n.spec.Name, err)
	}
	if err := os.WriteFile(filepath.Join(n.dataDir.Path(), "config.yaml"), config, 0o600); err != nil {
		return fmt.Errorf("node %s: %w", n.spec.Name, err)
	}
	return nil
}

// torrentLaunches bounds the launches of a Node that finds its torrent port
// taken. Another process can bind the port between torrentPort's probe and
// the Node's own bind, so each launch after the first gets a fresh port.
const torrentLaunches = 3

func (r *Run) startNode(ctx context.Context, undo *unwind, n *nodeRun) error {
	undo.push(func() { n.life.End(r.life) })
	for range torrentLaunches - 1 {
		if err := n.life.Start(ctx); err != nil {
			return err
		}
		if n.life.Ready().Listeners.Torrent.IsValid() {
			return nil
		}
		r.log.Warn("torrent port taken", "node", n.spec.Name)
		if err := n.life.Stop(ctx); err != nil {
			return err
		}
		config, err := os.ReadFile(filepath.Join(n.dataDir.Path(), "config.yaml"))
		if err != nil {
			return fmt.Errorf("node %s: %w", n.spec.Name, err)
		}
		if err := n.pinTorrent(ctx, config); err != nil {
			return err
		}
	}
	return n.life.Start(ctx)
}

func (r *Run) checkListeners(context.Context, *unwind) error {
	for _, n := range r.nodes {
		listeners, err := setup.Listeners(n.life.Ready().Listeners)
		if err != nil {
			return fmt.Errorf("node %s: %w", n.spec.Name, err)
		}
		for _, name := range slices.Sorted(maps.Keys(listeners)) {
			if err := n.checkListener(name, listeners[name]); err != nil {
				return err
			}
		}
	}
	return nil
}

func (n *nodeRun) checkListener(name, value string) error {
	if name == "control" {
		if rel, err := filepath.Rel(n.dataDir.Path(), value); err != nil || !filepath.IsLocal(rel) {
			return fmt.Errorf("node %s listener control is at %s, outside its data dir %s", n.spec.Name, value, n.dataDir)
		}
		return nil
	}
	if ap, err := netip.ParseAddrPort(value); err != nil || ap.Addr() != n.addr {
		return fmt.Errorf("node %s listener %s is on %s, not on its address %s", n.spec.Name, name, value, n.addr)
	}
	return nil
}

// pinPorts rewrites each Node's config.yaml with every listen key at the
// port it bound, so a Node started again returns on its first address and
// ports, then runs slipstream config on it again as the check.
func (r *Run) pinPorts(ctx context.Context, _ *unwind) error {
	for _, n := range r.nodes {
		name := n.spec.Name
		path := filepath.Join(n.dataDir.Path(), "config.yaml")
		config, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("node %s: %w", name, err)
		}
		listeners, err := setup.Listeners(n.life.Ready().Listeners)
		if err != nil {
			return fmt.Errorf("node %s: %w", name, err)
		}
		if config, err = setup.Pin(config, listeners); err != nil {
			return fmt.Errorf("node %s: %w", name, err)
		}
		if err := os.WriteFile(path, config, 0o600); err != nil {
			return fmt.Errorf("node %s: %w", name, err)
		}
		resolved, err := r.resolve(ctx, n.exe, name, n.dataDir.Path(), n.env)
		if err != nil {
			return err
		}
		if err := r.admit(name, resolved, nodeenv.World(r.caFile, r.v1Home(name))); err != nil {
			return err
		}
	}
	return nil
}

// setUp runs the setup steps over the OS network.
func (r *Run) setUp(ctx context.Context, _ *unwind) error {
	var err error
	r.claims, err = setup.Steps(ctx, http.DefaultClient, r.scenario, r.ready())
	if err != nil {
		return err
	}
	if r.claims.APIKey != "" {
		if err := setup.TCPOnly(ctx, http.DefaultClient, r.scenario, r.ready(), r.claims); err != nil {
			return err
		}
		if err := r.divergeDatabase(setup.TCPPeers); err != nil {
			return err
		}
	}
	r.log.Info("nodes set up")
	return nil
}

func (r *Run) seedAccounts(ctx context.Context, _ *unwind) error {
	if len(r.scenario.Members) == 0 && !r.scenario.Mail {
		return nil
	}
	var controller string
	for _, n := range r.scenario.Nodes {
		if n.Setup == scenario.SetupController {
			controller = n.Name
		}
	}
	smtpFront, _ := r.table.Find(fault.Target(smtp.Fake.Name), controller)
	var err error
	if r.accounts, err = setup.Accounts(ctx, http.DefaultClient, r.scenario, r.ready(), r.claims.APIKey, smtpFront.AddrPort); err != nil {
		return err
	}
	r.log.Info("accounts seeded")
	return nil
}

// seedLibrary creates the Scenario's library on the Controller, its roots'
// folders under the media dir and its Indexers on the site fakes, which
// each Node reaches at its own front.
func (r *Run) seedLibrary(ctx context.Context, _ *unwind) error {
	if r.scenario.Library == nil {
		return nil
	}
	sites := map[string]fake.Address{}
	for _, f := range r.fakes {
		sites[f.spec.Name] = f.at
	}
	solvers := map[string]string{}
	for _, n := range r.scenario.Nodes {
		if at, ok := r.table.Find(fault.Target(challengesolver.Fake.Name), n.Name); ok {
			solvers[n.Name] = challengesolver.Fake.URL(at)
		}
	}
	clients := func(node, kind string) (string, string) {
		at, _ := r.table.Find(fault.Target(kind), node)
		return at.URL(""), clientfake.Folder(r.fakeDir(kind), node)
	}
	if err := setup.Library(ctx, http.DefaultClient, r.scenario, r.ready(), r.claims, r.mediaDir(), sites, solvers, clients); err != nil {
		return err
	}
	r.log.Info("library seeded")
	if err := setup.AwaitPlayedFiles(ctx, http.DefaultClient, r.scenario, r.ready(), r.claims, r.mediaDir()); err != nil {
		return err
	}
	media := r.mediaWorld()
	if err := setup.MediaServers(ctx, http.DefaultClient, r.scenario, r.ready(), r.claims, r.mediaDir(), media); err != nil {
		return err
	}
	if err := setup.Access(ctx, http.DefaultClient, r.scenario, r.ready(), r.claims, r.accounts, media); err != nil {
		return err
	}
	if w := r.scenario.Library.Works; w != nil {
		start := time.Now()
		n, err := setup.Works(ctx, http.DefaultClient, r.scenario, r.ready(), r.claims)
		if err != nil {
			return err
		}
		added := worksAdded{ContentType: w.ContentType, Count: n, Seconds: time.Since(start).Seconds()}
		r.record(events.WorksAdded, added)
		r.log.Info("works added", "contentType", added.ContentType, "count", added.Count, "seconds", added.Seconds)
	}
	if len(r.scenario.Requests) == 0 && r.scenario.RequestSettings == nil {
		return nil
	}
	if err := setup.Requests(ctx, http.DefaultClient, r.scenario, r.ready(), r.claims.APIKey); err != nil {
		return err
	}
	r.log.Info("requests made", "count", len(r.scenario.Requests))
	return nil
}

// seedPlays plays the Scenario's Media Server plays through the fakes.
func (r *Run) seedPlays(ctx context.Context, _ *unwind) error {
	if r.scenario.Library == nil {
		return nil
	}
	if err := setup.Plays(ctx, http.DefaultClient, r.scenario, r.ready(), r.claims, r.mediaDir(), r.mediaWorld()); err != nil {
		return err
	}
	r.log.Info("plays seeded")
	return nil
}

// seedSubtitles uploads the Scenario's subtitle uploads and waits until
// the speech files' subtitles settle.
func (r *Run) seedSubtitles(ctx context.Context, _ *unwind) error {
	if r.scenario.Library == nil || r.scenario.Library.Subtitles == nil {
		return nil
	}
	if err := setup.Subtitles(ctx, http.DefaultClient, r.scenario, r.ready(), r.claims, r.mediaDir()); err != nil {
		return err
	}
	r.log.Info("subtitles seeded")
	return nil
}

// mediaWorld is the fronts and cues the Media Server steps reach the
// fakes through.
func (r *Run) mediaWorld() setup.MediaWorld {
	return setup.MediaWorld{
		Front: func(node, kind string) string {
			at, _ := r.table.Find(fault.Target(kind), node)
			return at.URL("")
		},
		Cue: func(ctx context.Context, name string, args, out any) error {
			data, err := json.Marshal(args)
			if err != nil {
				return fmt.Errorf("cue %s: %w", name, err)
			}
			rec, err := r.Cue(ctx, name, data)
			if err != nil || out == nil {
				return err
			}
			var c struct {
				Result json.RawMessage `json:"result"`
			}
			if err := json.Unmarshal(rec.Data, &c); err != nil {
				return fmt.Errorf("cue %s: %w", name, err)
			}
			if err := json.Unmarshal(c.Result, out); err != nil {
				return fmt.Errorf("cue %s: %w", name, err)
			}
			return nil
		},
	}
}

type worksAdded struct {
	ContentType string  `json:"contentType"`
	Count       int     `json:"count"`
	Seconds     float64 `json:"seconds"`
}

func (r *Run) ready() []node.Ready {
	ready := make([]node.Ready, len(r.nodes))
	for i, n := range r.nodes {
		ready[i] = n.life.Ready()
	}
	return ready
}

func (r *Run) mediaDir() string { return filepath.Join(r.scratchDir, "media") }

// fakeDir is the folder of the fake named name, which it alone writes.
func (r *Run) fakeDir(name string) string { return filepath.Join(r.scratchDir, "fakes", name) }

func (r *Run) publish(ctx context.Context, undo *unwind) error {
	var err error
	if r.control, err = control.Serve(ctx, r.socket, controlHandler(r)); err != nil {
		return err
	}
	undo.push(r.control.Close)
	r.manifestMu.Lock()
	defer r.manifestMu.Unlock()
	r.manifest, err = r.buildManifest()
	if err != nil {
		return err
	}
	if err := r.captureAdmin(ctx, undo); err != nil {
		return err
	}
	if err := writeAtomically(filepath.Join(r.runDir, manifestFile), marshal(r.manifest)); err != nil {
		return err
	}
	r.published = true
	return nil
}

// captureAdmin captures the Admin's stream on the Controller from launch,
// unasked, when the Scenario has an Admin.
func (r *Run) captureAdmin(ctx context.Context, undo *unwind) error {
	undo.push(r.stopCaptures)
	if r.manifest.Admin == nil {
		return nil
	}
	i := slices.IndexFunc(r.manifest.Nodes, func(n Node) bool { return n.Setup == scenario.SetupController })
	admin := r.manifest.Admin
	_, err := r.captureSSE(ctx, AdminIdentity, credentials{admin.Email, admin.PIN}, r.manifest.Nodes[i])
	return err
}

func (r *Run) buildManifest() (Manifest, error) {
	m := Manifest{
		Schema:      manifestSchema,
		RunID:       r.id,
		RunDir:      r.runDir,
		ScratchDir:  r.scratchDir,
		Scenario:    ScenarioRef{Name: r.scenario.Name, SHA256: r.scenario.Hash(), Seed: r.scenario.Seed},
		Binary:      r.binary,
		Supervisor:  Supervisor{PID: os.Getpid(), Log: filepath.Join(r.runDir, worldLogFile), Control: r.socket},
		CA:          CAFile{File: r.caFile},
		Events:      events.File,
		Divergences: usedIDs(r.used),
		Nodes:       []Node{},
		Fakes:       []Fake{},
		Fronts:      []Front{},
		Links:       map[string]string{},
		Releases:    []Release{},
		Members:     []Member{},
		APIKey:      r.claims.APIKey,
	}
	if r.scenario.Library != nil {
		m.MediaDir = r.mediaDir()
	}
	m.Binary.Version = r.nodes[0].life.Ready().Version
	if a := r.scenario.Admin; a != nil {
		m.Admin = &Admin{Email: a.Email, DisplayName: a.DisplayName, PIN: a.PIN}
	}
	for _, a := range r.accounts {
		m.Members = append(m.Members, Member{ID: a.ID, Email: a.Email, DisplayName: a.DisplayName, PIN: a.PIN, Admin: a.Admin})
	}
	for _, f := range r.fakes {
		m.Fakes = append(m.Fakes, Fake{Name: f.spec.Name, URL: f.spec.URL(f.at), Captures: append([]fake.CaptureSpec{}, f.spec.Captures...), Cues: append([]fake.CueSpec{}, f.spec.Cues...)})
	}
	for _, f := range r.table {
		entry := Front{Target: string(f.Target), Node: f.Node, Address: f.Address.AddrPort.String()}
		if i := slices.IndexFunc(r.fakes, func(fr *fakeRun) bool { return fault.Target(fr.spec.Name) == f.Target }); i >= 0 {
			entry.URL = r.fakes[i].spec.URL(f.Address)
		}
		m.Fronts = append(m.Fronts, entry)
	}
	for _, n := range r.nodes {
		m.Links[n.spec.Name] = r.linkFront(n.spec.Name).Addr().String()
	}
	for _, rel := range r.releases.Releases {
		m.Releases = append(m.Releases, setup.ReleaseEntry(rel))
	}
	for i := range r.nodes {
		entry, err := r.entry(i)
		if err != nil {
			return Manifest{}, err
		}
		m.Nodes = append(m.Nodes, entry)
	}
	m.Browser = browserFor(m.Nodes)
	return m, nil
}

// entry is Node i's manifest entry as its latest readiness record and
// its state make it.
func (r *Run) entry(i int) (Node, error) {
	n := r.nodes[i]
	entry, err := setup.Entry(setup.Ran{Spec: n.spec, Address: n.addr, State: n.life.State(), Ready: n.life.Ready(), DataDir: n.dataDir.Path(), Log: n.log}, r.claims.Members[i])
	entry.PID = n.life.PID()
	return entry, err
}

// browserFor maps every Node's name to its address, since a browser
// reaches a Node by name and no resolver knows the names.
func browserFor(nodes []Node) Browser {
	rules := make([]string, len(nodes))
	for i, n := range nodes {
		rules[i] = "MAP " + n.Host + " " + n.Address
	}
	b := Browser{HostResolverRules: strings.Join(rules, ","), Config: map[string]string{}, Presets: web.Presets()}
	for shell := range b.Presets {
		b.Config[shell] = "browser/" + shell + "/playwright-cli.json"
	}
	return b
}
