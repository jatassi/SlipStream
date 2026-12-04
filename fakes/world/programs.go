package world

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/jatassi/slipstream/fakes/internal/builds"
	"github.com/jatassi/slipstream/fakes/releasefeed"
	"github.com/jatassi/slipstream/fakes/scenario"
	"github.com/jatassi/slipstream/internal/install"
	"github.com/jatassi/slipstream/internal/updates/manifest"
)

// placePrograms has each Node run the binary under test, or, in a
// Scenario with an updates block, the From build in a program folder of
// its own, with the tool links and the install marker beside it. It keeps
// From and To in the run dir, linked where the volume allows, for a
// replay of the run, and signs them with the harness key for
// fake-releasefeed.
func (r *Run) placePrograms(ctx context.Context, _ *unwind) error {
	for _, n := range r.nodes {
		n.exe = r.binary.Path
	}
	if r.scenario.Updates == nil {
		return nil
	}
	from, to, err := builds.Pair(ctx)
	if err != nil {
		return err
	}
	for _, b := range []builds.Build{from, to} {
		kept := builds.At(filepath.Join(r.runDir, updateBuildsDir), b.Version).Path
		if err := os.MkdirAll(filepath.Dir(kept), 0o755); err != nil {
			return fmt.Errorf("keep %s: %w", b.Version, err)
		}
		if os.Link(b.Path, kept) == nil {
			continue
		}
		if _, err := CopyExecutable(b.Path, kept); err != nil {
			return fmt.Errorf("keep %s: %w", b.Version, err)
		}
	}
	for _, n := range r.nodes {
		if n.exe, err = r.writeProgram(n.spec, from); err != nil {
			return err
		}
	}
	r.feed, err = r.signReleases(from, to)
	return err
}

// writeProgram writes the program folder of the Node spec names, as its
// platform's install kind lays it out, and answers its executable.
func (r *Run) writeProgram(spec scenario.Node, from builds.Build) (string, error) {
	ext := filepath.Ext(r.binary.Path)
	folder := filepath.Join(r.runDir, "nodes", spec.Name, "program")
	exe := filepath.Join(folder, install.Executable+ext)
	kind := map[string]install.Kind{"linux": install.Tarball, "windows": install.ZIP, "darwin": install.App}[runtime.GOOS]
	if runtime.GOOS == "darwin" {
		exe = filepath.Join(folder, install.ProductName+".app", "Contents", "MacOS", install.Executable)
	}
	if spec.Install == "docker" {
		kind = install.Docker
	}
	if err := os.MkdirAll(filepath.Dir(exe), 0o755); err != nil {
		return "", fmt.Errorf("node %s's program folder: %w", spec.Name, err)
	}
	if _, err := CopyExecutable(from.Path, exe); err != nil {
		return "", fmt.Errorf("node %s's program folder: %w", spec.Name, err)
	}
	for _, tool := range []string{"ffmpeg", "ffprobe", "dovi_tool"} {
		if err := linkTool(filepath.Join(r.runDir, "bin", tool+ext), filepath.Join(filepath.Dir(exe), tool+ext)); err != nil {
			return "", fmt.Errorf("node %s's program folder: %s: %w", spec.Name, tool, err)
		}
	}
	marker := install.MarkerPath(install.Layout{GOOS: runtime.GOOS, Executable: exe})
	if err := os.MkdirAll(filepath.Dir(marker), 0o755); err != nil {
		return "", fmt.Errorf("node %s's program folder: %w", spec.Name, err)
	}
	if err := install.Write(marker, kind); err != nil {
		return "", fmt.Errorf("node %s's program folder: %w", spec.Name, err)
	}
	r.log.Info("program folder written", "node", spec.Name, "executable", exe, "install", kind.String(), "version", from.Version)
	return exe, nil
}

// signReleases is To and From as fake-releasefeed lists them, newest
// first, each listing its program for this platform and signed by the
// Scenario's harness key, To with the Scenario's cues. From was published
// two days ago, and To an hour ago, inside the automatic install's wait.
func (r *Run) signReleases(from, to builds.Build) ([]releasefeed.Release, error) {
	key, err := builds.Key(r.scenario.Seed)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	var out []releasefeed.Release
	for _, b := range []struct {
		build     builds.Build
		published time.Time
	}{{to, now.Add(-time.Hour)}, {from, now.Add(-48 * time.Hour)}} {
		data, err := os.ReadFile(b.build.Path)
		if err != nil {
			return nil, fmt.Errorf("release %s: %w", b.build.Version, err)
		}
		version := strings.TrimPrefix(b.build.Version, "v")
		rel, err := releasefeed.Signed(key, version, b.published, "- the harness's release "+version, runtime.GOOS, runtime.GOARCH,
			map[string][]byte{filepath.Base(b.build.Path): data})
		if err == nil && runtime.GOOS == "darwin" {
			var bundle []byte
			if bundle, err = r.appBundle(data); err == nil {
				rel, err = rel.WithWhole(key, manifest.App, "slipstream.app.zip", bundle)
			}
		}
		if err == nil && b.build.Version == builds.To && len(r.scenario.Updates.Cues) > 0 {
			rel, err = rel.Cued(key, r.scenario.Updates.Cues...)
		}
		if err != nil {
			return nil, err
		}
		out = append(out, rel)
	}
	return out, nil
}

// appBundle is the .app.zip of a macOS program folder writeProgram lays
// out, as ditto zips the release's bundle: program in Contents/MacOS with
// the tool links beside it, and the App marker in Contents/Resources.
func (r *Run) appBundle(program []byte) ([]byte, error) {
	app := install.ProductName + ".app/Contents/"
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	add := func(name string, mode fs.FileMode, body []byte) error {
		h := &zip.FileHeader{Name: app + name, Method: zip.Deflate}
		h.SetMode(mode)
		w, err := zw.CreateHeader(h)
		if err == nil {
			_, err = w.Write(body)
		}
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		return nil
	}
	err := add("MacOS/"+install.Executable, 0o755, program)
	for _, tool := range []string{"ffmpeg", "ffprobe", "dovi_tool"} {
		err = errors.Join(err, add("MacOS/"+tool, fs.ModeSymlink|0o777, []byte(filepath.Join(r.runDir, "bin", tool))))
	}
	err = errors.Join(err, add("Resources/"+install.MarkerName, 0o644, []byte(install.App.String()+"\n")), zw.Close())
	if err != nil {
		return nil, fmt.Errorf("the app bundle: %w", err)
	}
	return buf.Bytes(), nil
}

// updateBuildsDir holds an updates run's From and To, as Ship lays them
// out.
const updateBuildsDir = "builds"

// UpdateBuildsVar names a folder of From and To an updates Scenario runs
// instead of building them.
const UpdateBuildsVar = builds.ShippedVar

// ShipUpdateBuilds builds the From and To an updates Scenario runs into
// out, for a machine with no Go toolchain to run with
// TEST_FAKEWORLD_UPDATE_BUILDS naming out.
func ShipUpdateBuilds(ctx context.Context, out string) error {
	return builds.Ship(ctx, out)
}
