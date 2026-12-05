package converting

import (
	"context"
	"errors"
	"io/fs"
	"slices"
	"strings"
)

// The scratch folder's layout: source copies under in/, outputs and their
// .part names under out/, adjustments' work folders under work/, test
// clips under clips/. The Transfer receiver
// stages under .transfers/, which the holder never touches.
const (
	inDir    = "in"
	outDir   = "out"
	workDir  = "work"
	clipsDir = "clips"
)

// sweep deletes every file under in/ and out/ whose name keep doesn't
// list, nor the .part of one it does, and every folder under work/ keep
// doesn't list.
func (h *Holder) sweep(ctx context.Context, keep []string) {
	disk, style := h.cfg.Disk, h.cfg.Disk.Host().Style
	for _, dir := range []string{inDir, outDir, workDir} {
		folder := style.Join(h.cfg.Scratch(), dir)
		entries, err := disk.ReadDir(ctx, folder)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			h.cfg.Log.Warn("list the scratch folder", "folder", folder, "err", err.Error())
			continue
		}
		for _, e := range entries {
			name := dir + "/" + e.Name
			whole, _ := strings.CutSuffix(name, partSuffix)
			if e.Dir != (dir == workDir) || slices.Contains(keep, whole) {
				continue
			}
			remove := disk.Remove
			if e.Dir {
				remove = disk.RemoveAll
			}
			if err := remove(ctx, style.Join(folder, e.Name)); err != nil && !errors.Is(err, fs.ErrNotExist) {
				h.cfg.Log.Warn("delete a scratch file no Conversion needs", "file", name, "err", err.Error())
			}
		}
	}
}
