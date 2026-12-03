package handover

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/jatassi/slipstream/internal/backups"
	"github.com/jatassi/slipstream/internal/backups/archive"
	"github.com/jatassi/slipstream/internal/lifecycle"
	handoverv1 "github.com/jatassi/slipstream/internal/pb/slipstream/handover/v1"
	"github.com/jatassi/slipstream/internal/pb/slipstream/handover/v1/handoverv1connect"
	"github.com/jatassi/slipstream/internal/rpc"
)

// figures is the copy's progress, in memory under the Sender's mutex.
type figures struct {
	sent, total int64
	// rate is an EWMA over acks, in bytes a second.
	rate float64
}

// rateWeight is how much each ack's rate moves the EWMA.
const rateWeight = 0.25

func (f *figures) acked(n int64, took time.Duration) {
	f.sent += n
	if took <= 0 {
		return
	}
	r := float64(n) / took.Seconds()
	if f.rate == 0 {
		f.rate = r
		return
	}
	f.rate += rateWeight * (r - f.rate)
}

// abortError is a copy that can't finish, with the reason home records.
type abortError struct {
	reason  lifecycle.Reason
	refusal string
	err     error
}

func (e *abortError) Error() string { return fmt.Sprintf("%s: %v", e.reason, e.err) }

func (e *abortError) Unwrap() error { return e.err }

var errNoConfirm = errors.New("the Node becoming the Controller confirmed no chunk within the stall time")

var refusals = map[handoverv1.ShipRefusal]*abortError{
	handoverv1.ShipRefusal_SHIP_REFUSAL_BUSY:           {reason: lifecycle.ReasonReceiverRefused, refusal: "busy"},
	handoverv1.ShipRefusal_SHIP_REFUSAL_SPACE:          {reason: lifecycle.ReasonReceiverRefused, refusal: "space"},
	handoverv1.ShipRefusal_SHIP_REFUSAL_VERSION:        {reason: lifecycle.ReasonReceiverRefused, refusal: "version"},
	handoverv1.ShipRefusal_SHIP_REFUSAL_UNKNOWN_ID:     {reason: lifecycle.ReasonReceiverRestarted},
	handoverv1.ShipRefusal_SHIP_REFUSAL_STAGING_FAILED: {reason: lifecycle.ReasonStagingFailed},
}

// ship is the Snapshotter's ship func: it advances to shipping, then pipes
// archive.Write under a one-time passphrase into Ship calls. It returns
// nil once nas responds Staged.
func (s *Sender) ship(ctx context.Context, sh backups.Shipment) error {
	s.mu.Lock()
	err := s.event(lifecycle.SendSnapshotted, nil)
	s.total = sh.Entry.Size
	op := s.op
	s.mu.Unlock()
	if err != nil {
		return err
	}
	members, err := s.svc.cfg.Gather.Members(ctx)
	if err != nil {
		return fmt.Errorf("read this Node's name: %w", err)
	}
	var name string
	for _, m := range members {
		if m.ID == s.svc.cfg.Self {
			name = m.Name
		}
	}
	peer, err := s.peerID()
	if err != nil {
		return err
	}
	pass := archive.NewPassphrase(s.svc.cfg.Rand)
	pr, pw := io.Pipe()
	var sums archive.Sums
	wrote := make(chan struct{})
	go func() {
		defer close(wrote)
		var err error
		sums, err = archive.Write(pw, sh.Manifest, sh.Sources, pass, s.svc.cfg.Params)
		pw.CloseWithError(err)
	}()
	defer func() {
		_ = pr.CloseWithError(errMoved)
		<-wrote
	}()
	c := shipCall{s: s, client: s.svc.cfg.Peers.Node(peer), id: op.ID}
	first := &handoverv1.ShipBegin{
		Passphrase: pass.Reveal(),
		Size:       sh.Entry.Size,
		HomeNodeId: s.svc.cfg.Self.Bytes(),
		HomeName:   name,
		Folder:     s.svc.cfg.Folder,
		Version:    s.svc.cfg.Version,
	}
	buf := make([]byte, ChunkSize)
	for {
		n, err := io.ReadFull(pr, buf)
		if n > 0 {
			if _, err := c.send(ctx, &handoverv1.ShipRequest{Id: op.ID, Begin: first, Offset: c.offset, Data: buf[:n]}); err != nil {
				return err
			}
			first = nil
		}
		if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
			break
		}
		if err != nil {
			return fmt.Errorf("write the library for the Node becoming the Controller: %w", err)
		}
	}
	<-wrote
	resp, err := c.send(ctx, &handoverv1.ShipRequest{Id: op.ID, Offset: c.offset, Done: shipDone(sums)})
	if err != nil {
		return err
	}
	if !resp.GetStaged() {
		return &abortError{reason: lifecycle.ReasonStagingFailed, err: errors.New("the Node becoming the Controller didn't stage the library")}
	}
	return nil
}

