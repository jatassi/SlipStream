package node

import (
	"github.com/jatassi/slipstream/internal/backups"
	"github.com/jatassi/slipstream/internal/housekeeping"
	"github.com/jatassi/slipstream/internal/imports"
	"github.com/jatassi/slipstream/internal/metadata"
	"github.com/jatassi/slipstream/internal/tasks"
	"github.com/jatassi/slipstream/internal/updates"
)

// catalog is the built-in tasks in window order. Install update goes
// first, so the night's other work runs on the version it installs, then
// the Backup, so the rest runs on a library already backed up.
func catalog(h housekeeping.Config, r metadata.RefreshConfig, im *imports.Imports, b *backups.Backups, u *updates.Updates) []tasks.Task {
	return []tasks.Task{
		u.InstallTask(),
		b.Task(),
		metadata.RefreshTask(r),
		im.Task(),
		housekeeping.Task(h),
		u.CheckTask(),
	}
}
