package node

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync/atomic"

	"github.com/jatassi/slipstream/internal/contenttype"
	"github.com/jatassi/slipstream/internal/install"
	"github.com/jatassi/slipstream/internal/lifecycle"
	"github.com/jatassi/slipstream/internal/node/internal/desktop"
	"github.com/jatassi/slipstream/internal/node/internal/logs"
	"github.com/jatassi/slipstream/internal/system"
)

func app(args []string, types contenttype.Set) int {
	env, err := nodeEnv("app", args, types)
	if err != nil {
		desktop.Alert(install.ProductName, err.Error())
		return usage(err)
	}
	env.Mode = ModeApp
	command := append([]string{string(ModeApp)}, args...)
	leave := func() {}
	if desktop.RestartOnMainThread {
		env.Restart, leave = deferRestart(env.Restart)
	}
	_, err = os.Stat(env.DataDir.Path())
	fresh := errors.Is(err, fs.ErrNotExist)
	ready := false
	err = serve(context.Background(), env, func(n *Node, exit <-chan struct{}) {
		ready = true
		n.appReady(fresh)
		desktop.Run(appNode{n: n, exit: exit, leave: leave, env: env, args: command}, desktop.Options{Log: n.log})
	})
	if _, held := errors.AsType[*InUseError](err); held {
		return openRunning(env)
	}
	if swap, ok := errors.AsType[*SuperviseError](err); ok {
		return Supervise(context.Background(), env, swap.Swap, command)
	}
	if code := ExitCode(err); !ready && code != ExitOK && !inTrial(env.DataDir) {
		desktop.Alert(install.ProductName, fmt.Sprintf("SlipStream couldn't start: %v\n\nThe log is at %s", err, filepath.Join(env.DataDir.LogsDir(), logs.File)))
	}
	return ExitCode(err)
}

// inTrial is an update's start-up check running, whose failed start the
// update counts and rolls back, so it shows no Alert.
func inTrial(d DataDir) bool {
	op, _, _ := d.lifecycle(0).Read()
	u, ok := op.(*lifecycle.Update)
	return ok && u.Stage == lifecycle.Trial
}

func (n *Node) appReady(fresh bool) {
	if fresh && n.env.Install == install.App {
		if err := desktop.SetStartAtLogin(true); err != nil {
			n.log.Warn("turn on start at login", "err", err.Error())
		}
	}
	if n.ready.Claim != system.Unclaimed || n.env.RestartOf != 0 {
		return
	}
	go func() {
		if err := desktop.Open(setupURL(n.ready.Listeners.HTTP, n.ready.SetupCode)); err != nil {
			n.log.Warn("open the setup page", "err", err.Error())
		}
	}()
}

func openRunning(env Env) int {
	reply, err := awaitStatus(env)
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "slipstream app: %v\n", err)
		desktop.Alert(install.ProductName, fmt.Sprintf("SlipStream is already running on %s and didn't respond: %v", env.DataDir, err))
		return ExitInUse
	}
	if err := desktop.Open(reply.URL); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "slipstream app: %v\n", err)
	}
	return ExitOK
}

func appStatus(r *StatusReply) error {
	r.Tray = string(desktop.Tray())
	if !desktop.HasLoginItem {
		return nil
	}
	on, err := desktop.StartAtLogin()
	if err != nil {
		return err
	}
	r.StartAtLogin = &on
	return nil
}

// deferRestart splits restart in two: the Node's call records the request,
// and leave, on the main thread, starts the successor. A failed start has
// been reported, and exits 1.
func deferRestart(restart func(exe string) error) (record func(exe string) error, leave func()) {
	var asked atomic.Pointer[string]
	record = func(exe string) error {
		asked.Store(&exe)
		return nil
	}
	leave = func() {
		if exe := asked.Load(); exe != nil && restart(*exe) != nil {
			os.Exit(ExitFailed) //nolint:revive // AppKit exits 0 once the tray's exit hook returns
		}
	}
	return record, leave
}

type appNode struct {
	n     *Node
	exit  <-chan struct{}
	leave func()
	env   Env
	args  []string
}

func (a appNode) Status(ctx context.Context) (desktop.Status, error) {
	s, err := a.n.Status(ctx)
	if err != nil {
		return desktop.Status{}, err
	}
	return desktop.Status{Line: trayLine(s), URL: s.URL}, nil
}

func (a appNode) Stop() { a.n.Stop() }

func (a appNode) Done() <-chan struct{} { return a.exit }

// Leave runs the supervising parent a swap asked for on macOS, where AppKit
// exits once the tray's exit hook returns.
func (a appNode) Leave() {
	if swap, ok := errors.AsType[*SuperviseError](a.n.Err()); ok && desktop.RestartOnMainThread {
		os.Exit(Supervise(context.Background(), a.env, swap.Swap, a.args)) //nolint:revive // AppKit exits 0 once the tray's exit hook returns
	}
	a.leave()
}

func trayLine(s StatusReply) string {
	if s.Handover != "" {
		return "Making " + s.Handover + " the Controller"
	}
	switch *s.Claim {
	case system.Controller:
		return "Controller · " + updateLine(s.Update, "running")
	case system.Worker:
		if s.Controller == nil {
			return "Worker · joining"
		}
		state := "running"
		if !s.Controller.Reachable {
			state = "Controller unreachable"
		}
		return "Worker of " + s.Controller.Name + " · " + updateLine(s.Update, state)
	case system.Unclaimed:
	}
	return "Not set up · open " + install.ProductName + " to set it up"
}

// updateLine is the update's state in place of the Node's while it has
// one.
func updateLine(u *UpdateStatus, state string) string {
	switch {
	case u == nil:
		return state
	case u.Stage != "":
		return "Updating to " + u.To
	}
	return "Update available: " + u.Available
}