// shipCall sends one Ship request until nas acks it, resending the same
// bytes at the redial delay, and ends the change once no ack arrives for
// Stall.
type shipCall struct {
	s      *Sender
	client handoverv1connect.HandoverServiceClient
	id     string
	offset int64
}

func (c *shipCall) send(ctx context.Context, req *handoverv1.ShipRequest) (*handoverv1.ShipResponse, error) {
	cfg := c.s.svc.cfg
	began := cfg.Clock()
	want := c.offset + int64(len(req.GetData()))
	for n := 0; ; n++ {
		left := cfg.Timings.Stall - cfg.Clock().Sub(began)
		if left <= 0 {
			return nil, &abortError{reason: lifecycle.ReasonStalled, err: errNoConfirm}
		}
		callCtx, cancel := context.WithTimeout(ctx, left)
		resp, err := c.client.Ship(callCtx, req)
		cancel()
		switch {
		case err == nil && resp.GetReceived() >= want:
			c.s.mu.Lock()
			c.s.heard = cfg.Clock()
			c.s.acked(want-c.offset, c.s.heard.Sub(began))
			if c.s.rate > 0 {
				c.s.until = c.s.heard.Add(Left(c.s.sent, c.s.total, c.s.rate))
			}
			c.s.mu.Unlock()
			c.offset = want
			return resp, nil
		case ctx.Err() != nil:
			return nil, ctx.Err() //nolint:wrapcheck // the runner's own context
		case err != nil:
			if ab := shipAbort(err); ab != nil {
				return nil, ab
			}
			cfg.Log.Debug("a chunk didn't reach the Node becoming the Controller", "offset", c.offset, "err", err)
		}
		t := time.NewTimer(cfg.Redial(n))
		select {
		case <-ctx.Done():
			t.Stop()
			return nil, ctx.Err() //nolint:wrapcheck // the runner's own context
		case <-t.C:
		}
	}
}

// shipAbort is the abort a Ship error carries, nil for one worth resending.
// NotFound is nas holding no record of the id: it restarted.
func shipAbort(err error) *abortError {
	if r, ok := rpc.DetailOf[*handoverv1.ShipRefused](err); ok {
		if ab, ok := refusals[r.GetReason()]; ok {
			return &abortError{reason: ab.reason, refusal: ab.refusal, err: err}
		}
	}
	if rpc.CodeOf(err) == rpc.CodeNotFound {
		return &abortError{reason: lifecycle.ReasonReceiverRestarted, err: err}
	}
	return nil
}

// shipDone is the last call's sums: every entry's plaintext sum in archive
// order, then the ciphertext's. nas compares it with what it read.
func shipDone(s archive.Sums) *handoverv1.ShipDone {
	var plain []byte
	for _, e := range s.Entries {
		plain = append(plain, e[:]...)
	}
	return &handoverv1.ShipDone{PlaintextSum: plain, CiphertextSum: s.Ciphertext[:], Size: s.Size}
}
