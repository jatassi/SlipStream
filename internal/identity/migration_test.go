package identity_test

import (
	"context"
	"log/slog"
	"path/filepath"
	"testing"

	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/storage"
)

// TestTheCredentialMigrationKeepsAccountsAndLetsEmailAndPINBeUnset opens a
// library.db from before 00006 with an Account and its session, migrates
// it, and reads both back. An Account then needs neither an email nor a
// PIN, and an email still belongs to one Account.
func TestTheCredentialMigrationKeepsAccountsAndLetsEmailAndPINBeUnset(t *testing.T) {
	path := filepath.Join(t.TempDir(), storage.LibraryFile)
	log := slog.New(slog.DiscardHandler)
	id, session := storage.NewUUID(), storage.NewUUID()
	old, err := storage.OpenLibrary(t.Context(), path, []storage.Schema[storage.Library]{identity.Schema().Through(5)}, nil, storage.DefaultTimings(), log)
	if err != nil {
		t.Fatal(err)
	}
	err = old.Write(t.Context(), func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		if _, err := tx.ExecContext(ctx, `INSERT INTO identity_account (id, email, display_name, admin, pin_hash, created_at, last_sign_in_at)
			VALUES (?, 'ada@example.com', 'Ada', 1, 'hash', 1, 2)`, id); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO identity_session (id, token_hash, account_id, address, created_at, last_seen_at)
			VALUES (?, x'01', ?, '192.0.2.1', 1, 1)`, session, id)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := old.Close(); err != nil {
		t.Fatal(err)
	}
	lib, err := storage.OpenLibrary(t.Context(), path, []storage.Schema[storage.Library]{identity.Schema()}, nil, storage.DefaultTimings(), log)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = lib.Close() })

	var email, hash string
	var signedIn int64
	err = lib.QueryRowContext(t.Context(), "SELECT email, pin_hash, last_sign_in_at FROM identity_account WHERE id = ?", id).Scan(&email, &hash, &signedIn)
	if err != nil || email != "ada@example.com" || hash != "hash" || signedIn != 2 {
		t.Fatalf("Ada reads %q %q %d, %v; want her row kept", email, hash, signedIn, err)
	}
	var sessions int
	if err := lib.QueryRowContext(t.Context(), "SELECT COUNT(*) FROM identity_session WHERE account_id = ?", id).Scan(&sessions); err != nil || sessions != 1 {
		t.Fatalf("Ada has %d sessions, %v; want 1", sessions, err)
	}
	insert := func(email any) error {
		return lib.Write(t.Context(), func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
			_, err := tx.ExecContext(ctx, `INSERT INTO identity_account (id, email, display_name, admin, created_at) VALUES (?, ?, 'X', 0, 1)`, storage.NewUUID(), email)
			return err
		})
	}
	for _, c := range []struct {
		email any
		ok    bool
	}{{nil, true}, {nil, true}, {"kit@example.com", true}, {"kit@example.com", false}} {
		if err := insert(c.email); (err == nil) != c.ok {
			t.Errorf("an Account with email %v and no PIN: %v, want ok %v", c.email, err, c.ok)
		}
	}
	var fk int
	if err := lib.QueryRowContext(t.Context(), "SELECT COUNT(*) FROM pragma_foreign_key_check").Scan(&fk); err != nil || fk != 0 {
		t.Fatalf("foreign key check found %d rows, %v", fk, err)
	}
}
