package updates

import (
	"context"
	"path/filepath"

	"github.com/jatassi/slipstream/internal/semver"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/storing"
	"github.com/jatassi/slipstream/internal/updates/internal/db"
)

// preflight checks that the program folder's volume holds the staged
// files and the Backups folder's holds the update Backup, both together
// on one volume. A shortfall is stored, so its Health item and the lead
// stand across a restart, and a fit clears it.
func (u *Updates) preflight(ctx context.Context, v semver.Version, root string, staged int64) error {
	folder := root
	if kinds[u.cfg.Install].Replaces != Files {
		folder = filepath.Dir(root)
	}
	backup, err := u.cfg.Estimate(ctx)
	if err != nil {
		return err
	}
	program, err := u.cfg.Volume(ctx, folder)
	if err != nil {
		return err
	}
	backups, err := u.cfg.Volume(ctx, u.cfg.BackupsFolder)
	if err != nil {
		return err
	}
	short, at := shortfall(space{program, folder, staged}, space{backups, u.cfg.BackupsFolder, backup})
	if err := u.write(ctx, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		q := db.New(tx)
		if short == 0 {
			return q.ClearSpace(ctx)
		}
		version := v.String()
		return q.SetSpace(ctx, db.SetSpaceParams{Version: &version, Short: &short, Folder: &at, At: u.now()})
	}); err != nil {
		return err
	}
	if short > 0 {
		return errShort
	}
	return nil
}

type space struct {
	volume storing.Volume
	folder string
	need   int64
}

// shortfall is the bytes to free and the folder whose volume lacks them.
// The Backups folder is named when one volume holds both.
func shortfall(program, backups space) (short int64, folder string) {
	if program.volume.ID == backups.volume.ID {
		if need := program.need + backups.need; need > backups.volume.Free {
			return need - backups.volume.Free, backups.folder
		}
		return 0, ""
	}
	for _, s := range []space{program, backups} {
		if s.need > s.volume.Free {
			return s.need - s.volume.Free, s.folder
		}
	}
	return 0, ""
}
