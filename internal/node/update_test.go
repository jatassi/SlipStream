package node

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/jatassi/slipstream/internal/backups"
	"github.com/jatassi/slipstream/internal/backups/archive"
	"github.com/jatassi/slipstream/internal/history/entry"
	"github.com/jatassi/slipstream/internal/install"
	"github.com/jatassi/slipstream/internal/lifecycle"
	"github.com/jatassi/slipstream/internal/reconciling"
	"github.com/jatassi/slipstream/internal/semver"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/storing"
	"github.com/jatassi/slipstream/internal/updates"
)

const fromVersion, toVersion, runID = "2.5.0", "2.5.1", "run-1"

// program is a tarball's program folder whose slipstream file holds the
// version it is, as a swap from 2.5.0 to 2.5.1 left it.
type program struct{ dir string }

func swappedProgram(t *testing.T) program {
	t.Helper()
	p := program{dir: shortTempDir(t)}
	for name, v := range map[string]string{"slipstream": toVersion, "slipstream.old": fromVersion} {
		if err := os.WriteFile(filepath.Join(p.dir, name), []byte(v), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	return p
}

func (p program) exe() string { return filepath.Join(p.dir, "slipstream") }

// at is the version whose files sit at the path, and whether anything is
// left beside them.
func (p program) at(t *testing.T) (version string, beside []string) {
	t.Helper()
	b, err := os.ReadFile(p.exe())
	if err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(p.dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.Name() != "slipstream" {
			beside = append(beside, e.Name())
		}
	}
	return string(b), beside
}

// started is the version a start runs and its file: the file at the path,
// or, between the two renames of a Windows swap or put-back, the .old file
// the trampoline starts in its place.
func (p program) started(t *testing.T) (version, exe string) {
	t.Helper()
	exe = p.exe()
	if _, err := os.Stat(exe); errors.Is(err, fs.ErrNotExist) {
		exe += ".old"
	}
	b, err := os.ReadFile(exe)
	if err != nil {
		t.Fatal(err)
	}
	return string(b), exe
}

// starts is the version and file a start of exe runs: p.started when a
// crash leaves exe empty.
func (p program) starts(t *testing.T, exe string) (version, file string) {
	t.Helper()
	if exe == "" {
		return p.started(t)
	}
	b, err := os.ReadFile(exe)
	if err != nil {
		t.Fatalf("start %s: %v", exe, err)
	}
	return string(b), exe
}

// run is the update record the swap from 2.5.0 to 2.5.1 wrote, at stage.
func (p program) run(stage lifecycle.UpdateStage, attempts int, backup string) *lifecycle.Update {
	return &lifecycle.Update{
		ID: runID, From: fromVersion, To: toVersion, Cause: lifecycle.CauseNow, Stage: stage, Attempts: attempts, Backup: backup,
		Moves: []lifecycle.Move{{From: filepath.Join(p.dir, ".update-2.5.1", "slipstream"), To: p.exe(), Done: true}},
		At:    map[lifecycle.UpdateStage]time.Time{lifecycle.Quiescing: time.Date(2026, 11, 27, 4, 0, 0, 0, time.UTC)},
	}
}

// onVersion is env running the binary v from p, whose Env.Restart counts
// each successor it starts.
func onVersion(env Env, v string, p program, restarts *atomic.Int32) Env {
	env.Install = install.Tarball
	env.Layout = layoutAt(p.exe(), nil)
	env.Build.Version = "v" + v
	env.Version = "v" + v
	env.Restart = func(string) error {
		restarts.Add(1)
		return nil
	}
	return env
}

func record(t *testing.T, env Env) lifecycle.Op {
	t.Helper()
	op, ok, err := env.DataDir.lifecycle(0).Read()
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		return nil
	}
	return op
}

func writeRecord(t *testing.T, env Env, op lifecycle.Op) {
	t.Helper()
	if err := env.DataDir.lifecycle(0).Advance(op); err != nil {
		t.Fatal(err)
	}
}

func updateBackups(l backups.Ledger) []string {
	var names []string
	for _, e := range l.Backups {
		if e.Trigger == archive.Update {
			names = append(names, e.Name.String())
		}
	}
	return names
}

func TestTheTrialBackupIsTakenOnceBeforeAnyMigration(t *testing.T) {
	for _, c := range []struct {
		name    string
		schema  storage.Schema[storage.Library]
		version int64
	}{
		{"with a migration pending", markerAt(false), 2},
		{"with none", marker(), 1},
	} {
		t.Run(c.name, func(t *testing.T) {
			env := oldLibrary(t)
			p := swappedProgram(t)
			writeRecord(t, env, p.run(lifecycle.UpdateSwapped, 0, ""))
			var restarts atomic.Int32
			env = onVersion(env, toVersion, p, &restarts)
			env.Test.Library = []storage.Schema[storage.Library]{c.schema}
			var listedBefore []string
			var versionBefore int64
			env.Test.BeforeUpdateStep = func(updates.UpdateStep) error {
				if u, ok := record(t, env).(*lifecycle.Update); ok && u.Backup == "" && u.Stage == lifecycle.Trial {
					listedBefore, versionBefore = updateBackups(ledgerOf(t, env)), markerVersion(t, env)
				}
				return nil
			}
			synctest.Test(t, func(t *testing.T) {
				n, _ := startInMemory(t, env)
				assertTrialBackup(t, n, listedBefore, versionBefore, c.version)
			})
		})
	}
}

// assertTrialBackup asserts n is ready on its trial's first attempt, with
// one update Backup, listed before the record named it, of the library
// before its migration to version.
func assertTrialBackup(t *testing.T, n *Node, listedBefore []string, versionBefore, version int64) {
	t.Helper()
	env := n.env
	u, ok := record(t, env).(*lifecycle.Update)
	if !ok || u.Stage != lifecycle.Trial || u.Attempts != 1 || n.phase() != PhaseReady {
		t.Fatalf("record = %+v, phase %s; want the trial's first attempt, ready", record(t, env), n.phase())
	}
	if listed := updateBackups(ledgerOf(t, env)); len(listed) != 1 || listed[0] != u.Backup || !slices.Equal(listedBefore, listed) {
		t.Fatalf("update Backups %v, listed %v before the record named %q; want one, listed first", listed, listedBefore, u.Backup)
	}
	if versionBefore != 1 || markerVersion(t, env) != version {
		t.Fatalf("marker at %d when the Backup was named, %d once open; want 1, then %d", versionBefore, markerVersion(t, env), version)
	}
}

// sabotagedDisk is the OS disk, with one change made on the first Volume
// call after armed is set: the first call the trial's Backup makes.
type sabotagedDisk struct {
	storing.Disk
	armed  *atomic.Bool
	change func(v *storing.Volume)
}

func (d sabotagedDisk) Volume(ctx context.Context, path string) (storing.Volume, error) {
	v, err := d.Disk.Volume(ctx, path)
	if d.armed.CompareAndSwap(true, false) {
		d.change(&v)
	}
	return v, err
}

func TestABackupErrorInATrialRollsBack(t *testing.T) {
	foreignKey, err := os.ReadFile(oldLibrary(t).DataDir.LibraryKey())
	if err != nil {
		t.Fatal(err)
	}
	full := func(v *storing.Volume) { v.Free = 1 }
	for _, c := range []struct {
		name string
		// before breaks env's Backup before the start; at, on the trial's
		// first Volume call.
		before func(t *testing.T, env Env)
		at     func(env Env) func(v *storing.Volume)
		exit   int
		space  bool
	}{
		{"a full Backups folder", nil, func(Env) func(*storing.Volume) { return full }, ExitOK, true},
		{"a Backups folder that can't be made", func(t *testing.T, env Env) { put(t, env.DataDir.Resolve("backups"), []byte("a file")) }, nil, ExitOK, false},
		{"a list write", nil, func(env Env) func(*storing.Volume) {
			return func(*storing.Volume) {
				if err := os.Mkdir(filepath.Join(env.DataDir.Path(), backups.IndexFile), 0o700); err != nil {
					panic(err)
				}
			}
		}, ExitOK, false},
		{"a library.key that isn't the library's", func(t *testing.T, env Env) { put(t, env.DataDir.LibraryKey(), foreignKey) }, nil, ExitTrialFailed, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			env := oldLibrary(t)
			p := swappedProgram(t)
			writeRecord(t, env, p.run(lifecycle.UpdateSwapped, 0, ""))
			var restarts atomic.Int32
			env = onVersion(env, toVersion, p, &restarts)
			if c.before != nil {
				c.before(t, env)
			}
			if c.at != nil {
				sabotage(&env, c.at(env))
			}
			synctest.Test(t, func(t *testing.T) {
				env, _ := inMemory(env)
				_, err := Start(t.Context(), env)
				if got := ExitCode(err); got != c.exit {
					t.Fatalf("start = %v (exit %d), want exit %d", err, got, c.exit)
				}
			})
			if c.exit == ExitTrialFailed {
				assertAFailedAttempt(t, env, p, restarts.Load())
				return
			}
			assertRolledBackFiles(t, env, p, restarts.Load(), c.space)
		})
	}
}

