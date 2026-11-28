package requeststest

import (
	"context"
	"log/slog"
	"net/http"
	"path/filepath"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/jatassi/slipstream/fakes/scenario"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/identity/identitytest"
	"github.com/jatassi/slipstream/internal/reconciling"
	"github.com/jatassi/slipstream/internal/requests"
	"github.com/jatassi/slipstream/internal/storage"
)

// SettleEvery launches the World with a Settle window of d, for a test
// that acts between a change and the pass that follows it.
func SettleEvery(d time.Duration) Option {
	return func(s *scenario.Scenario) { s.Timings.Requests.Settle = d }
}

// Until advances the World a second at a time until ok holds, failing the
// test once within has passed.
func (w *World) Until(t *testing.T, what string, within time.Duration, ok func() bool) {
	t.Helper()
	for range within / time.Second {
		if ok() {
			return
		}
		w.Advance(time.Second)
	}
	t.Fatalf("not within %s: %s", within, what)
}

// Pace has the seedbox download release at bytes a second, so its Grab
// reports progress while it downloads.
func (w *World) Pace(t *testing.T, release string, bytes int64) {
	t.Helper()
	w.sim.Node("seedbox").Swarm().Transfer(w.sim.InfoHash(release), bytes, 0)
}

// Reconciling starts Reconciling as a restore to a new machine does, which
// waits until the Admin finishes it, or with on false finishes it.
func (w *World) Reconciling(t *testing.T, on bool) {
	t.Helper()
	if !on {
		if a := w.Keyed(t, http.MethodPost, "/api/v1/reconciling/finish", nil); a.Status >= http.StatusMultipleChoices {
			t.Fatalf("finishing Reconciling = %d %s", a.Status, a.Body)
		}
		synctest.Wait()
		return
	}
	err := w.Lib().Write(t.Context(), func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		return reconciling.Begin(ctx, tx, reconciling.BeginArgs{ID: storage.NewUUID().String(), Cause: reconciling.Restore, Backup: "requeststest", TakenAt: time.Now(), NewMachine: true})
	})
	if err != nil {
		t.Fatal(err)
	}
	reconciling.ChangedEvent.Bind(w.Hub()).Publish(t.Context(), reconciling.Changed{})
	synctest.Wait()
}

// Unmonitor has the Admin stop monitoring the level of Work id keyed
// level.
func (w *World) Unmonitor(t *testing.T, id, level string) {
	t.Helper()
	tree := Decode[struct {
		Levels []struct {
			ID  string `json:"id"`
			Key string `json:"key"`
		} `json:"levels"`
	}](t, w.Keyed(t, http.MethodGet, "/api/v1/works/"+id, nil), http.StatusOK)
	i := slices.IndexFunc(tree.Levels, func(l struct {
		ID  string `json:"id"`
		Key string `json:"key"`
	}) bool {
		return l.Key == level
	})
	if i < 0 {
		t.Fatalf("Work %s has no level %s", id, level)
	}
	body := map[string]any{"levelIds": []string{tree.Levels[i].ID}, "itemIds": []string{}, "on": false}
	if a := w.Keyed(t, http.MethodPut, "/api/v1/works/"+id+"/monitored", body); a.Status != http.StatusNoContent {
		t.Fatalf("unmonitoring %s of %s = %d %s, want 204", level, id, a.Status, a.Body)
	}
}

// Remove removes Work id from the library, leaving its files.
func (w *World) Remove(t *testing.T, id string) {
	t.Helper()
	if a := w.Keyed(t, http.MethodPost, "/api/v1/works/delete", map[string]any{"workIds": []string{id}, "files": "leave"}); a.Status != http.StatusOK {
		t.Fatalf("removing %s = %d %s, want 200", id, a.Status, a.Body)
	}
	synctest.Wait()
}

// RestoreWithout restores the library in place as a restore from a
// Backup that holds p does after p's Account was deleted: the restore's
// carry drops p, with no accounts-changed, and the Controller restarts.
func (w *World) RestoreWithout(t *testing.T, p Person) {
	t.Helper()
	pre := filepath.Join(t.TempDir(), storage.LibraryFile)
	if err := w.Lib().Snapshot(t.Context(), pre); err != nil {
		t.Fatal(err)
	}
	w.dropAccount(t, pre, p)
	tables := slices.Concat(identity.Carried, requests.Carried)
	err := w.Lib().Write(t.Context(), func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		return storage.CarryFrom(ctx, tx, pre, tables)
	})
	if err != nil {
		t.Fatal(err)
	}
	w.Restart(t)
}

// dropAccount deletes p's Account from the library.db at path, with what
// its foreign keys take along.
func (w *World) dropAccount(t *testing.T, path string, p Person) {
	t.Helper()
	id, err := storage.ParseUUID(p.Account)
	if err != nil {
		t.Fatal(err)
	}
	lib, err := storage.OpenLibrary(t.Context(), path, w.schemas, nil, storage.Timings{BusyTimeout: time.Second}, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := lib.Close(); err != nil {
			t.Error(err)
		}
	}()
	identitytest.DeleteAccount(t, lib, identity.AccountID{UUID: id})
}
