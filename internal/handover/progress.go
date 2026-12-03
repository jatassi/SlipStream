package handover

import (
	"time"

	"github.com/jatassi/slipstream/internal/lifecycle"
)

type Progress struct {
	ID string
	// Side is "sender" or "receiver".
	Side  string
	Stage string
	Peer  string
	// Self is this machine's own Node name.
	Self string
	// Sent and Total are set on a Sender at shipping.
	Sent, Total int64
	// Rate is the EWMA over acks, in bytes a second.
	Rate    float64
	Left    time.Duration
	Until   time.Time
	Abandon Abandon
	Reason  lifecycle.Reason
}

// Percent holds at 99 until the Sender leaves shipping, since the copy
// isn't done until nas answers Staged.
func Percent(sent, total int64, stage lifecycle.SendStage) int {
	switch {
	case stage == lifecycle.SendCommitted || stage == lifecycle.SendSteppingDown:
		return 100
	case total <= 0:
		return 0
	}
	return int(min(99, sent*100/total))
}

// Left is the bytes still to copy at rate, the EWMA over acks in bytes a
// second; 0 while no rate is measured.
func Left(sent, total int64, rate float64) time.Duration {
	if rate <= 0 || sent >= total {
		return 0
	}
	return time.Duration(float64(total-sent) / rate * float64(time.Second))
}
