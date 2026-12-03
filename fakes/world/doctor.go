package world

import (
	"bufio"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	gobuildinfo "debug/buildinfo"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/miekg/dns"
	"github.com/pion/stun/v4"

	fakedns "github.com/jatassi/slipstream/fakes/dns"
	"github.com/jatassi/slipstream/fakes/events"
	"github.com/jatassi/slipstream/fakes/fault"
	"github.com/jatassi/slipstream/fakes/gateway"
	"github.com/jatassi/slipstream/fakes/internal/netsite"
	"github.com/jatassi/slipstream/fakes/scenario"
	fakestun "github.com/jatassi/slipstream/fakes/stun"
	"github.com/jatassi/slipstream/fakes/tracker"
	"github.com/jatassi/slipstream/fakes/world/internal/control"
	"github.com/jatassi/slipstream/fakes/world/internal/nodeapi"
	"github.com/jatassi/slipstream/fakes/world/internal/proc"
	"github.com/jatassi/slipstream/internal/bencode"
	"github.com/jatassi/slipstream/internal/buildinfo"
	"github.com/jatassi/slipstream/internal/node"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/searching"
	"github.com/jatassi/slipstream/internal/worktree"
)

// Report is doctor's verdict on a run: each check's result, and the fault
// rules still set, which a run faulted on purpose holds without failing.
type Report struct {
	OK           bool          `json:"ok"`
	Checks       []CheckResult `json:"checks"`
	ActiveFaults []ActiveFault `json:"activeFaults"`
}

type CheckResult struct {
	N    int    `json:"n"`
	Name string `json:"name"`
	OK   bool   `json:"ok"`
	// Failures say why the check failed. Notes are what it reports without
	// failing, such as a Node an action stopped or a front a rule holds.
	Failures []string `json:"failures,omitempty"`
	Notes    []string `json:"notes,omitempty"`
}

// ActiveFault is a rule still set, with the seq of the fault.set that set
// it.
type ActiveFault struct {
	Seq    uint64 `json:"seq"`
	ID     string `json:"id"`
	Target string `json:"target"`
	Origin string `json:"origin,omitempty"`
	Fault  string `json:"fault"`
}

const (
	rebuild        = "run go run ./cmd/release build and relaunch"
	slipstreamMain = "github.com/jatassi/slipstream/cmd/slipstream"
	// probeTimeout bounds each request and handshake, so one stalled
	// answer fails its check and not every check after it.
	probeTimeout = 10 * time.Second
)

var doctorChecks = []struct {
	name  string
	check func(*doctor, *CheckResult)
}{
	{"the run is ours", (*doctor).runIsOurs},
	{"the build matches the worktree", (*doctor).buildMatches},
	{"the cluster matches the Scenario", (*doctor).clusterMatches},
	{"every fake answers", (*doctor).fakesAnswer},
	{"Admin-entered addresses point at fakes", (*doctor).enteredPointAtFakes},
	{"the API key works", (*doctor).apiKeyWorks},
}

type doctor struct {
	ctx      context.Context
	worktree string
	m        Manifest
	active   []ActiveFault
	client   *http.Client
	tls      *tls.Config

	system *systemReply
	// statuses are each running Node's GET /api/v1/status, by name.
	statuses map[string]statusReply
	// site is the run's network, nil for a Scenario without one.
	site *netsite.Model
}

type systemReply struct {
	status int
	body   []byte
	err    error
}

type statusReply struct {
	status int
	body   []byte
	err    error
	// moving is the Node's side of a running change of Controller.
	moving *changeSide
}

type changeSide struct {
	Side  string `json:"side"`
	Stage string `json:"stage"`
}

