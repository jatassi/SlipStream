//go:build unix

package updates

import (
	"fmt"
	"os"

	"github.com/jatassi/slipstream/internal/atomicfile"
	"github.com/jatassi/slipstream/internal/lifecycle"
)

// swapInFile links To to To.old, then renames From over To, so the path is
// never empty. To.old existing is this move's own link, and From missing
// is the move done.
func swapInFile(m lifecycle.Move, before func(string) error) error {
	staged, err := present(m.From)
	if err != nil || !staged {
		return err
	}
	old := m.To + oldSuffix
	kept, err := present(old)
	if err != nil {
		return err
	}
	live, err := present(m.To)
	if err != nil {
		return err
	}
	if !kept && live {
		if err := before("link"); err != nil {
			return err
		}
		if err := os.Link(m.To, old); err != nil {
			return fmt.Errorf("keep the old file: %w", err)
		}
	}
	if err := before("rename-in"); err != nil {
		return err
	}
	if err := os.Rename(m.From, m.To); err != nil {
		return fmt.Errorf("rename the new file in: %w", err)
	}
	return nil
}

// putBackFile renames To.old over To. A rename between two links to one
// file changes nothing, so To.old is then removed.
func putBackFile(m lifecycle.Move, before func(string) error) error {
	kept, err := present(m.From)
	if err != nil || !kept {
		return err
	}
	if err := before("put-back"); err != nil {
		return err
	}
	if err := os.Rename(m.From, m.To); err != nil {
		return fmt.Errorf("put the old file back: %w", err)
	}
	return atomicfile.Remove(m.From, 0)
}
