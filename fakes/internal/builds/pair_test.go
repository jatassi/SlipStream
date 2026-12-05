package builds

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestPruneDropsEntriesUnusedForAWeek(t *testing.T) {
	root := t.TempDir()
	now := time.Now()
	for name, used := range map[string]time.Time{"old": now.Add(-8 * 24 * time.Hour), "recent": now.Add(-6 * 24 * time.Hour)} {
		dir := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Join(dir, From), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(dir, used, used); err != nil {
			t.Fatal(err)
		}
	}
	prune(root, now)
	if _, err := os.Stat(filepath.Join(root, "old")); !os.IsNotExist(err) {
		t.Errorf("the entry unused for 8 days stays (%v)", err)
	}
	if _, err := os.Stat(filepath.Join(root, "recent")); err != nil {
		t.Errorf("the entry used 6 days ago went: %v", err)
	}
}
