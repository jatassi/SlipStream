package main

import (
	"context"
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

	"github.com/jatassi/slipstream/internal/install"
	"github.com/jatassi/slipstream/internal/lifecycle"
	"github.com/jatassi/slipstream/internal/node"
	"github.com/jatassi/slipstream/internal/updates"
)

// The supervision test runs this test binary in three roles, which the
// role variable names: the supervising parent, and the program at the
// path standing in for To and, after a put-back, for From.
const (
	roleVar    = "TEST_SUPERVISE_ROLE"
	dirVar     = "TEST_SUPERVISE_DIR"
	modeVar    = "TEST_SUPERVISE_MODE"
	exeVar     = "TEST_SUPERVISE_EXE"
	trialsVar  = "TEST_SUPERVISE_TRIALS"
	startsFile = "starts"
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

type start struct {
	Op       string                   `json:"op"`
	Attempts int                      `json:"attempts,omitempty"`
	Cause    lifecycle.Cause          `json:"cause,omitempty"`
	Reason   lifecycle.RollbackReason `json:"reason,omitempty"`
	Backup   string                   `json:"backup,omitempty"`
}

// supervisedChild is the program at the path. Under an update it is To:
// it counts an attempt and fails it until the attempt numbered by the
// trials variable, which passes, or with no trials it exits before its
// check. Under a rollback's restore it is From, put back: it finishes the
// restore and exits.
func supervisedChild() int {
	d := lifecycle.Dir{Path: os.Getenv(dirVar)}
	op, _, err := d.Read()
	if err != nil {
		return 1
	}
	var s start
	code := 0
	switch op := op.(type) {
	case *lifecycle.Update:
		s.Op = "update"
		trials := os.Getenv(trialsVar)
		if trials == "" {
			code = 9
			break
		}
		op.Attempts++
		op.Stage = lifecycle.Trial
		s.Attempts = op.Attempts
		if err := d.Advance(op); err != nil {
			return 1
		}
		if strconv.Itoa(op.Attempts) != trials {
			code = node.ExitTrialFailed
			break
		}
		err = d.Finish()
	case *lifecycle.Restore:
		s = start{Op: "restore", Cause: op.Cause, Reason: op.RolledBack.Reason, Backup: op.Backup.Name}
		err = d.Finish()
	}
	if err != nil {
		return 1
	}
	f, err := os.OpenFile(filepath.Join(d.Path, startsFile), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return 1
	}
	if err := json.NewEncoder(f).Encode(s); err != nil {
		return 1
	}
	if f.Close() != nil {
		return 1
	}
	return code
}

// TestTheParentRestartsAFailedChildThenPutsBack runs the supervising parent
// over a child at the path: a child that fails its trial is started again,
// and a child that exits before its check leaves a files-only not_started
// restore, which From, put back at the path, finds at its start.
func TestTheParentRestartsAFailedChildThenPutsBack(t *testing.T) {
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	exe := install.Executable
	if runtime.GOOS == "windows" {
		exe += ".exe"
	}
	putBack := start{Op: "restore", Cause: lifecycle.AutomaticRollback, Reason: lifecycle.NotStarted}
	for _, tc := range []struct {
		name   string
		trials string
		want   []start
	}{
		{"a failed trial is started again", "2", []start{{Op: "update", Attempts: 1}, {Op: "update", Attempts: 2}}},
		{"an exit before the check puts back", "", []start{{Op: "update"}, putBack}},
	} {
		for _, mode := range []node.Mode{node.ModeApp, node.ModeRun} {
			t.Run(tc.name+" in "+string(mode), func(t *testing.T) {
				dir := dataDir(t)
				path := filepath.Join(dir, "program", exe)
				supervise(t, self, dir, path, mode, tc.trials)
				if got := awaitStarts(t, dir, len(tc.want)); !slices.Equal(got, tc.want) {
					t.Errorf("the starts at the path are %+v, want %+v", got, tc.want)
				}
				if _, ok, err := (lifecycle.Dir{Path: dir}).Read(); ok || err != nil {
					t.Errorf("a record is left: %v", err)
				}
				if _, err := os.Stat(path + ".old"); tc.trials == "" && !errors.Is(err, fs.ErrNotExist) {
					t.Errorf("after the put-back, %s.old is still there: %v", exe, err)
				}
			})
		}
	}
}

// supervise places this test binary at path and at path.old, records an
// update to it at swapped, and runs the supervising parent to its exit.
func supervise(t *testing.T, self, dir, path string, mode node.Mode, trials string) {
	t.Helper()
	for _, p := range []string{path, path + ".old"} {
		copyFile(t, self, p)
	}
	rec := &lifecycle.Update{
		ID: "run-1", From: "2.5.0", To: "2.5.1", Cause: lifecycle.CauseWindow, Stage: lifecycle.UpdateSwapped,
		Moves: []lifecycle.Move{{From: filepath.Join(filepath.Dir(path), ".update-2.5.1", filepath.Base(path)), To: path, Done: true}},
	}
	if err := (lifecycle.Dir{Path: dir}).Begin(rec); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, self)
	cmd.Env = childEnv(roleVar+"=parent", dirVar+"="+dir, modeVar+"="+string(mode), exeVar+"="+path, trialsVar+"="+trials)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("the parent: %v\n%s", err, out)
	}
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

// awaitStarts is the starts the children recorded, once there are n: a
// desktop parent leaves as soon as it has started From.
func awaitStarts(t *testing.T, dir string, n int) []start {
	t.Helper()
	deadline := time.Now().Add(30 * time.Second)
	for {
		var got []start
		b, err := os.ReadFile(filepath.Join(dir, startsFile))
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			t.Fatal(err)
		}
		dec := json.NewDecoder(strings.NewReader(string(b)))
		for {
			var s start
			if dec.Decode(&s) != nil {
				break
			}
			got = append(got, s)
		}
		if len(got) >= n || time.Now().After(deadline) {
			return got
		}
		time.Sleep(100 * time.Millisecond)
	}
}
