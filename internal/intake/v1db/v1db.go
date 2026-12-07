// Package v1db reads a snapshot of a SlipStream v1 database, with v1's
// value rules: its three timestamp shapes and its mixed path separators.
package v1db

import (
	"fmt"
	"path"
	"strings"
	"time"

	"github.com/jatassi/slipstream/internal/storage"
)

// DB is a read-only handle on one snapshot. Read a v1 time or date column
// as CAST(col AS TEXT) into a Time, so the driver never parses it.
type DB struct{ *storage.Foreign }

// Open opens the snapshot at file for reading. Nothing else writes it.
func Open(file string) (*DB, error) {
	f, err := storage.OpenForeign(file)
	if err != nil {
		return nil, fmt.Errorf("open the v1 snapshot: %w", err)
	}
	return &DB{f}, nil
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
	var layout string
	switch {
	case len(fields) == 0:
		return time.Time{}, nil
	case len(fields) >= 3 && (fields[2][0] == '+' || fields[2][0] == '-'):
		layout, s = "2006-01-02 15:04:05.999999999 -0700", strings.Join(fields[:3], " ")
	case len(fields) == 2:
		layout = "2006-01-02 15:04:05.999999999"
	case len(fields) == 1 && len(s) == len(time.DateOnly):
		layout = time.DateOnly
	case len(fields) == 1:
		layout = time.RFC3339Nano
	default:
		return time.Time{}, fmt.Errorf("v1 time %q has no shape v1 writes", s)
	}
	t, err := time.Parse(layout, s)
	if err != nil {
		return time.Time{}, fmt.Errorf("v1 time: %w", err)
	}
	return t, nil
}

// Slashed is a v1 path with every \ made / and cleaned, as v1 compares
// paths.
func Slashed(p string) string {
	if p == "" {
		return ""
	}
	p = strings.ReplaceAll(p, `\`, "/")
	if strings.HasPrefix(p, "//") {
		return "/" + path.Clean(p[1:])
	}
	return path.Clean(p)
}
