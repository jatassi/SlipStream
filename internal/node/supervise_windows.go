package node

import (
	"context"
	"errors"
	"fmt"
	"os"
	"syscall"

	"golang.org/x/sys/windows"
)

// execInPlace is the deb and rpm launcher's exec, which launch refuses to
// reach on Windows.
func execInPlace(string, []string, []string) error {
	return errors.New("windows has no exec in place")
}

// childAttr gives the app's child no console window, which its ffmpeg
// children inherit.
func childAttr(app bool) *syscall.SysProcAttr {
	if app {
		return &syscall.SysProcAttr{CreationFlags: windows.CREATE_NO_WINDOW}
	}
	return nil
}

// forward has nothing to do: a console's Ctrl+C reaches the child, which
// shares it, and Windows has no other signal to send.
func forward(*os.Process, os.Signal) error { return nil }

// awaitRestartOf returns once the process this one followed has exited,
// since Windows doesn't move a file a process runs from: a supervising
// parent runs from the .old file the pass moves into the cache (R13).
func (n *Node) awaitRestartOf(ctx context.Context) error {
	if n.env.RestartOf == 0 {
		return nil
	}
	h, err := windows.OpenProcess(windows.SYNCHRONIZE, false, uint32(n.env.RestartOf)) //nolint:gosec // G115: a PID
	if errors.Is(err, windows.ERROR_INVALID_PARAMETER) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("find the previous process PID %d: %w", n.env.RestartOf, err)
	}
	defer func() { _ = windows.CloseHandle(h) }()
	for {
		ev, err := windows.WaitForSingleObject(h, 100)
		switch {
		case err != nil:
			return fmt.Errorf("wait for the previous process PID %d: %w", n.env.RestartOf, err)
		case ev == windows.WAIT_OBJECT_0:
			return nil
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("wait for the previous process PID %d: %w", n.env.RestartOf, ctx.Err())
		default:
		}
	}
}
