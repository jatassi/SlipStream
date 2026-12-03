package lifecycle

import (
	"errors"
	"fmt"
	"time"
)

// Handover is one Controller change as one machine's record. Exactly one of
// Send (home, giving the library) and Receive (nas, taking it) is set. The
// one-time passphrase is never a field.
type Handover struct {
	// ID is hex of 16 random bytes, the same on both machines.
	ID      string   `json:"id"`
	Peer    Peer     `json:"peer"`
	Send    *Send    `json:"send,omitempty"`
	Receive *Receive `json:"receive,omitempty"`
	// At is when this record reached its stage, by this machine's clock.
	At time.Time `json:"at"`
}

func (*Handover) name() string { return "handover" }

func (h *Handover) check() error {
	switch {
	case h.Send != nil && h.Receive != nil:
		return errors.New("a Controller change record with both a sending and a receiving side")
	case h.Send != nil:
		return h.Send.check()
	case h.Receive != nil:
		return h.Receive.check()
	}
	return errors.New("a Controller change record with neither a sending nor a receiving side")
}

// Peer is the other machine of the change. Ids and keys are text and bytes
// here, since lifecycle imports no role or link.
type Peer struct {
	NodeID    string   `json:"nodeId"`
	Key       []byte   `json:"key"`
	Name      string   `json:"name"`
	Addresses []string `json:"addresses"`
}

type SendStage string

const (
	// SendPausing is written by the API before the restart.
	SendPausing SendStage = "pausing"
	// SendFreezing is home paused, with the snapshot running.
	SendFreezing SendStage = "freezing"
	SendShipping SendStage = "shipping"
	// SendCommitted is the point of no return.
	SendCommitted SendStage = "committed"
	// SendSteppingDown is the resume writing pairing.json and wiping.
	SendSteppingDown SendStage = "stepping-down"
	// SendAborted is home the Controller again, with History pending.
	SendAborted SendStage = "aborted"
	// SendAbandoned is home the Controller again on the Admin's word, with
	// History pending.
	SendAbandoned SendStage = "abandoned"
)

type ReceiveStage string

const (
	ReceiveReceiving ReceiveStage = "receiving"
	ReceiveStaged    ReceiveStage = "staged"
	// ReceiveSwapping is the resume swapping and setting pairing aside,
	// with the Handover Write pending.
	ReceiveSwapping ReceiveStage = "swapping"
	// ReceiveSwapped is the Write run, waiting for Go.
	ReceiveSwapped ReceiveStage = "swapped"
	// ReceiveGoing is Go or the take-over: the resume drops the aside.
	ReceiveGoing ReceiveStage = "going"
	// ReceiveSwappingBack is home running the library: the resume wipes
	// and restores pairing.
	ReceiveSwappingBack ReceiveStage = "swapping-back"
)

type Send struct {
	Stage SendStage `json:"stage"`
	// By is the Admin's name at the start, for History.
	By string `json:"by"`
	// Dropped is the NodeIDs of the stragglers the Admin continued
	// without. Workers that can't connect are never here: they stay in
	// the redirect set.
	Dropped []string `json:"dropped,omitempty"`
	// TimeZone is the Admin's answer, nil when not asked. "" keeps the
	// Controller's clock.
	TimeZone *string `json:"timeZone,omitempty"`
	// Self is home's NodeID.
	Self     string   `json:"self"`
	Estimate Estimate `json:"estimate"`
	// Commit is set from committed on.
	Commit *Commit `json:"commit,omitempty"`
	// Reason is set at aborted and abandoned only.
	Reason Reason `json:"reason,omitempty"`
	// Refusal is the ShipRefusal word when Reason is receiver_refused.
	Refusal string `json:"refusal,omitempty"`
	// EndedBy is the Admin who canceled or abandoned.
	EndedBy string `json:"endedBy,omitempty"`
}

func (s *Send) check() error {
	switch s.Stage {
	case SendPausing, SendFreezing, SendShipping:
	case SendCommitted, SendSteppingDown:
		if s.Commit == nil {
			return fmt.Errorf("the sending side of a Controller change at %s with no commit", s.Stage)
		}
	case SendAborted, SendAbandoned:
		if !reasons[s.Reason] {
			return fmt.Errorf("the sending side of a Controller change at %s with reason %q", s.Stage, s.Reason)
		}
		return nil
	default:
		return fmt.Errorf("the sending side of a Controller change at stage %q", s.Stage)
	}
	if s.Reason != "" {
		return fmt.Errorf("the sending side of a Controller change at %s with reason %q", s.Stage, s.Reason)
	}
	return nil
}

type Estimate struct {
	Bytes int64 `json:"bytes"`
	// Rate is bytes a second, 0 when nothing measured one.
	Rate int64 `json:"rate"`
}

// Commit is what home stores at committed, so the step down never reads
// library.db.
type Commit struct {
	// Notice is a serialized linkv1.HandoverNotice.
	Notice     []byte  `json:"notice"`
	Signature  []byte  `json:"signature"`
	Generation uint64  `json:"generation"`
	Entries    []Entry `json:"entries"`
}

// Entry is one Node the notice moves: every live Node but home, nas and
// Dropped.
type Entry struct {
	NodeID string `json:"nodeId"`
	Key    []byte `json:"key"`
	// Dial is the Node's nodes_dial addresses, for home to dial it.
	Dial []string `json:"dial,omitempty"`
}

type Receive struct {
	Stage ReceiveStage `json:"stage"`
	// From is home's resolved Backups folder, from ShipBegin.
	From string `json:"from"`
	Size int64  `json:"size"`
	// Generation, Entries, By and TimeZone are set from committed on: the
	// verified notice's generation, home's entries, the Admin and the
	// answer.
	Generation uint64  `json:"generation,omitempty"`
	Entries    []Entry `json:"entries,omitempty"`
	By         string  `json:"by,omitempty"`
	TimeZone   *string `json:"timeZone,omitempty"`
	// TookOver is going by the Admin's take-over, not Go.
	TookOver bool `json:"tookOver,omitempty"`
}

func (r *Receive) check() error {
	switch r.Stage {
	case ReceiveReceiving, ReceiveStaged:
		return nil
	case ReceiveSwapping, ReceiveSwapped, ReceiveGoing, ReceiveSwappingBack:
		if r.Generation == 0 {
			return fmt.Errorf("the receiving side of a Controller change at %s with no generation", r.Stage)
		}
		return nil
	}
	return fmt.Errorf("the receiving side of a Controller change at stage %q", r.Stage)
}

// Reason is why a change didn't finish, kept until History records it.
type Reason string

const (
	ReasonCanceled     Reason = "canceled"
	ReasonStalled      Reason = "stalled"
	ReasonBackupFailed Reason = "backup_failed"
	// ReasonReceiverRefused comes with Refusal.
	ReasonReceiverRefused Reason = "receiver_refused"
	// ReasonReceiverRestarted is a chunk for an id nas no longer holds.
	ReasonReceiverRestarted Reason = "receiver_restarted"
	// ReasonStagingFailed is nas's checks of the staged files failing.
	ReasonStagingFailed Reason = "staging_failed"
	// ReasonCrashed is a start finding freezing or shipping.
	ReasonCrashed   Reason = "crashed"
	ReasonAbandoned Reason = "abandoned"
)

var reasons = map[Reason]bool{
	ReasonCanceled: true, ReasonStalled: true, ReasonBackupFailed: true, ReasonReceiverRefused: true,
	ReasonReceiverRestarted: true, ReasonStagingFailed: true, ReasonCrashed: true, ReasonAbandoned: true,
}
