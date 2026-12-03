package lifecycle_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jatassi/slipstream/internal/lifecycle"
)

// TestEveryReleasedRecordDecodes reads every record a released binary
// wrote, one per row of the update's stage table and one per stage of
// each handover half, so this binary never refuses a record an older or
// newer one of the same format leaves.
func TestEveryReleasedRecordDecodes(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join("testdata", "releases", "*", "*.json"))
	if err != nil || len(paths) == 0 {
		t.Fatalf("released records %v, %v", paths, err)
	}
	read := map[string]bool{}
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
			name := recordName(op)
			read[name] = true
			if !strings.HasPrefix(filepath.Base(path), name) {
				t.Fatalf("read a %s", name)
			}
		})
	}
	for _, name := range handoverStages() {
		if !read[name] {
			t.Errorf("no released record of %s", name)
		}
	}
}

// handoverStages is the record name of every stage of both halves.
func handoverStages() []string {
	var names []string
	for _, r := range lifecycle.SendRows() {
		names = append(names, "handover-send-"+string(r.From))
	}
	for _, r := range lifecycle.ReceiveRows() {
		names = append(names, "handover-receive-"+string(r.From))
	}
	return names
}

// recordName is the start of a released record's file name: its op, and
// a handover's half and stage.
func recordName(op lifecycle.Op) string {
	switch op := op.(type) {
	case *lifecycle.Restore:
		return "restore"
	case *lifecycle.Update:
		return "update"
	case *lifecycle.Wipe:
		return "wipe"
	case *lifecycle.Handover:
		if op.Send != nil {
			return "handover-send-" + string(op.Send.Stage)
		}
		return "handover-receive-" + string(op.Receive.Stage)
	}
	return ""
}
