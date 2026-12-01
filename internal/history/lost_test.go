package history_test

import (
	"context"
	"path/filepath"
	"testing"
	"testing/synctest"
	"time"

	"github.com/jatassi/slipstream/internal/history"
	"github.com/jatassi/slipstream/internal/history/entry"
	"github.com/jatassi/slipstream/internal/notifications"
	"github.com/jatassi/slipstream/internal/notifications/notificationstest"
	"github.com/jatassi/slipstream/internal/secret"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/storage/storagetest"
	"github.com/jatassi/slipstream/internal/works"
)

var (
	grabbedRow    = notedAs("grabbed", entry.Grabs, works.Noun{One: "Grab", Many: "Grabs"})
	grabFailedRow = notedAs("grab_failed", entry.Grabs, works.Noun{})
	importedRow   = notedAs("imported", entry.Imports, works.Noun{One: "Import", Many: "Imports"})
	upgradedRow   = notedAs("upgraded", entry.Imports, works.Noun{One: "Import", Many: "Imports"})
)

// TestCountSinceCountsTheGrabsAndImportsFromItsTime records one entry an
// hour, then counts from each hour.
func TestCountSinceCountsTheGrabsAndImportsFromItsTime(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		lib := storagetest.Library(t, notificationstest.Schemas()...)
		w := notificationstest.Over(t, lib, filepath.Join(t.TempDir(), secret.KeyFile), notifications.DefaultTimings(),
			notificationstest.Owner{Name: "lost", Rows: []entry.Entry{grabbedRow, grabFailedRow, importedRow, upgradedRow}})
		rec := w.Recorder("lost")
		start := time.Now()
		for _, row := range []entry.Row[noted]{grabbedRow, importedRow, grabFailedRow, upgradedRow, grabbedRow} {
			err := lib.Write(t.Context(), func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
				return row.Record(ctx, tx, rec, noted{Name: string(row.Kind)})
			})
			if err != nil {
				t.Fatal(err)
			}
			time.Sleep(time.Hour)
		}
		for _, r := range []struct {
			hours int
			want  history.Lost
		}{
			{0, history.Lost{Grabs: 2, Imports: 2}},
			{1, history.Lost{Grabs: 1, Imports: 2}},
			{2, history.Lost{Grabs: 1, Imports: 1}},
			{4, history.Lost{Grabs: 1}},
			{5, history.Lost{}},
		} {
			var got history.Lost
			err := lib.Read(t.Context(), func(ctx context.Context, rd storage.Reader[storage.Library]) error {
				var err error
				got, err = history.CountSince(ctx, rd, start.Add(time.Duration(r.hours)*time.Hour))
				return err
			})
			if err != nil || got != r.want {
				t.Errorf("since hour %d: %+v, %v; want %+v", r.hours, got, err, r.want)
			}
		}
	})
}
