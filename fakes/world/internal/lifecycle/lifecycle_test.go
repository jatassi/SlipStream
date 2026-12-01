package lifecycle_test

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"testing"

	"github.com/jatassi/slipstream/fakes/events"
	"github.com/jatassi/slipstream/fakes/testbin"
	"github.com/jatassi/slipstream/fakes/world/internal/lifecycle"
	"github.com/jatassi/slipstream/fakes/world/worldtest"
	"github.com/jatassi/slipstream/internal/node"
)

// A restart on Windows leaves a successor holding the Node's stderr, which
// closes before the successor counts as exited.
func TestStoppingARestartedNodeWaitsForTheSuccessorToExit(t *testing.T) {
	t.Parallel()
	n, dir := startStub(t, "-X=main.successor=1 -X=main.linger=1")
	ctx := worldtest.Context(t)
	if err := n.Restart(ctx); err != nil {
		t.Fatal(err)
	}
	successor := n.PID()
	if err := n.Stop(ctx); err != nil {
		t.Fatal(err)
	}
	exited, err := os.ReadFile(filepath.Join(dir.Path(), "exited"))
	if err != nil || string(exited) != strconv.Itoa(successor) {
		t.Fatalf("stop returned before the successor PID %d exited: its exited file holds %q, %v", successor, exited, err)
	}
}

// A Node that stops on its own, or restarts, as its world ends answers no
// slipstream stop, which fails the world's end only while the Node runs on
// unannounced.
func TestAWorldsEndReportsAFailedStopOnlyForANodeStillRunning(t *testing.T) {
	t.Parallel()
	type row struct {
		name       string
		ldflags    string
		stopFailed bool
		exitCode   int
	}
	// Windows has no exec in place, and a process Kill ends there exits 1.
	killed := 1
	rows := []row{{name: "restarts as a successor", ldflags: "-X=main.restarts=1s -X=main.successor=1"}}
	if runtime.GOOS != "windows" {
		killed = -1
		rows = append(rows, row{name: "restarts in place", ldflags: "-X=main.restarts=1s"})
	}
	rows = append(rows,
		row{name: "exits on its own", ldflags: "-X=main.deaf=500ms"},
		row{name: "runs on", ldflags: "-X=main.deaf=10m", stopFailed: true, exitCode: killed},
	)
	for _, tc := range rows {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			n, _ := startStub(t, tc.ldflags)
			e := n.End(worldtest.Context(t))
			if (e.StopFailed != "") != tc.stopFailed || e.ExitCode != tc.exitCode {
				t.Fatalf("the end reported stop failure %q and exit code %d, want a stop failure %t and exit code %d", e.StopFailed, e.ExitCode, tc.stopFailed, tc.exitCode)
			}
		})
	}
}

// startStub starts the stub Node built with ldflags on a data dir of its
// own.
func startStub(t *testing.T, ldflags string) (*lifecycle.Node, node.DataDir) {
	t.Helper()
	bin := testbin.Build(t, t.TempDir(), "./fakes/world/testdata/stubnode", "-ldflags", ldflags)
	dir := shortDataDir(t)
	const config = "torrent: {listen: 127.0.0.1:0}\nhttp: {listen: 127.0.0.1:0}\nlink: {listen: 127.0.0.1:0}\n"
	if err := os.WriteFile(filepath.Join(dir.Path(), "config.yaml"), []byte(config), 0o600); err != nil {
		t.Fatal(err)
	}
	n := lifecycle.New(lifecycle.Config{
		Name:    "home",
		Binary:  bin,
		DataDir: dir,
		Log:     filepath.Join(t.TempDir(), "home.log"),
		Record:  func(context.Context, events.Record) {},
		Append:  func(events.Record) {},
		Changed: func() {},
	})
	if err := n.Start(worldtest.Context(t)); err != nil {
		t.Fatal(err)
	}
	return n, dir
}

func shortDataDir(t *testing.T) node.DataDir {
	t.Helper()
	path, err := os.MkdirTemp("", "ss") //nolint:usetesting // t.TempDir's path is too long for the socket limit on macOS
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(path) })
	dir, err := node.ParseDataDir(path)
	if err != nil {
		t.Fatal(err)
	}
	return dir
}
