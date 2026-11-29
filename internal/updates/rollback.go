package updates

import "github.com/jatassi/slipstream/internal/lifecycle"

type RolledBack struct{ lifecycle.RolledBack }

// RolledBackOf turns a run's record into its rollback: To is From, the
// moves are put-backs of the run's moves in reverse. space is set only
// for backup_failed with a full Backups folder.
func RolledBackOf(lifecycle.Update, lifecycle.RollbackReason, *lifecycle.Shortfall) RolledBack {
	return RolledBack{}
}

// Restore is the rollback's restore record, cause automatic_rollback or
// manual_rollback.
func (rb RolledBack) Restore(lifecycle.Backup) *lifecycle.Restore { return nil }
