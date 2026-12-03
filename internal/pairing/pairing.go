// Package pairing owns a Worker's half of a pairing: pairing.json, Claim,
// the Worker's and Unclaimed Node's Trust, the join control op and the join
// config section.
package pairing

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/netip"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jatassi/slipstream/internal/joincode"
	"github.com/jatassi/slipstream/internal/link"
	linkv1 "github.com/jatassi/slipstream/internal/pb/slipstream/link/v1"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/system"
)

// Settings is the join config section.
type Settings struct {
	// Code joins an Unclaimed Node at start. It is always redacted.
	Code joincode.Code `yaml:"code"`
}

// Link is the Node link as a pairing uses it.
type Link interface {
	Pair(ctx context.Context, code joincode.Code, name string) (link.Paired, error)
	AwaitPair(ctx context.Context, code joincode.Code, name string) (link.Paired, error)
	Advertised() (link.Addresses, bool)
	Keep(t link.Target)
	Drop(key link.Key)
	Subscribe(ctx context.Context) <-chan link.Change
	Tell(ctx context.Context, t link.Target, s link.Superseded) error
}

// Timings is the timings.pairing section.
type Timings struct {
	// SupersededDial is how often a Worker tells each old Controller it
	// holds a proof for that a restore replaced it, until one answers.
	SupersededDial time.Duration `yaml:"superseded_dial"`
	// UnreachableAfter is how long a paired Worker goes without reaching
	// its Controller before its local page takes a Join Code.
	UnreachableAfter time.Duration `yaml:"unreachable_after"`
}

func DefaultTimings() Timings {
	return Timings{SupersededDial: time.Hour, UnreachableAfter: 15 * time.Minute}
}

// Claims is the composition root's one definition of the Node's claim.
type Claims interface {
	Claim(ctx context.Context) (system.Claim, error)
}

type Config struct {
	DataDir string
	// Key is this Node's, which its Node address carries.
	Key  link.Key
	Link Link
	// Name is sent once, at Pair.
	Name   string
	Claims Claims
	// AwaitDial bounds a claim's wait for its Controller to dial.
	AwaitDial time.Duration
	// Removed is called once the Controller refused this Worker's Hello as
	// removed, after the record says so and the link dropped it.
	Removed func(ctx context.Context)
	// Followed is called once this Worker accepted the notice of a new
	// Controller and pinned it, so the Node restarts toward it.
	Followed func() error
	// UnreachableAfter is how long Run waits for the pinned Controller
	// before it opens Local, which it shuts once the Controller is reached.
	UnreachableAfter time.Duration
	Local            LocalPage
	Log              *slog.Logger
}

// LocalPage is a Worker's own page taking a Join Code, so it can pair
// again with a Controller it can't reach.
type LocalPage interface {
	Open()
	Shut()
}

// Pairing is one Node's pairing record and what follows from it.
type Pairing struct {
	cfg  Config
	path string

	mu      sync.Mutex
	rec     atomic.Pointer[Record]
	pending atomic.Pointer[Pending]
	// retell wakes Tell when a proof to tell may have changed.
	retell chan struct{}
	// notices carries Redirected's notices to Run.
	notices chan notice
}

// Open reads pairing.json when the data dir holds one. A record it cannot
// use is a *RecordError.
func Open(cfg Config) (*Pairing, error) {
	p := &Pairing{cfg: cfg, path: recordPath(cfg.DataDir), retell: make(chan struct{}, 1), notices: make(chan notice, 1)}
	rec, ok, err := readRecord(p.path)
	if err != nil {
		return nil, err
	}
	if ok {
		p.rec.Store(&rec)
	}
	return p, nil
}

// Record is the pairing record, false on a Node that has none or that its
// Controller removed.
func (p *Pairing) Record() (Record, bool) {
	rec := p.paired()
	if rec == nil {
		return Record{}, false
	}
	return *rec, true
}

// Removal is when and by whom this Node was removed, false unless its
// Controller removed it since it last paired.
func (p *Pairing) Removal() (Removal, bool) {
	rec := p.rec.Load()
	if rec == nil || rec.Removed == nil {
		return Removal{}, false
	}
	return *rec.Removed, true
}

// paired is the record that pairs this Node, nil when it has none or its
// Controller removed it.
func (p *Pairing) paired() *Record {
	rec := p.rec.Load()
	if rec == nil || rec.Removed != nil {
		return nil
	}
	return rec
}

// Controller is the pinned Controller's key and recorded addresses. Only
// a Worker, which holds a record, asks.
func (p *Pairing) Controller() link.Target {
	return p.paired().Controller
}

