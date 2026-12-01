package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jatassi/slipstream/fakes/testbin"
	"github.com/jatassi/slipstream/internal/buildinfo"
	"github.com/jatassi/slipstream/internal/exitcode"
	"github.com/jatassi/slipstream/internal/install"
	"github.com/jatassi/slipstream/internal/lifecycle"
	"github.com/jatassi/slipstream/internal/node"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/updates"
)

// The supervision test runs this test binary in two roles, which the role
// variable names: the supervising parent, and the program at the path
// standing in for To.
const (
	roleVar    = "TEST_SUPERVISE_ROLE"
	dirVar     = "TEST_SUPERVISE_DIR"
	modeVar    = "TEST_SUPERVISE_MODE"
	exeVar     = "TEST_SUPERVISE_EXE"
	trialsVar  = "TEST_SUPERVISE_TRIALS"
	startsFile = "starts"
	childFile  = "child"
)

func init() {
	switch os.Getenv(roleVar) {
	case "parent":
		os.Exit(superviseParent())
	case "child":
		os.Exit(supervisedChild())
	}
}

func superviseParent() int {
	dir, err := node.ParseDataDir(os.Getenv(dirVar))
	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		return 1
	}
	environ := slices.DeleteFunc(os.Environ(), func(kv string) bool { return strings.HasPrefix(kv, roleVar+"=") })
	mode := node.Mode(os.Getenv(modeVar))
	env := node.Env{DataDir: dir, Mode: mode, Environ: append(environ, roleVar+"=child"), Stderr: os.Stderr}
	swap := updates.Swap{Restart: updates.Successor{Path: os.Getenv(exeVar), How: updates.Supervised}}
	return node.Supervise(context.Background(), env, swap, []string{string(mode), "--data-dir", dir.Path()})
}

// supervisedChild is To at the path: it counts an attempt and fails it
// until the attempt the trials variable numbers, which passes, or with no
// trials it exits before its check.
func supervisedChild() int {
	d := lifecycle.Dir{Path: os.Getenv(dirVar)}
	op, _, err := d.Read()
	u, ok := op.(*lifecycle.Update)
	if err != nil || !ok {
		return 1
	}
	trials := os.Getenv(trialsVar)
	if trials != "" {
		u.Attempts++
		u.Stage = lifecycle.Trial
		if err := d.Advance(u); err != nil {
			return 1
		}
	}
	f, err := os.OpenFile(filepath.Join(d.Path, startsFile), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return 1
	}
	if _, err := fmt.Fprintln(f, u.Attempts); err != nil {
		return 1
	}
	if f.Close() != nil {
		return 1
	}
	if os.WriteFile(filepath.Join(d.Path, childFile), []byte(strconv.Itoa(os.Getpid())), 0o600) != nil {
		return 1
	}
	switch {
	case trials == "":
		return 9
	case strconv.Itoa(u.Attempts) != trials:
		return node.ExitTrialFailed
	case d.Finish() != nil:
		return 1
	}
	return 0
}

// awaitChild waits for the last child to exit. A parent off the foreground
// exits once the record is gone, while that child may still hold the
// program file, which Windows then refuses to delete.
func awaitChild(t *testing.T, dir string) {
	t.Helper()
	if runtime.GOOS != "windows" {
		return
	}
	b, err := os.ReadFile(filepath.Join(dir, childFile))
	if err != nil {
		t.Fatal(err)
	}
	pid, err := strconv.Atoi(string(b))
	if err != nil {
		t.Fatal(err)
	}
	// FindProcess fails once the process has exited.
	p, err := os.FindProcess(pid)
	if err != nil {
		return
	}
	if _, err := p.Wait(); err != nil {
		t.Fatal(err)
	}
}

// TestTheParentRestartsAFailedChildThenPutsBack runs the supervising parent
// over a child at the path. A child that fails its trial is started again.
// A child that exits before its check leaves a files-only not_started
// restore, which From, put back at the path, finishes without skipping the
// version.
func TestTheParentRestartsAFailedChildThenPutsBack(t *testing.T) {
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Run("a failed trial is started again", func(t *testing.T) {
		for _, mode := range []node.Mode{node.ModeApp, node.ModeRun} {
			t.Run(string(mode), func(t *testing.T) { superviseAFailedTrial(t, self, mode) })
		}
	})
	t.Run("an exit before the check puts back without a skip", func(t *testing.T) { superviseAnExitBeforeTheCheck(t, self) })
}

func superviseAFailedTrial(t *testing.T, self string, mode node.Mode) {
	dir := dataDir(t)
	path := programPath(dir)
	placeProgram(t, dir, path, self, self)
	if err := runParent(t, self, dir, path, mode, "2").Wait(); err != nil {
		t.Fatalf("the parent: %v", err)
	}
	awaitChild(t, dir)
	if got := starts(t, dir); !slices.Equal(got, []string{"1", "2"}) {
		t.Errorf("the attempts at the path are %q, want 1 then 2", got)
	}
	assertNoRecord(t, dir)
}

