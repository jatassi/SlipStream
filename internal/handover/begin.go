package handover

import (
	"fmt"

	"github.com/jatassi/slipstream/internal/role"
)

type StartRequest struct {
	By string
	// ContinueWithout is the asks of either kind the Admin checked.
	ContinueWithout []role.NodeID
	// TimeZone is nil when not asked.
	TimeZone *string
}

// RefusedError is Start's refusal, RefuseUnanswered for an unchecked ask.
type RefusedError struct{ Refusal Refusal }

func (e *RefusedError) Error() string {
	return fmt.Sprintf("the change is refused: %s", e.Refusal.Reason)
}
