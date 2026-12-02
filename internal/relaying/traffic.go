package relaying

import (
	"context"
	"time"

	"github.com/jatassi/slipstream/internal/reachability/judge"
	"github.com/jatassi/slipstream/internal/role"
)

// Figures is what the Relay section and the tower show. Month and Last30
// are UTC days.
type Figures struct {
	Forwards  []ForwardFigures
	Listeners []Listener
	Month     Bytes
	Last30    Bytes
	Move      *MoveView
}

type MoveView struct {
	From, To role.NodeID
	Since    time.Time
	Waiting  []Waiting
}

type ForwardFigures struct {
	Exposure judge.ExposureID
	Open     int
	InBps    int64
	OutBps   int64
}

type Bytes struct{ In, Out int64 }

func (*Control) Figures(context.Context, role.NodeID) (Figures, bool) { return Figures{}, false }