// Doctor runs six read-only checks on the live run in runDir against the
// git worktree that holds dir. It never signs in.
func Doctor(ctx context.Context, runDir, dir string) Report {
	d := &doctor{ctx: ctx, worktree: dir}
	r := Report{OK: true, Checks: []CheckResult{}, ActiveFaults: []ActiveFault{}}
	err := d.load(runDir)
	if err == nil {
		r.ActiveFaults = append(r.ActiveFaults, d.active...)
	}
	for i, c := range doctorChecks {
		res := CheckResult{N: i + 1, Name: c.name}
		switch {
		case err == nil:
			c.check(d, &res)
		case i == 0:
			res.Failures = []string{err.Error()}
		default:
			res.Failures = []string{"not run: the run is not ours"}
		}
		res.OK = len(res.Failures) == 0
		r.OK = r.OK && res.OK
		r.Checks = append(r.Checks, res)
	}
	return r
}

func (d *doctor) load(runDir string) error {
	var err error
	if d.m, err = ReadManifest(runDir); err != nil {
		return fmt.Errorf("the run is not live: %w", err)
	}
	live, err := LiveFaults(runDir)
	if err != nil {
		return err
	}
	for _, rec := range live {
		var a ActiveFault
		if err := json.Unmarshal(rec.Data, &a); err != nil {
			return fmt.Errorf("%s %d: %w", rec.Kind, rec.Seq, err)
		}
		a.Seq = rec.Seq
		d.active = append(d.active, a)
	}
	pem, err := os.ReadFile(d.m.CA.File)
	if err != nil {
		return fmt.Errorf("the run CA: %w", err)
	}
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(pem) {
		return fmt.Errorf("the run CA %s holds no certificate", d.m.CA.File)
	}
	d.tls = &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12}
	d.client = &http.Client{Transport: &http.Transport{TLSClientConfig: d.tls}}
	data, err := os.ReadFile(filepath.Join(runDir, "scenario.yaml"))
	if err != nil {
		return fmt.Errorf("the run's scenario: %w", err)
	}
	s, err := scenario.Parse(d.m.Scenario.Name, data)
	if err != nil {
		return err
	}
	if netsite.Plays(s) {
		if d.site, err = netsite.New(s, nil); err != nil {
			return err
		}
	}
	return nil
}

// silent is the play that keeps the UDP front f from answering a ping, if
// any: a site's STUN timeout, or a router that speaks no NAT-PMP.
func (d *doctor) silent(f Front) (string, bool) {
	if d.site == nil {
		return "", false
	}
	stunAnswers, natPMP := d.site.Answers(f.Node)
	switch {
	case (f.Target == fakestun.Fake.Name || f.Target == fakestun.Second.Name) && !stunAnswers:
		return "a STUN timeout", true
	case f.Target == gateway.Fake.Name && !natPMP:
		return "a router that speaks no NAT-PMP", true
	}
	return "", false
}

func fail(c *CheckResult, format string, args ...any) {
	c.Failures = append(c.Failures, fmt.Sprintf(format, args...))
}

func note(c *CheckResult, format string, args ...any) {
	c.Notes = append(c.Notes, fmt.Sprintf(format, args...))
}

// controller is the manifest entry of the Node that claims Controller,
// or false for a run with no Controller or no API key to ask it with.
func (d *doctor) controller() (Node, bool) {
	i := slices.IndexFunc(d.m.Nodes, func(n Node) bool { return n.Claim == ClaimController })
	if i < 0 || d.m.APIKey == "" {
		return Node{}, false
	}
	return d.m.Nodes[i], true
}

func (d *doctor) get(target, apiKey string) (status int, body []byte, err error) {
	ctx, cancel := context.WithTimeout(d.ctx, probeTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, http.NoBody)
	if err != nil {
		return 0, nil, fmt.Errorf("GET %s: %w", target, err)
	}
	if apiKey != "" {
		req.Header.Set("X-Api-Key", apiKey)
	}
	res, err := d.client.Do(req)
	if err != nil {
		return 0, nil, fmt.Errorf("GET %s: %w", target, err)
	}
	defer func() { _ = res.Body.Close() }()
	body, err = io.ReadAll(res.Body)
	if err != nil {
		return 0, nil, fmt.Errorf("GET %s: %w", target, err)
	}
	return res.StatusCode, body, nil
}

