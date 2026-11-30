package updatesapi

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/jatassi/slipstream/internal/api"
	"github.com/jatassi/slipstream/internal/install"
	"github.com/jatassi/slipstream/internal/lifecycle"
	linkv1 "github.com/jatassi/slipstream/internal/pb/slipstream/link/v1"
	"github.com/jatassi/slipstream/internal/updates"
)

func states(t *testing.T, v api.Variants) []string {
	t.Helper()
	property, variants := v.Variants()
	var out []string
	for _, variant := range variants {
		for f := range reflect.TypeOf(variant).Fields() {
			if f.Tag.Get("json") == property {
				out = append(out, f.Tag.Get("enum"))
			}
		}
	}
	return out
}

func enumOf[T any](t *testing.T, field string) []string {
	t.Helper()
	f, ok := reflect.TypeFor[T]().FieldByName(field)
	if !ok {
		t.Fatalf("%s has no field %s", reflect.TypeFor[T](), field)
	}
	return strings.Split(f.Tag.Get("enum"), ",")
}

// camel is a proto enum value's name after prefix in lowerCamelCase:
// UPDATE_FAILURE_NO_SPACE is noSpace.
func camel(name, prefix string) string {
	words := strings.Split(strings.ToLower(strings.TrimPrefix(name, prefix)), "_")
	for i := 1; i < len(words); i++ {
		words[i] = strings.ToUpper(words[i][:1]) + words[i][1:]
	}
	return strings.Join(words, "")
}

func TestEveryEnumNamesEveryUpdatesValueInOrder(t *testing.T) {
	var proto []string
	for f := linkv1.UpdateFailure(1); int(f) < len(linkv1.UpdateFailure_name); f++ {
		proto = append(proto, camel(f.String(), "UPDATE_FAILURE_"))
	}
	var rows []string
	for _, r := range []updates.Row{
		updates.UpToDate{}, updates.Available{}, updates.Downloading{}, updates.FinishingJobs{}, updates.Restarting{}, updates.StartupCheck{},
		updates.Failed{Failure: updates.NoSpace}, updates.Manual{}, updates.Offline{}, updates.DevelopmentRow{},
	} {
		b, err := json.Marshal(rowOf(r))
		if err != nil {
			t.Fatal(err)
		}
		var got struct{ State string }
		if err := json.Unmarshal(b, &got); err != nil {
			t.Fatal(err)
		}
		rows = append(rows, got.State)
	}
	var kinds []string
	for _, k := range install.Kinds() {
		kinds = append(kinds, k.String())
	}
	for _, c := range []struct {
		name      string
		got, want []string
	}{
		{"failure", failureWord{}.Values(), proto},
		{"rollback reason", rollbackReason{}.Values(), []string{"noPrevious", "backupDeleted", "filesMissing", "docker", "development", "controllerChanged"}},
		{"rowOf over every updates Row", rows, []string{"upToDate", "available", "downloading", "finishingJobs", "restarting", "startupCheck", "failed", "manual", "offline", "development"}},
		{"node row", states(t, nodeRow{}), rows},
		{"lead", states(t, lead{}), []string{
			"development", "updating", "rollingBack", "rolledBackAuto", "needsAdmin", "dockerController", "spaceShort",
			"heldByReconciling", "heldByConversion", "heldByWait", "dueTonight", "skipped", "onlyTellMe", "updatedToday", "checkFailing", "upToDate",
		}},
		{"node.Install", enumOf[node](t, "Install"), kinds},
		{"run.Cause", enumOf[run](t, "Cause"), []string{string(lifecycle.CauseWindow), string(lifecycle.CauseNow), string(lifecycle.CauseRollback)}},
	} {
		if !slices.Equal(c.got, c.want) {
			t.Errorf("%s = %q, want %q", c.name, c.got, c.want)
		}
	}
}