// Admit pins the Controller, answers a Node this one redirects with the
// notice of its new Controller and a superseded one with the key that
// replaced it and the proof that fences it, and refuses the rest, every
// key once removed.
func (p *Pairing) Admit(key link.Key) link.Admission {
	rec := p.paired()
	if rec == nil {
		return link.Refused{}
	}
	if key == rec.Controller.Key {
		return link.Pinned{}
	}
	if r := rec.Redirecting; r != nil && slices.ContainsFunc(r.Entries, func(e Entry) bool { return e.Key == key }) {
		return r.Notice
	}
	if i := slices.IndexFunc(rec.Superseded, func(s Superseded) bool { return s.Key == key }); i >= 0 {
		return link.Superseded{By: rec.Controller.Key, Addresses: rec.Controller.Addresses, Proof: rec.Superseded[i].Proof}
	}
	return link.Refused{}
}

// Told ignores a peer's word that a restore replaced this Node: a Worker
// is not a Controller, so nothing fences it.
func (p *Pairing) Told(link.Key, link.Superseded) {}

// Pair refuses: a Worker is not a Controller.
func (p *Pairing) Pair(context.Context, link.Key, *linkv1.PairRequest) (*linkv1.PairResponse, error) {
	return &linkv1.PairResponse{Outcome: &linkv1.PairResponse_Refused{
		Refused: &linkv1.Refused{Reason: linkv1.RefusedReason_REFUSED_REASON_NOT_A_CONTROLLER},
	}}, nil
}

// Joined is a Claim that paired: this Node's id and name as the
// Controller recorded them, the Controller's name and key, and its address
// on the session the Pair made live.
type Joined struct {
	NodeID         role.NodeID
	Name           string
	ControllerName string
	Controller     link.Key
	Link           netip.AddrPort
}

// Claim joins the Controller code names, returning once the session is
// live. A code naming the pinned or a superseded Controller changes
// nothing, another Controller's code re-pairs, and a Controller refuses.
// A Controller none of the code's addresses answer within join_dial may
// dial this Node instead: Claim calls awaiting once with the pending
// claim, then waits for that dial within await_dial. Every refusal is an
// *Error, ErrJoinPending while another claim waits.
func (p *Pairing) Claim(ctx context.Context, code joincode.Code, awaiting func(Pending)) (Joined, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.Awaiting() {
		return Joined{}, ErrJoinPending
	}
	claim, err := p.cfg.Claims.Claim(ctx)
	if err != nil {
		return Joined{}, err
	}
	if claim == system.Controller {
		return Joined{}, &Error{Kind: IsController, Reason: "this Node is a Controller"}
	}
	prev := p.paired()
	if err := ignored(prev, code); err != nil {
		return Joined{}, err
	}
	var pend *Pending
	paired, err := p.cfg.Link.Pair(ctx, code, p.cfg.Name)
	if err != nil {
		refused := refusal(err)
		if refused.Kind != Unreachable {
			return Joined{}, refused
		}
		if pend, paired, err = p.await(ctx, code, refused, awaiting); err != nil {
			return Joined{}, err
		}
		prev = p.paired()
	}
	joined, err := p.record(prev, code, paired)
	if pend != nil {
		if err != nil {
			p.fail(pend, err)
			return Joined{}, err
		}
		done := *pend
		done.State, done.Joined = JoinedState, &joined
		p.pending.Store(&done)
	}
	return joined, err
}

// record writes the pairing paired made, superseding prev's Controller
// when paired names another, and keeps the Controller. Callers hold p.mu.
func (p *Pairing) record(prev *Record, code joincode.Code, paired link.Paired) (Joined, error) {
	id, err := storage.UUIDFromBytes(paired.NodeID)
	if err != nil {
		return Joined{}, fmt.Errorf("the Controller paired this Node as %x: %w", paired.NodeID, err)
	}
	addrs := paired.Node.Addresses
	if addrs.IsZero() {
		if addrs, err = link.ParseAddresses(code.Addresses()); err != nil {
			return Joined{}, err
		}
	}
	now := time.Now().UTC().Truncate(time.Microsecond)
	next := Record{
		NodeID:         role.NodeID{UUID: id},
		Controller:     link.Target{Key: paired.Controller, Addresses: addrs, Spliceable: true},
		ControllerName: paired.ControllerName,
		PairedAt:       now,
		Generation:     paired.Generation,
	}
	if prev != nil {
		next.Superseded = slices.Clone(prev.Superseded)
		if prev.Controller.Key != paired.Controller {
			for i := range next.Superseded {
				next.Superseded[i].Proof, next.Superseded[i].ToldAt = nil, time.Time{}
			}
			next.Superseded = append(next.Superseded, Superseded{Key: prev.Controller.Key, By: paired.Controller, At: now, Addresses: prev.Controller.Addresses})
		}
	}
	next.Superseded, _ = withProofs(next.Superseded, paired.Controller, paired.Superseded, now)
	if err := writeRecord(p.path, next); err != nil {
		return Joined{}, err
	}
	p.rec.Store(&next)
	p.wakeTell()
	if prev != nil && prev.Controller.Key != paired.Controller {
		p.cfg.Link.Drop(prev.Controller.Key)
	}
	p.cfg.Link.Keep(next.Controller)
	return Joined{NodeID: next.NodeID, Name: paired.Name, ControllerName: paired.ControllerName, Controller: paired.Controller, Link: paired.Remote}, nil
}

