package handover

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/netip"
	"strings"
	"sync"
	"time"

	"github.com/jatassi/slipstream/internal/backups"
	"github.com/jatassi/slipstream/internal/backups/archive"
	"github.com/jatassi/slipstream/internal/lifecycle"
	"github.com/jatassi/slipstream/internal/link"
	handoverv1 "github.com/jatassi/slipstream/internal/pb/slipstream/handover/v1"
	linkv1 "github.com/jatassi/slipstream/internal/pb/slipstream/link/v1"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/rpc"
	"github.com/jatassi/slipstream/internal/storage"
)

// Receiver is nas's runner. node runs it on every Worker half, with no
// record until a ShipBegin arrives, and on paused nas: Run's context is
// the life of every stream Ship starts. The record is its only memory
// across restarts, and every handler reads it under mu first, so a late
// chunk, Commit or Discard can't move a record it doesn't name.
type Receiver struct {
	svc *Service
	op  *lifecycle.Handover

	mu sync.Mutex
	// life is Run's context, nil until Run starts.
	life   context.Context
	kick   chan struct{}
	stream *stream
	// live is a Live session with home. since is the paused start or the
	// end of home's last Live session, whichever is later.
	live  bool
	since time.Time
}

// stream is one ShipBegin's staging: the chunks feed pw, and Config.Stage
// reads the other end in its own goroutine, which alone holds the
// passphrase. received is the only offset, and it lives in memory.
type stream struct {
	pw       *io.PipeWriter
	received int64
	stall    *time.Timer
	result   chan stageResult
	ended    chan struct{}
}

type stageResult struct {
	opened archive.Opened
	err    error
}

var (
	errStalled   = errors.New("no chunk arrived within the stall time")
	errDiscarded = errors.New("the Controller ended the change")
	errStopped   = errors.New("the Node is stopping")
)

// Ship stages one chunk. A ShipBegin naming a new id begins the record
// before any .restore byte. A chunk at the received offset is written, one
// below it is a resend and acked, and any other is OutOfRange.
func (r *Receiver) Ship(ctx context.Context, req *handoverv1.ShipRequest) (*handoverv1.ShipResponse, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.life == nil {
		return nil, rpc.Errorf(rpc.CodeUnavailable, "the Receiver isn't running yet")
	}
	if b := req.GetBegin(); b != nil && (r.op == nil || r.op.ID != req.GetId()) {
		if err := r.begin(ctx, req.GetId(), b); err != nil {
			return nil, err
		}
	}
	if r.op == nil || r.op.ID != req.GetId() {
		return nil, shipRefused(rpc.CodeNotFound, handoverv1.ShipRefusal_SHIP_REFUSAL_UNKNOWN_ID, "no Controller change "+req.GetId()+" is receiving here")
	}
	if r.op.Receive.Stage != lifecycle.ReceiveReceiving {
		return &handoverv1.ShipResponse{Received: r.op.Receive.Size, Staged: true}, nil
	}
	st := r.stream
	switch off := req.GetOffset(); {
	case off < st.received:
		return &handoverv1.ShipResponse{Received: st.received}, nil
	case off > st.received:
		return nil, rpc.Errorf(rpc.CodeOutOfRange, "a chunk at offset %d, and %d bytes are received", off, st.received)
	}
	if data := req.GetData(); len(data) > 0 {
		st.stall.Reset(r.svc.cfg.Timings.Stall)
		n, err := st.pw.Write(data)
		st.received += int64(n)
		if err != nil {
			return nil, r.failed(st, <-st.result)
		}
	}
	if done := req.GetDone(); done != nil {
		return r.staged(st, done)
	}
	return &handoverv1.ShipResponse{Received: st.received}, nil
}

