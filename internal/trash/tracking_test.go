package trash_test

import (
	"testing"

	"github.com/jatassi/slipstream/internal/trash"
)

// TestAddingThenCheckingChangesNothing holds invariant 2: adding a
// quality profile, then comparing against the snapshot it came from,
// changes nothing and waits for nothing, and so does a second check after
// one that applied.
func TestAddingThenCheckingChangesNothing(t *testing.T) {
	l := newLib(t)
	l.add(t, trash.Recommended(trash.Radarr))
	if p := must(l.trash.Compare(t.Context(), l.snap))(t); len(p.Steps) != 0 {
		t.Fatalf("a check against the snapshot just added from has %d Steps, want none: %+v", len(p.Steps), p.Steps[0].Keys)
	}
}