func superviseAnExitBeforeTheCheck(t *testing.T, self string) {
	from := stampedBuild(t, "v2.5.0")
	dir := dataDir(t)
	claimWith(t, from, dir)
	markAvailable(t, dir, "2.5.1")
	path := programPath(dir)
	placeProgram(t, dir, path, self, from)
	testbin.PlaceTools(t, filepath.Dir(path))
	parent := runParent(t, self, dir, path, node.ModeRun, "")
	if v := awaitReady(t, dir); v != "v2.5.0" {
		t.Errorf("the Node at the path after the put-back is %s, want v2.5.0", v)
	}
	if res := slipstream(t, childEnv(), "stop", "--data-dir", dir); res.code != node.ExitOK {
		t.Fatalf("stop: exit %d, stderr %q", res.code, res.stderr)
	}
	if err := parent.Wait(); err != nil {
		t.Fatalf("the parent: %v", err)
	}
	if got := starts(t, dir); !slices.Equal(got, []string{"0"}) {
		t.Errorf("the starts of To are %q, want one that counted no attempt", got)
	}
	assertNoRecord(t, dir)
	if _, err := os.Stat(path + ".old"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("after the put-back, the .old file is still there: %v", err)
	}
	lib := openLibrary(t, dir)
	var outcome, reason string
	if err := lib.QueryRowContext(t.Context(), "SELECT outcome, reason FROM updates_runs WHERE id = 'run-1'").Scan(&outcome, &reason); err != nil || outcome != "rolled_back" || reason != "not_started" {
		t.Errorf("the run is %q with reason %q, want rolled_back with not_started: %v", outcome, reason, err)
	}
	var skipped sql.NullInt64
	if err := lib.QueryRowContext(t.Context(), "SELECT skipped_at FROM updates_versions WHERE version = '2.5.1'").Scan(&skipped); err != nil || skipped.Valid {
		t.Errorf("2.5.1 has skipped_at %v, want none: %v", skipped, err)
	}
}

// TestAFailedTrialUnderSystemdRestartsInPlace plays systemd's
// Restart=on-failure over To at the path: each failed attempt exits with a
// code RestartPreventExitStatus doesn't hold, and the start after the last
// one puts From back and execs it in the same process.
func TestAFailedTrialUnderSystemdRestartsInPlace(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("systemd is Linux's")
	}
	from := stampedBuild(t, "v2.5.0")
	dir := dataDir(t)
	path := programPath(dir)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(stampedBuild(t, "v2.5.1"), path); err != nil {
		t.Fatal(err)
	}
	copyFile(t, from, path+".old")
	testbin.PlaceTools(t, filepath.Dir(path))
	beginUpdate(t, dir, path)
	var codes []int
	for len(codes) <= 2 {
		p := startArgs(t, path, []string{"run", "--data-dir", dir}, "INVOCATION_ID=0f3c", "SLIPSTREAM_TIMINGS_UPDATES_TRIAL=1ms")
		ready, code := readyOrExit(p)
		if ready == nil {
			if code == 0 || slices.Contains(exitcode.NoRestart, code) {
				t.Fatalf("after attempts that exited %v, a start exited %d, which systemd doesn't restart:\n%s", codes, code, p.output())
			}
			codes = append(codes, code)
			continue
		}
		if ready.PID != p.cmd.Process.Pid || ready.Version != "v2.5.0" {
			t.Errorf("after %v the Node ready is PID %d on %s, want PID %d on v2.5.0", codes, ready.PID, ready.Version, p.cmd.Process.Pid)
		}
		stopNode(t, p, dir)
		break
	}
	if !slices.Equal(codes, []int{node.ExitTrialFailed, node.ExitTrialFailed}) {
		t.Errorf("the attempts exited %v, want %d twice", codes, node.ExitTrialFailed)
	}
	assertNoRecord(t, dir)
	want, err := os.ReadFile(from)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(path); err != nil || !bytes.Equal(got, want) {
		t.Errorf("the file at the path isn't v2.5.0's: %v", err)
	}
}

func programPath(dir string) string {
	exe := install.Executable
	if runtime.GOOS == "windows" {
		exe += ".exe"
	}
	return filepath.Join(dir, "program", exe)
}

// placeProgram places To at path and From at path.old, and records an
// update from one to the other at swapped.
func placeProgram(t *testing.T, dir, path, to, from string) {
	t.Helper()
	copyFile(t, to, path)
	copyFile(t, from, path+".old")
	beginUpdate(t, dir, path)
}

