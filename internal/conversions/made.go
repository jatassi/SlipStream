package conversions

import (
	"context"

	"github.com/jatassi/slipstream/internal/conversions/internal/db"
	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/storage"
)

// Made is what a conversion Import reads of its Conversion: what it did,
// the made file's provenance, nil once its source file or Target is
// gone, the file an adjustment replaces, its Grab and steps, and the
// source file's name.
type Made struct {
	Action     Action
	Derived    *files.Derived
	Replaces   files.ID
	Grab       storage.UUID
	Steps      *files.Stepped
	SourceName string
}

// MadeFrom is Conversion id's Made, ErrNoConversion when none has id.
func MadeFrom(ctx context.Context, r storage.Reader[storage.Library], id ID) (Made, error) {
	row, err := readRow(ctx, db.New(r), id)
	if err != nil {
		return Made{}, err
	}
	m := Made{Action: row.Action, Grab: row.Grab, SourceName: row.Snapshot.SourceName}
	switch {
	case row.Action == ActionAdjust:
		m.Replaces = value(row.SourceFile)
	case row.SourceFile != nil && row.Target != nil:
		m.Derived = &files.Derived{From: *row.SourceFile, Target: *row.Target, Version: row.Version}
	}
	if s := row.Steps; s != nil && s.Did != nil {
		m.Steps = &files.Stepped{Target: value(row.Target), Version: s.Version, Did: *s.Did}
	}
	return m, nil
}
