package builds

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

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

// Build is one release build of cmd/slipstream: the binary at Path and the
// stamp it carries.
type Build struct {
	Path  string
	Stamp buildinfo.Stamp
}

// Pair builds cmd/slipstream of the worktree at dir as From and as To,
// each a release build stamped clean for this machine's target. Each build
// is kept under the user cache dir by the worktree's commit and
// fingerprint and the version, so a later run of the same worktree builds
// nothing.
func Pair(ctx context.Context, dir string) (from, to Build, err error) {
	stamp, err := worktree.Stamp(ctx, dir)
	if err != nil {
		return Build{}, Build{}, fmt.Errorf("the harness builds: %w", err)
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		return Build{}, Build{}, fmt.Errorf("the harness builds: %w", err)
	}
	cache = filepath.Join(cache, "slipstream-builds", stamp.Commit+"-"+stamp.Fingerprint)
	if from, err = build(ctx, dir, cache, stamp, From); err != nil {
		return Build{}, Build{}, err
	}
	if to, err = build(ctx, dir, cache, stamp, To); err != nil {
		return Build{}, Build{}, err
	}
	return from, to, nil
}

func build(ctx context.Context, dir, cache string, stamp buildinfo.Stamp, version string) (Build, error) {
	stamp.Version, stamp.Fingerprint, stamp.Target = version, buildinfo.CleanFingerprint, runtime.GOOS+"-"+runtime.GOARCH
	b := Build{Path: filepath.Join(cache, version, install.Executable+exe()), Stamp: stamp}
	if _, err := os.Stat(b.Path); err == nil {
		return b, nil
	}
	ldflag, err := buildinfo.Encode(stamp)
	if err != nil {
		return Build{}, err
	}
	if err := os.MkdirAll(filepath.Dir(b.Path), 0o755); err != nil {
		return Build{}, fmt.Errorf("build %s: %w", version, err)
	}
	part, err := os.CreateTemp(filepath.Dir(b.Path), "build-*"+exe())
	if err != nil {
		return Build{}, fmt.Errorf("build %s: %w", version, err)
	}
	if err := part.Close(); err != nil {
		return Build{}, fmt.Errorf("build %s: %w", version, err)
	}
	defer func() { _ = os.Remove(part.Name()) }()
	cmd := exec.CommandContext(ctx, "go", "build", "-tags", tags(), "-ldflags", "-X=github.com/jatassi/slipstream/internal/buildinfo.stamp="+ldflag, "-o", part.Name(), "./cmd/slipstream")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		return Build{}, fmt.Errorf("build %s: %w\n%s", version, err, out)
	}
	if err := os.Rename(part.Name(), b.Path); err != nil {
		return Build{}, fmt.Errorf("build %s: %w", version, err)
	}
	return b, nil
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

func exe() string {
	if runtime.GOOS == "windows" {
		return ".exe"
	}
	return ""
}
