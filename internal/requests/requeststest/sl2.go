package requeststest

import (
	"testing"
	"time"

	"github.com/jatassi/slipstream/internal/grabs/grabstest"
	"github.com/jatassi/slipstream/internal/indexers"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/works"
)

// Gap is the gap Backlog search keeps between searches of Work work's
// search group group, as its due row holds it.
func (w *World) Gap(t *testing.T, work, group string) time.Duration {
	t.Helper()
	id, err := storage.ParseUUID(work)
	if err != nil {
		t.Fatal(err)
	}
	return grabstest.Gap(t, w.Lib(), works.WorkID{UUID: id}, indexers.GroupKey(group))
}
