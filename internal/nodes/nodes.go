// Package nodes owns a Controller's Nodes: library set nodes, the roster,
// the Controller's Trust and Pair handler, Join Code minting, the Join Code
// lifetime setting, the facts view and nodes.changed.
package nodes

import (
	"bytes"
	"context"
	"crypto/sha256"
	"embed"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"net/netip"
	"slices"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jatassi/slipstream/internal/link"
	"github.com/jatassi/slipstream/internal/live"
	"github.com/jatassi/slipstream/internal/nodes/internal/db"
	"github.com/jatassi/slipstream/internal/nodesystem"
	linkv1 "github.com/jatassi/slipstream/internal/pb/slipstream/link/v1"
	nodev1 "github.com/jatassi/slipstream/internal/pb/slipstream/node/v1"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/rpc"
	"github.com/jatassi/slipstream/internal/setting"
	"github.com/jatassi/slipstream/internal/storage"
)

type file = storage.Library

//go:embed schema/*.sql
var schemaFiles embed.FS

func Schema() storage.Schema[file] { return storage.NewSchema[file]("nodes", schemaFiles) }

// ID is a Node's id, the NodeID that intent, results and calls name.
type ID = role.NodeID

// Changed tells Admins that a Node's row, link or facts changed.
type Changed struct {
	NodeID string `json:"nodeId" format:"uuid"`
}

var ChangedEvent = live.AdminEvent[Changed]("nodes.changed")

// Publisher is ChangedEvent bound to the hub.
type Publisher interface {
	Publish(ctx context.Context, v Changed)
}

// Fenced tells Admins that this Controller became Superseded, or that an
// Admin resumed it.
type Fenced struct {
	Superseded bool `json:"superseded"`
}

var FencedEvent = live.AdminEvent[Fenced]("nodes.fenced")

// SettingsChanged tells Admins that a Node's settings view changed: a
// save, or a restart that adopted a pending value.
type SettingsChanged struct {
	NodeID string `json:"nodeId" format:"uuid"`
}

var SettingsChangedEvent = live.AdminEvent[SettingsChanged]("node.settings-changed")

// SettingsPublisher is SettingsChangedEvent bound to the hub.
type SettingsPublisher interface {
	Publish(ctx context.Context, v SettingsChanged)
}

// Link is the Node link as the roster reads it.
type Link interface {
	State(key link.Key) link.State
	Subscribe(ctx context.Context) <-chan link.Change
	Advertised() (link.Addresses, bool)
	// Reset closes key's live session, keeping whoever dials it.
	Reset(key link.Key)
	Keep(t link.Target)
	Drop(key link.Key)
	Invite(ctx context.Context, t link.Target) error
	Stats(key link.Key) (link.Stats, bool)
	// LaneBytes is every byte on this Node's Transfer lanes with key,
	// closed lanes included.
	LaneBytes(key link.Key) link.Stats
}

