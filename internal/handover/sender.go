package handover

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"sync"
	"time"

	"github.com/jatassi/slipstream/internal/backups"
	"github.com/jatassi/slipstream/internal/lifecycle"
	"github.com/jatassi/slipstream/internal/link"
	handoverv1 "github.com/jatassi/slipstream/internal/pb/slipstream/handover/v1"
	linkv1 "github.com/jatassi/slipstream/internal/pb/slipstream/link/v1"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/storage"
)

// Snapshotter is backups.(*Engine).TakeHandover bound at the root to the
// open library and keys.
type Snapshotter func(ctx context.Context, ship func(context.Context, backups.Shipment) error) (backups.Entry, error)

// errMoved is a step the runner skips because Cancel moved the record
// first.
var errMoved = errors.New("the change was canceled first")

// ChunkSize is the bytes one Ship call carries.
const ChunkSize = 1 << 20

// Sender is paused home's runner. The record is its only memory across
// restarts. mu guards the record and the figures, so Cancel, Abandon and
// Swapped each see one stage against a step in flight.
type Sender struct {
	svc *Service

	mu sync.Mutex
	op *lifecycle.Handover
	// heard is the later of the paused start and nas's last response.
	heard time.Time
	until time.Time
	figures
	// stop ends the snapshot and the copy once Cancel has moved the record.
	stop context.CancelFunc
}

// Run drives the record from its stage until a row says Restart or ctx
// ends. Every Advance happens before the effect it licenses. Swapped,
// Following or Cancel can move the record before Run reads it, and that
// step already restarts the Node.
func (s *Sender) Run(ctx context.Context) error {
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	s.mu.Lock()
	s.stop = stop
	s.heard = s.svc.cfg.Clock()
	s.until = s.heard.Add(estimate(s.op.Send.Estimate))
	stage := s.op.Send.Stage
	s.mu.Unlock()
	switch stage {
	case lifecycle.SendFreezing:
		return s.freeze(ctx)
	case lifecycle.SendCommitted:
		return s.committed(ctx)
	case lifecycle.SendSteppingDown, lifecycle.SendAborted, lifecycle.SendAbandoned:
		return nil
	case lifecycle.SendPausing, lifecycle.SendShipping:
	}
	return fmt.Errorf("a paused start with the sending side at stage %s", stage)
}

// freeze takes the before-handover Backup and ships it, then commits.
func (s *Sender) freeze(ctx context.Context) error {
	_, err := s.svc.cfg.Snapshot(ctx, s.ship)
	if err != nil {
		return s.failed(ctx, err)
	}
	switch err := s.commit(ctx); {
	case errors.Is(err, errMoved):
		return nil
	case err != nil:
		return err
	}
	return s.committed(ctx)
}

// failed ends a snapshot or a copy that didn't finish: aborted with its
// reason, unless Cancel moved the record first or the process is stopping.
func (s *Sender) failed(ctx context.Context, err error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.op.Send.Stage == lifecycle.SendAborted || ctx.Err() != nil {
		return nil
	}
	reason, refusal := lifecycle.ReasonBackupFailed, ""
	var ab *abortError
	switch {
	case errors.As(err, &ab):
		reason, refusal = ab.reason, ab.refusal
	case errors.As(err, new(*backups.TakeError)):
	default:
		return err
	}
	s.svc.cfg.Log.Warn("the Controller change stopped before the commit", "reason", reason, "refusal", refusal, "err", err)
	return s.event(lifecycle.SendFailed, func(snd *lifecycle.Send) { snd.Reason, snd.Refusal = reason, refusal })
}

