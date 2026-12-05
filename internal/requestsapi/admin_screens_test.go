package requestsapi_test

import (
	"net/http"
	"slices"
	"testing"
	"testing/synctest"

	"github.com/jatassi/slipstream/internal/requests/requeststest"
)

// Sam owns a Webhook to a private address, which the approval of his
// Request pauses, while Ada's bell is off. Ada's Webhook to the Sink is the
// one connection her list, the Notifying Role's reach test and her live
// events know; Sam's reaches none of them, nor Health.
func TestMemberConnectionsStayOffTheAdminsScreens(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := requeststest.New(t, quiet, hearingCatalog)
		sink := w.ServeSink(t)
		ada, sam := w.Admin(t, "Ada Okafor"), w.Member(t, "Sam Reed", nil)
		one, _ := w.Types(t, ada)
		ok := func(t *testing.T, what string, a requeststest.Answer) {
			t.Helper()
			if a.Status >= http.StatusMultipleChoices {
				t.Fatalf("%s = %d %s", what, a.Status, a.Body)
			}
		}
		ok(t, "turning Ada's bell off", w.Call(t, ada, http.MethodPatch, "/api/v1/notifications/bell", map[string][]string{"events": {}}))
		before := len(w.Events(t, ada))
		ok(t, "adding Ada's Webhook", w.Call(t, ada, http.MethodPost, "/api/v1/notifications/connections", map[string]any{
			"name": "Ada's hook", "provider": "webhook", "on": true, "events": []string{}, "secrets": map[string]string{"url": sink.URL("/ada")},
		}))
		if got := w.Events(t, ada)[before:]; !slices.Contains(got, "notifications.changed") {
			t.Fatalf("Ada's stream received %v for her own Webhook, want notifications.changed", got)
		}

		before = len(w.Events(t, ada))
		w.Connect(t, sam, map[string]any{"name": "Sam's hook", "provider": "webhook", "on": true, "secrets": map[string]string{"url": "http://192.168.1.20:8123/hook"}})
		approveAsMade(t, w, ada, memberAsks(t, w, sam, one, "Juniper Station"))
		w.Settled(t)
		mine := requeststest.Decode[struct {
			Connections []struct {
				Status struct {
					Shown string `json:"shown"`
				} `json:"status"`
			} `json:"connections"`
		}](t, w.Call(t, sam, http.MethodGet, "/api/v1/account/notifications/connections", nil), http.StatusOK)
		if len(mine.Connections) != 1 || mine.Connections[0].Status.Shown != "paused" {
			t.Fatalf("Sam's connections read %+v, want his Webhook paused", mine.Connections)
		}

		if got := w.Events(t, ada)[before:]; slices.Contains(got, "notifications.changed") {
			t.Errorf("Ada's stream received %v while only Sam's connection changed, want no notifications.changed", got)
		}
		listed := requeststest.Decode[struct {
			Connections []struct {
				Name string `json:"name"`
			} `json:"connections"`
		}](t, w.Call(t, ada, http.MethodGet, "/api/v1/notifications/connections", nil), http.StatusOK).Connections
		if len(listed) != 1 || listed[0].Name != "Ada's hook" {
			t.Errorf("Ada's connections are %+v, want only her own Webhook", listed)
		}
		if got := reachTargets(t, w, ada); !slices.Equal(got, []string{"192.0.2.80:80"}) {
			t.Errorf("the Notifying Role's reach test ran against %v, want only the Sink Ada's Webhook posts to", got)
		}
		if got := notificationItems(t, w); len(got) != 0 {
			t.Errorf("Health's Notifications items are %v, want none", got)
		}
	})
}

// boardSeat is one Node on the Roles board.
type boardSeat struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Assigned []string `json:"assigned"`
}

// reachTargets is each target the reach test runs against when the
// seedbox gains the Notifying Role.
func reachTargets(t *testing.T, w *requeststest.World, ada requeststest.Person) []string {
	t.Helper()
	board := requeststest.Decode[struct {
		Basis string      `json:"basis"`
		Nodes []boardSeat `json:"nodes"`
	}](t, w.Call(t, ada, http.MethodGet, "/api/v1/nodes/roles", nil), http.StatusOK)
	seedbox := board.Nodes[slices.IndexFunc(board.Nodes, func(n boardSeat) bool { return n.Name == "seedbox" })]
	plan := requeststest.Decode[struct {
		Checks []struct {
			Role   string `json:"role"`
			Target string `json:"target"`
		} `json:"checks"`
	}](t, w.Call(t, ada, http.MethodPost, "/api/v1/nodes/roles/plan", map[string]any{
		"basis": board.Basis, "test": true,
		"set": []map[string]any{{"nodeId": seedbox.ID, "roles": append(seedbox.Assigned, "notifying")}},
	}), http.StatusOK)
	var out []string
	for _, c := range plan.Checks {
		if c.Role == "notifying" && c.Target != "" {
			out = append(out, c.Target)
		}
	}
	return out
}