type Config struct {
	Library *storage.DB[file]
	// Key and Name are this Node's. Name is its row's name when Open
	// creates the row.
	Key  link.Key
	Name string
	// Node is this Node's build, shown on its own row.
	Node    link.NodeInfo
	Link    Link
	Changed Publisher
	// Traffic carries the sampled rates to Admins.
	Traffic TrafficPublisher
	// SettingsChanged is published whenever a Node's facts carry a new
	// settings revision.
	SettingsChanged SettingsPublisher
	// Served is every Role's control half.
	Served []role.Served
	// Owners keeps each Role's work: exactly one per Role of the table.
	Owners []Owner
	// Kept is the Torrents a Node's client keeps, and Torrents their live
	// samples.
	Kept     func(ctx context.Context, r storage.Reader[file], node ID) ([]Kept, error)
	Torrents Torrents
	Storage  func(ctx context.Context, r storage.Reader[file], node ID) (StorageFigures, error)
	// Pending is every Node waiting to be adopted, read with the roster.
	// Such a Node keeps Downloading's work until its Holdings are in. Nil
	// is no Node pending.
	Pending func(ctx context.Context, r storage.Reader[file]) (map[ID]bool, error)
	// Television is whether any Media Server node reaches responds, from
	// its Media Server link facts. It must not block.
	Television func(node ID) bool
	// Facts is called after a holder's Role facts are stored, with the
	// Role's name, as role.ControlsConfig.Facts is. It must not block.
	Facts func(node ID, scope string)
	// Applied is called after a batch of a holder's results commits, as
	// role.ControlsConfig.Applied is. It must not block.
	Applied func(node ID, scope string)
	// Reach runs a reach test from node to t.
	Reach func(ctx context.Context, node ID, t nodesystem.Target) (nodesystem.Reached, error)
	// Probe has node run every probe now, answering the verdicts it
	// reported in its facts.
	Probe func(ctx context.Context, node ID) ([]role.ProbeResult, error)
	// Always is Roles every Node holds beyond its nodes_role rows: only a
	// test's, as the simulation tier runs roletest's Probe.
	Always  []role.Name
	Timings Timings
	// Stall is how long a Worker's Sync stream may carry nothing before
	// the roster closes its link, so a wedged Worker whose link still
	// answers pings goes out of step and redials.
	Stall time.Duration
	// Fence checks the proof a pinned Worker carries that a restore
	// replaced this Controller.
	Fence Fencer
	// Paired is called in the Write that pairs a key the roster has no row
	// for, with the new row's id.
	Paired func(ctx context.Context, tx *storage.Tx[file], node ID) error
	// Fenced is called once a Write that made this Controller Superseded,
	// or resumed it, commits, with every Node's id.
	Fenced func(ctx context.Context, superseded bool, nodes []ID)
	// Updating is how a Node on another version stands with its update,
	// which decides its item in the Nodes category.
	Updating func(node ID) UpdateStanding
	// RelayRoutes is how many routes run through the Relay Node node. It
	// must not block.
	RelayRoutes func(node ID) int
	// Relaying is what the Relay Node node forwards now, false while it
	// has no figures. It must not block.
	Relaying func(node ID) (RelayFigures, bool)
	// Following pushes the Nodes still to connect through redirector, once
	// a Write changed its list. It must not block.
	Following func(redirector ID, remaining []ID)
	// AddressAt is the Address and the Node its DNS names, read in r. Nil
	// is no Address.
	AddressAt func(ctx context.Context, r storage.Reader[storage.Library]) (address string, node ID, ok bool, err error)
	// Clock is this machine's clock's time zone, which an empty Time zone
	// uses.
	Clock *time.Location
	Log   *slog.Logger
}

var (
	ErrNotFound      = errors.New("no Node has this id")
	ErrNoLinkAddress = errors.New("the Controller has no address other Nodes can connect to")
)

var JoinCodeLifetime = setting.Duration{
	Key:     "nodes.joinCodeLifetime",
	Label:   "Join Code lifetime",
	Default: time.Hour,
	Min:     10 * time.Minute,
	Max:     7 * 24 * time.Hour,
	Step:    time.Minute,
}

// Service is the Controller's roster and its Nodes' records. Its memory
// holds what calls read on every request: each Node's key, and the board.
type Service struct {
	cfg      Config
	self     ID
	opened   time.Time
	owners   map[role.Name]Owner
	controls *role.Controls

	mu    sync.Mutex
	keys  map[ID]link.Key
	byKey map[link.Key]ID
	// removed is every key only a tombstone holds.
	removed map[link.Key]bool
	wake    map[ID]chan struct{}
	// revisions is each Node's last settings revision. It outlives a
	// session, so a Node that reconnects unchanged publishes nothing.
	revisions map[ID]string
	// probes is each Node's last probe verdicts, kept while it is away.
	probes map[ID][]role.ProbeResult

	reloading sync.Mutex
	// rmu guards in and saved. board is derived from in, and replaced
	// whole, so reads never lock.
	rmu   sync.Mutex
	in    inputs
	saved map[ID]time.Time
	board atomic.Pointer[Board]
	rearm chan struct{}
	// recount wakes Run to settle the forfeits.
	recount chan struct{}

	invites map[JoinCodeID]*inviting
	// tells queues the superseded claims pinned Workers made, for Run.
	tells chan toldClaim
	// fmu orders the fence's Writes and their Fenced calls. superseded is
	// whether the committed fence holds this Controller, read on every
	// request.
	fmu        sync.Mutex
	superseded atomic.Bool
	// dmu guards kept: the Nodes the link keeps for nodes_dial.
	dmu  sync.Mutex
	kept map[link.Key]link.Target

	meter *meter

	// unknownMu guards unknown.
	unknownMu sync.Mutex
	unknown   unknownList

	// generation is nodes_generation's, which only a paused start's
	// Handover Write raises.
	generation uint64
	zone       atomic.Pointer[time.Location]
}

