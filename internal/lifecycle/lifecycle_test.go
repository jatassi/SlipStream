package lifecycle_test

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/jatassi/slipstream/internal/lifecycle"
)

// names is every file the swap can find or make.
func names() []string {
	var all []string
	for _, f := range lifecycle.SwapFiles {
		all = append(all, f, f+lifecycle.Restored, f+lifecycle.Aside)
	}
	for _, s := range []string{"-wal", "-shm"} {
		all = append(all, "library.db"+s, "library.db"+lifecycle.Aside+s)
	}
	return all
}

func apply(t *testing.T, files map[string]bool, s lifecycle.Step) {
	t.Helper()
	if !files[s.From] {
		t.Fatalf("step %v renames a file that isn't there: %v", s, files)
	}
	delete(files, s.From)
	files[s.To] = true
}

// starts is every set of live, restored and sidecar files a swap can
// begin from.
func starts() []map[string]bool {
	var start []string
	for _, f := range lifecycle.SwapFiles {
		start = append(start, f, f+lifecycle.Restored)
	}
	start = append(start, "library.db-wal", "library.db-shm")
	var all []map[string]bool
	for mask := range 1 << len(start) {
		files := map[string]bool{}
		for i, name := range start {
			if mask&(1<<i) != 0 {
				files[name] = true
			}
		}
		all = append(all, files)
	}
	return all
}

func TestPlanDerivesTheRestFromAnyPrefix(t *testing.T) {
	for _, files := range starts() {
		plan := func() []lifecycle.Step { return lifecycle.Plan(func(name string) bool { return files[name] }) }
		full := plan()
		for k, s := range full {
			if rest := plan(); !slices.Equal(rest, full[k:]) {
				t.Fatalf("after %d of %v, Plan = %v; want %v", k, full, rest, full[k:])
			}
			if s.From == "library.db"+lifecycle.Restored && (files["library.db-wal"] || files["library.db-shm"] || files["library.db"]) {
				t.Fatalf("library.db.restore moves in beside %v", files)
			}
			apply(t, files, s)
		}
		if rest := plan(); len(rest) != 0 {
			t.Fatalf("after the whole plan, Plan = %v", rest)
		}
		for _, f := range lifecycle.SwapFiles {
			if files[f+lifecycle.Restored] {
				t.Fatalf("%s.restore is still there after the swap: %v", f, files)
			}
		}
	}
}

func TestPlanMovesTheLiveFilesAsideAndTheRestoredIn(t *testing.T) {
	files := map[string]bool{"library.key": true, "library.key.restore": true, "library.db": true, "library.db-wal": true, "library.db-shm": true, "library.db.restore": true, "backups.json": true}
	got := lifecycle.Plan(func(name string) bool { return files[name] })
	want := []lifecycle.Step{
		{From: "library.key", To: "library.key.pre-restore"},
		{From: "library.key.restore", To: "library.key"},
		{From: "library.db-wal", To: "library.db.pre-restore-wal"},
		{From: "library.db-shm", To: "library.db.pre-restore-shm"},
		{From: "library.db", To: "library.db.pre-restore"},
		{From: "library.db.restore", To: "library.db"},
	}
	if !slices.Equal(got, want) {
		t.Fatalf("Plan = %v, want %v", got, want)
	}
}

func write(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

// contents is every file in dir with its body.
func contents(t *testing.T, dir string) map[string]string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, e := range entries {
		b, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		got[e.Name()] = string(b)
	}
	return got
}

var errCrash = errors.New("crash")

func TestASwapStoppedBeforeAnyStepFinishesNextTime(t *testing.T) {
	stage := func(dir string) {
		for _, f := range []string{"library.key", "backup.key", "library.db", "library.db-wal"} {
			write(t, dir, f, "old "+f)
		}
		for _, f := range lifecycle.SwapFiles {
			write(t, dir, f+lifecycle.Restored, "restored "+f)
		}
	}
	want := map[string]string{
		"library.key": "restored library.key", "library.key.pre-restore": "old library.key",
		"backup.key": "restored backup.key", "backup.key.pre-restore": "old backup.key",
		"backups.json": "restored backups.json",
		"library.db":   "restored library.db", "library.db.pre-restore": "old library.db",
		"library.db.pre-restore-wal": "old library.db-wal",
	}
	whole := t.TempDir()
	stage(whole)
	var steps int
	if err := (lifecycle.Dir{Path: whole}).Swap(func(lifecycle.Step) error { steps++; return nil }); err != nil {
		t.Fatal(err)
	}
	if got := contents(t, whole); !maps.Equal(got, want) {
		t.Fatalf("after the swap, dir = %v; want %v", got, want)
	}
	for stop := range steps {
		t.Run(strconv.Itoa(stop), func(t *testing.T) {
			d := lifecycle.Dir{Path: t.TempDir()}
			stage(d.Path)
			var i int
			err := d.Swap(func(lifecycle.Step) error {
				if i == stop {
					return errCrash
				}
				i++
				return nil
			})
			if !errors.Is(err, errCrash) {
				t.Fatalf("swap = %v, want it stopped", err)
			}
			if err := d.Swap(func(lifecycle.Step) error { return nil }); err != nil {
				t.Fatal(err)
			}
			if got := contents(t, d.Path); !maps.Equal(got, want) {
				t.Fatalf("after a swap stopped before step %d, dir = %v; want %v", stop, got, want)
			}
		})
	}
}