// adminGet is a GET of path on the Controller with the API key, which
// must answer 200.
func (d *doctor) adminGet(path string) ([]byte, error) {
	n, _ := d.controller()
	status, body, err := d.get(n.URL+path, d.m.APIKey)
	if err != nil {
		return nil, err
	}
	if status != http.StatusOK {
		return nil, fmt.Errorf("GET %s on %s = %d %s", path, n.Name, status, strings.TrimSpace(string(body)))
	}
	return body, nil
}

// systemReport is the Controller's GET /api/v1/system with the API key,
// sent once for checks 1 and 6.
func (d *doctor) systemReport() systemReply {
	if d.system == nil {
		n, _ := d.controller()
		status, body, err := d.get(n.URL+"/api/v1/system", d.m.APIKey)
		d.system = &systemReply{status, body, err}
	}
	return *d.system
}

// statusOf is the Node n's GET /api/v1/status, sent once.
func (d *doctor) statusOf(n Node) statusReply {
	if d.statuses == nil {
		d.statuses = map[string]statusReply{}
	}
	if r, ok := d.statuses[n.Name]; ok {
		return r
	}
	var r statusReply
	r.status, r.body, r.err = d.get(n.URL+"/api/v1/status", "")
	if r.err == nil && r.status == http.StatusOK {
		var body struct {
			Handover *changeSide `json:"handover"`
		}
		if err := json.Unmarshal(r.body, &body); err != nil {
			r.err = fmt.Errorf("GET /api/v1/status: %w", err)
		} else if body.Handover != nil && body.Handover.Side != "serving" {
			r.moving = body.Handover
		}
	}
	d.statuses[n.Name] = r
	return r
}

// changing is each running Node's side and stage of a change of
// Controller, empty while none runs. Its paused machines answer no
// operation but the status, so the checks that ask the Controller wait
// it out.
func (d *doctor) changing() []string {
	var sides []string
	for _, n := range d.m.Nodes {
		if n.State != NodeRunning {
			continue
		}
		if m := d.statusOf(n).moving; m != nil {
			sides = append(sides, fmt.Sprintf("%s is the %s at %s", n.Name, m.Side, m.Stage))
		}
	}
	return sides
}

// asks answers whether a check can ask the Controller, noting why not:
// none, or a change of Controller running.
func (d *doctor) asks(c *CheckResult, none string) bool {
	if _, ok := d.controller(); !ok {
		note(c, "%s", none)
		return false
	}
	if sides := d.changing(); len(sides) > 0 {
		note(c, "the Controller is changing: %s", strings.Join(sides, ", "))
		return false
	}
	return true
}

func (d *doctor) runIsOurs(c *CheckResult) {
	if !proc.Alive(d.m.Supervisor.PID) {
		fail(c, "the supervisor (PID %d) is not running", d.m.Supervisor.PID)
	} else if err := d.ping(); err != nil {
		fail(c, "the control socket %s does not answer: %v", d.m.Supervisor.Control, err)
	}
	controller, hasController := d.controller()
	hasController = hasController && len(d.changing()) == 0
	for _, n := range d.m.Nodes {
		switch {
		case n.State != NodeRunning:
			note(c, "node %s is %s", n.Name, n.State)
		case !proc.Alive(n.PID):
			fail(c, "node %s (PID %d) is not running", n.Name, n.PID)
		case hasController && n.Name == controller.Name:
			d.checkSystem(c, n)
		default:
			if r := d.statusOf(n); r.err != nil || r.status != http.StatusOK {
				fail(c, "node %s: GET /api/v1/status = %d %s %v", n.Name, r.status, strings.TrimSpace(string(r.body)), r.err)
			}
		}
	}
}