// tellsQueued is how many superseded claims wait for Run: one per Worker
// of the most a Controller pairs, with room to spare.
const tellsQueued = 32

// Open creates this Node's own row when it has none, holding every Role
// but Relaying, loads the roster and builds the control half. It panics
// unless every Role has exactly one owner.
func Open(ctx context.Context, cfg Config) (*Service, error) {
	s := &Service{
		cfg:     cfg,
		unknown: unknownList{max: cfg.Timings.UnknownNodes, keep: cfg.Timings.UnknownFor},
		opened:  time.Now(),
		owners:  ownersByRole(cfg.Owners),
		keys:    map[ID]link.Key{},
		byKey:   map[link.Key]ID{},
		removed: map[link.Key]bool{},
		wake:    map[ID]chan struct{}{},

		revisions: map[ID]string{},
		probes:    map[ID][]role.ProbeResult{},
		saved:     map[ID]time.Time{},
		rearm:     make(chan struct{}, 1),
		recount:   make(chan struct{}, 1),
		invites:   map[JoinCodeID]*inviting{},
		tells:     make(chan toldClaim, tellsQueued),
		kept:      map[link.Key]link.Target{},
		meter:     newMeter(),
	}
	err := cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[file]) error {
		q := db.New(tx)
		now := storage.Now()
		row, err := q.GetNodeByKey(ctx, cfg.Key[:])
		if err == nil {
			s.self = row.ID
			return holdControllerRoles(ctx, q, s.self, now)
		}
		if !errors.Is(err, storage.ErrNoRows) {
			return err
		}
		s.self = ID{UUID: storage.NewUUID()}
		name, err := freeName(ctx, q, s.self, cfg.Name)
		if err != nil {
			return err
		}
		if err := q.InsertNode(ctx, db.InsertNodeParams{ID: s.self, PublicKey: cfg.Key[:], Name: name, PairedAt: now}); err != nil {
			return err
		}
		for _, r := range role.Names() {
			if r == role.Relaying {
				continue
			}
			if err := q.InsertRole(ctx, db.InsertRoleParams{NodeID: s.self, Role: r, AssignedAt: now}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("open the roster: %w", err)
	}
	if err := s.load(ctx); err != nil {
		return nil, err
	}
	rows, removed, grace, err := s.read(ctx)
	if err != nil {
		return nil, err
	}
	s.in = inputs{
		controller: s.self,
		start:      s.opened,
		grace:      grace,
		blip:       cfg.Timings.Blip,
		settle:     cfg.Timings.Settle,
		nodes:      rows,
		removed:    removed,
	}
	s.board.Store(derive(s.in, s.opened))
	s.controls = role.NewControls(role.ControlsConfig{
		Library: cfg.Library,
		Nodes:   s,
		Scope:   s.scope,
		Changed: s.changed,
		Facts:   cfg.Facts,
		Applied: cfg.Applied,
		Touched: s.touched,
		InStep:  s.inStep,
		Seen:    s.seen,
		Stalled: s.stalled,
		Stall:   cfg.Stall,
		Log:     cfg.Log,
	}, cfg.Served...)
	return s, nil
}

func (s *Service) load(ctx context.Context) error {
	q := db.New(s.cfg.Library)
	rows, err := q.ListNodes(ctx)
	if err != nil {
		return fmt.Errorf("load the roster: %w", err)
	}
	for _, row := range rows {
		key, err := link.KeyFromBytes(row.PublicKey)
		if err != nil {
			return fmt.Errorf("load the roster: node %s: %w", row.ID, err)
		}
		s.keys[row.ID] = key
		s.byKey[key] = row.ID
	}
	removed, err := q.ListRemovedNodes(ctx)
	if err != nil {
		return fmt.Errorf("load the roster: %w", err)
	}
	for _, row := range removed {
		key, err := link.KeyFromBytes(row.RemovedKey)
		if err != nil {
			return fmt.Errorf("load the roster: removed node %s: %w", row.ID, err)
		}
		s.removed[key] = true
	}
	f, fenced, err := FenceIn(ctx, s.cfg.Library)
	if err != nil {
		return err
	}
	s.superseded.Store(fenced && f.Superseded())
	if s.generation, _, err = ReadStamp(ctx, s.cfg.Library); err != nil {
		return err
	}
	return s.loadZone(ctx, s.cfg.Library)
}

// holdControllerRoles ticks every Role the Controller always holds on
// self, which a library from before a Role's rule became Controller-held
// may lack.
func holdControllerRoles(ctx context.Context, q *db.Queries, self ID, now storage.Time) error {
	for _, r := range role.Names() {
		if !r.Rule().Controller {
			continue
		}
		if err := q.InsertRole(ctx, db.InsertRoleParams{NodeID: self, Role: r, AssignedAt: now}); err != nil {
			return err
		}
	}
	return nil
}

// Controls is the control half, serving every Role over this roster.
func (s *Service) Controls() *role.Controls { return s.controls }

func (s *Service) Self() ID { return s.self }

func (s *Service) NodeOf(key link.Key) (ID, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	id, ok := s.byKey[key]
	return id, ok
}

// Caller is the Node whose call ctx serves, false for one the roster
// doesn't know.
func (s *Service) Caller(ctx context.Context) (ID, bool) {
	key, ok := rpc.CallerOf(ctx)
	if !ok {
		return ID{}, false
	}
	return s.NodeOf(key)
}

func (s *Service) Key(node ID) (link.Key, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	key, ok := s.keys[node]
	return key, ok
}

// Remote is the remote address of node's live Node link and whether the
// Controller dialed it, false while no session is up. Dialed by the
// Worker, it is the Worker's source after any NAT. Dialed by the
// Controller, it is the address the Controller connected to.
func (s *Service) Remote(node ID) (addr netip.AddrPort, controllerDialed, ok bool) {
	key, known := s.Key(node)
	if !known {
		return netip.AddrPort{}, false, false
	}
	session, isLive := s.cfg.Link.State(key).(link.Live)
	return session.Remote, session.Dialed, isLive
}

// Generation is the Controller's generation, which each Welcome names.
func (s *Service) Generation() uint64 { return s.generation }

// Admit pins every Worker in the roster at this Controller's generation,
// tells a key only a tombstone holds that it was removed, and lets any
// other key only Pair.
func (s *Service) Admit(key link.Key) link.Admission {
	if key == s.cfg.Key {
		return link.Refused{}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.byKey[key]; ok {
		return link.Pinned{Generation: s.generation}
	}
	if s.removed[key] {
		return link.Removed{}
	}
	return link.Pairing{}
}

// freeName is name, or name-2, name-3 and on when a Node other than id
// holds it.
func freeName(ctx context.Context, q *db.Queries, id ID, name string) (string, error) {
	if name == "" {
		name = "node"
	}
	for n := 1; ; n++ {
		candidate := name
		if n > 1 {
			candidate = name + "-" + strconv.Itoa(n)
		}
		taken, err := q.NameTaken(ctx, db.NameTakenParams{Name: candidate, ID: id})
		if err != nil || !taken {
			return candidate, err
		}
	}
}

// Pair accepts a Join Code's secret from peer in one Write: it finds the
// code by the secret's hash, refuses an unknown, expired or used one,
// upserts peer's row by its key and marks the code used. A known key keeps
// its id, name and Roles, and the key that used a code may use it again.
// A removed key pairs as a new row. Peer is pinned before Pair returns, so
// its Hello is welcome.
func (s *Service) Pair(ctx context.Context, peer link.Key, req *linkv1.PairRequest) (*linkv1.PairResponse, error) {
	hash := sha256.Sum256(req.GetSecret())
	var (
		row        db.NodesNode
		self       db.NodesNode
		refused    linkv1.RefusedReason
		superseded []link.SupersededProof
		wasOld     bool
	)
	err := s.cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[file]) error {
		q := db.New(tx)
		var err error
		if self, err = q.GetNode(ctx, s.self); err != nil {
			return err
		}
		if wasOld, err = q.IsSuperseded(ctx, peer[:]); err != nil {
			return err
		}
		if row, refused, err = s.pairIn(ctx, tx, peer, hash[:], req.GetName()); err != nil || refused != 0 {
			return err
		}
		superseded, err = unpaired(ctx, q)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("pair %s: %w", peer.Fingerprint(), err)
	}
	if refused != linkv1.RefusedReason_REFUSED_REASON_UNSPECIFIED {
		return &linkv1.PairResponse{Outcome: &linkv1.PairResponse_Refused{Refused: &linkv1.Refused{Reason: refused}}}, nil
	}
	s.mu.Lock()
	if _, ok := s.keys[row.ID]; !ok {
		s.keys[row.ID] = peer
		s.byKey[peer] = row.ID
	}
	s.mu.Unlock()
	if err := s.reload(ctx); err != nil {
		return nil, fmt.Errorf("pair %s: %w", peer.Fingerprint(), err)
	}
	s.changed(row.ID)
	if wasOld {
		s.controls.Touch(s.ids()...)
	}
	return &linkv1.PairResponse{Outcome: &linkv1.PairResponse_Paired{
		Paired: &linkv1.Paired{NodeId: row.ID.Bytes(), Name: row.Name, ControllerName: self.Name, Superseded: supersededProto(superseded)},
	}}, nil
}

// ids is every Node the roster pins.
func (s *Service) ids() []ID {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Collect(maps.Keys(s.keys))
}

// pairIn is Pair inside its Write: peer's row, or why the code is refused.
// A key with no row gets a new one, which Config.Paired hears of in tx.
func (s *Service) pairIn(ctx context.Context, tx *storage.Tx[file], peer link.Key, hash []byte, name string) (db.NodesNode, linkv1.RefusedReason, error) {
	q := db.New(tx)
	code, err := q.GetJoinCode(ctx, hash)
	if errors.Is(err, storage.ErrNoRows) {
		return db.NodesNode{}, linkv1.RefusedReason_REFUSED_REASON_JOIN_CODE_UNKNOWN, nil
	}
	if err != nil {
		return db.NodesNode{}, 0, err
	}
	row, err := q.GetNodeByKey(ctx, peer[:])
	known := err == nil
	if err != nil && !errors.Is(err, storage.ErrNoRows) {
		return db.NodesNode{}, 0, err
	}
	now := storage.Now()
	switch {
	case known && code.UsedBy == row.ID:
		return row, 0, nil
	case !code.UsedBy.IsZero():
		return db.NodesNode{}, linkv1.RefusedReason_REFUSED_REASON_JOIN_CODE_USED, nil
	case code.ExpiresAt.Compare(now) <= 0:
		return db.NodesNode{}, linkv1.RefusedReason_REFUSED_REASON_JOIN_CODE_EXPIRED, nil
	}
	if known {
		err = q.SetPairedAt(ctx, db.SetPairedAtParams{ID: row.ID, PairedAt: now})
	} else {
		row = db.NodesNode{ID: ID{UUID: storage.NewUUID()}, PublicKey: peer[:], PairedAt: now}
		if row.Name, err = freeName(ctx, q, row.ID, name); err == nil {
			err = q.InsertNode(ctx, db.InsertNodeParams{ID: row.ID, PublicKey: row.PublicKey, Name: row.Name, PairedAt: row.PairedAt})
		}
		if err == nil {
			err = s.cfg.Paired(ctx, tx, row.ID)
		}
	}
	if err != nil {
		return db.NodesNode{}, 0, err
	}
	if dials := pasted(code, peer); dials != nil {
		if err := writeDials(ctx, q, row.ID, dials); err != nil {
			return db.NodesNode{}, 0, err
		}
	}
	return row, 0, q.UseJoinCode(ctx, db.UseJoinCodeParams{UsedBy: row.ID, UsedAt: now, SecretHash: hash})
}

func (s *Service) JoinCodeLifetimeField(ctx context.Context) (setting.DurationField, error) {
	lifetime, err := db.New(s.cfg.Library).GetJoinCodeLifetime(ctx)
	if err != nil {
		return setting.DurationField{}, fmt.Errorf("read the Join Code lifetime: %w", err)
	}
	return JoinCodeLifetime.Field(lifetime), nil
}

func (s *Service) SetJoinCodeLifetime(ctx context.Context, v setting.Stored[int64]) error {
	return s.cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[file]) error {
		return db.New(tx).SetJoinCodeLifetime(ctx, v.Override())
	})
}

