package updates

import (
	"context"
	"os"
	"reflect"
	"time"

	"github.com/jatassi/slipstream/internal/exitcode"
	"github.com/jatassi/slipstream/internal/lifecycle"
	"github.com/jatassi/slipstream/internal/semver"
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

// NextSupervision is design.md's supervision table. A foreground parent
// stays while its child runs, since on Unix the child's own restarts exec
// in the same process; a desktop parent leaves once the update is over.
// Both trial rows start the child again, so the rollback runs in the
// child's resume. A child that exits 0 at trial was stopped, so the
// parent exits too and the next start resumes the trial, as under systemd.
func NextSupervision(o Observation, foreground bool) Action {
	u, updating := o.Record.(*lifecycle.Update)
	trying := updating && (u.Stage == lifecycle.UpdateSwapped || u.Stage == lifecycle.Trial)
	_, restoring := o.Record.(*lifecycle.Restore)
	switch {
	case o.Exited == nil && trying && o.Overdue:
		return KillThenDecide
	case o.Exited == nil && (updating || foreground):
		return WaitForChild
	case o.Exited == nil:
		return ExitZero
	case updating && u.Stage == lifecycle.UpdateSwapped:
		return PutBackAndStartFrom
	case updating && u.Stage == lifecycle.Trial && *o.Exited != exitcode.OK:
		return StartAgain
	case restoring && !foreground:
		return ExitZero
	default:
		return ExitWithChild
	}
}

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
	// Report is each error the loop meets, since the Node's log has closed.
	Report func(error)
}

// superviseTick is how often the parent reads the record while the child
// runs.
const superviseTick = 500 * time.Millisecond

// Supervise is the parent's loop, which answers its exit code. It starts
// the child at From, then acts on NextSupervision after each exit, signal
// and read of the record.
func Supervise(ctx context.Context, c SuperviseConfig) int {
	s := &supervision{c: c, changed: c.Clock(), tick: time.NewTicker(superviseTick)}
	defer s.tick.Stop()
	if err := s.start(ctx); err != nil {
		c.Report(err)
		return exitcode.Failed
	}
	for {
		o, err := s.observe()
		if err != nil {
			c.Report(err)
			if s.exited != nil {
				return *s.exited
			}
		}
		code, done, err := s.act(ctx, NextSupervision(o, c.Foreground), o.Record)
		if err != nil {
			c.Report(err)
			return exitcode.Failed
		}
		if done {
			return code
		}
	}
}

type supervision struct {
	c    SuperviseConfig
	tick *time.Ticker
	p    Process
	// exited is the child's code once it exits, nil while it runs.
	exited *int
	// last is the record as last read, which changed when it last
	// differed.
	last    lifecycle.Op
	changed time.Time
}

func (s *supervision) start(ctx context.Context) error {
	p, err := s.c.Child.Start(ctx, s.c.From)
	if err != nil {
		return err
	}
	s.p, s.exited, s.changed = p, nil, s.c.Clock()
	return nil
}

func (s *supervision) observe() (Observation, error) {
	op, ok, err := s.c.Dir.Read()
	if !reflect.DeepEqual(op, s.last) {
		s.last, s.changed = op, s.c.Clock()
	}
	return Observation{Exited: s.exited, Record: op, Present: ok, Limit: s.c.Limit, Overdue: s.c.Clock().Sub(s.changed) >= s.c.Deadline}, err
}

// act carries out a, and reports the parent's exit code once it is done.
func (s *supervision) act(ctx context.Context, a Action, record lifecycle.Op) (code int, done bool, err error) {
	switch a {
	case WaitForChild:
		s.wait()
	case KillThenDecide:
		if err := s.p.Kill(); err != nil {
			s.c.Report(err)
		}
		code := <-s.p.Wait()
		s.exited = &code
	case StartAgain:
		return 0, false, s.start(ctx)
	case PutBackAndStartFrom:
		// NextSupervision answers it only for an update.
		u, _ := record.(*lifecycle.Update)
		if err := putBackNotStarted(ctx, s.c.Dir, u); err != nil {
			return 0, false, err
		}
		return exitcode.OK, !s.c.Foreground, s.start(ctx)
	case ExitZero:
		return exitcode.OK, true, nil
	case ExitWithChild:
		return *s.exited, true, nil
	}
	return 0, false, nil
}

// wait returns at the child's exit, a signal for it, or the next read of
// the record.
func (s *supervision) wait() {
	select {
	case code := <-s.p.Wait():
		s.exited = &code
	case sig := <-s.c.Signals:
		if err := s.p.Signal(sig); err != nil {
			s.c.Report(err)
		}
	case <-s.tick.C:
	}
}

// putBackNotStarted rolls back an update whose To exited before it counted
// an attempt: a files-only restore with reason not_started, then the
// put-backs, so a crash during them is finished by the next start.
func putBackNotStarted(ctx context.Context, d lifecycle.Dir, u *lifecycle.Update) error {
	if _, _, err := lifecycle.UpdateStep(u.Stage, lifecycle.RollsBack); err != nil {
		return err
	}
	r := RolledBackOf(*u, lifecycle.NotStarted, nil).Restore(lifecycle.Backup{})
	if err := d.Advance(r); err != nil {
		return err
	}
	from, err := semver.Parse(u.From)
	if err != nil {
		return err
	}
	return PutBack(ctx, d, r, from, func(UpdateStep) error { return nil })
}