func (d *doctor) ping() error {
	ctx, cancel := context.WithTimeout(d.ctx, probeTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://fakeworld/v1", http.NoBody)
	if err != nil {
		return fmt.Errorf("ping: %w", err)
	}
	_, _, err = control.Do(ctx, d.m.Supervisor.Control, req)
	return err
}

// checkSystem checks the Controller n reports the PID the manifest names
// and a data dir under the run's scratch dir.
func (d *doctor) checkSystem(c *CheckResult, n Node) {
	sys := d.systemReport()
	if sys.err != nil || sys.status != http.StatusOK {
		fail(c, "node %s: GET /api/v1/system = %d %s %v", n.Name, sys.status, strings.TrimSpace(string(sys.body)), sys.err)
		return
	}
	var report struct {
		PID     int    `json:"pid"`
		DataDir string `json:"dataDir"`
	}
	if err := json.Unmarshal(sys.body, &report); err != nil {
		fail(c, "node %s: GET /api/v1/system: %v", n.Name, err)
		return
	}
	if report.PID != n.PID {
		fail(c, "node %s answers as PID %d, not the manifest's %d", n.Name, report.PID, n.PID)
	}
	if rel, err := filepath.Rel(d.m.ScratchDir, report.DataDir); err != nil || !filepath.IsLocal(rel) {
		fail(c, "node %s runs on data dir %s, outside the run's scratch dir %s", n.Name, report.DataDir, d.m.ScratchDir)
	}
}

func (d *doctor) buildMatches(c *CheckResult) {
	path := d.m.Binary.Path
	if sum, err := fileSHA256(path); err != nil {
		fail(c, "%v", err)
	} else if sum != d.m.Binary.SHA256 {
		fail(c, "%s hashes to %s, not the manifest's %s", path, sum, d.m.Binary.SHA256)
	}
	if info, err := gobuildinfo.ReadFile(path); err != nil {
		fail(c, "%s: %v", path, err)
	} else if info.Path != slipstreamMain {
		fail(c, "%s is built from %s, not %s", path, info.Path, slipstreamMain)
	}
	stamp, err := buildinfo.ReadFile(path)
	if errors.Is(err, buildinfo.ErrUnstamped) {
		fail(c, "%s is an unstamped build; %s", path, rebuild)
		return
	}
	if err != nil {
		fail(c, "%v", err)
		return
	}
	root, err := worktree.Root(d.ctx, d.worktree)
	if err != nil {
		fail(c, "%v", err)
		return
	}
	head, err := worktree.Stamp(d.ctx, root)
	if err != nil {
		fail(c, "%v", err)
		return
	}
	if stamp.Commit != head.Commit {
		fail(c, "the binary was built at commit %s, and the worktree's HEAD is %s; %s", stamp.Commit, head.Commit, rebuild)
	}
	if stamp.Fingerprint != head.Fingerprint {
		fail(c, "worktree changed since the build (fingerprint %s vs %s); %s", Abbrev(stamp.Fingerprint), Abbrev(head.Fingerprint), rebuild)
	}
}

// Abbrev is a fingerprint as doctor writes it: its first four characters
// and an ellipsis, or "clean" whole.
func Abbrev(fingerprint string) string {
	if fingerprint == worktree.CleanFingerprint {
		return fingerprint
	}
	return fingerprint[:min(4, len(fingerprint))] + "…"
}

func fileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("hash the binary: %w", err)
	}
	defer func() { _ = f.Close() }()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", fmt.Errorf("hash the binary: %w", err)
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

type nodeRow struct {
	ID    string             `json:"id"`
	Roles []nodeapi.RoleView `json:"roles"`
	Link  struct {
		State string `json:"state"`
	} `json:"link"`
}

