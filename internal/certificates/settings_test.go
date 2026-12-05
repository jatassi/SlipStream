package certificates_test

import (
	"slices"
	"testing"

	"github.com/jatassi/slipstream/internal/certificates"
	"github.com/jatassi/slipstream/internal/tasks"
)

// TestASettingsChangeRunsAgainAfterARunUnderWay: a change asks for the
// certificate's unit by name, which the scheduler queues behind a run
// under way instead of refusing it as already running.
func TestASettingsChangeRunsAgainAfterARunUnderWay(t *testing.T) {
	w := newWorld(t, nil, "https://acme.example/dir")
	units, err := w.certs.Task().Units(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	w.setName("slipstream.example.com")
	if st := w.tasks.last; st.Task != certificates.TaskID || len(units) != 1 || !slices.Equal(st.Units, []tasks.UnitKey{units[0].Key}) {
		t.Fatalf("the change started %s naming %v, want %s naming its unit %v", st.Task, st.Units, certificates.TaskID, units)
	}
}
