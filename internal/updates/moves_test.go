package updates

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/jatassi/slipstream/internal/install"
	"github.com/jatassi/slipstream/internal/lifecycle"
	"github.com/jatassi/slipstream/internal/semver"
)

var (
	fromVersion = semver.MustParse("2.5.0")
	toVersion   = semver.MustParse("2.5.1")
	leftover    = semver.MustParse("2.4.0")
)

var errCrash = errors.New("crash")

// program is one install of a kind on this OS at From, with To staged.
type program struct {
	data  lifecycle.Dir
	moves []lifecycle.Move
	// fromFiles are the live files From has, and toOnly the live files only
	// To has.
	fromFiles, toOnly []string
}

// updatingKinds are this OS's install kinds whose update replaces files.
func updatingKinds() []install.Kind {
	var out []install.Kind
	for _, k := range install.Kinds() {
		if k.GOOS() == runtime.GOOS && kinds[k].Replaces != Nothing {
			out = append(out, k)
		}
	}
	return out
}

func programOf(t *testing.T, k install.Kind, leftovers bool) program {
	t.Helper()
	base := t.TempDir()
	ext := ""
	if runtime.GOOS == "windows" {
		ext = ".exe"
	}
	row := kinds[k]
	l := install.Layout{
		GOOS:       runtime.GOOS,
		Executable: filepath.Join(base, "program", "slipstream"+ext),
		Environ:    []string{"APPIMAGE=" + filepath.Join(base, "SlipStream.AppImage")},
	}
	if row.Replaces == Bundle {
		l.Executable = filepath.Join(base, "SlipStream.app", "Contents", "MacOS", "slipstream")
	}
	p := program{data: lifecycle.Dir{Path: filepath.Join(base, "data")}}
	root, err := row.Root(l, p.data.Path)
	if err != nil {
		t.Fatal(err)
	}
	switch row.Replaces {
	case Files:
		from := []string{"ffmpeg" + ext, "ffprobe" + ext}
		if runtime.GOOS == "windows" {
			from = append(from, "slipstream-app.exe")
		}
		from = append(from, "slipstream"+ext)
		for _, name := range append([]string{"fpcalc" + ext}, from...) {
			p.moves = append(p.moves, lifecycle.Move{From: filepath.Join(root, ".update-2.5.1", name), To: filepath.Join(root, name)})
			writeVersion(t, filepath.Join(root, ".update-2.5.1", name), toVersion)
		}
		for _, name := range from {
			p.fromFiles = append(p.fromFiles, filepath.Join(root, name))
			writeVersion(t, filepath.Join(root, name), fromVersion)
		}
		p.toOnly = []string{filepath.Join(root, "fpcalc"+ext)}
	case AppImageFile:
		p.moves = []lifecycle.Move{{From: root + ".update", To: root}}
		p.fromFiles = []string{root}
		writeVersion(t, root, fromVersion)
		writeVersion(t, root+".update", toVersion)
	case Bundle:
		p.moves = []lifecycle.Move{{From: root + ".update", To: root}}
		for _, name := range []string{"slipstream", "slipstream-app"} {
			p.fromFiles = append(p.fromFiles, filepath.Join(root, "Contents", "MacOS", name))
			writeVersion(t, filepath.Join(root, "Contents", "MacOS", name), fromVersion)
			writeVersion(t, filepath.Join(root+".update", "Contents", "MacOS", name), toVersion)
		}
	case Nothing:
		t.Fatalf("%s replaces nothing", k)
	}
	if leftovers {
		p.leaveAsides(t, row.Replaces == Bundle)
	}
	if err := os.MkdirAll(p.data.Path, 0o700); err != nil {
		t.Fatal(err)
	}
	return p
}

// leaveAsides writes an older version's .old and .new beside each move, as
// a crash between an earlier pass and its cache step can leave them.
func (p program) leaveAsides(t *testing.T, bundle bool) {
	t.Helper()
	for _, m := range p.moves {
		for _, aside := range []string{m.To + ".old", m.To + ".new"} {
			if bundle {
				aside = filepath.Join(aside, "Contents", "MacOS", "slipstream")
			}
			writeVersion(t, aside, leftover)
		}
	}
}

// writeVersion writes a file carrying v's build stamp, as a release's
// program files do.
func writeVersion(t *testing.T, path string, v semver.Version) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, fmt.Appendf(nil, `slipstream-stamp:{"version":%q}`, v.Tag()), 0o600); err != nil {
		t.Fatal(err)
	}
}