// begin refuses as the preview would at this moment, then writes the
// record and starts staging.
func (r *Receiver) begin(ctx context.Context, id string, b *handoverv1.ShipBegin) error {
	_, ok, err := r.svc.cfg.Dir.Read()
	_, unknown := errors.AsType[*lifecycle.RefusedError](err)
	switch {
	case err != nil && !unknown:
		return rpc.Errorf(rpc.CodeInternal, "read the lifecycle record: %v", err)
	case ok || unknown:
		return shipRefused(rpc.CodeFailedPrecondition, handoverv1.ShipRefusal_SHIP_REFUSAL_BUSY, "this Node is already restoring a Backup, updating or changing the Controller")
	}
	free, err := r.svc.cfg.Checks.Free(ctx)
	if err != nil {
		return rpc.Errorf(rpc.CodeInternal, "read the data folder's free space: %v", err)
	}
	if free < 2*b.GetSize() {
		return shipRefused(rpc.CodeFailedPrecondition, handoverv1.ShipRefusal_SHIP_REFUSAL_SPACE, fmt.Sprintf("the data folder has %d bytes free and needs %d", free, 2*b.GetSize()))
	}
	if b.GetVersion() != r.svc.cfg.Version {
		return shipRefused(rpc.CodeFailedPrecondition, handoverv1.ShipRefusal_SHIP_REFUSAL_VERSION, "this Node runs SlipStream "+r.svc.cfg.Version+", not "+b.GetVersion())
	}
	home, err := storage.UUIDFromBytes(b.GetHomeNodeId())
	if err != nil {
		return rpc.Errorf(rpc.CodeInvalidArgument, "the Controller's Node id: %v", err)
	}
	pass, err := archive.ParsePassphrase(b.GetPassphrase())
	if err != nil {
		return rpc.Errorf(rpc.CodeInvalidArgument, "the passphrase is empty")
	}
	caller, _ := rpc.CallerOf(ctx)
	op := &lifecycle.Handover{
		ID: id,
		Peer: lifecycle.Peer{
			NodeID:    home.String(),
			Key:       caller[:],
			Name:      b.GetHomeName(),
			Addresses: advertised(r.svc.cfg.Link.State(caller)),
		},
		Receive: &lifecycle.Receive{Stage: lifecycle.ReceiveReceiving, From: b.GetFolder(), Size: b.GetSize()},
		At:      r.svc.cfg.Clock(),
	}
	switch err := r.svc.cfg.Dir.Begin(op); {
	case errors.Is(err, lifecycle.ErrBusy):
		return shipRefused(rpc.CodeFailedPrecondition, handoverv1.ShipRefusal_SHIP_REFUSAL_BUSY, "this Node is already restoring a Backup, updating or changing the Controller")
	case err != nil:
		return rpc.Errorf(rpc.CodeInternal, "write the lifecycle record: %v", err)
	}
	r.op = op
	r.live, r.since = true, op.At
	r.startStream(pass)
	return nil
}

func (r *Receiver) startStream(pass archive.Passphrase) {
	pr, pw := io.Pipe()
	ctx, cancel := context.WithCancel(r.life)
	st := &stream{pw: pw, result: make(chan stageResult, 1), ended: make(chan struct{})}
	st.stall = time.AfterFunc(r.svc.cfg.Timings.Stall, func() { pw.CloseWithError(errStalled) })
	r.stream = st
	go func() {
		defer close(st.ended)
		defer cancel()
		opened, err := r.svc.cfg.Stage(ctx, pr, pass)
		_ = pr.CloseWithError(errStopped)
		st.result <- stageResult{opened, err}
		if err == nil {
			return
		}
		r.mu.Lock()
		defer r.mu.Unlock()
		if r.stream == st && r.life.Err() == nil {
			r.logged("end the stream", r.failed(st, stageResult{err: err}))
		}
	}()
}

// failed ends st after Stage failed: the record finishes after Leftovers.
func (r *Receiver) failed(st *stream, res stageResult) error {
	r.endStream(st)
	r.svc.cfg.Log.Warn("staging the library from the Controller failed", "id", r.op.ID, "error", res.err)
	if _, err := r.step(lifecycle.ReceiveStreamFailed, nil); err != nil {
		return rpc.Errorf(rpc.CodeInternal, "end the change: %v", err)
	}
	return shipRefused(rpc.CodeFailedPrecondition, handoverv1.ShipRefusal_SHIP_REFUSAL_STAGING_FAILED, "the library didn't pass its checks")
}

