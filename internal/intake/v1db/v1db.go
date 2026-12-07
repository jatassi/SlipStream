// Package v1db reads a snapshot of a SlipStream v1 database, with v1's
// value rules: its three timestamp shapes and its mixed path separators.
package v1db

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"path"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite" // the driver every SlipStream database is read with
)

// DB is a read-only handle on one snapshot.
type DB struct{ db *sql.DB }

// Open opens the snapshot at file for reading. Nothing else writes it.
func Open(file string) (*DB, error) {
	slashed := filepath.ToSlash(file)
	if filepath.VolumeName(file) != "" {
		slashed = "/" + slashed
	}
	db, err := sql.Open("sqlite", "file:"+(&url.URL{Path: slashed}).EscapedPath()+"?mode=ro&immutable=1")
	if err != nil {
		return nil, fmt.Errorf("open the v1 snapshot: %w", err)
	}
	return &DB{db: db}, nil
}

func (d *DB) Close() error { return d.db.Close() }

// Query reads rows. Read a v1 time or date column as CAST(col AS TEXT)
// into a Time, so the driver never parses it.
func (d *DB) Query(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	return d.db.QueryContext(ctx, query, args...)
}

func (d *DB) QueryRow(ctx context.Context, query string, args ...any) *sql.Row {
	return d.db.QueryRowContext(ctx, query, args...)
}

// Time is a v1 timestamp read as text. SQL defaults are UTC
// "2006-01-02 15:04:05"; times Go wrote are t.String(), read by their
// numeric offset whatever the zone name, without the monotonic suffix; a
// date alone is midnight UTC. NULL and "" are zero.
type Time struct{ time.Time }

func (t *Time) Scan(src any) error {
	var s string
	switch v := src.(type) {
	case nil:
		t.Time = time.Time{}
		return nil
	case string:
		s = v
	case []byte:
		s = string(v)
	default:
		return fmt.Errorf("v1 time: %T isn't text; read it as CAST(col AS TEXT)", src)
	}
	parsed, err := ParseTime(s)
	if err != nil {
		return err
	}
	t.Time = parsed
	return nil
}

// ParseTime reads one v1 timestamp as Time.Scan does.
func ParseTime(s string) (time.Time, error) {
	fields := strings.Fields(s)
	switch {
	case len(fields) == 0:
		return time.Time{}, nil
	case len(fields) >= 3 && (fields[2][0] == '+' || fields[2][0] == '-'):
		return time.Parse("2006-01-02 15:04:05.999999999 -0700", strings.Join(fields[:3], " "))
	case len(fields) == 2:
		return time.Parse("2006-01-02 15:04:05.999999999", s)
	case len(fields) == 1 && len(s) == len(time.DateOnly):
		return time.Parse(time.DateOnly, s)
	case len(fields) == 1:
		return time.Parse(time.RFC3339Nano, s)
	}
	return time.Time{}, fmt.Errorf("v1 time %q has no shape v1 writes", s)
}

// Slashed is a v1 path with every \ made / and cleaned, as v1 compares
// paths.
func Slashed(p string) string {
	if p == "" {
		return ""
	}
	return path.Clean(strings.ReplaceAll(p, `\`, "/"))
}