// versionAt is the version of the file at path, "" when none is there.
func versionAt(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return ""
	}
	if err != nil {
		t.Fatal(err)
	}
	var s struct{ Version string }
	stamp, ok := strings.CutPrefix(string(b), "slipstream-stamp:")
	if err := json.Unmarshal([]byte(stamp), &s); !ok || err != nil {
		t.Fatalf("%s holds %q", path, b)
	}
	return s.Version
}

// assertOneVersion fails unless every live program file is want's. A file
// only To has may stay beside From's files, since a manifest lists it.
func (p program) assertOneVersion(t *testing.T, want semver.Version) {
	t.Helper()
	for _, f := range p.fromFiles {
		if got := versionAt(t, f); got != want.Tag() {
			t.Errorf("%s is %q, want %s", f, got, want.Tag())
		}
	}
	for _, f := range p.toOnly {
		if got := versionAt(t, f); got != toVersion.Tag() && (want.Tag() == toVersion.Tag() || got != "") {
			t.Errorf("%s is %q at %s", f, got, want.Tag())
		}
	}
}

// crashAt is a before hook that fails at its nth call, as a crash there
// would. Off Windows it also checks that no live file is missing, since a
// Unix move renames over the path.
type crashAt struct {
	t       *testing.T
	p       program
	n       int
	calls   int
	stopped bool
}

func (c *crashAt) before(UpdateStep) error {
	if runtime.GOOS != "windows" {
		for _, f := range c.p.fromFiles {
			if versionAt(c.t, f) == "" {
				c.t.Errorf("%s is missing at step %d", f, c.calls)
			}
		}
	}
	if c.calls == c.n {
		c.stopped = true
		return errCrash
	}
	c.calls++
	return nil
}

// swapStoppedAt begins the run's record and swaps until the nth step,
// answering whether it stopped there.
func swapStoppedAt(t *testing.T, p program, n int) bool {
	t.Helper()
	rec := &lifecycle.Update{ID: "run", From: fromVersion.String(), To: toVersion.String(), Cause: lifecycle.CauseNow, Stage: lifecycle.Quiescing}
	if err := p.data.Begin(rec); err != nil {
		t.Fatal(err)
	}
	c := &crashAt{t: t, p: p, n: n}
	err := SwapFiles(t.Context(), p.data, Swap{Record: rec, Moves: p.moves, Want: toVersion}, c.before)
	if c.stopped != errors.Is(err, errCrash) || (!c.stopped && err != nil) {
		t.Fatalf("SwapFiles stopped %t: %v", c.stopped, err)
	}
	return c.stopped
}

func (p program) record(t *testing.T) lifecycle.Op {
	t.Helper()
	op, ok, err := p.data.Read()
	if err != nil || !ok {
		t.Fatalf("record %v, %t: %v", op, ok, err)
	}
	return op
}

func (p program) update(t *testing.T) *lifecycle.Update {
	t.Helper()
	u, ok := p.record(t).(*lifecycle.Update)
	if !ok {
		t.Fatal("the record isn't an update")
	}
	return u
}

func (p program) restore(t *testing.T) *lifecycle.Restore {
	t.Helper()
	r, ok := p.record(t).(*lifecycle.Restore)
	if !ok {
		t.Fatal("the record isn't a restore")
	}
	return r
}

// resume does what the stage table does with the record a stopped swap
// left, and answers the version that then runs: quiescing ends with
// From's files, swapping puts every move back, and swapped runs To.
func (p program) resume(t *testing.T) semver.Version {
	t.Helper()
	u := p.update(t)
	switch u.Stage {
	case lifecycle.Quiescing:
	case lifecycle.Swapping:
		p.rollBack(t, u)
		p.putBackStoppedAt(t, -1)
	case lifecycle.UpdateSwapped:
		return toVersion
	case lifecycle.Trial:
		t.Fatal("the swap wrote trial")
	}
	return fromVersion
}