// AwaitDelivery waits while node can receive its intent and its facts lag
// the node scope the library derives now. A Node can receive while it is
// in step, or while its link is live and matched and its Sync session is
// about to attach.
func (s *Service) AwaitDelivery(ctx context.Context, node ID) error {
	for {
		woken := s.awaitChange(node)
		if !s.receives(node) {
			return nil
		}
		want, err := s.controls.NodeVersion(ctx, s.cfg.Library, node)
		if err != nil {
			return err
		}
		if f, ok := s.controls.NodeFacts(node); ok && bytes.Equal(f.GetAppliedVersion(), want) {
			return nil
		}
		select {
		case <-woken:
		case <-ctx.Done():
			return fmt.Errorf("await delivery to node %s: %w", node, ctx.Err())
		}
	}
}

func (s *Service) receives(node ID) bool {
	if s.InStep(node) {
		return true
	}
	key, ok := s.Key(node)
	if !ok {
		return false
	}
	up, on := s.cfg.Link.State(key).(link.Live)
	return on && up.Matched
}

// linkOf is how the Controller reaches node now and since when: Local for
// itself, Up while its Sync session is attached, Mismatched while its link
// is live on another build, and Down otherwise, since its last Sync frame.
// A Node that can start work is Local or Up.
func (s *Service) linkOf(node ID) (LinkState, time.Time) {
	v, ok := s.Board().Node(node)
	switch {
	case !ok:
		return Down, s.opened
	case v.Controller:
		return Local, v.Since
	case v.Standing == InStep:
		return Up, v.Since
	case v.Standing == MismatchedNode:
		return Mismatched, v.Since
	}
	return Down, v.Since
}

