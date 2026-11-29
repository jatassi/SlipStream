package updates

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/sys/unix"

	"github.com/jatassi/slipstream/internal/buildinfo"
	"github.com/jatassi/slipstream/internal/lifecycle"
	"github.com/jatassi/slipstream/internal/semver"
)

func swapIn(m lifecycle.Move, want semver.Version, _ time.Duration, before func(string) error) error {
	if isBundle(m.To) {
		return swapInBundle(m, want, before)
	}
	return swapInFile(m, before)
}

func putBack(m lifecycle.Move, want semver.Version, _ time.Duration, before func(string) error) error {
	if isBundle(m.To) {
		return putBackBundle(m, want, before)
	}
	return putBackFile(m, before)
}

func isBundle(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && info.IsDir()
}

// swapInBundle renames the staged bundle to To.old, then exchanges it with
// To while the bundle at To.old carries want, so every stop point is
// decided by that stamp.
func swapInBundle(m lifecycle.Move, want semver.Version, before func(string) error) error {
	old := m.To + oldSuffix
	staged, err := present(m.From)
	if err != nil {
		return err
	}
	kept, err := present(old)
	if err != nil {
		return err
	}
	if staged && !kept {
		if err := before("rename-old"); err != nil {
			return err
		}
		if err := os.Rename(m.From, old); err != nil {
			return fmt.Errorf("rename the new bundle aside: %w", err)
		}
	}
	return exchangeIn(old, m.To, want, before)
}

// putBackBundle exchanges the bundle at To.old back in while it carries
// want, then moves the other one to To.new.
func putBackBundle(m lifecycle.Move, want semver.Version, before func(string) error) error {
	kept, err := present(m.From)
	if err != nil || !kept {
		return err
	}
	if err := exchangeIn(m.From, m.To, want, before); err != nil {
		return err
	}
	if err := before("rename-old"); err != nil {
		return err
	}
	if err := os.Rename(m.From, m.To+newSuffix); err != nil {
		return fmt.Errorf("rename the other bundle aside: %w", err)
	}
	return nil
}

func exchangeIn(old, live string, want semver.Version, before func(string) error) error {
	ok, err := stamped(old, want)
	if err != nil || !ok {
		return err
	}
	if err := before("exchange"); err != nil {
		return err
	}
	if err := unix.RenamexNp(old, live, unix.RENAME_SWAP); err != nil {
		return fmt.Errorf("exchange %s with %s: %w", old, live, err)
	}
	return nil
}

// stamped is whether the bundle's slipstream binary is want's release.
func stamped(bundle string, want semver.Version) (bool, error) {
	s, err := buildinfo.ReadFile(filepath.Join(bundle, "Contents", "MacOS", "slipstream"))
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, buildinfo.ErrUnstamped) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("read the bundle's version: %w", err)
	}
	v, ok := semver.Release(s.Version)
	return ok && v.Compare(want) == 0, nil
}
