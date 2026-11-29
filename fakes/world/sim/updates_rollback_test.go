package sim_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/jatassi/slipstream/internal/storage"
)

// passed is home on 2.5.1 after Update now passed, with 2.5.0's files
// cached and its update Backup listed.
func passed(t *testing.T) *runWorld {
	t.Helper()
	r := launchRun(t)
	r.publish("2.5.1", "2.5.0")
	r.install()
	r.w.Node("home").AwaitRestart()
	synctest.Wait()
	r.expectOn("after the pass", "2.5.1")
	return r
}

// rollBack presses Roll back with typed and answers the status.
func (r *runWorld) rollBack(typed string) int {
	r.t.Helper()
	reply := r.w.API().Admin("home", http.MethodPost, "/api/v1/updates/rollback", `{"version":"2.5.0","typed":"`+typed+`"}`)
	synctest.Wait()
	return reply.Status
}

// signedEntries is how many History entries of kind in group a signed-in
// Admin reads: the rollback replaced the API key.
func (r *runWorld) signedEntries(session, group, kind string) int {
	r.t.Helper()
	q := url.Values{"groups": {group}, "kinds": {kind}}
	reply := r.w.API().Signed("home", session, http.MethodGet, "/api/v1/history?"+q.Encode(), "")
	var page struct {
		Entries []json.RawMessage `json:"entries"`
	}
	if err := json.Unmarshal([]byte(reply.Body), &page); reply.Status != http.StatusOK || err != nil {
		r.t.Fatalf("History = %d %s", reply.Status, reply.Body)
	}
	return len(page.Entries)
}

// skipped is whether the library skips v.
func (r *runWorld) skipped(v string) bool {
	r.t.Helper()
	var at *int64
	err := r.w.Node("home").Half().Library.Read(r.t.Context(), func(ctx context.Context, rd storage.Reader[storage.Library]) error {
		return rd.QueryRowContext(ctx, `SELECT skipped_at FROM updates_versions WHERE version = ?`, v).Scan(&at)
	})
	if err != nil {
		r.t.Fatal(err)
	}
	return at != nil
}

// TestAManualRollbackStartsReconcilingAndSkipsTheVersion rolls a passed
// 2.5.1 back: the next starts put 2.5.0's files back and restore the
// update Backup, which records Backup restored, skips 2.5.1, records no
// Update failed and spends Roll back.
func TestAManualRollbackStartsReconcilingAndSkipsTheVersion(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		r := passed(t)
		r.expectLead("after the pass", "updatedToday", "rollBack", "check")
		r.call(http.MethodGet, "/api/v1/updates/rollback/preview", "", http.StatusOK)
		if status := r.rollBack("2.5.0"); status != http.StatusAccepted {
			t.Fatalf("Roll back answered %d, want 202", status)
		}
		r.w.Node("home").AwaitRestartThrough()
		synctest.Wait()
		r.expectOn("after the rollback", "2.5.0")
		if status := r.w.API().Admin("home", http.MethodGet, "/api/v1/nodes", "").Status; status != http.StatusUnauthorized {
			t.Errorf("the API key from before the rollback answered %d, want it replaced", status)
		}
		session := r.w.API().SignIn("home")
		if n := r.signedEntries(session, "backups", "backup_restored"); n != 1 {
			t.Errorf("History holds %d Backup restored entries, want 1", n)
		}
		if n := r.signedEntries(session, "updates", "update_failed"); n != 0 {
			t.Errorf("History holds %d Update failed entries, want none", n)
		}
		if !r.skipped("2.5.1") {
			t.Error("2.5.1 isn't skipped after the rollback")
		}
		if reply := r.w.API().Signed("home", session, http.MethodGet, "/api/v1/updates/rollback/preview", ""); !strings.Contains(reply.Body, `"rollback_unavailable"`) {
			t.Errorf("the preview after the rollback answered %d %s, want rollback_unavailable", reply.Status, reply.Body)
		}
	})
}

// TestARefusedRollbackLeavesNothingBesideTheProgram refuses Roll back
// while an update quiesces and with a mistyped version: each leaves no
// record and no file beside the program, and Roll back then runs clean.
func TestARefusedRollbackLeavesNothingBesideTheProgram(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		r := passed(t)
		r.publish("2.5.2", "2.5.1", "2.5.0")
		r.holdJob()
		r.call(http.MethodPost, "/api/v1/updates/install", `{"version":"2.5.2"}`, http.StatusAccepted)
		synctest.Wait()
		if code := r.problem(http.MethodPost, "/api/v1/updates/rollback", `{"version":"2.5.0","typed":"2.5.0"}`); code != "update_running" {
			t.Fatalf("Roll back while updating answered %s, want update_running", code)
		}
		r.call(http.MethodPost, "/api/v1/updates/cancel", "", http.StatusNoContent)
		close(r.release)
		synctest.Wait()
		r.expectOn("after the refusal while updating", "2.5.1")
		for _, typed := range []string{"2.5.1", "two"} {
			if status := r.rollBack(typed); status != http.StatusUnprocessableEntity {
				t.Fatalf("Roll back typed %q answered %d, want 422", typed, status)
			}
			r.expectOn("after typing "+typed, "2.5.1")
		}
		if status := r.rollBack("2.5.0"); status != http.StatusAccepted {
			t.Fatalf("Roll back answered %d, want 202", status)
		}
		r.w.Node("home").AwaitRestartThrough()
		synctest.Wait()
		r.expectOn("after the rollback", "2.5.0")
	})
}
