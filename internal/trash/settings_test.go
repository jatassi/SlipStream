package trash_test

import (
	"encoding/json"
	"errors"
	"slices"
	"testing"

	"github.com/jatassi/slipstream/internal/setting"
	"github.com/jatassi/slipstream/internal/tasks"
	"github.com/jatassi/slipstream/internal/trash"
)

// values is each field's key and value as JSON.
func values(t *testing.T, p setting.Panel) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, f := range must(p.Fields(t.Context()))(t) {
		var v struct {
			Key   string          `json:"key"`
			Value json.RawMessage `json:"value"`
		}
		if err := json.Unmarshal(must(json.Marshal(f))(t), &v); err != nil {
			t.Fatal(err)
		}
		out[v.Key] = string(v.Value)
	}
	return out
}

// TestChangesFromTRaSHGuidesRunsACheckOnceApplying: the settings read
// their defaults, a move to Let me review first runs nothing, a move back to
// Apply automatically runs the check soon, and a key the section lacks or
// a cadence under an hour is refused.
func TestChangesFromTRaSHGuidesRunsACheckOnceApplying(t *testing.T) {
	l := newLib(t)
	p := l.trash.Settings()
	if got := values(t, p); got["trash.take"] != `"apply"` || got["tasks.trash-check.cadence"] != "86400" {
		t.Fatalf("the defaults read %v", got)
	}
	apply := func(patch string) error {
		var pt setting.Patch
		if err := json.Unmarshal([]byte(patch), &pt); err != nil {
			t.Fatal(err)
		}
		return p.Apply(t.Context(), pt)
	}
	if err := apply(`{"trash.take":"review","tasks.trash-check.cadence":21600}`); err != nil {
		t.Fatal(err)
	}
	if got := values(t, p); got["trash.take"] != `"review"` || got["tasks.trash-check.cadence"] != "21600" || len(l.tasks.soon) != 0 {
		t.Fatalf("after the patch the settings read %v and the check ran %v", got, l.tasks.soon)
	}
	if err := apply(`{"trash.take":null}`); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(l.tasks.soon, []tasks.TaskID{trash.TaskID}) {
		t.Fatalf("a move back to Apply automatically ran %v, want the check", l.tasks.soon)
	}
	if err := apply(`{"trash.when":"ask"}`); !errors.As(err, new(*setting.UnknownKeyError)) {
		t.Fatalf("an unknown key = %v, want an UnknownKeyError", err)
	}
	if err := apply(`{"tasks.trash-check.cadence":60}`); !errors.As(err, new(*setting.RangeError)) {
		t.Fatalf("a cadence of a minute = %v, want a RangeError", err)
	}
}
