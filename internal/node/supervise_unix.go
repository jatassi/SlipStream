//go:build unix

package node

import (
	"context"
	"fmt"
	"os"
	"syscall"
)

// execInPlace replaces this process with exe in the same PID, which a
// service manager keeps supervising.
func execInPlace(exe string, args, environ []string) error {
	if err := syscall.Exec(exe, args, environ); err != nil { //nolint:gosec // G204: the program's own copy
		return fmt.Errorf("run %s: %w", exe, err)
	}
	return nil
}

func childAttr(bool) *syscall.SysProcAttr { return &syscall.SysProcAttr{Setsid: true} }

func forward(p *os.Process, sig os.Signal) error {
	if err := p.Signal(sig); err != nil {
		return fmt.Errorf("pass %s to the successor PID %d: %w", sig, p.Pid, err)
	}
	return nil
}

// awaitRestartOf has nothing to wait for: Unix moves a file a process runs.
func (*Node) awaitRestartOf(context.Context) error { return nil }