func (s *Service) awaitChange(node ID) <-chan struct{} {
	s.mu.Lock()
	defer s.mu.Unlock()
	ch, ok := s.wake[node]
	if !ok {
		ch = make(chan struct{})
		s.wake[node] = ch
	}
	return ch
}

// changed wakes whoever waits on node and tells Admins, of its settings
// too when its facts carry a new revision. It keeps the probe verdicts
// facts carry. It never blocks.
func (s *Service) changed(node ID) {
	facts, ok := s.controls.NodeFacts(node)
	revision := facts.GetSettingsRevision()
	s.mu.Lock()
	if ok {
		s.probes[node] = role.ProbesOf(facts.GetProbes())
	}
	ch := s.wake[node]
	delete(s.wake, node)
	settings := revision != "" && revision != s.revisions[node]
	if settings {
		s.revisions[node] = revision
	}
	s.mu.Unlock()
	if ch != nil {
		close(ch)
	}
	s.cfg.Changed.Publish(context.Background(), Changed{NodeID: node.String()})
	if settings {
		s.cfg.SettingsChanged.Publish(context.Background(), SettingsChanged{NodeID: node.String()})
	}
}

// probesOf is node's last probe verdicts, from facts it may have sent
// before it went away.
func (s *Service) probesOf(node ID) []role.ProbeResult {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.probes[node]
}

