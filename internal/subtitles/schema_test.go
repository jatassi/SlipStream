package subtitles_test

import (
	"context"
	"slices"
	"testing"
	"testing/synctest"

	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/subtitles/subtitlestest"
)

const sam = `X'00000000000000000000000000000001'`

func TestTheSchemaRefusesWhatNoRecordMeans(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w, f := adopted(t)
		w.Write(reported)
		for _, c := range []struct{ name, stmt string }{
			{"a found Sidecar naming a provider", `UPDATE subtitles_sidecar SET provider = 'subdl'`},
			{"a tail with a folder", `UPDATE subtitles_sidecar SET tail = 'Subs/en.srt'`},
			{"a timed Sidecar with no match", `UPDATE subtitles_sidecar SET timed = 1`},
			{"a hash that isn't SHA-256", `UPDATE subtitles_sidecar SET sha256 = x'00'`},
			{"an audio list without its commas", `UPDATE subtitles_file SET audio = 'en'`},
			{"two open reports for one key", `INSERT INTO subtitles_report (id, item_id, work_id, language, forced, again, opened_at)
				SELECT randomblob(16), item_id, work_id, language, forced, 0, 20 FROM subtitles_report`},
			{"a closed report with no closed_at", `UPDATE subtitles_report SET closed = 'fixed'`},
			{"an open report without its Item", `UPDATE subtitles_report SET item_id = NULL`},
			{"a note on a fixed close", `UPDATE subtitles_report SET closed = 'fixed', closed_at = 20, note = 'Fine now'`},
			{"a reason on a searching file", `UPDATE subtitles_report_file SET reason = 'not_wanted'`},
			{"replaced_at without reported_again", `UPDATE subtitles_report_file SET state = 'stuck', replaced_at = 5`},
			{"reported_again without replaced_at", `UPDATE subtitles_report_file SET state = 'stuck', reason = 'reported_again'`},
			{"an earlier attempt on a stuck file", `UPDATE subtitles_report_file SET state = 'stuck', earlier_attempt = randomblob(16)`},
			{"a reporter on a passed try", `UPDATE subtitles_tried SET reporter_id = ` + sam},
			{"51 reports a day", `UPDATE subtitles_settings SET reports_per_day = 51`},
		} {
			if tryStmt(t, w, c.stmt) == nil {
				t.Errorf("the schema took %s", c.name)
			}
		}
		if err := tryStmt(t, w, `INSERT INTO subtitles_report (id, item_id, work_id, language, forced, again, opened_at, closed_at, closed)
			SELECT randomblob(16), item_id, work_id, language, forced, 0, 1, 2, 'fixed' FROM subtitles_report`); err != nil {
			t.Errorf("the schema refused a closed report beside the open one: %v", err)
		}
		err := w.Lib.Write(t.Context(), func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
			return doom(ctx, tx, w, f, "Heat/Heat.mkv", nil, files.ID{})
		})
		if err != nil {
			t.Fatal(err)
		}
		err = w.Lib.Write(t.Context(), func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
			_, err := tx.ExecContext(ctx, `DELETE FROM files_file WHERE id = ?`, f)
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		for _, table := range []string{"subtitles_file", "subtitles_want", "subtitles_sidecar"} {
			if got := query(t, w, `SELECT count(*) FROM `+table); got[0] != "0" {
				t.Errorf("%s keeps %s rows of a deleted file", table, got[0])
			}
		}
		if got := query(t, w, `SELECT count(*) FROM subtitles_removal`); got[0] != "2" {
			t.Errorf("the file's delete took its removal rows, %s left, want them kept for the Keeper", got[0])
		}
		if got := query(t, w, `SELECT "table" FROM pragma_foreign_key_check`); !slices.Equal(got, nil) {
			t.Errorf("foreign keys break in %v", got)
		}
	})
}

// reported writes an open report by Sam on the World's one file and a
// passed try of it.
func reported(ctx context.Context, tx *storage.Tx[storage.Library]) error {
	for _, stmt := range []string{
		`INSERT INTO identity_account (id, email, display_name, admin, pin_hash, created_at) VALUES (` + sam + `, 'sam@example.com', 'Sam', 0, '', 0)`,
		`INSERT INTO subtitles_report (id, item_id, work_id, language, forced, again, opened_at) SELECT randomblob(16), id, work_id, 'en', 0, 0, 10 FROM works_item`,
		`INSERT INTO subtitles_report_member (report_id, account_id, problem, filed_at, opened) SELECT id, ` + sam + `, 'out_of_sync', 10, 1 FROM subtitles_report`,
		`INSERT INTO subtitles_report_file (report_id, file_id, state) SELECT r.id, f.file_id, 'searching' FROM subtitles_report r, subtitles_file f`,
		`INSERT INTO subtitles_tried (file_id, language, forced, candidate_key, outcome, tried_at) SELECT file_id, 'en', 0, 'subdl:1', 'passed', 0 FROM subtitles_file`,
	} {
		if _, err := tx.ExecContext(ctx, stmt); err != nil {
			return err
		}
	}
	return nil
}

func tryStmt(t *testing.T, w *subtitlestest.World, stmt string) error {
	t.Helper()
	return w.Lib.Write(t.Context(), func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		_, err := tx.ExecContext(ctx, stmt)
		return err
	})
}