// rollBack advances the update to a restore whose put-backs are its moves
// in reverse, as a rollback does.
func (p program) rollBack(t *testing.T, u *lifecycle.Update) {
	t.Helper()
	rb := &lifecycle.RolledBack{RunID: u.ID, From: u.To, To: u.From, Cause: u.Cause, Reason: lifecycle.NotStarted}
	for _, m := range slices.Backward(u.Moves) {
		rb.Moves = append(rb.Moves, lifecycle.Move{From: m.To + ".old", To: m.To})
	}
	if err := p.data.Advance(&lifecycle.Restore{ID: "restore", Stage: lifecycle.Staged, Cause: lifecycle.AutomaticRollback, RolledBack: rb}); err != nil {
		t.Fatal(err)
	}
}

func (p program) putBackStoppedAt(t *testing.T, n int) bool {
	t.Helper()
	c := &crashAt{t: t, p: p, n: n}
	err := PutBack(t.Context(), p.data, p.restore(t), fromVersion, c.before)
	if c.stopped != errors.Is(err, errCrash) || (!c.stopped && err != nil) {
		t.Fatalf("PutBack stopped %t: %v", c.stopped, err)
	}
	return c.stopped
}

// TestASwapStoppedAtEachStepConverges stops a swap before each record write
// and file primitive, then resumes from the record as the stage table does.
func TestASwapStoppedAtEachStepConverges(t *testing.T) {
	t.Parallel()
	for _, k := range updatingKinds() {
		for _, leftovers := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/leftovers=%t", k, leftovers), func(t *testing.T) {
				t.Parallel()
				for n := 0; ; n++ {
					p := programOf(t, k, leftovers)
					stopped := swapStoppedAt(t, p, n)
					if !stopped && p.update(t).Stage != lifecycle.UpdateSwapped {
						t.Fatalf("a finished swap left the record at %s", p.update(t).Stage)
					}
					p.assertOneVersion(t, p.resume(t))
					if !stopped {
						return
					}
				}
			})
		}
	}
}

// TestAPutBackStoppedAtEachStepConverges rolls back a swap stopped at each
// step at swapping, and a finished one, stops the put-back before each of
// its steps, then puts back again from the record.
func TestAPutBackStoppedAtEachStepConverges(t *testing.T) {
	t.Parallel()
	for _, k := range updatingKinds() {
		t.Run(k.String(), func(t *testing.T) {
			t.Parallel()
			for n := 0; ; n++ {
				p := programOf(t, k, false)
				stopped := swapStoppedAt(t, p, n)
				if !stopped || p.update(t).Stage == lifecycle.Swapping {
					putBackStoppedAtEachStep(t, k, n)
				}
				if !stopped {
					return
				}
			}
		})
	}
}

// putBackStoppedAtEachStep rolls back a swap stopped at its nth step, with
// the put-back stopped at each of its own steps and then run again: every
// live file is then From's and every put-back Done.
func putBackStoppedAtEachStep(t *testing.T, k install.Kind, n int) {
	t.Helper()
	for m := 0; ; m++ {
		p := programOf(t, k, false)
		swapStoppedAt(t, p, n)
		p.rollBack(t, p.update(t))
		stopped := p.putBackStoppedAt(t, m)
		p.putBackStoppedAt(t, -1)
		p.assertOneVersion(t, fromVersion)
		for _, mv := range p.restore(t).RolledBack.Moves {
			if !mv.Done {
				t.Fatalf("swap step %d, put-back step %d: %s isn't Done", n, m, mv.To)
			}
		}
		if !stopped {
			return
		}
	}
}

func TestAStartOfAKeptCopyRunsAsTheProgramAtThePath(t *testing.T) {
	bin := filepath.Join("Programs", "SlipStream")
	app := filepath.Join("Contents", "MacOS", "slipstream")
	for exe, want := range map[string]string{
		filepath.Join(bin, "slipstream.exe.old"):                    filepath.Join(bin, "slipstream.exe"),
		filepath.Join("Applications", "SlipStream.app.old", app):    filepath.Join("Applications", "SlipStream.app", app),
		filepath.Join(bin, "slipstream.exe"):                        filepath.Join(bin, "slipstream.exe"),
		filepath.Join("Applications.old", "SlipStream.app", app):    filepath.Join("Applications.old", "SlipStream.app", app),
		filepath.Join("opt", "slipstream.old", "bin", "slipstream"): filepath.Join("opt", "slipstream.old", "bin", "slipstream"),
	} {
		if got := ProgramPath(exe); got != want {
			t.Errorf("ProgramPath(%s) = %s, want %s", exe, got, want)
		}
	}
}
