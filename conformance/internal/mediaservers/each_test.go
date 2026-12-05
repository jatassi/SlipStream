package mediaservers

import (
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/jatassi/slipstream/fakes/world/worldtest"
)

func TestASkippedCaseLetsTheNextCaseRun(t *testing.T) {
	var ran []string
	Each(t, []Case{
		{Name: "first", Run: func(t *testing.T) { Skip(t, "no player"); ran = append(ran, "first") }},
		{Name: "second", Run: func(*testing.T) { ran = append(ran, "second") }},
	})
	if len(ran) != 1 || ran[0] != "second" {
		t.Fatalf("ran %v, want only second", ran)
	}
	if t.Skipped() {
		t.Fatal("a skipped case skipped the whole test")
	}
}

// TestAFailingCaseLetsTheNextCaseRun runs, in a test binary of its own, a
// case that calls t.Fatal before another: the second still runs and the
// test fails.
func TestAFailingCaseLetsTheNextCaseRun(t *testing.T) {
	if os.Getenv("EACH_FATAL") == "1" {
		Each(t, []Case{
			{Name: "first", Run: func(t *testing.T) { t.Fatal("first fails") }},
			{Name: "second", Run: func(t *testing.T) { t.Log("second ran") }},
		})
		return
	}
	cmd := exec.CommandContext(worldtest.Context(t), os.Args[0], "-test.run=^TestAFailingCaseLetsTheNextCaseRun$", "-test.v")
	cmd.Env = append(os.Environ(), "EACH_FATAL=1")
	out, err := cmd.CombinedOutput()
	if err == nil || !strings.Contains(string(out), "first fails") || !strings.Contains(string(out), "second ran") {
		t.Errorf("the run ended with %v and said:\n%s\nwant it failed after running second", err, out)
	}
}