// commit signs the notice for every Node that follows nas and stores it
// with the record at committed, from the frozen library.
func (s *Sender) commit(ctx context.Context) error {
	g := s.svc.cfg.Gather
	members, err := g.Members(ctx)
	if err != nil {
		return fmt.Errorf("read the Nodes to redirect: %w", err)
	}
	gen, err := g.Generation(ctx)
	if err != nil {
		return fmt.Errorf("read the Controller generation: %w", err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.op.Send.Stage != lifecycle.SendShipping {
		return errMoved
	}
	peer, key, err := peerIDs(s.op.Peer)
	if err != nil {
		return err
	}
	var addrs link.Addresses
	for _, m := range members {
		if m.ID == peer {
			addrs = m.Address
		}
	}
	dropped, err := nodeIDs(s.op.Send.Dropped)
	if err != nil {
		return err
	}
	entries := RedirectSet(members, s.svc.cfg.Self, peer, dropped)
	r := s.svc.cfg.Sign(link.Notice{NewKey: key, Name: s.op.Peer.Name, Addresses: addrs, Generation: gen + 1, IssuedAt: s.svc.cfg.Clock()})
	return s.event(lifecycle.SendStaged, func(snd *lifecycle.Send) {
		snd.Commit = &lifecycle.Commit{Notice: r.Notice, Signature: r.Signature, Generation: gen + 1, Entries: entries}
	})
}

// committed sends Commit at the redial delay until nas responds, and asks
// nas's Status at each Live change, until a step down or an Abandon
// restarts the Node.
func (s *Sender) committed(ctx context.Context) error {
	if err := s.svc.before(Step{Side: "sender", Stage: string(lifecycle.SendCommitted), Do: "commit-send"}); err != nil {
		return err
	}
	s.mu.Lock()
	req, err := commitRequest(s.op)
	peerKey := s.op.Peer.Key
	s.mu.Unlock()
	if err != nil {
		return err
	}
	key, err := link.KeyFromBytes(peerKey)
	if err != nil {
		return fmt.Errorf("read the peer's key: %w", err)
	}
	changes := s.svc.cfg.Link.Subscribe(ctx)
	if _, ok := s.svc.cfg.Link.State(key).(link.Live); ok {
		s.status(ctx)
	}
	resend := time.NewTimer(0)
	defer resend.Stop()
	for n := 0; ; {
		select {
		case <-ctx.Done():
			return nil
		case <-resend.C:
			if !s.sendCommit(ctx, req) {
				resend.Reset(s.svc.cfg.Redial(n))
				n++
			}
		case c := <-changes:
			if _, ok := c.State.(link.Live); ok && c.Key == key {
				s.status(ctx)
			}
		}
	}
}

func (s *Sender) sendCommit(ctx context.Context, req *handoverv1.CommitRequest) bool {
	peer, err := s.peerID()
	if err != nil {
		return false
	}
	if _, err := s.svc.cfg.Peers.Node(peer).Commit(ctx, req); err != nil {
		s.svc.cfg.Log.Debug("the commit didn't reach the Node becoming the Controller", "err", err)
		return false
	}
	s.heardNow()
	return true
}

// status asks nas how its side stands and steps down on Swapped or
// TookOver.
func (s *Sender) status(ctx context.Context) {
	s.mu.Lock()
	id := s.op.ID
	s.mu.Unlock()
	resp, err := s.svc.cfg.Peers.Peer().Status(ctx, &handoverv1.StatusRequest{Id: id})
	if err != nil {
		s.svc.cfg.Log.Debug("the status of the Node becoming the Controller didn't arrive", "err", err)
		return
	}
	s.heardNow()
	on := map[handoverv1.Answer]lifecycle.SendEvent{
		handoverv1.Answer_ANSWER_SWAPPED:   lifecycle.SendSwapped,
		handoverv1.Answer_ANSWER_TOOK_OVER: lifecycle.SendTookOver,
	}[resp.GetAnswer()]
	if on == "" {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.op.Send.Stage != lifecycle.SendCommitted {
		return
	}
	if err := s.event(on, nil); err != nil {
		s.svc.cfg.Log.Error("couldn't step down", "err", err)
	}
}

// Cancel ends the change before the commit, ErrCommitted from committed
// on. It holds the runner's mutex, so the answer is exact against a commit
// in flight.
func (s *Sender) Cancel(by string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, _, err := lifecycle.SendStep(s.op.Send.Stage, lifecycle.SendCanceled); err != nil {
		return ErrCommitted
	}
	if s.stop != nil {
		s.stop()
	}
	if err := s.event(lifecycle.SendCanceled, func(snd *lifecycle.Send) {
		snd.Reason, snd.EndedBy = lifecycle.ReasonCanceled, by
	}); err != nil {
		return err
	}
	s.pushPeer("request that the Node becoming the Controller discard the library", func(ctx context.Context, peer role.NodeID, id string) error {
		_, err := s.svc.cfg.Peers.Node(peer).Discard(ctx, &handoverv1.DiscardRequest{Id: id})
		return err
	})
	return nil
}

// Abandon makes home the Controller again at committed, once nas hasn't
// responded for AbandonAfter and the Admin typed "<nas> is off".
func (s *Sender) Abandon(_ context.Context, by, typed string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if typed != s.op.Peer.Name+" is off" {
		return ErrTyped
	}
	if !AbandonOffer(s.op, s.heard, s.svc.cfg.Clock(), s.svc.cfg.Timings.AbandonAfter).Offered {
		return ErrNotAbandonable
	}
	if err := s.event(lifecycle.SendAbandon, func(snd *lifecycle.Send) {
		snd.Reason, snd.EndedBy = lifecycle.ReasonAbandoned, by
	}); err != nil {
		return err
	}
	s.pushPeer("report the abandoned change to the Node becoming the Controller", func(ctx context.Context, peer role.NodeID, id string) error {
		_, err := s.svc.cfg.Peers.Node(peer).Abandoned(ctx, &handoverv1.AbandonedRequest{Id: id})
		return err
	})
	return nil
}

// Swapped answers HandoverPeerService.Swapped on paused home: Go at
// committed, which steps down, and again at stepping-down. Any other id
// or stage answers as Status does.
func (s *Sender) Swapped(id string) (Answer, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if id != s.op.ID {
		return StatusOf(s.op, id, Stamp{}, false), nil
	}
	switch s.op.Send.Stage {
	case lifecycle.SendCommitted:
		s.heard = s.svc.cfg.Clock()
		if err := s.event(lifecycle.SendSwapped, nil); err != nil {
			return 0, err
		}
		return AnswerGo, nil
	case lifecycle.SendSteppingDown:
		return AnswerGo, nil
	case lifecycle.SendPausing, lifecycle.SendFreezing, lifecycle.SendShipping, lifecycle.SendAborted, lifecycle.SendAbandoned:
	}
	return StatusOf(s.op, id, Stamp{}, false), nil
}

// Following is a Following push naming this id from nas as the
// Controller, which steps home down as TookOver does.
func (s *Sender) Following(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if id != s.op.ID || s.op.Send.Stage != lifecycle.SendCommitted {
		return nil
	}
	s.heard = s.svc.cfg.Clock()
	return s.event(lifecycle.SendTookOver, nil)
}

func (s *Sender) Progress() Progress {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.svc.cfg.Clock()
	return Progress{
		ID:      s.op.ID,
		Side:    "sender",
		Stage:   string(s.op.Send.Stage),
		Peer:    s.op.Peer.Name,
		Sent:    s.sent,
		Total:   s.total,
		Rate:    s.rate,
		Left:    Left(s.sent, s.total, s.rate),
		Until:   s.until,
		Abandon: AbandonOffer(s.op, s.heard, now, s.svc.cfg.Timings.AbandonAfter),
		Reason:  s.op.Send.Reason,
	}
}

func (s *Sender) Moving() (until time.Time, ok bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.until, true
}

// event applies on to the record and writes it before its effect, then
// restarts when the row says so. The caller holds s.mu.
func (s *Sender) event(on lifecycle.SendEvent, set func(*lifecycle.Send)) error {
	op, then, err := sendStep(s.svc, s.op, on, set)
	if err != nil {
		return err
	}
	s.op = op
	if then == lifecycle.Restart {
		s.svc.restart()
	}
	return nil
}

// sendStep writes op's next record on on, or finishes it, and answers the
// record and what follows. Only this writes a Sender's stage.
func sendStep(svc *Service, op *lifecycle.Handover, on lifecycle.SendEvent, set func(*lifecycle.Send)) (*lifecycle.Handover, lifecycle.Then, error) {
	from := op.Send.Stage
	to, then, err := lifecycle.SendStep(from, on)
	if err != nil {
		return nil, 0, err
	}
	if err := svc.before(Step{Side: "sender", Stage: string(from), Do: string(on)}); err != nil {
		return nil, 0, err
	}
	next, snd := *op, *op.Send
	snd.Stage = to
	if set != nil {
		set(&snd)
	}
	next.Send, next.At = &snd, svc.cfg.Clock()
	if then == lifecycle.Finish {
		err = svc.cfg.Dir.Finish()
	} else {
		err = svc.cfg.Dir.Advance(&next)
	}
	if err != nil {
		return nil, 0, fmt.Errorf("write the Controller change record at %s: %w", to, err)
	}
	return &next, then, nil
}

func (s *Service) before(st Step) error {
	if s.cfg.Before == nil {
		return nil
	}
	return s.cfg.Before(st)
}

func (s *Service) restart() {
	if err := s.cfg.Restart(); err != nil {
		s.cfg.Log.Warn("couldn't restart for the Controller change", "err", err)
	}
}

// pushPeer sends one best-effort call to the record's peer in the
// background, bounded by Handshake. The caller holds s.mu.
func (s *Sender) pushPeer(what string, call func(ctx context.Context, peer role.NodeID, id string) error) {
	peer, _, err := peerIDs(s.op.Peer)
	id := s.op.ID
	go func() {
		if err != nil {
			s.svc.cfg.Log.Warn("couldn't "+what, "err", err)
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), s.svc.cfg.Handshake)
		defer cancel()
		if err := call(ctx, peer, id); err != nil {
			s.svc.cfg.Log.Warn("couldn't "+what, "err", err)
		}
	}()
}

func (s *Sender) heardNow() {
	s.mu.Lock()
	s.heard = s.svc.cfg.Clock()
	s.mu.Unlock()
}

func (s *Sender) peerID() (role.NodeID, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	id, _, err := peerIDs(s.op.Peer)
	return id, err
}

func peerIDs(p lifecycle.Peer) (role.NodeID, link.Key, error) {
	u, err := storage.ParseUUID(p.NodeID)
	if err != nil {
		return role.NodeID{}, link.Key{}, fmt.Errorf("read the peer's id: %w", err)
	}
	key, err := link.KeyFromBytes(p.Key)
	if err != nil {
		return role.NodeID{}, link.Key{}, fmt.Errorf("read the peer's key: %w", err)
	}
	return role.NodeID{UUID: u}, key, nil
}

func nodeIDs(ids []string) ([]role.NodeID, error) {
	out := make([]role.NodeID, 0, len(ids))
	for _, s := range ids {
		u, err := storage.ParseUUID(s)
		if err != nil {
			return nil, fmt.Errorf("read a dropped Node's id: %w", err)
		}
		out = append(out, role.NodeID{UUID: u})
	}
	return out, nil
}

// commitRequest is the Commit home sends from its committed record.
func commitRequest(op *lifecycle.Handover) (*handoverv1.CommitRequest, error) {
	c := op.Send.Commit
	req := &handoverv1.CommitRequest{
		Id:       op.ID,
		Notice:   &linkv1.Redirect{Notice: c.Notice, Signature: c.Signature},
		By:       op.Send.By,
		TimeZone: op.Send.TimeZone,
	}
	for _, e := range c.Entries {
		pe, err := entryProto(e)
		if err != nil {
			return nil, err
		}
		req.Entries = append(req.Entries, pe)
	}
	return req, nil
}

func entryProto(e lifecycle.Entry) (*handoverv1.Entry, error) {
	u, err := storage.ParseUUID(e.NodeID)
	if err != nil {
		return nil, fmt.Errorf("read a following Node's id: %w", err)
	}
	out := &handoverv1.Entry{NodeId: u.Bytes(), Key: e.Key}
	if len(e.Dial) == 0 {
		return out, nil
	}
	list := make([]netip.AddrPort, 0, len(e.Dial))
	for _, a := range e.Dial {
		ap, err := netip.ParseAddrPort(a)
		if err != nil {
			return nil, fmt.Errorf("read a following Node's address: %w", err)
		}
		list = append(list, ap)
	}
	addrs, err := link.ParseAddresses(list)
	if err != nil {
		return nil, fmt.Errorf("read a following Node's addresses: %w", err)
	}
	out.Dial = addrs.Proto()
	return out, nil
}
