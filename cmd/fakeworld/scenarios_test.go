package main_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/jatassi/slipstream/fakes/scenario"
)

func TestScenariosDescribesEachCatalogScenario(t *testing.T) {
	t.Parallel()
	got := fakeworld(t, "scenarios")
	if got.code != 0 {
		t.Fatalf("scenarios = %+v, want exit 0", got)
	}
	var names []string
	for line := range strings.Lines(got.stdout) {
		name, description, _ := strings.Cut(strings.TrimSuffix(line, "\n"), ": ")
		if description == "" {
			t.Errorf("line %q describes no Scenario", line)
		}
		names = append(names, name)
	}
	if want := scenario.Catalog(); !slices.Equal(names, want) {
		t.Errorf("scenarios names %v, want %v", names, want)
	}
}

func TestHelpPrintsUsageAndSucceeds(t *testing.T) {
	t.Parallel()
	for _, flag := range []string{"--help", "-h", "help"} {
		got := fakeworld(t, flag)
		if got.code != 0 || !strings.HasPrefix(got.stdout, "usage: fakeworld") || !strings.Contains(got.stdout, "\n  scenarios\n") {
			t.Errorf("fakeworld %s = %+v, want the usage on stdout and exit 0", flag, got)
		}
	}
}