// staged ends the stream at done: Stage's checks, the sums, then the
// index rewrite, and only then StreamChecked.
func (r *Receiver) staged(st *stream, done *handoverv1.ShipDone) (*handoverv1.ShipResponse, error) {
	st.stall.Stop()
	if err := st.pw.Close(); err != nil {
		return nil, rpc.Errorf(rpc.CodeInternal, "close the stream: %v", err)
	}
	res := <-st.result
	if res.err == nil && !sumsMatch(done, res.opened.Sums()) {
		res.err = errors.New("the sums differ from the ones the Controller sent")
	}
	if res.err == nil {
		res.err = r.svc.cfg.Index(backups.HandoverHome{
			Node:   r.home(),
			Folder: r.op.Receive.From,
			Dest:   backups.DestinationOf(r.op.ID),
			At:     r.svc.cfg.Clock(),
		})
	}
	if res.err != nil {
		return nil, r.failed(st, res)
	}
	r.endStream(st)
	if _, err := r.step(lifecycle.ReceiveStreamChecked, nil); err != nil {
		return nil, rpc.Errorf(rpc.CodeInternal, "advance the change: %v", err)
	}
	select {
	case r.kick <- struct{}{}:
	default:
	}
	return &handoverv1.ShipResponse{Received: st.received, Staged: true}, nil
}

func (r *Receiver) endStream(st *stream) {
	st.stall.Stop()
	st.pw.CloseWithError(errStopped)
	r.stream = nil
}

// sumsMatch is whether done carries sums: every entry's plaintext sum in
// archive order, then the ciphertext's, and the size.
func sumsMatch(done *handoverv1.ShipDone, s archive.Sums) bool {
	var plain []byte
	for _, e := range s.Entries {
		plain = append(plain, e[:]...)
	}
	return bytes.Equal(done.GetPlaintextSum(), plain) && bytes.Equal(done.GetCiphertextSum(), s.Ciphertext[:]) && done.GetSize() == s.Size
}

// Commit verifies the notice under home's pinned key, names this Node as
// the new key and the id as the record's, and stores what the Handover
// Write needs. A repeat at swapping or swapped answers again.
func (r *Receiver) Commit(_ context.Context, req *handoverv1.CommitRequest) (*handoverv1.CommitResponse, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.op == nil || r.op.ID != req.GetId() {
		return nil, rpc.Errorf(rpc.CodeNotFound, "no Controller change %s is staged here", req.GetId())
	}
	switch r.op.Receive.Stage {
	case lifecycle.ReceiveSwapping:
		return &handoverv1.CommitResponse{State: handoverv1.CommitState_COMMIT_STATE_SWAPPING}, nil
	case lifecycle.ReceiveSwapped:
		return &handoverv1.CommitResponse{State: handoverv1.CommitState_COMMIT_STATE_SWAPPED}, nil
	case lifecycle.ReceiveStaged:
	case lifecycle.ReceiveReceiving, lifecycle.ReceiveGoing, lifecycle.ReceiveSwappingBack:
		return nil, rpc.Errorf(rpc.CodeFailedPrecondition, "the change is at %s, not staged", r.op.Receive.Stage)
	}
	home, err := link.KeyFromBytes(r.op.Peer.Key)
	if err != nil {
		return nil, rpc.Errorf(rpc.CodeInternal, "the Controller's key in the record: %v", err)
	}
	n, err := link.ReadNotice(home, link.Redirect{Notice: req.GetNotice().GetNotice(), Signature: req.GetNotice().GetSignature()})
	if err != nil {
		return nil, rpc.Errorf(rpc.CodeInvalidArgument, "the Controller didn't sign the notice")
	}
	if n.NewKey != r.svc.cfg.Key {
		return nil, rpc.Errorf(rpc.CodeInvalidArgument, "the notice names another Node")
	}
	entries, err := entriesOf(req.GetEntries())
	if err != nil {
		return nil, rpc.Errorf(rpc.CodeInvalidArgument, "the entries: %v", err)
	}
	then, err := r.step(lifecycle.ReceiveCommitted, func(rc *lifecycle.Receive) {
		rc.Generation, rc.Entries, rc.By, rc.TimeZone = n.Generation, entries, req.GetBy(), req.TimeZone
	})
	if err != nil {
		return nil, rpc.Errorf(rpc.CodeInternal, "advance the change: %v", err)
	}
	r.then(then)
	return &handoverv1.CommitResponse{State: handoverv1.CommitState_COMMIT_STATE_SWAPPING}, nil
}

