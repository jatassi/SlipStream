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
	// Sent and Total are set on a Sender at shipping.
	Sent, Total int64
	// Rate is the EWMA over acks, in bytes a second.
	Rate    float64
	Left    time.Duration
	Until   time.Time
	Abandon Abandon
	Reason  lifecycle.Reason
}

// Percent holds at 99 until the Sender leaves shipping.
func Percent(_, _ int64, _ lifecycle.SendStage) int { return 0 }

func Left(_, _ int64, _ float64) time.Duration { return 0 }