// withProofs is list with each proof the Controller holding by gave: an
// entry it names takes its proof, a key it names that list lacks is
// added, and an entry it doesn't name loses its proof. A changed proof
// clears ToldAt, so the new one is told. It reports whether list changed.
func withProofs(list []Superseded, by link.Key, proofs []link.SupersededProof, now time.Time) ([]Superseded, bool) {
	out := slices.Clone(list)
	changed := false
	for i := range out {
		var proof []byte
		if j := slices.IndexFunc(proofs, func(p link.SupersededProof) bool { return p.Key == out[i].Key }); j >= 0 {
			proof = proofs[j].Proof
		}
		if !bytes.Equal(proof, out[i].Proof) {
			out[i].Proof, out[i].ToldAt, changed = proof, time.Time{}, true
		}
	}
	for _, p := range proofs {
		if !slices.ContainsFunc(out, func(s Superseded) bool { return s.Key == p.Key }) {
			out = append(out, Superseded{Key: p.Key, By: by, At: now, Proof: p.Proof})
			changed = true
		}
	}
	return out, changed
}

// Remember stores the superseded list a node-scope intent from the pinned
// Controller gives. It is role.HoldingConfig.Superseded on a Worker.
func (p *Pairing) Remember(proofs []link.SupersededProof) {
	p.mu.Lock()
	defer p.mu.Unlock()
	rec := p.paired()
	if rec == nil {
		return
	}
	next := *rec
	var changed bool
	next.Superseded, changed = withProofs(rec.Superseded, rec.Controller.Key, proofs, time.Now().UTC().Truncate(time.Microsecond))
	if !changed {
		return
	}
	if err := writeRecord(p.path, next); err != nil {
		p.cfg.Log.Error("record the old Controllers' proofs", "err", err.Error())
		return
	}
	p.rec.Store(&next)
	p.wakeTell()
}

func (p *Pairing) wakeTell() {
	select {
	case p.retell <- struct{}{}:
	default:
	}
}

// Tell dials each old Controller this Node holds an untold proof for,
// with Link.Tell, at once and every every, until one answers or ctx ends.
// A changed list starts a round at once.
func (p *Pairing) Tell(ctx context.Context, every time.Duration) error {
	for {
		p.tellRound(ctx)
		t := time.NewTimer(every)
		select {
		case <-t.C:
		case <-p.retell:
			t.Stop()
		case <-ctx.Done():
			t.Stop()
			return nil
		}
	}
}

// tellRound tells each untold proof once, and records each one answered.
func (p *Pairing) tellRound(ctx context.Context) {
	rec := p.paired()
	if rec == nil {
		return
	}
	for _, s := range rec.Superseded {
		if s.Proof == nil || !s.ToldAt.IsZero() || s.Addresses.IsZero() {
			continue
		}
		err := p.cfg.Link.Tell(ctx, link.Target{Key: s.Key, Addresses: s.Addresses}, link.Superseded{By: rec.Controller.Key, Addresses: rec.Controller.Addresses, Proof: s.Proof})
		if err != nil {
			p.cfg.Log.Debug("send an old Controller the proof that a restore replaced it", "key", s.Key.Fingerprint(), "err", err.Error())
			continue
		}
		if err := p.told(s.Key, s.Proof); err != nil {
			p.cfg.Log.Error("record that an old Controller received its proof", "err", err.Error())
		}
	}
}