func (d *doctor) clusterMatches(c *CheckResult) {
	if !d.asks(c, "the run has no Controller") {
		return
	}
	body, err := d.adminGet("/api/v1/nodes")
	if err != nil {
		fail(c, "%v", err)
		return
	}
	var list struct {
		Nodes []nodeRow `json:"nodes"`
	}
	if err := json.Unmarshal(body, &list); err != nil {
		fail(c, "listNodes: %v", err)
		return
	}
	for _, n := range d.m.Nodes {
		if n.Setup == scenario.SetupNone {
			continue
		}
		if n.State != NodeRunning {
			note(c, "node %s is %s", n.Name, n.State)
			continue
		}
		i := slices.IndexFunc(list.Nodes, func(r nodeRow) bool { return r.ID == n.NodeID })
		if i < 0 {
			fail(c, "node %s (%s) is not paired", n.Name, n.NodeID)
			continue
		}
		row, link := list.Nodes[i], "up"
		if n.Claim == ClaimController {
			link = "local"
		}
		if row.Link.State != link {
			fail(c, "node %s's link is %s, not %s", n.Name, row.Link.State, link)
		}
		if held, want := nodeapi.Assigned(row.Roles), holds(n); !slices.Equal(held, want) {
			fail(c, "node %s holds %v, not %v", n.Name, held, want)
		}
	}
}

// holds is the Roles the Node n should hold, in the Role table's order:
// those its setup gave it, and every Role the Controller always holds
// once it claims Controller.
func holds(n Node) []string {
	out := []string{}
	for _, r := range role.Names() {
		if slices.Contains(n.Roles, string(r)) || n.Claim == ClaimController && r.Rule().Controller {
			out = append(out, string(r))
		}
	}
	return out
}

// holding is the active fault that covers the front f, if any.
func (d *doctor) holding(f Front) (ActiveFault, bool) {
	for _, a := range d.active {
		if (fault.Rule{Target: fault.Target(a.Target), Origin: a.Origin}).Covers(fault.Front{Target: fault.Target(f.Target), Origin: f.Node}) {
			return a, true
		}
	}
	return ActiveFault{}, false
}

func frontName(f Front) string {
	if f.Node == "" {
		return f.Target
	}
	return f.Target + "@" + f.Node
}

func (d *doctor) fakesAnswer(c *CheckResult) {
	held := map[string]bool{}
	for _, f := range d.m.Fronts {
		if play, ok := d.silent(f); ok {
			note(c, "%s plays %s", frontName(f), play)
			continue
		}
		if a, ok := d.holding(f); ok {
			note(c, "%s is held by fault %s (seq %d)", frontName(f), a.ID, a.Seq)
			held[frontName(f)] = true
			continue
		}
		if err := d.handshake(f); err != nil {
			fail(c, "%s: %v", frontName(f), err)
		}
	}
	for _, f := range d.m.Fakes {
		if held[f.Name+"@"+events.World] {
			continue
		}
		if err := d.answers(f.Name, f.URL); err != nil {
			fail(c, "%s: %v", f.Name, err)
		}
	}
}

func (d *doctor) answers(name, rawURL string) error {
	if addr, ok := strings.CutPrefix(rawURL, "udp://"); ok {
		return d.pingUDP(name, addr)
	}
	if addr, ok := strings.CutPrefix(rawURL, "socks5://"); ok {
		return d.connectSOCKS5(addr)
	}
	if addr, ok := strings.CutPrefix(rawURL, "tcp://"); ok {
		return d.resolveTCP(addr)
	}
	addr, ok := strings.CutPrefix(rawURL, "smtp://")
	if !ok {
		_, _, err := d.get(rawURL+"/", "")
		return err
	}
	ctx, cancel := context.WithTimeout(d.ctx, probeTimeout)
	defer cancel()
	conn, err := new(net.Dialer).DialContext(ctx, "tcp", addr)
	if err != nil {
		return fmt.Errorf("dial %s: %w", addr, err)
	}
	defer func() { _ = conn.Close() }()
	deadline, _ := ctx.Deadline()
	_ = conn.SetReadDeadline(deadline)
	greeting, err := bufio.NewReader(conn).ReadString('\n')
	if err != nil {
		return fmt.Errorf("read the greeting of %s: %w", addr, err)
	}
	if !strings.HasPrefix(greeting, "220 ") {
		return fmt.Errorf("%s greets %q, not 220", addr, strings.TrimSpace(greeting))
	}
	return nil
}

