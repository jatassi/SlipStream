package node

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	"github.com/jatassi/slipstream/internal/install"
	"github.com/jatassi/slipstream/internal/updates"
)

// Supervise is the parent a swap with no systemd needs: this process,
// stopped, starts the successor as its child with args, its own command
// line, and runs updates.Supervise over it. It answers the process's exit
// code.
func Supervise(ctx context.Context, env Env, s updates.Swap, args []string) int {
	report := func(err error) { _ = restartFailed(env.DataDir.LogsDir(), env.Stderr, err) }
	cfg, _, err := LoadConfig(env.DataDir, env.Environ, env.Types, env.Install)
	if err != nil {
		report(err)
		return ExitFailed
	}
	sigs := make(chan os.Signal, 2)
	signal.Notify(sigs, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(sigs)
	return updates.Supervise(ctx, updates.SuperviseConfig{
		Child:      processChild{args: childArgs(s.Restart.Path, args), environ: successorEnviron(env.Environ), app: env.Mode == ModeApp},
		Dir:        env.DataDir.lifecycle(cfg.Timings.Backups.WindowsRetry),
		Limit:      cfg.Timings.Updates.TrialAttempts,
		Deadline:   cfg.Timings.Updates.Trial + cfg.Timings.Node.StopDeadline,
		Foreground: env.Mode == ModeRun && runtime.GOOS != "windows",
		Signals:    sigs,
		From:       s.Restart.Path,
		Clock:      time.Now,
		Report:     report,
	})
}

// childArgs is the successor's command line. The macOS trampoline adds
// the app verb itself.
func childArgs(exe string, args []string) []string {
	if strings.TrimSuffix(filepath.Base(exe), filepath.Ext(exe)) == install.Trampoline {
		return args[1:]
	}
	return args
}

// processChild starts the successor with this process's stdio, in its own
// session on Unix so a terminal's signals reach it only through the
// parent, and with no console window for the Windows app.
type processChild struct {
	args    []string
	environ []string
	app     bool
}

func (c processChild) Start(ctx context.Context, exe string) (updates.Process, error) {
	cmd := exec.CommandContext(ctx, exe, c.args...) //nolint:gosec // G204: the program's own successor
	cmd.Env = c.environ
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	cmd.SysProcAttr = childAttr(c.app)
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start %s: %w", exe, err)
	}
	p := childProcess{p: cmd.Process, exited: make(chan int, 1)}
	go func() {
		_ = cmd.Wait()
		code := cmd.ProcessState.ExitCode()
		if code < 0 {
			code = ExitFailed
		}
		p.exited <- code
	}()
	return p, nil
}

type childProcess struct {
	p      *os.Process
	exited chan int
}

func (p childProcess) Wait() <-chan int { return p.exited }

func (p childProcess) Kill() error {
	if err := p.p.Kill(); err != nil {
		return fmt.Errorf("stop the successor PID %d: %w", p.p.Pid, err)
	}
	return nil
}

func (p childProcess) Signal(sig os.Signal) error { return forward(p.p, sig) }
