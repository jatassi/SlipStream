package trash

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"testing"
)

// TestTheCompareNeverChangesAnEditedField holds invariant 1 over
// generated (B, L, T): each field's Outcome is its row of the table, a
// field whose live value differs from Base keeps it, an upstream change
// to an unedited field applies unless a rule holds it, and a format with
// a conflict waits whole.
func TestTheCompareNeverChangesAnEditedField(t *testing.T) {
	values := []json.RawMessage{nil, json.RawMessage(`1`), json.RawMessage(`2`), json.RawMessage(`3`)}
	rng := rand.New(rand.NewPCG(53, 178)) //nolint:gosec // seeded on purpose so the test replays
	for run := range 2000 {
		b, l, th := Fields{}, Fields{}, Fields{}
		for f := range rng.IntN(6) + 1 {
			field := Field(fmt.Sprintf("f%d", f))
			for _, fs := range []Fields{b, l, th} {
				set(fs, field, values[rng.IntN(len(values))])
			}
		}
		kind := []Kind{FormatKind, TargetKind, NamingKind}[run%3]
		m := compare(b, l, th, rules{kind: kind})
		conflict := false
		for f := range union(b, l, th) {
			conflict = conflict || Merge(b[f], l[f], th[f]) == Conflict
		}
		for f := range union(b, l, th) {
			if wrong := fieldWrong(m, kind, conflict, f, b[f], l[f], th[f]); wrong != "" {
				t.Fatalf("run %d: %s with B %s L %s T %s %s", run, f, b[f], l[f], th[f], wrong)
			}
		}
	}
}

// fieldWrong is how the compare m broke invariant 1 at field f, "" when
// it held.
func fieldWrong(m merged, kind Kind, conflict bool, f Field, b, l, th json.RawMessage) string {
	o := Merge(b, l, th)
	row := map[Outcome]bool{
		Unchanged:   jsonEqual(th, b) && jsonEqual(l, b),
		ChangedHere: jsonEqual(th, b) && !jsonEqual(l, b),
		Upstream:    !jsonEqual(th, b) && jsonEqual(l, b),
		Agreed:      !jsonEqual(th, b) && !jsonEqual(l, b) && jsonEqual(l, th),
		Conflict:    !jsonEqual(th, b) && !jsonEqual(l, b) && !jsonEqual(l, th),
	}
	held := kind == NamingKind || kind == FormatKind && conflict
	waits := waiting(m, f)
	switch {
	case !row[o]:
		return fmt.Sprintf("is outcome %d, against its row", o)
	case !jsonEqual(l, b) && !jsonEqual(m.live[f], l):
		return "was edited here and changed to " + string(m.live[f])
	case o == Upstream && !held && (!jsonEqual(m.live[f], th) || !jsonEqual(m.base[f], th) || waits):
		return "didn't take the upstream change"
	case o == Upstream && held && (!jsonEqual(m.live[f], l) || !waits):
		return "applied a held change or doesn't wait"
	case o == Agreed && (!jsonEqual(m.base[f], th) || waits):
		return "agreed and left Base"
	case o == Conflict && (!jsonEqual(m.base[f], b) || !waits):
		return "is a conflict that moved Base or doesn't wait"
	case (o == Unchanged || o == ChangedHere) && (waits || !jsonEqual(m.base[f], b)):
		return "had no upstream change and waits or moved Base"
	}
	return ""
}

func waiting(m merged, f Field) bool {
	for _, r := range m.waiting {
		if r.Field == f {
			return true
		}
	}
	return false
}
