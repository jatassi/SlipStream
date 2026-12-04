package builds

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/jatassi/slipstream/internal/buildinfo"
	"github.com/jatassi/slipstream/internal/install"
	"github.com/jatassi/slipstream/internal/worktree"
)

// The versions an updates Scenario runs: every Node starts on From, and
// fake-releasefeed offers To.
const (
	From = "v9.0.0"
	To   = "v9.0.1"
)

// ShippedVar names a folder Ship filled, whose builds Pair answers instead
// of building any. CI's build job ships one in its dist/, so the e2e and
// browser jobs run updates Scenarios with no Go toolchain.
const ShippedVar = "TEST_FAKEWORLD_UPDATE_BUILDS"

// Build is one release build of cmd/slipstream: the binary at Path,
// stamped as Version.
type Build struct {
	Path    string
	Version string
}

// Pair is From and To: those in the folder ShippedVar names when set,
// otherwise cmd/slipstream of the worktree holding the working directory
// built as each, stamped clean for this machine's target. Each build is
// kept under the user cache dir by the worktree's commit and fingerprint
// and the version, so a later run of the same worktree builds nothing.
func Pair(ctx context.Context) (from, to Build, err error) {
	if shipped, ok := os.LookupEnv(ShippedVar); ok {
		return shippedPair(shipped)
	}
	dir, stamp, err := source(ctx)
	if err != nil {
		return Build{}, Build{}, err
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		return Build{}, Build{}, fmt.Errorf("the harness builds: %w", err)
	}
	root := filepath.Join(cache, "slipstream-builds")
	cache = filepath.Join(root, stamp.Commit+"-"+stamp.Fingerprint)
	from, to = At(cache, From), At(cache, To)
	for _, b := range []Build{from, to} {
		if _, err := os.Stat(b.Path); err == nil {
			continue
		}
		if err := build(ctx, dir, stamp, b); err != nil {
			return Build{}, Build{}, err
		}
	}
	now := time.Now()
	if err := os.Chtimes(cache, now, now); err != nil {
		return Build{}, Build{}, fmt.Errorf("the harness builds: %w", err)
	}
	prune(root, now)
	return from, to, nil
}

// kept is how long a cache entry stays after its last use.
const kept = 7 * 24 * time.Hour

// prune removes the entries under root last used more than kept before
// now. An entry a running test holds open on Windows stays until a later
// prune.
func prune(root string, now time.Time) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return
	}
	for _, e := range entries {
		if info, err := e.Info(); err == nil && now.Sub(info.ModTime()) > kept {
			_ = os.RemoveAll(filepath.Join(root, e.Name()))
		}
	}
}

// Ship builds From and To of the worktree holding the working directory
// into the folder out, as ShippedVar names it.
func Ship(ctx context.Context, out string) error {
	dir, stamp, err := source(ctx)
	if err != nil {
		return err
	}
	for _, version := range []string{From, To} {
		if err := build(ctx, dir, stamp, At(out, version)); err != nil {
			return err
		}
	}
	return nil
}

func shippedPair(folder string) (from, to Build, err error) {
	from, to = At(folder, From), At(folder, To)
	for _, b := range []Build{from, to} {
		if _, err := os.Stat(b.Path); err != nil {
			return Build{}, Build{}, fmt.Errorf("the harness builds %s names: %w", ShippedVar, err)
		}
	}
	return from, to, nil
}

func source(ctx context.Context) (string, buildinfo.Stamp, error) {
	dir, err := worktree.Root(ctx, ".")
	if err != nil {
		return "", buildinfo.Stamp{}, fmt.Errorf("the harness builds: %w", err)
	}
	stamp, err := worktree.Stamp(ctx, dir)
	if err != nil {
		return "", buildinfo.Stamp{}, fmt.Errorf("the harness builds: %w", err)
	}
	return dir, stamp, nil
}

// At is the build of version in folder, laid out as Ship lays it out.
func At(folder, version string) Build {
	return Build{Path: filepath.Join(folder, version, install.Program(runtime.GOOS, install.Executable)), Version: version}
}

func build(ctx context.Context, dir string, stamp buildinfo.Stamp, b Build) error {
	stamp.Version, stamp.Fingerprint, stamp.Target = b.Version, buildinfo.CleanFingerprint, runtime.GOOS+"-"+runtime.GOARCH
	ldflag, err := buildinfo.Encode(stamp)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(b.Path), 0o755); err != nil {
		return fmt.Errorf("build %s: %w", b.Version, err)
	}
	part, err := os.CreateTemp(filepath.Dir(b.Path), install.Program(runtime.GOOS, "build-*"))
	if err != nil {
		return fmt.Errorf("build %s: %w", b.Version, err)
	}
	if err := part.Close(); err != nil {
		return fmt.Errorf("build %s: %w", b.Version, err)
	}
	defer func() { _ = os.Remove(part.Name()) }()
	cmd := exec.CommandContext(ctx, "go", "build", "-tags", tags(), "-ldflags", "-X=github.com/jatassi/slipstream/internal/buildinfo.stamp="+ldflag, "-o", part.Name(), "./cmd/slipstream")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("build %s: %w\n%s", b.Version, err, out)
	}
	// Parallel tests build a missing version at once, and Windows refuses
	// to replace the first one's build while a test runs it. Builds of one
	// commit, fingerprint and version are the same program, so the one
	// already in place stands.
	if err := os.Rename(part.Name(), b.Path); err != nil {
		if _, statErr := os.Stat(b.Path); statErr == nil {
			return nil
		}
		return fmt.Errorf("build %s: %w", b.Version, err)
	}
	return nil
}

// tags are the release tag and the tags GOFLAGS names, which a -tags flag
// on the command line would otherwise replace.
func tags() string {
	for _, f := range strings.Fields(os.Getenv("GOFLAGS")) {
		if t, ok := strings.CutPrefix(f, "-tags="); ok {
			return t + ",release"
		}
	}
	return "release"
}
