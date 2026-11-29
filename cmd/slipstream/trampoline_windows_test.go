package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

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
	var pid int
	t.Cleanup(func() { stopAndAwait(t, old, dir, pid) })
	ready := awaitReadyLog(t, filepath.Join(dir, "logs", "slipstream.log"), func() string { return startDiagnosis(filepath.Dir(bin), old, launch, out) })
	pid = ready.PID

	if got := statusOf(t, dir); got["pid"] != float64(ready.PID) || got["mode"] != "app" {
		t.Fatalf("status = %v, want the Node slipstream.exe.old started in app mode", got)
	}
}

// stopAndAwait stops the Node in dir through bin and waits for its
// process to end, so the install folder holds no running image when the
// test removes it.
func stopAndAwait(t *testing.T, bin, dir string, pid int) {
	t.Helper()
	if out, err := exec.CommandContext(context.Background(), bin, "stop", "--data-dir", dir).CombinedOutput(); err != nil {
		t.Errorf("stop: %v\n%s", err, out)
	}
	if pid == 0 {
		return
	}
	p, err := os.FindProcess(pid)
	if err != nil {
		return
	}
	done := make(chan struct{})
	go func() {
		_, _ = p.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(30 * time.Second):
		t.Errorf("the Node %d still runs 30s after stop", pid)
		_ = p.Kill()
		<-done
	}
}
