package updates

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/jatassi/slipstream/internal/atomicfile"
	"github.com/jatassi/slipstream/internal/lifecycle"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/updates/internal/db"
)

// Pass ends a run whose start-up check passed on the Controller. state.json
// comes first: the resume reads it before library.db opens, so a crash
// after it answers Passed and never rolls the version back. Each step is
// idempotent, so a Passed start runs Pass again.
func (u *Updates) Pass(ctx context.Context, rec *lifecycle.Update) error {
	if _, _, err := lifecycle.UpdateStep(rec.Stage, lifecycle.Passed); err != nil {
		return err
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	if err := u.cfg.State.Passed(rec, true); err != nil {
		return err
	}
	if err := u.passWrite(ctx, rec); err != nil {
		return err
	}
	if err := u.cfg.Dir.Finish(); err != nil {
		return err
	}
	u.cfg.Gate.Release(ctx, rec.ID)
	err := u.cfg.Previous(ctx)
	if err == nil {
		err = cacheOld(u.cfg.Cache, rec.Moves, u.cfg.Timings.WindowsRetry)
	}
	if err != nil {
		u.cfg.Log.Warn("SlipStream couldn't keep the previous version's files for a rollback", "err", err.Error())
	}
	return nil
}

// cacheOld moves each file the swap set aside into the cache, where a
// manual rollback finds the version it goes back to, and deletes it and
// the emptied staging folder.
func cacheOld(c Cache, moves []lifecycle.Move, retry time.Duration) error {
	var errs []error
	for _, m := range moves {
		staging := filepath.Dir(m.From)
		errs = append(errs, atomicfile.Retried(retry, func() error { return os.RemoveAll(staging) }))
		old := m.To + oldSuffix
		blob, err := blobOf(old)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err == nil {
			err = c.Adopt(old, blob)
		}
		if err == nil {
			err = atomicfile.Remove(old, retry)
		}
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}

func blobOf(path string) (Blob, error) {
	f, err := os.Open(path) //nolint:gosec // a program file the swap set aside
	if err != nil {
		return Blob{}, fmt.Errorf("read %s: %w", path, err)
	}
	defer func() { _ = f.Close() }()
	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil {
		return Blob{}, fmt.Errorf("hash %s: %w", path, err)
	}
	return Blob{SHA256: hex.EncodeToString(h.Sum(nil)), Size: n}, nil
}

// passWrite records the run as passed and Update installed once, and
// clears a skip of the version the Admin installed anyway.
func (u *Updates) passWrite(ctx context.Context, rec *lifecycle.Update) error {
	now := storage.FromTime(u.cfg.Clock())
	err := u.cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		q := db.New(tx)
		inserted, err := q.InsertRun(ctx, db.InsertRunParams{
			ID: db.RunID(rec.ID), FromVersion: rec.From, ToVersion: rec.To, Cause: string(rec.Cause),
			StartedAt: storage.FromTime(rec.At[lifecycle.Quiescing]), EndedAt: now, Outcome: "passed", TimedOut: rec.TimedOut, Backup: nonEmpty(rec.Backup),
		})
		if err != nil || inserted == 0 {
			return err
		}
		if err := q.ClearSkip(ctx, rec.To); err != nil {
			return err
		}
		return InstalledRow.Record(ctx, tx, u.cfg.History, InstalledFacts{From: rec.From, To: rec.To, At: now.Time(), Run: rec.ID})
	})
	if err != nil {
		return fmt.Errorf("record the update to %s: %w", rec.To, err)
	}
	return nil
}

func nonEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
