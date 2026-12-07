package requestsapi_test

import (
	"context"
	"maps"
	"net/http"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/notifications"
	"github.com/jatassi/slipstream/internal/requests"
	"github.com/jatassi/slipstream/internal/requests/requeststest"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/works"
)

// Pat comes in from SlipStream v1 with an email, a built-in Email and a
// Webhook, and has never signed in. Ada denies Pat's Request and Sam's:
// both read the denial in their list, but only Sam's Email and Webhook
// hear it.
func TestABroughtInAccountHearsOnlyInItsListUntilItSignsIn(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := requeststest.New(t, quiet, hearingCatalog)
		sink, box := w.ServeSink(t), w.ServeMail(t)
		ada, sam := w.Admin(t, "Ada Okafor"), w.Member(t, "Sam Reed", nil)
		one, _ := w.Types(t, ada)
		w.Connect(t, sam, hook(sink, "/sam", nil))
		samsID := memberAsks(t, w, sam, one, "Cobalt Ferry")

		pat, patsID := bringInPat(t, w, sink, one)

		letters, posts := len(box.Letters()), len(sink.Received())
		for _, id := range []string{samsID, patsID.String()} {
			if a := w.Call(t, ada, http.MethodPost, "/api/v1/requests/"+id+"/deny", map[string]string{"reason": "Not this week"}); a.Status != http.StatusNoContent {
				t.Fatalf("denying %s = %d %s, want 204", id, a.Status, a.Body)
			}
		}
		w.Settled(t)
		w.Advance(time.Minute)

		if got := mailedTo(t, box.Letters()[letters:]); !slices.Equal(got, []string{sam.Email}) {
			t.Errorf("the mail server received emails to %v, want one to %s", got, sam.Email)
		}
		if got := hooked(sink.Received()[posts:]); !slices.Equal(got, []string{"/sam request_denied"}) {
			t.Errorf("the Webhooks heard %v, want only Sam's denial", got)
		}
		listed := deniedIn(t, w)
		if want := map[string]int{sam.Account: 1, pat.String(): 1}; !maps.Equal(listed, want) {
			t.Errorf("the lists hold denials %v, want %v", listed, want)
		}
	})
}

// bringInPat brings in Pat, who has never signed in, with a built-in
// Email, a Webhook to sink and a Pending Request for Wren Hollow.
func bringInPat(t *testing.T, w *requeststest.World, sink *requeststest.Sink, one requeststest.Type) (identity.AccountID, requests.ID) {
	t.Helper()
	key := w.Key(t, one, "Wren Hollow")
	var pat identity.AccountID
	var id requests.ID
	w.BringIn(t, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		var err error
		if pat, err = identity.BringInIn(ctx, tx, identity.NewAccount{Email: "pat@example.test", DisplayName: "Pat Lowe"}); err != nil {
			return err
		}
		d := notifications.Draft{Name: "Hook", Provider: "webhook", On: true, Secrets: map[string]string{"url": sink.URL("/pat")}}
		if _, err := w.Dispatcher().BringInIn(ctx, tx, &pat, d); err != nil {
			return err
		}
		if err := w.Dispatcher().BringInEmailIn(ctx, tx, pat, requests.BroughtInEmail()); err != nil {
			return err
		}
		id, err = w.Requests().BringInIn(ctx, tx, requests.NewRequest{
			Type: works.TypeID(one.ID), Key: works.Key(key), Label: "Wren Hollow", Requester: &pat, MadeAt: time.Now(), Decision: requests.Pending,
		})
		return err
	})
	return pat, id
}