func TestAStopDuringTheTrialBackupResumesTheTrial(t *testing.T) {
	env := oldLibrary(t)
	p := swappedProgram(t)
	writeRecord(t, env, p.run(lifecycle.UpdateSwapped, 0, ""))
	var restarts atomic.Int32
	env = onVersion(env, toVersion, p, &restarts)
	stopping := env
	var stop context.CancelFunc
	sabotage(&stopping, func(*storing.Volume) { stop() })
	synctest.Test(t, func(t *testing.T) {
		stopping, _ := inMemory(stopping)
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		stop = cancel
		if _, err := Start(ctx, stopping); ExitCode(err) != ExitOK {
			t.Fatalf("start = %v (exit %d), want a stop", err, ExitCode(err))
		}
		u, ok := record(t, env).(*lifecycle.Update)
		if at, _ := p.at(t); !ok || u.Stage != lifecycle.Trial || u.Attempts != 1 || u.Backup != "" || at != toVersion || restarts.Load() != 0 {
			t.Fatalf("record %+v, %s at the path, %d restarts; want the trial's first attempt kept on %s", record(t, env), at, restarts.Load(), toVersion)
		}
		n, _ := startInMemory(t, env)
		u, ok = record(t, env).(*lifecycle.Update)
		if !ok || u.Stage != lifecycle.Trial || u.Backup == "" || n.phase() != PhaseReady || restarts.Load() != 0 {
			t.Fatalf("record %+v, phase %s, %d restarts; want the trial resumed with its Backup named", record(t, env), n.phase(), restarts.Load())
		}
	})
}