func entriesOf(in []*handoverv1.Entry) ([]lifecycle.Entry, error) {
	out := make([]lifecycle.Entry, 0, len(in))
	for _, e := range in {
		id, err := storage.UUIDFromBytes(e.GetNodeId())
		if err != nil {
			return nil, err
		}
		key, err := link.KeyFromBytes(e.GetKey())
		if err != nil {
			return nil, err
		}
		dial, err := link.AddressesFromProto(e.GetDial())
		if err != nil {
			return nil, err
		}
		out = append(out, lifecycle.Entry{NodeID: id.String(), Key: key[:], Dial: addrStrings(dial.All())})
	}
	return out, nil
}

// Discard is home's Cancel or abort. Any other id is ok.
func (r *Receiver) Discard(_ context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.senderControls(id)
}

// Abandoned is home's Abandon. Any other id is ok.
func (r *Receiver) Abandoned(_ context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.senderControls(id)
}

// Removed is pairing's removal hook while a record exists.
func (r *Receiver) Removed() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.op != nil {
		r.logged("end the change after the removal", r.senderControls(r.op.ID))
	}
}

// senderControls is home running the library: at receiving or staged the
// record finishes after Leftovers, at swapping or swapped it swaps back.
func (r *Receiver) senderControls(id string) error {
	if r.op == nil || r.op.ID != id {
		return nil
	}
	switch r.op.Receive.Stage {
	case lifecycle.ReceiveGoing, lifecycle.ReceiveSwappingBack:
		return nil
	case lifecycle.ReceiveStaged, lifecycle.ReceiveSwapping, lifecycle.ReceiveSwapped:
	case lifecycle.ReceiveReceiving:
		st := r.stream
		st.pw.CloseWithError(errDiscarded)
		<-st.result
		r.endStream(st)
	}
	then, err := r.step(lifecycle.ReceiveSenderControls, nil)
	if err != nil {
		return rpc.Errorf(rpc.CodeInternal, "end the change: %v", err)
	}
	r.then(then)
	return nil
}

// Go is home stepped down: nas starts as the Controller.
func (r *Receiver) Go(_ context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	switch {
	case r.op == nil || r.op.ID != id:
		return rpc.Errorf(rpc.CodeNotFound, "no Controller change %s is swapped here", id)
	case r.op.Receive.Stage == lifecycle.ReceiveGoing:
		return nil
	case r.op.Receive.Stage != lifecycle.ReceiveSwapped:
		return rpc.Errorf(rpc.CodeFailedPrecondition, "the change is at %s, not swapped", r.op.Receive.Stage)
	}
	then, err := r.step(lifecycle.ReceiveGo, nil)
	if err != nil {
		return rpc.Errorf(rpc.CodeInternal, "advance the change: %v", err)
	}
	r.then(then)
	return nil
}

// TakeOver is nas's Abandon: the typed text is home's name and " is off",
// and home has had no Live session for timings.handover.abandon_after.
func (r *Receiver) TakeOver(_ context.Context, by, typed string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.op == nil {
		return ErrNoRun
	}
	if strings.TrimSpace(typed) != r.op.Peer.Name+" is off" {
		return ErrTyped
	}
	if !r.offer().Offered {
		return ErrNotAbandonable
	}
	then, err := r.step(lifecycle.ReceiveTakeOver, func(rc *lifecycle.Receive) { rc.TookOver = true })
	if err != nil {
		return err
	}
	r.svc.cfg.Log.Warn("an Admin made this Node the Controller without the old one", "id", r.op.ID, "by", by)
	r.then(then)
	return nil
}

