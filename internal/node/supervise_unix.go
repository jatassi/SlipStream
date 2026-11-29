//go:build unix

package node

import (
	"fmt"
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
