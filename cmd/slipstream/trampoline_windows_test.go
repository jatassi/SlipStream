package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/jatassi/slipstream/fakes/testbin"
)

// TestTheTrampolineStartsTheOldFileWhenTheNewOneIsMissing starts a ZIP
// install's slipstream-app.exe while only slipstream.exe.old is there, as
// between an update's two renames.
func TestTheTrampolineStartsTheOldFileWhenTheNewOneIsMissing(t *testing.T) {
	t.Parallel()
	bin := installedCopy(t, "zip\n")
	old := bin + ".old"
	if err := os.Rename(bin, old); err != nil {
		t.Fatal(err)
	}
	trampoline := testbin.Build(t, filepath.Dir(bin), "./cmd/slipstream-app", "-ldflags=-H windowsgui")
	dir := filepath.Join(filepath.Dir(bin), "data")
	launch := exec.CommandContext(t.Context(), trampoline)
	launch.Env = childEnv(localListeners...)
	out, err := launch.CombinedOutput()
	if err != nil {
		t.Fatalf("slipstream-app: %v\n%s", err, out)
	}
	t.Cleanup(func() { _ = exec.CommandContext(context.Background(), old, "stop", "--data-dir", dir).Run() })
	ready := awaitReadyLog(t, filepath.Join(dir, "logs", "slipstream.log"), func() string { return startDiagnosis(filepath.Dir(bin), old, launch, out) })

	if got := statusOf(t, dir); got["pid"] != float64(ready.PID) || got["mode"] != "app" {
		t.Fatalf("status = %v, want the Node slipstream.exe.old started in app mode", got)
	}
}
