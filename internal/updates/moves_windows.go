package updates

import (
	"time"

	"github.com/jatassi/slipstream/internal/atomicfile"
	"github.com/jatassi/slipstream/internal/lifecycle"
	"github.com/jatassi/slipstream/internal/semver"
)

// swapIn renames To to To.old, then From to To. A running file can be
// renamed but not replaced, which is how a Node swaps its own executable.
// To.old existing is this move's own first half, and From missing is the
// move done.
func swapIn(m lifecycle.Move, _ semver.Version, retry time.Duration, before func(string) error) error {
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
		if err := before("rename-aside"); err != nil {
			return err
		}
		if err := atomicfile.Rename(m.To, old, retry); err != nil {
			return err
		}
	}
	if err := before("rename-in"); err != nil {
		return err
	}
	return atomicfile.Rename(m.From, m.To, retry)
}

// putBack renames To to To.new, since To may be the running file, then
// To.old to To.
func putBack(m lifecycle.Move, _ semver.Version, retry time.Duration, before func(string) error) error {
	kept, err := present(m.From)
	if err != nil || !kept {
		return err
	}
	live, err := present(m.To)
	if err != nil {
		return err
	}
	if live {
		if err := before("rename-aside"); err != nil {
			return err
		}
		if err := atomicfile.Rename(m.To, m.To+newSuffix, retry); err != nil {
			return err
		}
	}
	if err := before("put-back"); err != nil {
		return err
	}
	return atomicfile.Rename(m.From, m.To, retry)
}