// told sets ToldAt on key's entry while it still holds proof.
func (p *Pairing) told(key link.Key, proof []byte) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	rec := p.paired()
	if rec == nil {
		return nil
	}
	i := slices.IndexFunc(rec.Superseded, func(s Superseded) bool { return s.Key == key && bytes.Equal(s.Proof, proof) })
	if i < 0 {
		return nil
	}
	next := *rec
	next.Superseded = slices.Clone(rec.Superseded)
	next.Superseded[i].ToldAt = time.Now().UTC().Truncate(time.Microsecond)
	if err := writeRecord(p.path, next); err != nil {
		return err
	}
	p.rec.Store(&next)
	return nil
}

// ignored is the refusal of a code naming rec's pinned or a superseded
// Controller, nil for any other code or with no record. A code naming the
// pinned Controller re-pairs once that Controller refused this Node as a
// key it has no record of.
func ignored(rec *Record, code joincode.Code) *Error {
	switch {
	case rec == nil:
		return nil
	case code.Names(rec.Controller.Key[:]) && rec.RefusedUnknownAt.IsZero():
		return &Error{Kind: AlreadyJoined, Reason: "already joined"}
	case code.Names(rec.Controller.Key[:]):
		return nil
	case slices.ContainsFunc(rec.Superseded, func(s Superseded) bool { return code.Names(s.Key[:]) }):
		return &Error{Kind: SupersededController, Reason: "superseded Controller"}
	}
	return nil
}

// Repairs is whether Claim would re-pair this Node with code: it holds a
// record, and code names no superseded Controller, nor its pinned one
// unless that one refused this Node as a key it has no record of.
func (p *Pairing) Repairs(code joincode.Code) bool {
	rec := p.paired()
	return rec != nil && !code.IsZero() && ignored(rec, code) == nil
}

// Run follows the link until ctx ends, pinning the new Controller a notice
// names when Accept allows it, rewriting the Controller's
// addresses when its Welcome advertises others, so re-dials find a moved
// Controller, recording the removal when the Controller refuses a Hello as
// removed, and recording when it refuses one as a key it has no record
// of, until it welcomes this Node again. Once the pinned Controller has
// been out of reach for UnreachableAfter, from the start or since it was
// last live, it opens the local page, and shuts it once it is live. It
// keeps the pinned Controller only once it follows the link, so no
// refusal comes before it listens.
func (p *Pairing) Run(ctx context.Context) error {
	unreached := time.NewTimer(p.cfg.UnreachableAfter)
	defer unreached.Stop()
	waiting, open := true, false
	changes := p.cfg.Link.Subscribe(ctx)
	if rec := p.paired(); rec != nil {
		p.cfg.Link.Keep(rec.Controller)
	}
	for {
		select {
		case c, ok := <-changes:
			if !ok {
				return nil
			}
			_, live := c.State.(link.Live)
			switch rec := p.paired(); {
			case rec == nil || rec.Controller.Key != c.Key:
			case live:
				unreached.Stop()
				waiting = false
				if open {
					open = false
					p.cfg.Local.Shut()
				}
			case !waiting && !open:
				unreached.Reset(p.cfg.UnreachableAfter)
				waiting = true
			}
			p.follow(ctx, c)
		case n := <-p.notices:
			p.accept(n)
		case <-unreached.C:
			waiting = false
			if p.paired() != nil {
				open = true
				p.cfg.Local.Open()
			}
		}
	}
}

// follow records what one change of the link says about the pairing.
func (p *Pairing) follow(ctx context.Context, c link.Change) {
	var err error
	switch st := c.State.(type) {
	case link.Live:
		err = p.followAddresses(c.Key, st.Peer.Addresses)
	case link.Down:
		switch st.Refused {
		case linkv1.RefusedReason_REFUSED_REASON_REMOVED:
			err = p.removed(ctx, c.Key)
		case linkv1.RefusedReason_REFUSED_REASON_UNKNOWN_KEY:
			err = p.unknown(c.Key)
		case linkv1.RefusedReason_REFUSED_REASON_UNSPECIFIED, linkv1.RefusedReason_REFUSED_REASON_JOIN_CODE_UNKNOWN,
			linkv1.RefusedReason_REFUSED_REASON_JOIN_CODE_EXPIRED, linkv1.RefusedReason_REFUSED_REASON_JOIN_CODE_USED,
			linkv1.RefusedReason_REFUSED_REASON_NOT_A_CONTROLLER, linkv1.RefusedReason_REFUSED_REASON_SUPERSEDED:
		}
	}
	if err != nil {
		p.cfg.Log.Error("rewrite the pairing record", "err", err.Error())
	}
}