func (r *Receiver) offer() Abandon {
	now := r.svc.cfg.Clock()
	since := r.since
	if r.live {
		since = now
	}
	return AbandonOffer(r.op, since, now, r.svc.cfg.Timings.AbandonAfter)
}

// Run is the life of every stream. At swapping it runs the Handover Write
// once, then advances Written. Then, on each Live change of home, it calls
// Status at staged and swapping, and Swapped at swapped at the redial
// delay until home answers. A Removed refusal from home is SenderControls.
func (r *Receiver) Run(ctx context.Context) error {
	changes := r.svc.cfg.Link.Subscribe(ctx)
	r.mu.Lock()
	r.life, r.kick, r.since = ctx, make(chan struct{}, 1), r.svc.cfg.Clock()
	if r.op != nil {
		r.live = isLive(r.svc.cfg.Link.State(r.homeKey()))
	}
	err := r.write(ctx)
	r.mu.Unlock()
	defer r.stop()
	if err != nil {
		return err
	}
	var retry <-chan time.Time
	tries := 0
	for due := true; ; {
		if due {
			retry = nil
			if r.ask(ctx) {
				retry = time.After(r.svc.cfg.Redial(tries))
				tries++
			} else {
				tries = 0
			}
		}
		select {
		case <-ctx.Done():
			return nil
		case <-r.kick:
			due = true
		case <-retry:
			due = true
		case c := <-changes:
			due = r.heard(c)
		}
	}
}

// write is the Handover Write at swapping. A Write that fails leaves the
// record at swapping for the Admin.
func (r *Receiver) write(ctx context.Context) error {
	if r.op == nil || r.op.Receive.Stage != lifecycle.ReceiveSwapping {
		return nil
	}
	if err := r.before("write"); err != nil {
		return err
	}
	if err := r.svc.cfg.Write(ctx, r.op); err != nil {
		r.svc.cfg.Log.Error("the Handover Write failed", "id", r.op.ID, "error", err)
		return nil
	}
	_, err := r.step(lifecycle.ReceiveWritten, nil)
	return err
}

func (r *Receiver) stop() {
	r.mu.Lock()
	st := r.stream
	if st != nil {
		st.stall.Stop()
		st.pw.CloseWithError(errStopped)
	}
	r.mu.Unlock()
	if st != nil {
		<-st.ended
	}
}

// heard notes a change of home's session, and answers whether to call
// home again.
func (r *Receiver) heard(c link.Change) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.op == nil || c.Key != r.homeKey() {
		return false
	}
	switch s := c.State.(type) {
	case link.Live:
		r.live = true
		return true
	case link.Down:
		if r.live {
			r.live, r.since = false, r.svc.cfg.Clock()
		}
		if s.Refused == linkv1.RefusedReason_REFUSED_REASON_REMOVED {
			r.logged("end the change after the removal", r.senderControls(r.op.ID))
		}
	}
	return false
}