func TestAsideAndLeftoversDeleteOnlyTheirFiles(t *testing.T) {
	d := lifecycle.Dir{Path: t.TempDir()}
	for _, name := range names() {
		write(t, d.Path, name, name)
	}
	write(t, d.Path, "library.db.restore-wal", "")
	if err := d.Aside(); err != nil {
		t.Fatal(err)
	}
	if err := d.Leftovers(); err != nil {
		t.Fatal(err)
	}
	got := slices.Sorted(maps.Keys(contents(t, d.Path)))
	want := []string{"backup.key", "backups.json", "library.db", "library.db-shm", "library.db-wal", "library.key"}
	if !slices.Equal(got, want) {
		t.Fatalf("dir = %v, want %v", got, want)
	}
}

func restore() *lifecycle.Restore {
	return &lifecycle.Restore{
		ID:          "r1",
		Stage:       lifecycle.Staged,
		Cause:       lifecycle.ByRestore,
		Backup:      lifecycle.Backup{Name: "slipstream-20261114T040012Z-2.1.0-scheduled-7k3m.tar.zst.age", TakenAt: time.Date(2026, 11, 14, 4, 0, 12, 0, time.UTC), Version: "2.1.0", ControllerKey: []byte{1, 2}},
		NewMachine:  true,
		Remove:      []string{"node-1"},
		RemovedKeys: [][]byte{{3}},
		Typed:       true,
		Superseded:  []lifecycle.Proof{{OldKey: []byte{1, 2}, Proof: []byte{4}}},
	}
}

func TestARecordRoundTripsUntilFinished(t *testing.T) {
	d := lifecycle.Dir{Path: t.TempDir()}
	if _, ok, err := d.Read(); ok || err != nil {
		t.Fatalf("read with no record = %v, %v", ok, err)
	}
	r := restore()
	if err := d.Begin(r); err != nil {
		t.Fatal(err)
	}
	got, ok, err := d.Read()
	if err != nil || !ok || !reflect.DeepEqual(got, r) {
		t.Fatalf("read = %+v, %v, %v; want %+v", got, ok, err, r)
	}
	r.Stage = lifecycle.Swapped
	if err := d.Advance(r); err != nil {
		t.Fatal(err)
	}
	if got, _, err := d.Read(); err != nil || !reflect.DeepEqual(got, r) {
		t.Fatalf("read after Advance = %+v, %v; want %+v", got, err, r)
	}
	if err := d.Finish(); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := d.Read(); ok || err != nil {
		t.Fatalf("read after Finish = %v, %v; want no record", ok, err)
	}
	w := &lifecycle.Wipe{Stage: lifecycle.Deleting, JoinCode: "ABCD-EFGH-JKLM"}
	if err := d.Begin(w); err != nil {
		t.Fatal(err)
	}
	if got, _, err := d.Read(); err != nil || !reflect.DeepEqual(got, w) {
		t.Fatalf("read the wipe = %+v, %v; want %+v", got, err, w)
	}
	if info, err := os.Stat(filepath.Join(d.Path, lifecycle.FileName)); err != nil || (os.PathSeparator == '/' && info.Mode().Perm() != 0o600) {
		t.Fatalf("record stat = %v, %v; want mode 0600", info, err)
	}
}