func put(t *testing.T, path string, b []byte) {
	t.Helper()
	if err := os.WriteFile(path, b, 0o600); err != nil {
		t.Fatal(err)
	}
}

// sabotage makes change on env's first Volume call once the trial began.
func sabotage(env *Env, change func(*storing.Volume)) {
	armed := new(atomic.Bool)
	env.Disk = func(data string) (storing.Disk, error) {
		d, err := OSDisk(data)
		return sabotagedDisk{Disk: d, armed: armed, change: change}, err
	}
	env.Test.BeforeUpdateStep = func(s updates.UpdateStep) error {
		armed.Store(s.Stage == lifecycle.Trial)
		return nil
	}
}

func assertAFailedAttempt(t *testing.T, env Env, p program, restarts int32) {
	t.Helper()
	at, _ := p.at(t)
	if u, ok := record(t, env).(*lifecycle.Update); !ok || u.Stage != lifecycle.Trial || u.Attempts != 1 || at != toVersion || restarts != 0 {
		t.Fatalf("record %+v, %s at the path, %d restarts; want one failed attempt on %s", record(t, env), at, restarts, toVersion)
	}
}

func assertRolledBackFiles(t *testing.T, env Env, p program, restarts int32, space bool) {
	t.Helper()
	r, ok := record(t, env).(*lifecycle.Restore)
	if !ok || r.RolledBack == nil || r.RolledBack.Reason != lifecycle.BackupFailed || r.Backup.Name != "" || (r.RolledBack.Space != nil) != space {
		t.Fatalf("record = %+v, want a files-only backup_failed rollback, space %t", record(t, env), space)
	}
	// A Windows put-back renames the running file to slipstream.new, which
	// the next start deletes.
	var aside []string
	if runtime.GOOS == "windows" {
		aside = []string{"slipstream.new"}
	}
	if at, beside := p.at(t); at != fromVersion || !slices.Equal(beside, aside) || restarts != 1 {
		t.Fatalf("%s at the path with %v beside it, %d restarts; want %s with %v beside it, started once", at, beside, restarts, fromVersion, aside)
	}
}

