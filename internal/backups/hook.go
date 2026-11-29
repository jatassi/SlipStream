package backups

import (
	"context"
	"errors"
	"path/filepath"

	"github.com/jatassi/slipstream/internal/backups/archive"
	"github.com/jatassi/slipstream/internal/secret"
	"github.com/jatassi/slipstream/internal/storage"
)

// HookError is the update Backup's failure, before a migration or at the
// first start of a newer version: nothing migrated, so the previous binary
// still opens library.db. node.ExitCode maps it to BackupFailed
// (7). Space is set when the cause is room, so the CLI adds its hint
// without reading the words.
type HookError struct {
	Space *SpaceError
	Err   error
}

func (e *HookError) Error() string { return "back up library.db: " + e.Err.Error() }

func (e *HookError) Unwrap() error { return e.Err }

// BeforeMigrating is the storage.PreMigrationHook every open of a live
// library.db runs. storage calls it only when the file holds an applied
// migration and a migration is pending. It verifies library.key against
// the secret set's check row, so a foreign key refuses with
// LibraryRefused (5) before anything is written, then takes an update
// Backup and lists it before it returns, so a crash after the migration
// leaves it for a rollback. phase is true while the Backup runs.
func BeforeMigrating(e *Engine, phase func(backingUp bool)) storage.PreMigrationHook {
	return func(ctx context.Context, u *storage.Unmigrated, _ storage.Plan) error {
		_, err := e.takeUpdate(ctx, u, phase)
		return err
	}
}

// KeyCheckOnly is a trial's hook, whose update Backup ForUpdate already
// took: BeforeMigrating's key check without a Backup.
func KeyCheckOnly(e *Engine) storage.PreMigrationHook {
	return func(ctx context.Context, u *storage.Unmigrated, _ storage.Plan) error {
		_, err := e.verifyKey(ctx, u)
		return err
	}
}

// takeUpdate verifies library.key, then takes an update Backup of u and
// lists it before it returns. Every failure after the key check is a
// *HookError.
func (e *Engine) takeUpdate(ctx context.Context, u *storage.Unmigrated, phase func(backingUp bool)) (Entry, error) {
	keys, err := e.verifyKey(ctx, u)
	if err != nil {
		return Entry{}, err
	}
	if _, err := e.Vault(keys); err != nil {
		return Entry{}, &HookError{Err: err}
	}
	phase(true)
	defer phase(false)
	entry, err := e.take(ctx, u, request{Trigger: archive.Update})
	if err != nil {
		space, _ := errors.AsType[*SpaceError](err)
		return Entry{}, &HookError{Space: space, Err: err}
	}
	return entry, nil
}

// verifyKey checks library.key against u's secret check row, so a foreign
// key refuses with LibraryRefused (5) before anything is written.
func (e *Engine) verifyKey(ctx context.Context, u *storage.Unmigrated) (*secret.Keys, error) {
	check, ok, err := u.SecretCheck(ctx)
	if err != nil {
		return nil, err
	}
	return secret.Verify(filepath.Join(e.cfg.Dir, secret.KeyFile), check, ok)
}
