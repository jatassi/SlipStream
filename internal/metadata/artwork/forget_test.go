package artwork_test

import (
	"testing"
	"time"

	"github.com/jatassi/slipstream/internal/metadata/artwork"
	"github.com/jatassi/slipstream/internal/storage"
)

// TestForget leaves a Worker's local.db with no artwork row, held or
// missing, however often it runs.
func TestForget(t *testing.T) {
	s := openStore(t, 10)
	if _, err := s.Put(t.Context(), want("/held.png"), pngOf(t, 8)); err != nil {
		t.Fatal(err)
	}
	if err := s.MarkMissing(t.Context(), want("/missing.png"), time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := artwork.Forget(t.Context(), s.local); err != nil {
			t.Fatal(err)
		}
	}
	for _, table := range []string{"artwork_entry", "artwork_blob"} {
		if n := rows(t, s.local, table); n != 0 {
			t.Errorf("%s holds %d rows after Forget, want none", table, n)
		}
	}
}

func rows(t *testing.T, local *storage.DB[storage.Local], table string) int {
	t.Helper()
	var n int
	if err := local.QueryRowContext(t.Context(), "SELECT count(*) FROM "+table).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}