// Probe has node run every probe now, and returns once the verdicts it
// reported are kept.
func (s *Service) Probe(ctx context.Context, node ID) error {
	answer, err := s.cfg.Probe(ctx, node)
	if err != nil {
		return err
	}
	for {
		woken := s.awaitChange(node)
		if probedSince(s.probesOf(node), answer) {
			return nil
		}
		select {
		case <-woken:
		case <-ctx.Done():
			return fmt.Errorf("await the probes of node %s: %w", node, ctx.Err())
		}
	}
}

// probedSince reports whether kept holds a verdict of each probe in
// answer, from its run or a later one.
func probedSince(kept, answer []role.ProbeResult) bool {
	for _, a := range answer {
		i := slices.IndexFunc(kept, func(k role.ProbeResult) bool { return k.Probe == a.Probe })
		if i < 0 || kept[i].At.Before(a.At) {
			return false
		}
	}
	return true
}

func (s *Service) recordAddresses(ctx context.Context, node ID, addrs []netip.AddrPort) error {
	return s.cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[file]) error {
		q := db.New(tx)
		held, err := q.NodeAddresses(ctx, node)
		if err != nil {
			return err
		}
		if slices.Equal(held, addressStrings(addrs)) {
			return nil
		}
		if err := q.DeleteAddresses(ctx, node); err != nil {
			return err
		}
		for i, a := range addrs {
			if err := q.InsertAddress(ctx, db.InsertAddressParams{NodeID: node, Position: int64(i), Address: a.String()}); err != nil {
				return err
			}
		}
		return nil
	})
}

