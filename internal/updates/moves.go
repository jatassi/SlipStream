package updates

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/jatassi/slipstream/internal/atomicfile"
	"github.com/jatassi/slipstream/internal/lifecycle"
	"github.com/jatassi/slipstream/internal/semver"
)

const (
	oldSuffix = ".old"
	// newSuffix is where a put-back moves a file it can't replace in place.
	newSuffix = ".new"
)

// ProgramPath is the program file or bundle path the running image exe
// belongs to: exe itself, or To for the copy a swap or put-back keeps at
// To.old, which the trampoline or a person may start. A restart then
// starts the binary at the path, never the copy beside it.
func ProgramPath(exe string) string {
	if path, ok := strings.CutSuffix(exe, oldSuffix); ok {
		return path
	}
	bundle := filepath.Dir(filepath.Dir(filepath.Dir(exe)))
	if root, ok := strings.CutSuffix(bundle, ".app"+oldSuffix); ok {
		return filepath.Join(root+".app", strings.TrimPrefix(exe, bundle))
	}
	return exe
}

// SwapFiles deletes every To.old and To.new beside a move while the record
// is still at quiescing, then advances to swapping with every move, applies
// each (Done after each), then advances to swapped, asking
// lifecycle.UpdateStep before each write. It leaves s.Record as it wrote it
// last. before sees each record write and file primitive first, and an
// error from it stops there, as a crash would.
func SwapFiles(_ context.Context, d lifecycle.Dir, s Swap, before func(UpdateStep) error) error {
	for _, m := range s.Moves {
		for _, aside := range []string{m.To + oldSuffix, m.To + newSuffix} {
			if err := atomicfile.Retried(d.Retry, func() error { return os.RemoveAll(aside) }); err != nil {
				return fmt.Errorf("delete %s: %w", aside, err)
			}
		}
	}
	rec := s.Record
	rec.Moves = slices.Clone(s.Moves)
	if err := advanceUpdate(d, rec, lifecycle.Quiesced, before); err != nil {
		return err
	}
	for i := range rec.Moves {
		m := rec.Moves[i]
		if err := swapIn(m, s.Want, d.Retry, func(p string) error {
			return before(UpdateStep{Stage: rec.Stage, Move: i, Primitive: p})
		}); err != nil {
			return fmt.Errorf("move %s to %s: %w", m.From, m.To, err)
		}
		if err := atomicfile.SyncDir(filepath.Dir(m.To)); err != nil {
			return err
		}
		rec.Moves[i].Done = true
		if err := advanceUpdate(d, rec, lifecycle.Moved, before); err != nil {
			return err
		}
	}
	return advanceUpdate(d, rec, lifecycle.AllMoved, before)
}

func advanceUpdate(d lifecycle.Dir, u *lifecycle.Update, on lifecycle.UpdateEvent, before func(UpdateStep) error) error {
	to, _, err := lifecycle.UpdateStep(u.Stage, on)
	if err != nil {
		return err
	}
	if err := before(UpdateStep{Stage: to, Move: -1}); err != nil {
		return err
	}
	if to != u.Stage {
		if u.At == nil {
			u.At = map[lifecycle.UpdateStage]time.Time{}
		}
		u.At[to] = time.Now()
		u.Stage = to
	}
	return d.Advance(u)
}

// PutBack applies the put-backs in rb.RolledBack that aren't Done, writing
// Done after each, and leaves the record otherwise as it is. want is the
// version being put back, which a bundle at .old must carry to be
// exchanged in. before sees each record write and file primitive first.
func PutBack(_ context.Context, d lifecycle.Dir, rb *lifecycle.Restore, want semver.Version, before func(UpdateStep) error) error {
	moves := rb.RolledBack.Moves
	for i, m := range moves {
		if m.Done {
			continue
		}
		if err := putBack(m, want, d.Retry, func(p string) error {
			return before(UpdateStep{Move: i, Primitive: p})
		}); err != nil {
			return fmt.Errorf("put %s back at %s: %w", m.From, m.To, err)
		}
		if err := atomicfile.SyncDir(filepath.Dir(m.To)); err != nil {
			return err
		}
		moves[i].Done = true
		if err := before(UpdateStep{Move: -1}); err != nil {
			return err
		}
		if err := d.Advance(rb); err != nil {
			return err
		}
	}
	return nil
}

// present is whether path exists. A stat that fails for another reason is
// an error, so no verb guesses which half of itself ran.
func present(path string) (bool, error) {
	_, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("look for %s: %w", path, err)
	}
	return true, nil
}