func beginUpdate(t *testing.T, dir, path string) {
	t.Helper()
	rec := &lifecycle.Update{
		ID: "run-1", From: "2.5.0", To: "2.5.1", Cause: lifecycle.CauseWindow, Stage: lifecycle.UpdateSwapped,
		Moves: []lifecycle.Move{{From: filepath.Join(filepath.Dir(path), ".update-2.5.1", filepath.Base(path)), To: path, Done: true}},
		At:    map[lifecycle.UpdateStage]time.Time{lifecycle.Quiescing: time.Now()},
	}
	if err := (lifecycle.Dir{Path: dir}).Begin(rec); err != nil {
		t.Fatal(err)
	}
}

// runParent starts this test binary as the supervising parent, with its
// output in a file, so a child that outlives it holds no pipe.
func runParent(t *testing.T, self, dir, path string, mode node.Mode, trials string) *exec.Cmd {
	t.Helper()
	out, err := os.Create(filepath.Join(t.TempDir(), "parent.log"))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), 2*time.Minute)
	cmd := exec.CommandContext(ctx, self)
	cmd.Env = childEnv(append(slices.Clone(localListeners), roleVar+"=parent", dirVar+"="+dir, modeVar+"="+string(mode), exeVar+"="+path, trialsVar+"="+trials)...)
	cmd.Stdout, cmd.Stderr = out, out
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cancel()
		_ = out.Close()
		if t.Failed() {
			b, _ := os.ReadFile(out.Name())
			t.Logf("the parent's output:\n%s", b)
		}
	})
	return cmd
}

func starts(t *testing.T, dir string) []string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, startsFile))
	if err != nil {
		t.Fatal(err)
	}
	return strings.Fields(string(b))
}

func assertNoRecord(t *testing.T, dir string) {
	t.Helper()
	if op, ok, err := (lifecycle.Dir{Path: dir}).Read(); ok || err != nil {
		t.Errorf("the record %+v is left: %v", op, err)
	}
}

// stampedBuild is cmd/slipstream stamped with the release version, with the
// bundled tools beside it.
func stampedBuild(t *testing.T, version string) string {
	t.Helper()
	stamp, err := buildinfo.Encode(buildinfo.Stamp{
		Version: version, Commit: strings.Repeat("a", 40), Fingerprint: buildinfo.CleanFingerprint,
		Target: runtime.GOOS + "-" + runtime.GOARCH, NativeBundle: "sha256:" + strings.Repeat("b", 64), Libtorrent: "2.0.11",
	})
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	testbin.PlaceTools(t, dir)
	return testbin.Build(t, dir, "./cmd/slipstream", "-ldflags", "-X=github.com/jatassi/slipstream/internal/buildinfo.stamp="+stamp)
}

// claimWith makes dir a Controller's data dir on bin, so it holds
// library.db.
func claimWith(t *testing.T, bin, dir string) {
	t.Helper()
	p := startBinary(t, bin, dir)
	ready := p.ready()
	if r := claimController(t, ready, ready.SetupCode); r.status != 201 {
		t.Fatalf("claimController = %d %s, want 201", r.status, r.body)
	}
	stopNode(t, p, dir)
}

// markAvailable stands in for an Update check that found version.
func markAvailable(t *testing.T, dir, version string) {
	t.Helper()
	lib := openLibrary(t, dir)
	if _, err := lib.ExecContext(t.Context(), "INSERT INTO updates_versions (version, channel, published_at, notes, key_id, found_at) VALUES (?, 'stable', 0, '', '0123456789abcdef', 0)", version); err != nil {
		t.Fatal(err)
	}
}

func openLibrary(t *testing.T, dir string) *sql.DB {
	t.Helper()
	lib, err := sql.Open("sqlite", filepath.Join(dir, storage.LibraryFile))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = lib.Close() })
	return lib
}

// awaitReady is the version of the Node on dir once it is ready.
func awaitReady(t *testing.T, dir string) string {
	t.Helper()
	deadline := time.Now().Add(time.Minute)
	for {
		res := slipstream(t, childEnv(), "status", "--data-dir", dir)
		var s struct {
			Phase   node.Phase `json:"phase"`
			Version string     `json:"version"`
		}
		if res.code == 0 && json.Unmarshal([]byte(res.stdout), &s) == nil && s.Phase == node.PhaseReady {
			return s.Version
		}
		if time.Now().After(deadline) {
			t.Fatalf("no Node on %s was ready within a minute: %s", dir, res.stderr)
		}
		time.Sleep(200 * time.Millisecond)
	}
}

// readyOrExit is p's readiness record, or its exit code when it exits
// first.
func readyOrExit(p *nodeProc) (ready *node.Ready, code int) {
	for line := range p.lines {
		if r, err := node.ParseReady([]byte(line)); err == nil {
			return &r, 0
		}
	}
	return nil, p.wait()
}

func copyFile(t *testing.T, src, dst string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		t.Fatal(err)
	}
	in, err := os.Open(src)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = in.Close() }()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o755) //nolint:gosec // G302: the copy is a program the test runs
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.Copy(out, in); err != nil {
		t.Fatal(err)
	}
	if err := out.Close(); err != nil {
		t.Fatal(err)
	}
}