// removed records that the Controller holding key removed this Node,
// stops dialing it and calls Config.Removed. A key that isn't the pinned
// Controller's changes nothing.
func (p *Pairing) removed(ctx context.Context, key link.Key) error {
	p.mu.Lock()
	rec := p.paired()
	if rec == nil || rec.Controller.Key != key {
		p.mu.Unlock()
		return nil
	}
	next := *rec
	next.Removed = &Removal{At: time.Now().UTC().Truncate(time.Microsecond), ControllerName: rec.ControllerName}
	if err := writeRecord(p.path, next); err != nil {
		p.mu.Unlock()
		return err
	}
	p.rec.Store(&next)
	p.mu.Unlock()
	p.cfg.Log.Warn(next.Removed.Sentence())
	p.cfg.Link.Drop(key)
	p.cfg.Removed(ctx)
	return nil
}

// unknown records the pinned Controller's first refusal of this Node as a
// key it has no record of, after which a Join Code from it re-pairs.
func (p *Pairing) unknown(key link.Key) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	rec := p.paired()
	if rec == nil || rec.Controller.Key != key || !rec.RefusedUnknownAt.IsZero() {
		return nil
	}
	next := *rec
	next.RefusedUnknownAt = time.Now().UTC().Truncate(time.Microsecond)
	if err := writeRecord(p.path, next); err != nil {
		return err
	}
	p.rec.Store(&next)
	p.cfg.Log.Warn("The Controller has no record of this Node. Select New Join Code in Add a Node on the Controller, then run slipstream join with it.")
	return nil
}

// followAddresses rewrites the pinned Controller's addresses to those its
// Welcome advertises, when it advertises any, and clears an unknown-key
// refusal.
func (p *Pairing) followAddresses(key link.Key, addrs link.Addresses) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	rec := p.paired()
	if rec == nil || rec.Controller.Key != key {
		return nil
	}
	next := *rec
	next.RefusedUnknownAt = time.Time{}
	if !addrs.IsZero() {
		next.Controller.Addresses = addrs
	}
	if next.Controller.Addresses == rec.Controller.Addresses && rec.RefusedUnknownAt.IsZero() {
		return nil
	}
	if err := writeRecord(p.path, next); err != nil {
		return err
	}
	p.rec.Store(&next)
	p.cfg.Link.Keep(next.Controller)
	return nil
}

// Kind is why a Claim changed nothing. The refusals a Setup request can
// meet are named as its problem codes.
type Kind string

const (
	AlreadyJoined        Kind = "already_joined"
	SupersededController Kind = "superseded_controller"
	IsController         Kind = "controller_node"
	CodeUnknown          Kind = "join_code_unknown"
	CodeExpired          Kind = "join_code_expired"
	CodeUsed             Kind = "join_code_used"
	KeyMismatch          Kind = "controller_key_mismatch"
	Unreachable          Kind = "controller_unreachable"
	RestartRequired      Kind = "restart_required"
	JoinPending          Kind = "join_pending"
	Unaddressed          Kind = "node_unaddressed"
)

// Ignored is whether k left a pairing in place rather than refusing one:
// the code names the pinned or a superseded Controller.
func (k Kind) Ignored() bool { return k == AlreadyJoined || k == SupersededController }

// Error is a Claim that changed nothing, with the reason a person reads.
type Error struct {
	Kind   Kind   `json:"kind"`
	Reason string `json:"reason"`
}

func (e *Error) Error() string { return e.Reason }

// refusedBy is each Pair refusal a Controller can answer a Join with.
var refusedBy = map[linkv1.RefusedReason]Error{
	linkv1.RefusedReason_REFUSED_REASON_JOIN_CODE_UNKNOWN: {Kind: CodeUnknown, Reason: "the Controller has no such Join Code"},
	linkv1.RefusedReason_REFUSED_REASON_JOIN_CODE_EXPIRED: {Kind: CodeExpired, Reason: "the Join Code has expired"},
	linkv1.RefusedReason_REFUSED_REASON_JOIN_CODE_USED:    {Kind: CodeUsed, Reason: "the Join Code was already used"},
}

func refusal(err error) *Error {
	if r, ok := errors.AsType[*link.RefusedError](err); ok {
		if e, ok := refusedBy[r.Reason]; ok {
			return &e
		}
	}
	if errors.Is(err, link.ErrKeyMismatch) {
		return &Error{Kind: KeyMismatch, Reason: err.Error()}
	}
	return &Error{Kind: Unreachable, Reason: "the Controller is unreachable: " + err.Error()}
}

// Paired is whether this Node holds a pairing record its Controller
// didn't remove.
func (p *Pairing) Paired() bool { return p.paired() != nil }