// connectSOCKS5 asks the SOCKS5 fake at addr to CONNECT to addr itself
// and reads its reply, whatever its code: no site holds a loopback
// address, so it refuses.
func (d *doctor) connectSOCKS5(addr string) error {
	ctx, cancel := context.WithTimeout(d.ctx, probeTimeout)
	defer cancel()
	conn, err := new(net.Dialer).DialContext(ctx, "tcp", addr)
	if err != nil {
		return fmt.Errorf("dial %s: %w", addr, err)
	}
	defer func() { _ = conn.Close() }()
	deadline, _ := ctx.Deadline()
	_ = conn.SetDeadline(deadline)
	at := netip.MustParseAddrPort(addr)
	ip := at.Addr().As4()
	req := binary.BigEndian.AppendUint16(append([]byte{5, 1, 0, 5, 1, 0, 1}, ip[:]...), at.Port())
	if _, err := conn.Write(req); err != nil {
		return fmt.Errorf("connect through %s: %w", addr, err)
	}
	res := make([]byte, 12)
	if _, err := io.ReadFull(conn, res); err != nil {
		return fmt.Errorf("read the CONNECT reply of %s: %w", addr, err)
	}
	if res[0] != 5 || res[1] != 0 || res[2] != 5 {
		return fmt.Errorf("%s answers a CONNECT with %x", addr, res)
	}
	return nil
}

// pingUDP pings the UDP fake name at addr in its own protocol: a BEP 15
// connect for fake-tracker's UDP announce, a STUN Binding for fake-stun,
// a NAT-PMP address request for fake-gateway, an A query for fake-dns,
// and a KRPC ping for fake-dht.
func (d *doctor) pingUDP(name, addr string) error {
	switch name {
	case tracker.UDP.Name:
		return d.connectBEP15(addr)
	case fakestun.Fake.Name, fakestun.Second.Name:
		return d.bindSTUN(addr)
	case gateway.Fake.Name:
		return d.askNATPMP(addr)
	case fakedns.Fake.Name:
		return d.resolve(addr)
	}
	return d.pingKRPC(addr)
}

// askNATPMP sends a NAT-PMP external address request to addr and reads
// its answer.
func (d *doctor) askNATPMP(addr string) error {
	res, err := d.exchange(addr, []byte{0, 0})
	if err != nil {
		return err
	}
	if len(res) != 12 || res[0] != 0 || res[1] != 128 {
		return fmt.Errorf("%s responds to a NAT-PMP address request with %x", addr, res)
	}
	return nil
}

// resolve asks the resolver at addr for an A record and reads any
// answer to it, NXDOMAIN included.
func (d *doctor) resolve(addr string) error {
	query, err := new(dns.Msg).SetQuestion("doctor.localhost.", dns.TypeA).Pack()
	if err != nil {
		return fmt.Errorf("pack a query: %w", err)
	}
	res, err := d.exchange(addr, query)
	if err != nil {
		return err
	}
	var m dns.Msg
	if m.Unpack(res) != nil || !m.Response || m.Id != binary.BigEndian.Uint16(query) {
		return fmt.Errorf("%s responds to a query with %x", addr, res)
	}
	return nil
}

// resolveTCP asks the resolver at addr for an A record over TCP and reads
// any answer to it, NXDOMAIN included.
func (d *doctor) resolveTCP(addr string) error {
	ctx, cancel := context.WithTimeout(d.ctx, probeTimeout)
	defer cancel()
	q := new(dns.Msg).SetQuestion("doctor.localhost.", dns.TypeA)
	m, _, err := (&dns.Client{Net: "tcp"}).ExchangeContext(ctx, q, addr)
	if err != nil {
		return fmt.Errorf("query %s over TCP: %w", addr, err)
	}
	if !m.Response || m.Id != q.Id {
		return fmt.Errorf("%s responds to a query over TCP with %v", addr, m)
	}
	return nil
}