func addressStrings(addrs []netip.AddrPort) []string {
	out := make([]string, len(addrs))
	for i, a := range addrs {
		out[i] = a.String()
	}
	return out
}

// LinkState is how the Controller reaches a Node: Local for itself, else
// Up, Down or Mismatched.
type LinkState uint8

const (
	Down LinkState = iota
	Local
	Up
	Mismatched
)

func (l LinkState) String() string {
	return [...]string{"down", "local", "up", "mismatched"}[l]
}

// Node is one Node as an Admin sees it: its row, the node-scope version
// the library derives now, its link and its facts. Facts is nil while it
// has no session.
type Node struct {
	ID        ID
	Name      string
	Key       link.Key
	Self      bool
	PairedAt  time.Time
	Addresses link.Addresses
	// Roles is every Role the Node stands in, in table order.
	Roles   []RoleView
	Version []byte
	Link    LinkState
	Since   time.Time
	// Standing is how the Node stands on the board, since Since.
	Standing Standing
	// Build is the peer's, or this Node's own for Local; nil while Down.
	Build *link.NodeInfo
	Facts *nodev1.NodeFacts
	// Probes is the Node's last probe verdicts, kept while it is away.
	Probes []role.ProbeResult
	Dial   Dial
}

type Named struct {
	ID   ID
	Name string
	// Key is set by Names alone.
	Key link.Key
	// Removed: the Node's row is a tombstone, kept for history.
	Removed bool
}

// Names is every live Node's id, name and key in id order. After a
// change of Controller the Controller's own row needn't come first: find
// it by key or by Self.
func Names(ctx context.Context, r storage.Reader[file]) ([]Named, error) {
	rows, err := db.New(r).ListNodes(ctx)
	if err != nil {
		return nil, fmt.Errorf("list the Nodes: %w", err)
	}
	out := make([]Named, len(rows))
	for i, row := range rows {
		key, err := link.KeyFromBytes(row.PublicKey)
		if err != nil {
			return nil, fmt.Errorf("the key of Node %s: %w", row.Name, err)
		}
		out[i] = Named{ID: row.ID, Name: row.Name, Key: key}
	}
	return out, nil
}