// historyKinds is how many History entries of kind n's library holds.
func historyKinds(t *testing.T, n *Node, kind entry.Kind) int {
	t.Helper()
	var count int
	err := n.lib.Load().db.Read(t.Context(), func(ctx context.Context, r storage.Reader[storage.Library]) error {
		return r.QueryRowContext(ctx, `SELECT count(*) FROM history_event WHERE kind = ?`, kind).Scan(&count)
	})
	if err != nil {
		t.Fatal(err)
	}
	return count
}

// runs is each updates_runs row of n's library, as "outcome reason".
func runs(t *testing.T, n *Node) []string {
	t.Helper()
	var out []string
	err := n.lib.Load().db.Read(t.Context(), func(ctx context.Context, r storage.Reader[storage.Library]) error {
		rows, err := r.QueryContext(ctx, `SELECT outcome || ' ' || coalesce(reason, '') FROM updates_runs ORDER BY ended_at, id`)
		if err != nil {
			return err
		}
		defer func() { _ = rows.Close() }()
		for rows.Next() {
			var s string
			if err := rows.Scan(&s); err != nil {
				return fmt.Errorf("scan a run: %w", err)
			}
			out = append(out, s)
		}
		return rows.Err()
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestAPassInterruptedAfterStateIsNotRolledBack(t *testing.T) {
	env, _ := testEnv(t)
	p := swappedProgram(t)
	var restarts atomic.Int32
	synctest.Test(t, func(t *testing.T) {
		controllerWithBackup(t, env)
		env := onVersion(env, toVersion, p, &restarts)
		writeRecord(t, env, p.run(lifecycle.Trial, 2, "slipstream-update.tar.zst.age"))
		state := updates.NewStateFile(filepath.Join(env.DataDir.Path(), UpdatesDir, "state.json"), 0)
		if err := state.Passed(p.run(lifecycle.Trial, 2, ""), true); err != nil {
			t.Fatal(err)
		}
		for range 2 {
			n, _ := startInMemory(t, env)
			if op := record(t, env); op != nil || n.updating.Held() {
				t.Fatalf("record %+v, gate held %t; want the pass finished", op, n.updating.Held())
			}
			if got := runs(t, n); !slices.Equal(got, []string{"passed "}) || historyKinds(t, n, updates.InstalledRow.Kind) != 1 {
				t.Fatalf("runs %v and %d Update installed, want one passed run recorded once", got, historyKinds(t, n, updates.InstalledRow.Kind))
			}
			stop(n)
		}
		if at, _ := p.at(t); at != toVersion || restarts.Load() != 0 {
			t.Fatalf("%s at the path after %d restarts, want %s kept", at, restarts.Load(), toVersion)
		}
	})
}

// takeUpdateBackup takes the update Backup a trial on env takes, and
// answers its name.
func takeUpdateBackup(t *testing.T, env Env) string {
	t.Helper()
	cfg, _, err := LoadConfig(env.DataDir, env.Environ, env.Types, env.Install)
	if err != nil {
		t.Fatal(err)
	}
	key, err := openKey(env.DataDir)
	if err != nil {
		t.Fatal(err)
	}
	disk, err := env.Disk(env.DataDir.Path())
	if err != nil {
		t.Fatal(err)
	}
	engine, err := backupsEngine(env.DataDir, cfg, disk, key.Public(), env.Version, append(LibrarySchemas(env.Types), env.Test.Library...), slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	name, err := backups.ForUpdate(t.Context(), engine, env.DataDir.LibraryDB(), cfg.Timings.Storage, func(bool) {})
	if err != nil {
		t.Fatal(err)
	}
	return name
}

func TestAnAutomaticRollbackRecordsUpdateFailedOnce(t *testing.T) {
	env, _ := testEnv(t)
	p := swappedProgram(t)
	var restarts atomic.Int32
	synctest.Test(t, func(t *testing.T) {
		_, session, apiKey := controllerWithBackup(t, env)
		to := onVersion(env, toVersion, p, &restarts)
		writeRecord(t, env, p.run(lifecycle.Trial, 2, takeUpdateBackup(t, to)))
		{
			to, _ := inMemory(to)
			if _, err := Start(t.Context(), to); ExitCode(err) != ExitOK || restarts.Load() != 1 {
				t.Fatalf("the last attempt = %v after %d restarts, want the rollback to start %s", err, restarts.Load(), fromVersion)
			}
		}
		if at, _ := p.at(t); at != fromVersion {
			t.Fatalf("%s at the path, want %s", at, fromVersion)
		}
		from := onVersion(env, fromVersion, p, &restarts)
		n, c := startInMemory(t, from)
		if op := record(t, env); op != nil || phaseOf(t, n) != reconciling.None {
			t.Fatalf("record %+v, Reconciling %v; want the rollback finished with no Reconciling", op, phaseOf(t, n))
		}
		if r := c.admin(apiKey, http.MethodGet, "/api/v1/nodes", ""); r.status != http.StatusOK {
			t.Fatalf("the API key = %d %s, want it kept", r.status, r.body)
		}
		if r := c.getSession(session); r.status != http.StatusOK {
			t.Fatalf("the session = %d %s, want it kept", r.status, r.body)
		}
		stop(n)
		// The same version failing the same way again, files only.
		second := p.run(lifecycle.Trial, 2, "")
		second.ID = "run-2"
		again := updates.RolledBackOf(*second, lifecycle.TrialFailed, nil).Restore(lifecycle.Backup{})
		for i := range again.RolledBack.Moves {
			again.RolledBack.Moves[i].Done = true
		}
		writeRecord(t, env, again)
		n, _ = startInMemory(t, from)
		if got := runs(t, n); !slices.Equal(got, []string{"rolled_back trial_failed", "rolled_back trial_failed"}) || historyKinds(t, n, updates.FailedRow.Kind) != 1 {
			t.Fatalf("runs %v and %d Update failed, want two rolled back runs recorded once", got, historyKinds(t, n, updates.FailedRow.Kind))
		}
	})
}

// crashRow is a record a start can find, with the program files beside it.
type crashRow struct {
	name string
	// files is each program file's version, and old each .old's.
	files, old string
	// staged is the version staged in .update-2.5.1, which the walk swaps in
	// first, as the Node's stop does.
	staged string
	// op is the record, none when nil.
	op func(p program, backup string) *lifecycle.Update
	// first is the file the first start runs: the one at the path when
	// empty.
	first string
	// lands is the versions the walk may end on: a swap stopped before
	// swapped ends on From.
	lands []string
}

var programFiles = []string{"ffmpeg", "slipstream"}

func (p program) lay(t *testing.T, r crashRow) {
	t.Helper()
	for _, name := range programFiles {
		put(t, filepath.Join(p.dir, name), []byte(r.files))
		if r.old != "" {
			put(t, filepath.Join(p.dir, name+".old"), []byte(r.old))
		}
		if r.staged != "" {
			if err := os.MkdirAll(filepath.Join(p.dir, ".update-2.5.1"), 0o700); err != nil {
				t.Fatal(err)
			}
			put(t, filepath.Join(p.dir, ".update-2.5.1", name), []byte(r.staged))
		}
	}
}

func (p program) moves() []lifecycle.Move {
	var moves []lifecycle.Move
	for _, name := range programFiles {
		moves = append(moves, lifecycle.Move{From: filepath.Join(p.dir, ".update-2.5.1", name), To: filepath.Join(p.dir, name), Done: true})
	}
	return moves
}

func (p program) update(stage lifecycle.UpdateStage, attempts int, backup string) *lifecycle.Update {
	u := p.run(stage, attempts, backup)
	u.Moves = p.moves()
	return u
}

// assertOneVersion asserts every program file holds v, with no staging and
// no .new beside them, and no .old once a rollback put them back.
func (p program) assertOneVersion(t *testing.T, v string) {
	t.Helper()
	for _, name := range programFiles {
		if b, err := os.ReadFile(filepath.Join(p.dir, name)); err != nil || string(b) != v {
			t.Fatalf("%s holds %q, %v; want %s", name, b, err, v)
		}
	}
	_, beside := p.at(t)
	for _, name := range beside {
		if name == "ffmpeg" || v == toVersion && strings.HasSuffix(name, ".old") {
			continue
		}
		t.Fatalf("%s left beside the program files on %s", name, v)
	}
}

func copyTree(t *testing.T, src, dst string) {
	t.Helper()
	err := filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, path)
		info, err := d.Info()
		if err != nil {
			return fmt.Errorf("copy %s: %w", rel, err)
		}
		switch {
		case d.IsDir():
			return os.MkdirAll(filepath.Join(dst, rel), info.Mode().Perm())
		case !info.Mode().IsRegular():
			return nil
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("copy %s: %w", rel, err)
		}
		return os.WriteFile(filepath.Join(dst, rel), b, info.Mode().Perm())
	})
	if err != nil {
		t.Fatal(err)
	}
}

// walk runs starts from r's record, the first stopped before its n-th
// update step, until one is ready: after a crash the binary at the path,
// after a restart the binary the restart started. The ready Node's own
// restart must start the binary at the path. It answers whether the stop
// was reached.
func (r crashRow) walk(t *testing.T, base Env, backup string, n int) bool {
	t.Helper()
	data, err := ParseDataDir(shortTempDir(t))
	if err != nil {
		t.Fatal(err)
	}
	copyTree(t, base.DataDir.Path(), data.Path())
	base.DataDir = data
	p := program{dir: shortTempDir(t)}
	p.lay(t, r)
	steps, stopped := 0, false
	crash := func(updates.UpdateStep) error {
		steps++
		if steps == n+1 {
			stopped = true
			return errCrash
		}
		return nil
	}
	op := r.record(t, base, p, backup)
	if r.staged != "" {
		swap := updates.Swap{Record: op, Moves: p.moves(), Want: semver.MustParse(toVersion)}
		for i := range swap.Moves {
			swap.Moves[i].Done = false
		}
		if err := updates.SwapFiles(t.Context(), base.DataDir.lifecycle(0), swap, crash); err != nil && !errors.Is(err, errCrash) {
			t.Fatalf("swap: %v", err)
		}
	}
	exe, restarted := "", ""
	if r.first != "" {
		exe = filepath.Join(p.dir, r.first)
	}
	for range 6 {
		var v string
		v, exe = p.starts(t, exe)
		env, _ := inMemory(onVersion(base, v, p, new(atomic.Int32)))
		env.Layout = layoutAt(exe, nil)
		env.Restart = func(exe string) error {
			restarted = exe
			return nil
		}
		env.Test.BeforeUpdateStep = crash
		node, err := Start(t.Context(), env)
		ran := exe
		exe, restarted = restarted, ""
		switch {
		case err == nil:
			r.assertReady(t, p, env, ran, v)
			if err := node.Restart(); err != nil {
				t.Fatal(err)
			}
			<-node.Done()
			if restarted != p.exe() {
				t.Fatalf("the ready Node restarts %q, want %s", restarted, p.exe())
			}
			return stopped
		case errors.Is(err, errCrash), ExitCode(err) == ExitOK:
		default:
			t.Fatalf("start = %v", err)
		}
	}
	t.Fatalf("no start was ready after six")
	return stopped
}

// assertReady asserts a ready start runs on one of r's versions with the
// record gone, and that the file ran, version v, is still there or is now
// the one at the path.
func (r crashRow) assertReady(t *testing.T, p program, env Env, ran, v string) {
	t.Helper()
	at, _ := p.at(t)
	if !slices.Contains(r.lands, at) || record(t, env) != nil {
		t.Fatalf("ready on %s with %+v left, want one of %v with no record", at, record(t, env), r.lands)
	}
	p.assertOneVersion(t, at)
	if _, err := os.Stat(ran); err != nil && at != v {
		t.Fatalf("%s ran as %s and is gone, with %s at the path", ran, v, at)
	}
}

// record writes r's record, if it has one, and returns it.
func (r crashRow) record(t *testing.T, env Env, p program, backup string) *lifecycle.Update {
	t.Helper()
	if r.op == nil {
		return nil
	}
	op := r.op(p, backup)
	writeRecord(t, env, op)
	return op
}

// TestACrashAtEachUpdateStepResumesOnOneVersion stops a start before each
// record write and file primitive of each row of the stage table, then
// starts whichever binary sits at the path until one is ready, which must
// run on one version's files with the record gone.
func TestACrashAtEachUpdateStepResumesOnOneVersion(t *testing.T) {
	base, _ := testEnv(t)
	var backup string
	synctest.Test(t, func(t *testing.T) {
		controllerWithBackup(t, base)
		backup = takeUpdateBackup(t, onVersion(base, toVersion, program{dir: shortTempDir(t)}, new(atomic.Int32)))
	})
	for _, r := range []crashRow{
		{name: "a swap from quiescing, passing", files: fromVersion, staged: toVersion, lands: []string{fromVersion, toVersion},
			op: func(p program, _ string) *lifecycle.Update { return p.update(lifecycle.Quiescing, 0, "") }},
		{name: "the attempts run out with a Backup", files: toVersion, old: fromVersion, lands: []string{fromVersion},
			op: func(p program, b string) *lifecycle.Update { return p.update(lifecycle.Trial, 2, b) }},
		{name: "the attempts run out with none", files: toVersion, old: fromVersion, lands: []string{fromVersion},
			op: func(p program, _ string) *lifecycle.Update { return p.update(lifecycle.Trial, 2, "") }},
		{name: "From started by hand at swapped", files: toVersion, old: fromVersion, first: "slipstream.old", lands: []string{toVersion},
			op: func(p program, _ string) *lifecycle.Update { return p.update(lifecycle.UpdateSwapped, 0, "") }},
		{name: "From started by hand with no record", files: toVersion, old: fromVersion, first: "slipstream.old", lands: []string{toVersion}},
		{name: "a third version at trial", files: "2.5.2", old: fromVersion, lands: []string{"2.5.2"},
			op: func(p program, _ string) *lifecycle.Update { return p.update(lifecycle.Trial, 1, "") }},
	} {
		t.Run(r.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				for n := 0; ; n++ {
					if !r.walk(t, base, backup, n) {
						return
					}
				}
			})
		})
	}
}
