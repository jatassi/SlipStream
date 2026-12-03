package certificates_test

import (
	"context"
	"testing"

	"github.com/jatassi/slipstream/internal/certificates"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/storage/storagetest"
)

// TestForget leaves a Worker's local.db with no certificate, key or ACME
// account, however often it runs.
func TestForget(t *testing.T) {
	local := storagetest.Local(t, certificates.LocalSchema())
	err := local.Write(t.Context(), func(ctx context.Context, tx *storage.Tx[storage.Local]) error {
		if _, err := tx.ExecContext(ctx, `INSERT INTO certificates_state (id, name, source_id, chain_pem, key_pem, not_before, not_after, attempt)
			VALUES (1, 'home.example', x'01', x'02', x'03', 1, 2, 'idle')`); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, "INSERT INTO certificates_account (directory, key_pem) VALUES ('https://acme.example/dir', x'04')")
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := certificates.Forget(t.Context(), local); err != nil {
			t.Fatal(err)
		}
	}
	for _, table := range []string{"certificates_state", "certificates_account"} {
		var n int
		if err := local.QueryRowContext(t.Context(), "SELECT count(*) FROM "+table).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 0 {
			t.Errorf("%s holds %d rows after Forget, want none", table, n)
		}
	}
}