// Names is every Node's id and name, tombstones included, for history
// that names a removed Node.
func (s *Service) Names(ctx context.Context) (map[ID]Named, error) {
	rows, err := db.New(s.cfg.Library).ListNames(ctx)
	if err != nil {
		return nil, fmt.Errorf("list the Nodes' names: %w", err)
	}
	out := make(map[ID]Named, len(rows))
	for _, row := range rows {
		out[row.ID] = Named{ID: row.ID, Name: row.Name, Removed: !row.RemovedAt.IsZero()}
	}
	return out, nil
}

// List is every Node, in id order, read in one snapshot.
func (s *Service) List(ctx context.Context) ([]Node, error) {
	var nodes []Node
	err := s.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[file]) error {
		q := db.New(r)
		rows, err := q.ListNodes(ctx)
		if err != nil {
			return err
		}
		addrs, err := q.ListAddresses(ctx)
		if err != nil {
			return err
		}
		byNode := map[ID][]string{}
		for _, a := range addrs {
			byNode[a.NodeID] = append(byNode[a.NodeID], a.Address)
		}
		nodes = make([]Node, 0, len(rows))
		for _, row := range rows {
			addrs, err := addressRecord(row.ID, byNode[row.ID])
			if err != nil {
				return err
			}
			n, err := s.view(ctx, r, row, addrs)
			if err != nil {
				return err
			}
			nodes = append(nodes, n)
		}
		return nil
	})
	return nodes, err
}

// Get is one Node read in one snapshot, or ErrNotFound.
func (s *Service) Get(ctx context.Context, id ID) (Node, error) {
	var n Node
	err := s.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[file]) error {
		q := db.New(r)
		row, err := q.GetNode(ctx, id)
		if errors.Is(err, storage.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		held, err := q.NodeAddresses(ctx, id)
		if err != nil {
			return err
		}
		addrs, err := addressRecord(id, held)
		if err != nil {
			return err
		}
		n, err = s.view(ctx, r, row, addrs)
		return err
	})
	return n, err
}

// addressRecord reads a Node's nodes_address rows through the peer
// address record's parser. No rows is the zero record.
func addressRecord(node ID, rows []string) (link.Addresses, error) {
	if len(rows) == 0 {
		return link.Addresses{}, nil
	}
	aps := make([]netip.AddrPort, len(rows))
	for i, a := range rows {
		ap, err := netip.ParseAddrPort(a)
		if err != nil {
			return link.Addresses{}, fmt.Errorf("node %s address %d: %w", node, i, err)
		}
		aps[i] = ap
	}
	addrs, err := link.ParseAddresses(aps)
	if err != nil {
		return link.Addresses{}, fmt.Errorf("node %s addresses: %w", node, err)
	}
	return addrs, nil
}

func (s *Service) view(ctx context.Context, r storage.Reader[file], row db.NodesNode, addrs link.Addresses) (Node, error) {
	key, err := link.KeyFromBytes(row.PublicKey)
	if err != nil {
		return Node{}, fmt.Errorf("node %s: %w", row.ID, err)
	}
	held, _, err := s.work(ctx, r, row.ID)
	if err != nil {
		return Node{}, err
	}
	version, err := s.controls.NodeVersion(ctx, r, row.ID)
	if err != nil {
		return Node{}, err
	}
	n := Node{
		ID:        row.ID,
		Name:      row.Name,
		Key:       key,
		Self:      row.ID == s.self,
		PairedAt:  row.PairedAt.Time(),
		Addresses: addrs,
		Roles:     s.Board().Roles(row.ID, held),
		Version:   version,
	}
	n.Facts, _ = s.controls.NodeFacts(row.ID)
	n.Probes = s.probesOf(row.ID)
	n.Link, n.Since = s.linkOf(row.ID)
	n.Standing, _ = s.Standing(row.ID)
	if n.Self {
		own := s.cfg.Node
		n.Build = &own
		if advertised, ok := s.cfg.Link.Advertised(); ok {
			n.Addresses = advertised
		}
		return n, nil
	}
	if up, ok := s.cfg.Link.State(key).(link.Live); ok {
		n.Build = &up.Peer
	}
	if n.Dial, err = s.dialOf(ctx, r, row, key); err != nil {
		return Node{}, err
	}
	return n, nil
}
