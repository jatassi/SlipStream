package conversions

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jatassi/slipstream/internal/conversions/internal/db"
	"github.com/jatassi/slipstream/internal/converting"
	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/media"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/storing"
	"github.com/jatassi/slipstream/internal/transfers"
)

// checks probes each checking output on its root's Node, outside any
// Write, and applies each verdict in a Write of its own. A probe that
// fails is tried again after Timings.Landing, at retry.
func (c *Conversions) checks(ctx context.Context) (moved []ID, retry time.Time, err error) {
	var rows []Row
	err = c.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[storage.Library]) error {
		raws, err := db.New(r).ListChecking(ctx)
		for _, raw := range raws {
			row, err := rowOf(raw)
			if err != nil {
				return err
			}
			rows = append(rows, row)
		}
		return err
	})
	if err != nil {
		return nil, time.Time{}, fmt.Errorf("read the outputs to check: %w", err)
	}
	now := c.cfg.Clock()
	for _, row := range rows {
		c.rec.mu.Lock()
		at, waits := c.rec.retry[row.ID]
		c.rec.mu.Unlock()
		if waits && at.After(now) {
			retry = earliest(retry, at)
			continue
		}
		checked, err := c.check(ctx, row)
		if err != nil {
			return moved, retry, err
		}
		c.rec.mu.Lock()
		if checked {
			delete(c.rec.retry, row.ID)
		} else {
			c.rec.retry[row.ID] = now.Add(c.cfg.Timings.Landing)
			retry = earliest(retry, c.rec.retry[row.ID])
		}
		c.rec.mu.Unlock()
		if checked {
			moved = append(moved, row.ID)
		}
	}
	return moved, retry, nil
}

func earliest(a, b time.Time) time.Time {
	if a.IsZero() || b.Before(a) {
		return b
	}
	return a
}

// check probes row's output and applies its verdict, false when the
// probe couldn't run, such as while the root's Node is away, or while
// the original an adjustment replaces is in use.
func (c *Conversions) check(ctx context.Context, row Row) (bool, error) {
	var src files.Located
	var a aim
	var rel storing.Rel
	var busy bool
	err := c.cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		m, err := c.moveOf(ctx, tx, row.ID)
		if err != nil {
			return err
		}
		if src, err = m.source(ctx); err != nil {
			return err
		}
		if a, err = m.aim(ctx); err != nil {
			return err
		}
		if busy, err = c.inUse(ctx, tx, a, src); err != nil || busy {
			return err
		}
		if src.Node == *row.Node {
			rel = holdingRel(row.ID, row.Attempt, a.ext())
			return nil
		}
		id, err := m.outputTransfer(ctx, 0)
		rel = transfers.StagedRel(id, 0)
		return err
	})
	if err != nil || busy {
		return false, err
	}
	out, err := c.cfg.Probes.ProbeIn(ctx, src.Node, src.Root.UUID, rel)
	var unreadable *media.UnreadableError
	switch {
	case errors.As(err, &unreadable):
	case err != nil:
		c.cfg.Log.Info("check a made file later", "conversion", row.ID, "err", err)
		return false, nil //nolint:nilerr // a probe that couldn't run is tried again after Timings.Landing
	}
	code := CodeStreams
	if unreadable == nil {
		code = verdict(a, src, out, c.cfg.Run.LengthTolerance)
	}
	err = c.cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		if busy, err = c.inUse(ctx, tx, a, src); err != nil || busy {
			return err
		}
		return c.advance(ctx, tx, row.ID, Event{
			On: Checked, Verdict: Verdict{Code: code, Class: faults[code].Class}, Probe: &out, Basis: Basis{Stage: row.Stage, Attempt: row.Attempt},
		})
	})
	return !busy, err
}

// inUse is whether src, which a's output replaces, is played, sent or
// written beside now.
func (c *Conversions) inUse(ctx context.Context, r storage.Reader[storage.Library], a aim, src files.Located) (bool, error) {
	if !a.replaces() {
		return false, nil
	}
	b, err := c.cfg.Busy(ctx, r, src.ID)
	if err != nil {
		return false, fmt.Errorf("read what uses the original: %w", err)
	}
	return b.Any(), nil
}

// verdict is the root-side check of out, made from src for a: a length
// within tol is a run fault's to miss, and the rest is a's. "" passes.
func verdict(a aim, src files.Located, out media.Record, tol converting.Tolerance) Code {
	diff := out.Duration - src.Media.Duration
	if diff < 0 {
		diff = -diff
	}
	if diff > tol.Of(src.Media.Duration) {
		return CodeShortOutput
	}
	return a.verdict(src, out)
}
