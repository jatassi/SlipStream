package files_test

import (
	"context"
	"io/fs"
	"path/filepath"
	"sync"
	"testing"

	"golang.org/x/sys/windows"

	"github.com/jatassi/slipstream/internal/contenttype/contenttypetest"
	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/release"
	"github.com/jatassi/slipstream/internal/roots/rootstest"
	"github.com/jatassi/slipstream/internal/storing"
)

// inUseDisk is a storing.Disk that refuses to remove held, as Windows
// refuses while a Media Server holds the file open.
type inUseDisk struct {
	storing.Disk
	mu       sync.Mutex
	held     string
	refusals int
}

func (d *inUseDisk) Remove(ctx context.Context, path string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.held != "" && filepath.Clean(path) == d.held {
		d.refusals++
		return &fs.PathError{Op: "remove", Path: path, Err: windows.ERROR_SHARING_VIOLATION}
	}
	return d.Disk.Remove(ctx, path) //nolint:wrapcheck // the OS's own error, as a Disk answers it
}

func (d *inUseDisk) hold(path string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.held = filepath.Clean(path)
}

func (d *inUseDisk) refused() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.refusals
}

func TestASwapWaitsInHoldingWhileTheOriginalIsHeld(t *testing.T) {
	s := newSwapping(t, false)
	onOS, err := storing.NewOSDisk(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	disk := &inUseDisk{Disk: onOS}
	s.svc = s.on(files.NoGrabs{}, rootstest.HeldOn(t, s.lib, s.root.Node, rootstest.On{Disk: disk}, contenttypetest.ID))
	original := s.downloadProbed(t, s.svc, s.tree, 0, release.WEBDL2160p, "original", heard("en", "fr"))
	s.settle(t, s.svc)
	named := s.cellAt(t, s.svc, s.tree, s.uhd.ID).File.Path
	disk.hold(filepath.Join(s.root.Path, filepath.FromSlash(named)))

	holding := adjustedHolding()
	adjusted := s.adjust(t, original, holding, heard("en"), files.Stepped{Target: s.uhd.ID, Version: 1}).File
	if adjusted.Path != named {
		t.Fatalf("the adjusted file is named %q, want the original's name %q", adjusted.Path, named)
	}
	s.runUntil(t, s.svc, "the disk queue tries the held original again", func() bool { return disk.refused() >= 2 })
	held := s.onDisk(t)
	if held[named] != "original" || held[holding] != "adjusted" {
		t.Fatalf("while the original is held the root holds %v, want the original at %q and the adjusted file in holding", held, named)
	}

	disk.hold("")
	s.settle(t, s.svc)
	if after := s.onDisk(t); after[named] != "adjusted" || len(after) != 1 {
		t.Fatalf("once the original is free the root holds %v, want the adjusted file alone at %q", after, named)
	}
}
