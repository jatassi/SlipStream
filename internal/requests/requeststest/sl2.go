package requeststest

import (
	"context"
	"testing"
	"time"

	"github.com/jatassi/slipstream/internal/storage"
)

// Gap is the gap Backlog search keeps between searches of Work work's
// search group group, as its due row holds it.
func (w *World) Gap(t *testing.T, work, group string) time.Duration {
	t.Helper()
	id, err := storage.ParseUUID(work)
	if err != nil {
		t.Fatal(err)
	}
	var seconds int64
	err = w.Lib().Read(t.Context(), func(ctx context.Context, r storage.Reader[storage.Library]) error {
		return r.QueryRowContext(ctx, "SELECT gap_seconds FROM grabs_due WHERE work_id = ? AND group_key = ?", id, group).Scan(&seconds)
	})
	if err != nil {
		t.Fatalf("reading the due row of %s in Work %s: %v", group, work, err)
	}
	return time.Duration(seconds) * time.Second
}
