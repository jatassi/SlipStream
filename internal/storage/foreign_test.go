package storage_test

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"

	"github.com/jatassi/slipstream/internal/storage"
)

// foreignWriter is another program's SQLite file in WAL mode with rows
// left in its WAL, open until the test ends unless closed.
func foreignWriter(t *testing.T, dir string, rows int) *sql.DB {
	t.Helper()
	src := filepath.Join(dir, "slipstream.db")
	w, err := sql.Open("sqlite", "file:"+filepath.ToSlash(src)+"?_pragma=journal_mode(WAL)&_pragma=wal_autocheckpoint(0)")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = w.Close() })
	w.SetMaxOpenConns(1)
	if _, err := w.ExecContext(t.Context(), "CREATE TABLE movies (id INTEGER PRIMARY KEY, title TEXT NOT NULL)"); err != nil {
		t.Fatal(err)
	}
	for range rows {
		if _, err := w.ExecContext(t.Context(), "INSERT INTO movies (title) VALUES ('Heat')"); err != nil {
			t.Fatal(err)
		}
	}
	return w
}

func names(t *testing.T, dir string) []string {
	t.Helper()
	es, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range es {
		out = append(out, e.Name())
	}
	return out
}

const foreignRows = 3

func runningSource(t *testing.T, dir string) string {
	t.Helper()
	foreignWriter(t, dir, foreignRows)
	return filepath.Join(dir, "slipstream.db")
}

func stoppedSource(t *testing.T, dir string) string {
	t.Helper()
	if err := foreignWriter(t, dir, foreignRows).Close(); err != nil {
		t.Fatal(err)
	}
	return filepath.Join(dir, "slipstream.db")
}

// walWithoutSHM is a running program's file and -wal copied without the
// -shm, as a crash and a cleanup can leave them.
func walWithoutSHM(t *testing.T, dir string) string {
	t.Helper()
	live := t.TempDir()
	foreignWriter(t, live, foreignRows)
	for _, name := range []string{"slipstream.db", "slipstream.db-wal"} {
		b, err := os.ReadFile(filepath.Join(live, name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return filepath.Join(dir, "slipstream.db")
}

func notSQLite(t *testing.T, dir string) string {
	t.Helper()
	p := filepath.Join(dir, "notes.db")
	if err := os.WriteFile(p, []byte("not a database, but long enough to have a header of its own"), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestCopyForeignNeverWritesTheSourceFolder(t *testing.T) {
	for _, c := range []struct {
		name   string
		source func(t *testing.T, dir string) string
		want   error
	}{
		{"a running program's file", runningSource, nil},
		{"a stopped program's file", stoppedSource, nil},
		{"a -wal with no -shm", walWithoutSHM, storage.ErrWALWithoutSHM},
		{"a file that isn't SQLite", notSQLite, storage.ErrNotADatabase},
	} {
		t.Run(c.name, func(t *testing.T) {
			src := c.source(t, t.TempDir())
			before := names(t, filepath.Dir(src))
			out := t.TempDir()
			dst := filepath.Join(out, "run.db")
			if err := os.WriteFile(dst+".part", []byte("a copy a crash left"), 0o600); err != nil {
				t.Fatal(err)
			}

			err := storage.CopyForeign(t.Context(), src, dst, storage.DefaultTimings())

			if after := names(t, filepath.Dir(src)); !slices.Equal(after, before) {
				t.Errorf("the source folder holds %q after the copy, want %q", after, before)
			}
			if !errors.Is(err, c.want) {
				t.Fatalf("CopyForeign = %v, want %v", err, c.want)
			}
			want := []string{"run.db"}
			if c.want != nil {
				want = nil
			}
			if got := names(t, out); !slices.Equal(got, want) {
				t.Fatalf("the copy's folder holds %q, want %q", got, want)
			}
			if c.want == nil {
				holdsTheRows(t, dst)
			}
		})
	}
}

func holdsTheRows(t *testing.T, dst string) {
	t.Helper()
	if info, err := os.Stat(dst); err != nil || runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Errorf("the copy is %v, %v; want mode 0600", info, err)
	}
	copied, err := sql.Open("sqlite", "file:"+filepath.ToSlash(dst)+"?mode=ro")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = copied.Close() }()
	var n int
	if err := copied.QueryRowContext(t.Context(), "SELECT count(*) FROM movies").Scan(&n); err != nil || n != foreignRows {
		t.Errorf("the copy holds %d movies, %v; want %d", n, err, foreignRows)
	}
}