// bindSTUN sends a STUN Binding request to addr and reads its success.
func (d *doctor) bindSTUN(addr string) error {
	req := stun.MustBuild(stun.TransactionID, stun.BindingRequest, stun.Fingerprint)
	res, err := d.exchange(addr, req.Raw)
	if err != nil {
		return err
	}
	m := &stun.Message{Raw: res}
	if m.Decode() != nil || m.Type != stun.BindingSuccess || m.TransactionID != req.TransactionID {
		return fmt.Errorf("%s responds to a Binding with %x", addr, res)
	}
	return nil
}

// pingKRPC sends a KRPC ping to the UDP fake at addr and reads its
// response.
func (d *doctor) pingKRPC(addr string) error {
	query, err := bencode.Encode(map[string]any{"t": "dr", "y": "q", "q": "ping", "a": map[string]any{"id": "fakeworld-doctor-000"}})
	if err != nil {
		return fmt.Errorf("encode a ping: %w", err)
	}
	res, err := d.exchange(addr, query)
	if err != nil {
		return err
	}
	v, _ := bencode.Decode(res)
	if m, ok := v.(map[string]any); !ok || m["y"] != "r" {
		return fmt.Errorf("%s responds to a ping with %q", addr, res)
	}
	return nil
}

// connectBEP15 sends a BEP 15 connect to the UDP fake at addr and reads
// the connection ID it answers.
func (d *doctor) connectBEP15(addr string) error {
	query := binary.BigEndian.AppendUint32(binary.BigEndian.AppendUint32(binary.BigEndian.AppendUint64(nil, 0x41727101980), 0), 0xd0c7)
	res, err := d.exchange(addr, query)
	if err != nil {
		return err
	}
	if len(res) != 16 || binary.BigEndian.Uint32(res) != 0 || binary.BigEndian.Uint32(res[4:]) != 0xd0c7 {
		return fmt.Errorf("%s responds to a connect with %x", addr, res)
	}
	return nil
}

// exchange sends query to addr over UDP and reads its response.
func (d *doctor) exchange(addr string, query []byte) ([]byte, error) {
	ctx, cancel := context.WithTimeout(d.ctx, probeTimeout)
	defer cancel()
	conn, err := new(net.Dialer).DialContext(ctx, "udp", addr)
	if err != nil {
		return nil, fmt.Errorf("dial %s: %w", addr, err)
	}
	defer func() { _ = conn.Close() }()
	deadline, _ := ctx.Deadline()
	_ = conn.SetDeadline(deadline)
	if _, err := conn.Write(query); err != nil {
		return nil, fmt.Errorf("ping %s: %w", addr, err)
	}
	buf := make([]byte, 1500)
	n, err := conn.Read(buf)
	if err != nil {
		return nil, fmt.Errorf("read the ping response of %s: %w", addr, err)
	}
	return buf[:n], nil
}

// handshake dials the front f, and completes a TLS handshake with the run
// CA when f serves HTTPS, or pings it when f is a UDP fake's socket.
func (d *doctor) handshake(f Front) error {
	if strings.HasPrefix(f.URL, "udp:") {
		return d.pingUDP(f.Target, f.Address)
	}
	ctx, cancel := context.WithTimeout(d.ctx, probeTimeout)
	defer cancel()
	var dial interface {
		DialContext(ctx context.Context, network, address string) (net.Conn, error)
	} = &net.Dialer{}
	if strings.HasPrefix(f.URL, "https:") {
		dial = &tls.Dialer{Config: d.tls}
	}
	conn, err := dial.DialContext(ctx, "tcp", f.Address)
	if err != nil {
		return fmt.Errorf("dial %s: %w", f.Address, err)
	}
	return conn.Close() //nolint:wrapcheck // closing a probe that connected has nothing to add
}

