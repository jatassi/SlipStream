package updates

import (
	"context"
	"os"
	"time"

	"github.com/jatassi/slipstream/internal/lifecycle"
)

type Supervisor uint8

const (
	NoSupervisor Supervisor = iota
	// Systemd is $INVOCATION_ID set.
	Systemd
)

type Child interface {
	Start(ctx context.Context, exe string) (Process, error)
}

type Process interface {
	// Wait is the exit code.
	Wait() <-chan int
	Kill() error
	Signal(os.Signal) error
}

type Observation struct {
	Exited *int
	// Record is nil with no record.
	Record  lifecycle.Op
	Present bool
	Limit   int
	// Overdue is trial plus stop_deadline passed with no record change.
	Overdue bool
}

type Action uint8

const (
	WaitForChild Action = iota
	StartAgain
	// PutBackAndStartFrom writes a not_started RolledBack restore first.
	PutBackAndStartFrom
	ExitZero
	ExitWithChild
	KillThenDecide
)

func NextSupervision(Observation, bool) Action { return WaitForChild }

type SuperviseConfig struct {
	Child      Child
	Dir        lifecycle.Dir
	Limit      int
	Deadline   time.Duration
	Foreground bool
	Signals    <-chan os.Signal
	// From is this binary's path, now at .old or put back.
	From  string
	Clock func() time.Time
}

// Supervise is the parent's loop, which answers its exit code.
func Supervise(context.Context, SuperviseConfig) int { return 0 }