// ask calls home for the record's stage, and answers whether to call
// again at the redial delay.
func (r *Receiver) ask(ctx context.Context) bool {
	r.mu.Lock()
	op, live := r.op, r.live
	r.mu.Unlock()
	if op == nil || !live {
		return false
	}
	peer := r.svc.cfg.Peers.Peer()
	var answer handoverv1.Answer
	switch op.Receive.Stage {
	case lifecycle.ReceiveStaged, lifecycle.ReceiveSwapping:
		res, err := peer.Status(ctx, &handoverv1.StatusRequest{Id: op.ID})
		if err != nil {
			return false
		}
		answer = res.GetAnswer()
	case lifecycle.ReceiveSwapped:
		res, err := peer.Swapped(ctx, &handoverv1.SwappedRequest{Id: op.ID})
		if err != nil {
			return true
		}
		answer = res.GetAnswer()
	case lifecycle.ReceiveReceiving, lifecycle.ReceiveGoing, lifecycle.ReceiveSwappingBack:
		return false
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.op == nil || r.op.ID != op.ID || r.op.Receive.Stage != op.Receive.Stage {
		return false
	}
	switch answer {
	case handoverv1.Answer_ANSWER_CONTROLS:
		r.logged("end the change", r.senderControls(op.ID))
	case handoverv1.Answer_ANSWER_GO:
		then, err := r.step(lifecycle.ReceiveGo, nil)
		r.logged("start as the Controller", err)
		r.then(then)
	case handoverv1.Answer_ANSWER_UNSPECIFIED, handoverv1.Answer_ANSWER_WAIT, handoverv1.Answer_ANSWER_SWAPPED, handoverv1.Answer_ANSWER_TOOK_OVER:
		return op.Receive.Stage == lifecycle.ReceiveSwapped
	}
	return false
}

// step writes the row for on before the effect it licenses. A row that
// finishes deletes the .restore files first.
func (r *Receiver) step(on lifecycle.ReceiveEvent, edit func(*lifecycle.Receive)) (lifecycle.Then, error) {
	from := r.op.Receive.Stage
	to, then, err := lifecycle.ReceiveStep(from, on)
	if err != nil {
		return 0, err
	}
	if err := r.before(string(on)); err != nil {
		return 0, err
	}
	if then == lifecycle.Finish {
		if err := r.svc.cfg.Dir.Leftovers(); err != nil {
			return 0, err
		}
		if err := r.svc.cfg.Dir.Finish(); err != nil {
			return 0, err
		}
		r.op = nil
		return then, nil
	}
	next, rc := *r.op, *r.op.Receive
	rc.Stage = to
	if edit != nil {
		edit(&rc)
	}
	next.Receive, next.At = &rc, r.svc.cfg.Clock()
	if err := r.svc.cfg.Dir.Advance(&next); err != nil {
		return 0, err
	}
	r.op = &next
	return then, nil
}

func (r *Receiver) then(then lifecycle.Then) {
	if then == lifecycle.Restart {
		r.logged("restart", r.svc.cfg.Restart())
	}
}

// before is Config.Before at the record's stage.
func (r *Receiver) before(do string) error {
	if r.svc.cfg.Before == nil {
		return nil
	}
	return r.svc.cfg.Before(Step{Side: "receiver", Stage: string(r.op.Receive.Stage), Do: do})
}

func (r *Receiver) logged(what string, err error) {
	if err != nil {
		r.svc.cfg.Log.Error("the Receiver couldn't "+what, "error", err)
	}
}

func (r *Receiver) home() role.NodeID {
	id, err := storage.ParseUUID(r.op.Peer.NodeID)
	if err != nil {
		panic(err)
	}
	return role.NodeID{UUID: id}
}

func (r *Receiver) homeKey() link.Key {
	k, err := link.KeyFromBytes(r.op.Peer.Key)
	if err != nil {
		panic(err)
	}
	return k
}

func (r *Receiver) Progress() Progress {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.op == nil {
		return Progress{}
	}
	until, _ := r.moving()
	return Progress{ID: r.op.ID, Side: "receiver", Stage: string(r.op.Receive.Stage), Peer: r.op.Peer.Name, Until: until, Abandon: r.offer()}
}

// Moving is paused nas's until: when the Admin may take over.
func (r *Receiver) Moving() (until time.Time, ok bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.moving()
}

func (r *Receiver) moving() (time.Time, bool) {
	if r.op == nil || r.op.Receive.Stage != lifecycle.ReceiveSwapping && r.op.Receive.Stage != lifecycle.ReceiveSwapped {
		return time.Time{}, false
	}
	return r.offer().Since.Add(r.svc.cfg.Timings.AbandonAfter), true
}

func isLive(s link.State) bool {
	_, ok := s.(link.Live)
	return ok
}

// advertised is the addresses a Live peer advertises, for the paused half
// to keep home.
func advertised(s link.State) []string {
	live, ok := s.(link.Live)
	if !ok {
		return nil
	}
	return addrStrings(live.Peer.Addresses.All())
}

func addrStrings(in []netip.AddrPort) []string {
	out := make([]string, 0, len(in))
	for _, a := range in {
		out = append(out, a.String())
	}
	return out
}

func shipRefused(code rpc.Code, why handoverv1.ShipRefusal, message string) error {
	return rpc.ErrorWith(code, &handoverv1.ShipRefused{Reason: why}, message)
}