// deniedIn is how many denials each Account's list holds, by its id.
func deniedIn(t *testing.T, w *requeststest.World) map[string]int {
	t.Helper()
	rows, err := w.Lib().QueryContext(t.Context(), "SELECT account_id FROM notifications_member_shown WHERE kind = 'request_denied'")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var account storage.UUID
		if err := rows.Scan(&account); err != nil {
			t.Fatal(err)
		}
		out[account.String()]++
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// Every Request reads as brought in. A Request whose file a Library scan
// found is stamped Ready to watch quietly, one a Grab filled is heard,
// and an approved Request already Delayed when brought in stamps nothing
// while one Delayed later is stamped quietly. History lists every stamp.
func TestABroughtInRequestsStampsAreQuietUnlessAGrabFilledThem(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := requeststest.New(t, quiet, hearingCatalog, requeststest.ShelvesInRoots())
		w.BringAllIn()
		ada, sam := w.Admin(t, "Ada Okafor"), w.Member(t, "Sam Reed", nil)
		one, _ := w.Types(t, ada)
		readyWait(t, w, ada, 0)
		samUUID, err := storage.ParseUUID(sam.Account)
		if err != nil {
			t.Fatal(err)
		}
		samID := identity.AccountID{UUID: samUUID}
		status := func(t *testing.T, id string) staged {
			t.Helper()
			return requeststest.Decode[staged](t, w.Call(t, ada, http.MethodGet, "/api/v1/requests/"+id, nil), http.StatusOK)
		}
		approved := func(t *testing.T, title string, decided time.Time) {
			t.Helper()
			key := w.Key(t, one, title)
			w.BringIn(t, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
				_, err := w.Requests().BringInIn(ctx, tx, requests.NewRequest{
					Type: works.TypeID(one.ID), Key: works.Key(key), Label: title, Requester: &samID, MadeAt: decided,
					Decision: requests.Approved, Approval: requests.ByAdmin, DecidedAt: decided,
				})
				return err
			})
		}

		cases := []struct {
			name string
			do   func(t *testing.T)
			// heard is what Sam's list reads after, newest first; logged
			// the History kinds the case adds.
			heard  []string
			logged []string
		}{
			{
				name:   "a brought-in Request a scanned file fills",
				do:     func(t *testing.T) { approved(t, "Lanterns at Low Tide", time.Now()) },
				logged: []string{"request_ready"},
			},
			{
				name: "a Request a grabbed file fills",
				do: func(t *testing.T) {
					id := memberAsks(t, w, sam, one, "The Quiet Orchard")
					approveAsMade(t, w, ada, id)
					w.Until(t, "The Quiet Orchard is ready to watch", 3*time.Minute, func() bool { return status(t, id).AvailableAt != nil })
				},
				heard:  []string{"request_ready"},
				logged: []string{"request_ready"},
			},
			{
				name: "an approved Request Delayed when brought in",
				do: func(t *testing.T) {
					w.Add(t, one, w.Key(t, one, "Juniper Station"))
					approved(t, "Juniper Station", time.Now().AddDate(0, 0, -10))
				},
			},
			{
				name: "an approved Request Delayed later",
				do: func(t *testing.T) {
					id := memberAsks(t, w, sam, one, "Wren Hollow")
					approveAsMade(t, w, ada, id)
					unmonitor := map[string]any{"workIds": []string{*status(t, id).WorkID}, "preset": "none", "monitorNew": false, "includeAsides": false, "preview": false}
					if a := w.Call(t, ada, http.MethodPut, "/api/v1/works/monitoring", unmonitor); a.Status != http.StatusOK {
						t.Fatalf("unmonitoring = %d %s", a.Status, a.Body)
					}
				},
				logged: []string{"request_delayed"},
			},
		}
		for _, c := range cases {
			seen, stamped := newest(w.Notifications(t, sam)), stampsIn(w.History(t))
			c.do(t)
			w.Settled(t)
			var heard []string
			for _, r := range rowsAfter(w.Notifications(t, sam), seen) {
				if r.event != "request_approved" {
					heard = append(heard, r.event)
				}
			}
			if !slices.Equal(heard, c.heard) {
				t.Errorf("%s: Sam's list reads %v, want %v", c.name, heard, c.heard)
			}
			added := stampsIn(w.History(t))[len(stamped):]
			if !slices.Equal(added, c.logged) {
				t.Errorf("%s: History added stamps %v, want %v", c.name, added, c.logged)
			}
		}
	})
}

// stampsIn is each Ready to watch and Delayed kind of history, oldest
// first.
func stampsIn(history []string) []string {
	var out []string
	for _, k := range slices.Backward(history) {
		if k == "request_ready" || k == "request_delayed" {
			out = append(out, k)
		}
	}
	return out
}
