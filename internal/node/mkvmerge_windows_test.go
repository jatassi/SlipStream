package node

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestANodeFindsMKVMergeOnPathElseWhereMKVToolNixInstalls(t *testing.T) {
	onPath, programFiles := t.TempDir(), t.TempDir()
	write := func(path string) string {
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("mkvmerge"), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	t.Setenv("ProgramFiles", programFiles)
	t.Setenv("PATH", onPath)
	if got := installedMKVMerge(); got != "" {
		t.Errorf("with no mkvmerge installed, found %q", got)
	}
	installed := write(filepath.Join(programFiles, "MKVToolNix", "mkvmerge.exe"))
	if got := installedMKVMerge(); got != installed {
		t.Errorf("with MKVToolNix installed, found %q, want %q", got, installed)
	}
	path := write(filepath.Join(onPath, "mkvmerge.exe"))
	if got := installedMKVMerge(); !strings.EqualFold(got, path) {
		t.Errorf("with mkvmerge on PATH too, found %q, want %q", got, path)
	}
}
