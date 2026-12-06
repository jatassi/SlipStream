package subtitlestest

import (
	"context"
	"time"

	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/subtitles/internal/db"
)

// SearchWork counts the subtitle searches due, queued or running in r,
// and the subtitle file writes and removals due.
func SearchWork(ctx context.Context, r storage.Reader[storage.Library]) (int64, error) {
	return db.New(r).CountSearchWork(ctx, storage.FromTime(time.Now()))
}

// OpenReportRows are file's rows in open subtitle reports, oldest report
// first, each as its state and, when stored, its reason: "searching",
// "stuck has_subtitle".
func OpenReportRows(ctx context.Context, r storage.Reader[storage.Library], file files.ID) ([]string, error) {
	rows, err := db.New(r).ListOpenRowsOfFiles(ctx, []files.ID{file})
	if err != nil {
		return nil, err
	}
	var out []string
	for _, row := range rows {
		rf := row.SubtitlesReportFile
		if rf.Reason != nil {
			out = append(out, rf.State+" "+*rf.Reason)
		} else {
			out = append(out, rf.State)
		}
	}
	return out, nil
}