// TestAnUpdateAdvancesToTheRestoreThatRollsItBack writes a rollback's
// restore over the update, as every rollback does, never by Begin.
func TestAnUpdateAdvancesToTheRestoreThatRollsItBack(t *testing.T) {
	d := lifecycle.Dir{Path: t.TempDir()}
	at := time.Date(2026, 11, 20, 4, 0, 0, 0, time.UTC)
	u := &lifecycle.Update{
		ID: "u1", From: "2.5.0", To: "2.5.1", Cause: lifecycle.CauseWindow, Stage: lifecycle.Trial, Attempts: 2, TimedOut: true,
		Moves: []lifecycle.Move{{From: ".update-2.5.1/slipstream", To: "slipstream", Done: true}},
		At:    map[lifecycle.UpdateStage]time.Time{lifecycle.Quiescing: at, lifecycle.Trial: at.Add(time.Minute)},
	}
	if err := d.Begin(u); err != nil {
		t.Fatal(err)
	}
	if got, _, err := d.Read(); err != nil || !reflect.DeepEqual(got, u) {
		t.Fatalf("read the update = %+v, %v; want %+v", got, err, u)
	}
	r := &lifecycle.Restore{ID: "r2", Stage: lifecycle.Staged, Cause: lifecycle.AutomaticRollback, RolledBack: &lifecycle.RolledBack{
		RunID: u.ID, From: u.To, To: u.From, Cause: u.Cause, StartedAt: at, Reason: lifecycle.BackupFailed, TimedOut: true,
		Space: &lifecycle.Shortfall{Folder: "/backups", Short: 5 << 20},
		Moves: []lifecycle.Move{{From: "slipstream.old", To: "slipstream"}},
	}}
	if err := d.Advance(r); err != nil {
		t.Fatal(err)
	}
	if got, _, err := d.Read(); err != nil || !reflect.DeepEqual(got, r) {
		t.Fatalf("read the update rolled back = %+v, %v; want %+v", got, err, r)
	}
}

func TestABegunRecordRefusesASecondOp(t *testing.T) {
	d := lifecycle.Dir{Path: t.TempDir()}
	if err := d.Begin(restore()); err != nil {
		t.Fatal(err)
	}
	if err := d.Begin(&lifecycle.Wipe{Stage: lifecycle.Deleting}); !errors.Is(err, lifecycle.ErrBusy) {
		t.Fatalf("second Begin = %v, want ErrBusy", err)
	}
	if got, _, err := d.Read(); err != nil || !reflect.DeepEqual(got, restore()) {
		t.Fatalf("record after a refused Begin = %+v, %v; want the first", got, err)
	}
}

// rolledBack is a restore record of cause, naming Backup backup, that
// carries rb, or nothing when rb is null.
func rolledBack(cause, backup, rb string) string {
	return fmt.Sprintf(`{"format": 1, "op": "restore", "restore": {"id": "r1", "stage": "staged", "cause": %q, "backup": {"name": %q}, "rolledBack": %s}}`, cause, backup, rb)
}

func rollback(reason, space string) string {
	return fmt.Sprintf(`{"runId": "u1", "from": "2.5.1", "to": "2.5.0", "cause": "window", "startedAt": "2026-11-20T04:00:00Z", "reason": %q, "space": %s, "moves": []}`, reason, space)
}

func update(stage, cause, extra string) string {
	return fmt.Sprintf(`{"format": 1, "op": "update", "update": {"id": "u1", "from": "2.5.0", "to": "2.5.1", "cause": %q, "stage": %q%s}}`, cause, stage, extra)
}

const fullFolder = `{"folder": "/backups", "short": 5}`

func TestReadRefusesOnlyARecordThisBinaryCantResume(t *testing.T) {
	for _, c := range []struct {
		name    string
		body    string
		refused bool
	}{
		{"newer format", `{"format": 2, "op": "update", "update": {}}`, true},
		{"unknown op", `{"format": 1, "op": "handover", "handover": {}}`, true},
		{"unknown field", `{"format": 1, "op": "wipe", "wipe": {"stage": "deleting", "joinCode": ""}, "address": "x"}`, true},
		{"unknown stage", `{"format": 1, "op": "wipe", "wipe": {"stage": "backed-up", "joinCode": ""}}`, true},
		{"another op's body", `{"format": 1, "op": "wipe", "restore": {}}`, true},
		{"two bodies", `{"format": 1, "op": "wipe", "wipe": {"stage": "deleting", "joinCode": ""}, "update": {}}`, true},
		{"not json", `{"format": 1,`, true},
		{"no format", `{"op": "wipe", "wipe": {"stage": "deleting", "joinCode": ""}}`, true},
		{"empty", ``, true},
		{"unknown update stage", update("installing", "now", ""), true},
		{"unknown update cause", update("trial", "schedule", ""), true},
		{"a restore naming an update", rolledBack("restore", "b", rollback("admin", "null")), true},
		{"a manual rollback of a failed trial", rolledBack("manual_rollback", "b", rollback("trial_failed", "null")), true},
		{"an automatic rollback of no update", rolledBack("automatic_rollback", "b", "null"), true},
		{"an automatic rollback by the Admin", rolledBack("automatic_rollback", "b", rollback("admin", "null")), true},
		{"a full folder on a failed trial", rolledBack("automatic_rollback", "", rollback("trial_failed", fullFolder)), true},
		{"a child that never started naming a Backup", rolledBack("automatic_rollback", "b", rollback("not_started", "null")), true},
		{"a failed Backup naming a Backup", rolledBack("automatic_rollback", "b", rollback("backup_failed", "null")), true},
		{"unknown rolled back cause", rolledBack("automatic_rollback", "", `{"runId": "u1", "cause": "schedule", "reason": "trial_failed", "moves": []}`), true},
		{"unknown rollback reason", rolledBack("automatic_rollback", "", rollback("gave_up", "null")), true},
		{"unknown field inside update", update("trial", "now", `, "attempts": 1, "handover": "x"`), false},
		{"unknown field inside restore", rolledBack("manual_rollback", "b", `{"runId": "u1", "cause": "rollback", "reason": "admin", "by": "sam", "byName": "Sam"}`), false},
		{"unknown field inside wipe", `{"format": 1, "op": "wipe", "wipe": {"stage": "deleting", "joinCode": "", "address": "x"}}`, false},
		{"a full folder on a failed Backup", rolledBack("automatic_rollback", "", rollback("backup_failed", fullFolder)), false},
		{"a failed trial through its Backup", rolledBack("automatic_rollback", "b", rollback("trial_failed", "null")), false},
		{"a restore", rolledBack("restore", "b", "null"), false},
	} {
		t.Run(c.name, func(t *testing.T) {
			d := lifecycle.Dir{Path: t.TempDir()}
			write(t, d.Path, lifecycle.FileName, c.body)
			_, ok, err := d.Read()
			if refused := errors.As(err, new(*lifecycle.RefusedError)); refused != c.refused || !c.refused && (!ok || err != nil) {
				t.Fatalf("read %s = %v, %v; want refused %v", c.body, ok, err, c.refused)
			}
		})
	}
}

