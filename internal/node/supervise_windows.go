package node

import (
	"errors"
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
