package backups

import (
	"context"
	"fmt"
	"slices"

	"github.com/jatassi/slipstream/internal/backups/archive"
	"github.com/jatassi/slipstream/internal/lifecycle"
	"github.com/jatassi/slipstream/internal/storage"
)

// ForUpdate takes an update trial's Backup of the library at libraryDB
// through its own unmigrated open, whatever the plan (R3), and answers its
// name. A foreign library.key refuses with LibraryRefused (5) first, and
// every later failure is a *HookError (7), with Space set when the
// Backups folder is full.
func ForUpdate(ctx context.Context, e *Engine, libraryDB string, t storage.Timings, phase func(backingUp bool)) (string, error) {
	var entry Entry
	err := storage.WithUnmigrated[storage.Library](ctx, libraryDB, t, func(ctx context.Context, u *storage.Unmigrated) error {
		var err error
		entry, err = e.takeUpdate(ctx, u, phase)
		return err
	})
	return entry.Name.String(), err
}

// StageRollback stages the update Backup named name for an automatic
// rollback: no before-restore Backup, no candidate open, no vault merge.
// Its passphrase is the generation it was taken with, from backup.key,
// which the library's own key unlocks.
func StageRollback(ctx context.Context, e *Engine, libraryDB, name string, t storage.Timings) (*Staged, error) {
	err := storage.WithUnmigrated[storage.Library](ctx, libraryDB, t, func(ctx context.Context, u *storage.Unmigrated) error {
		keys, err := e.verifyKey(ctx, u)
		if err != nil {
			return err
		}
		_, err = e.Vault(keys)
		return err
	})
	if err != nil {
		return nil, err
	}
	listed := e.cfg.Index.Read().Backups
	i := slices.IndexFunc(listed, func(b Entry) bool { return b.Name.String() == name && b.State == Verified })
	if i < 0 {
		return nil, fmt.Errorf("the update Backup %s isn't listed", name)
	}
	entry := listed[i]
	pass, ok := e.opened().Passphrase(entry.Generation)
	if !ok {
		return nil, fmt.Errorf("backup.key holds no passphrase for the update Backup %s", name)
	}
	s := &Stager{Engine: e, Storage: t, Log: e.cfg.Log}
	return s.Stage(ctx, e.path(entry.Name), pass, false, lifecycle.AutomaticRollback)
}

// Backup is the staged archive's facts for a restore record.
func (st *Staged) Backup() lifecycle.Backup {
	m := st.opened.Manifest()
	return lifecycle.Backup{Name: archive.NameOf(m).String(), TakenAt: m.TakenAt, Version: m.Version, ControllerKey: m.ControllerKey}
}