// TestWipeDeletesTheLibraryFirstAndConvergesAcrossStops stops a wipe
// before each delete in turn, then runs it again: the deletes go in
// WipeFiles' order, library.db first, node.key and local.db stay, and
// every run ends with the library's files gone.
func TestWipeDeletesTheLibraryFirstAndConvergesAcrossStops(t *testing.T) {
	if lifecycle.WipeFiles[0] != "library.db" {
		t.Fatalf("WipeFiles %v, want library.db first", lifecycle.WipeFiles)
	}
	for at := range lifecycle.WipeFiles {
		wipeStoppedBefore(t, at)
	}
}

func wipeStoppedBefore(t *testing.T, at int) {
	t.Helper()
	stop := errors.New("stopped")
	d := lifecycle.Dir{Path: t.TempDir()}
	for _, name := range append([]string{"node.key", "local.db"}, lifecycle.WipeFiles...) {
		if err := os.WriteFile(filepath.Join(d.Path, name), []byte(name), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	var order []string
	err := d.Wipe(func(name string) error {
		if name == lifecycle.WipeFiles[at] {
			return stop
		}
		order = append(order, name)
		return nil
	})
	if !errors.Is(err, stop) || !slices.Equal(order, lifecycle.WipeFiles[:at]) {
		t.Fatalf("stopped before %s: %v after deleting %v, want %v", lifecycle.WipeFiles[at], err, order, lifecycle.WipeFiles[:at])
	}
	if err := d.Wipe(func(string) error { return nil }); err != nil {
		t.Fatal(err)
	}
	for _, name := range lifecycle.WipeFiles {
		if _, err := os.Stat(filepath.Join(d.Path, name)); !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("after the wipe resumed, %s: %v; want it gone", name, err)
		}
	}
	for _, name := range []string{"node.key", "local.db"} {
		if _, err := os.Stat(filepath.Join(d.Path, name)); err != nil {
			t.Fatalf("the wipe took %s: %v", name, err)
		}
	}
}

// A reader in another process, such as the update's supervising parent,
// reads the record while the Node replaces and deletes it, and sees
// either a whole record or none, never an error.
func TestAReadDuringReplacesAndFinishesSeesARecordOrNone(t *testing.T) {
	d := lifecycle.Dir{Path: t.TempDir(), Retry: 5 * time.Second}
	done := make(chan error, 1)
	go func() {
		for i := range 200 {
			r := restore()
			if err := d.Begin(r); err != nil {
				done <- err
				return
			}
			r.Stage = lifecycle.Swapped
			if err := d.Advance(r); err != nil {
				done <- fmt.Errorf("advance %d: %w", i, err)
				return
			}
			if err := d.Finish(); err != nil {
				done <- fmt.Errorf("finish %d: %w", i, err)
				return
			}
		}
		done <- nil
	}()
	for {
		select {
		case err := <-done:
			if err != nil {
				t.Fatal(err)
			}
			return
		default:
		}
		if _, _, err := d.Read(); err != nil {
			t.Fatalf("read while the record changes: %v", err)
		}
	}
}
