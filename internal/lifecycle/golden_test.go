package lifecycle_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jatassi/slipstream/internal/lifecycle"
)

// TestEveryReleasedRecordDecodes reads every record a released binary
// wrote, one per row of the update's stage table, so this binary never
// refuses a record an older or newer one of the same format leaves.
func TestEveryReleasedRecordDecodes(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join("testdata", "releases", "*", "*.json"))
	if err != nil || len(paths) == 0 {
		t.Fatalf("released records %v, %v", paths, err)
	}
	for _, path := range paths {
		t.Run(filepath.Join(filepath.Base(filepath.Dir(path)), filepath.Base(path)), func(t *testing.T) {
			b, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			d := lifecycle.Dir{Path: t.TempDir()}
			write(t, d.Path, lifecycle.FileName, string(b))
			op, ok, err := d.Read()
			if !ok || err != nil {
				t.Fatalf("read = %v, %v", ok, err)
			}
			var name string
			switch op.(type) {
			case *lifecycle.Restore:
				name = "restore"
			case *lifecycle.Update:
				name = "update"
			case *lifecycle.Wipe:
				name = "wipe"
			}
			if !strings.HasPrefix(filepath.Base(path), name) {
				t.Fatalf("read a %s", name)
			}
		})
	}
}