func (d *doctor) enteredPointAtFakes(c *CheckResult) {
	if !d.asks(c, "the run has no Controller to ask") {
		return
	}
	for _, spec := range fakes {
		if spec.Entered == nil || !slices.ContainsFunc(d.m.Fakes, func(f Fake) bool { return f.Name == spec.Name }) {
			continue
		}
		entered, err := spec.Entered(d.adminGet)
		if err != nil {
			fail(c, "%s: %v", spec.Name, err)
			continue
		}
		for _, e := range entered {
			d.checkEntered(c, spec.Name, e.What, e.URL, e.NodeID)
		}
	}
}

// checkEntered checks the URL an Admin entered as what, which the Node
// with id dials, reaches the fake target's front for that Node.
func (d *doctor) checkEntered(c *CheckResult, target, what, rawURL, id string) {
	i := slices.IndexFunc(d.m.Nodes, func(n Node) bool { return n.NodeID == id })
	if i < 0 {
		fail(c, "%s %s is dialed from %s, no Node of the run", what, rawURL, id)
		return
	}
	n := d.m.Nodes[i]
	sites, err := siteAddresses(n)
	if err != nil {
		fail(c, "node %s: %v", n.Name, err)
		return
	}
	j := slices.IndexFunc(d.m.Fronts, func(f Front) bool { return f.Target == target && f.Node == n.Name })
	u, err := url.Parse(rawURL)
	if j < 0 || err != nil {
		fail(c, "%s %s is not %s's front for %s", what, rawURL, target, n.Name)
		return
	}
	dialed := u.Host
	if at, ok := sites.Address(u.Hostname()); ok {
		dialed = at.String()
	}
	switch {
	case dialed == d.m.Fronts[j].Address:
	case strings.HasSuffix(u.Hostname(), ".plex.direct") || u.Port() == "32400":
		fail(c, "%s %s looks like a real Plex server; type %s's front for %s, %s", what, rawURL, target, n.Name, d.m.Fronts[j].Address)
	default:
		fail(c, "%s %s is not %s's front for %s", what, rawURL, target, n.Name)
	}
}

// siteAddresses is the endpoints.searching block of the Node n, from its
// overrides.
func siteAddresses(n Node) (searching.Endpoints, error) {
	var e searching.Endpoints
	i := slices.IndexFunc(n.Overrides, func(k node.Key) bool { return k.Key == "endpoints.searching.sites" })
	if i < 0 {
		return e, nil
	}
	for item := range strings.SplitSeq(n.Overrides[i].Value, ",") {
		var a searching.SiteAddress
		if err := a.UnmarshalText([]byte(item)); err != nil {
			return e, fmt.Errorf("endpoints.searching.sites %q: %w", item, err)
		}
		e.Sites = append(e.Sites, a)
	}
	return e, nil
}

func (d *doctor) apiKeyWorks(c *CheckResult) {
	if !d.asks(c, "the run has no API key") {
		return
	}
	if sys := d.systemReport(); sys.err != nil || sys.status != http.StatusOK {
		fail(c, "GET /api/v1/system with the API key = %d %s %v", sys.status, strings.TrimSpace(string(sys.body)), sys.err)
	}
}

// String is the report as doctor prints it: one line per check, then
// each active fault.
func (r Report) String() string {
	var b strings.Builder
	for _, c := range r.Checks {
		mark := "ok  "
		if !c.OK {
			mark = "FAIL"
		}
		fmt.Fprintf(&b, "%s %d %s\n", mark, c.N, c.Name)
		for _, f := range c.Failures {
			fmt.Fprintf(&b, "       %s\n", f)
		}
		for _, n := range c.Notes {
			fmt.Fprintf(&b, "       (%s)\n", n)
		}
	}
	for _, a := range r.ActiveFaults {
		at := a.Target
		if a.Origin != "" {
			at += "@" + a.Origin
		}
		fmt.Fprintf(&b, "active fault %s (seq %d): %s %s\n", a.ID, a.Seq, at, a.Fault)
	}
	return b.String()
}
