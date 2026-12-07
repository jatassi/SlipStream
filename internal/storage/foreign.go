package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

var (
	// ErrNotADatabase is a foreign file that isn't SQLite, or whose copy
	// fails quick_check.
	ErrNotADatabase = errors.New("not a readable SQLite database")
	// ErrWALWithoutSHM is a foreign file with a -wal beside it and no -shm.
	// SQLite would create the -shm in the file's folder to read the WAL.
	ErrWALWithoutSHM = errors.New("the database has a -wal file and no -shm file beside it")
)

// CopyForeign copies the SQLite file at src, which another program may
// have open, to dst with mode 0600. It never writes src's folder: src
// opens read-only, or immutable when no -wal is beside it, so the program
// that owns it is stopped. The copy is VACUUM INTO dst+".part", which
// takes what is still in the WAL, then quick_check on the copy, then a
// rename. Any earlier dst+".part" is removed first. t times the read
// of src.
func CopyForeign(ctx context.Context, src, dst string, t Timings) (err error) {
	part := dst + ".part"
	if err := removeIfThere(part); err != nil {
		return err
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, removeIfThere(part))
		}
	}()
	immutable, err := stopped(src)
	if err != nil {
		return err
	}
	if err := foreignVacuum(ctx, src, immutable, part, t); err != nil {
		return err
	}
	if err := foreignCheck(ctx, part); err != nil {
		return err
	}
	if err := os.Chmod(part, 0o600); err != nil {
		return fmt.Errorf("make the copy private: %w", err)
	}
	if err := os.Rename(part, dst); err != nil {
		return fmt.Errorf("finish the copy: %w", err)
	}
	return nil
}

// stopped reports whether src has no -wal beside it. A -wal with no -shm
// is ErrWALWithoutSHM.
func stopped(src string) (bool, error) {
	wal, err := exists(src + "-wal")
	if err != nil || !wal {
		return !wal, err
	}
	shm, err := exists(src + "-shm")
	if err != nil {
		return false, err
	}
	if !shm {
		return false, fmt.Errorf("%s: %w", filepath.Base(src), ErrWALWithoutSHM)
	}
	return false, nil
}

func exists(p string) (bool, error) {
	_, err := os.Lstat(p)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return false, nil
	case err != nil:
		return false, fmt.Errorf("look beside the database: %w", err)
	}
	return true, nil
}

func foreignVacuum(ctx context.Context, src string, immutable bool, part string, t Timings) (err error) {
	if _, err := os.Stat(src); err != nil {
		return fmt.Errorf("open the database: %w", err)
	}
	name := dsn(src, policy{}, t, roleForeign)
	if immutable {
		name += "&immutable=1"
	}
	conn, err := sql.Open("sqlite", name)
	if err != nil {
		return fmt.Errorf("open %s: %w", filepath.Base(src), err)
	}
	defer func() { err = errors.Join(err, conn.Close()) }()
	conn.SetMaxOpenConns(1)
	if _, err := conn.ExecContext(ctx, "VACUUM INTO ?", part); err != nil {
		return notADatabaseOr(fmt.Errorf("copy %s: %w", filepath.Base(src), err))
	}
	return nil
}

func foreignCheck(ctx context.Context, part string) (err error) {
	conn, err := sql.Open("sqlite", dsn(part, policy{}, unshared, roleInspect))
	if err != nil {
		return fmt.Errorf("open the copy: %w", err)
	}
	defer func() { err = errors.Join(err, conn.Close()) }()
	var result string
	if err := conn.QueryRowContext(ctx, "PRAGMA quick_check(1)").Scan(&result); err != nil {
		return notADatabaseOr(fmt.Errorf("check the copy: %w", err))
	}
	if result != "ok" {
		return fmt.Errorf("%w: quick_check: %s", ErrNotADatabase, result)
	}
	return nil
}

func notADatabaseOr(err error) error {
	if serr, ok := errors.AsType[*sqlite.Error](err); ok {
		switch serr.Code() & 0xff {
		case sqlite3.SQLITE_NOTADB, sqlite3.SQLITE_CORRUPT:
			return fmt.Errorf("%w: %w", ErrNotADatabase, err)
		}
	}
	return err
}

func removeIfThere(p string) error {
	if err := os.Remove(p); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("remove the partial copy: %w", err)
	}
	return nil
}

// Foreign is a read-only handle on a private copy of another program's
// SQLite file, such as one CopyForeign made. The schema is that
// program's, so no query of it is generated: its reader writes them.
type Foreign struct{ db *sql.DB }

// OpenForeign opens the copy at file for reading. Nothing writes it
// while it is open.
func OpenForeign(file string) (*Foreign, error) {
	db, err := sql.Open("sqlite", dsn(file, policy{}, unshared, roleInspect)+"&immutable=1")
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", filepath.Base(file), err)
	}
	return &Foreign{db: db}, nil
}

func (f *Foreign) Close() error {
	if err := f.db.Close(); err != nil {
		return fmt.Errorf("close the foreign database: %w", err)
	}
	return nil
}

func (f *Foreign) Query(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	rows, err := f.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query the foreign database: %w", err)
	}
	return rows, nil
}

func (f *Foreign) QueryRow(ctx context.Context, query string, args ...any) *sql.Row {
	return f.db.QueryRowContext(ctx, query, args...)
}
