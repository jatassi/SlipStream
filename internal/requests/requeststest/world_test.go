package requeststest_test

import (
	"net/http"
	"slices"
	"testing"
	"testing/synctest"

	"github.com/jatassi/slipstream/internal/requests/requeststest"
)

func TestTheWorldCountsNoRequestsAndDeletesAMemberWithTheGrantersBound(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := requeststest.New(t)
		roots := requeststest.Decode[struct {
			Roots []struct {
				ContentType string `json:"contentType"`
			} `json:"roots"`
		}](t, w.Keyed(t, http.MethodGet, "/api/v1/roots", nil), http.StatusOK)
		var types []string
		for _, r := range roots.Roots {
			types = append(types, r.ContentType)
		}
		slices.Sort(types)
		if len(types) != 2 || types[0] == types[1] {
			t.Fatalf("the roots are of %v, want one for each of two Content Types", types)
		}
		ada := w.Admin(t, "Ada Okafor")
		counts := requeststest.Decode[struct {
			Pending *int `json:"pendingRequests"`
			Delayed *int `json:"delayedRequests"`
		}](t, w.Call(t, ada, http.MethodGet, "/api/v1/counts", nil), http.StatusOK)
		if counts.Pending == nil || *counts.Pending != 0 || counts.Delayed == nil || *counts.Delayed != 0 {
			t.Fatalf("getCounts answered pendingRequests %v and delayedRequests %v, want 0 and 0", counts.Pending, counts.Delayed)
		}
		sam := w.Member(t, "Sam Reed", nil)
		if a := w.Call(t, sam, http.MethodGet, "/api/v1/account/requests/status", nil); a.Status != http.StatusNotImplemented {
			t.Fatalf("getMyRequestsStatus = %d %s, want 501 until it is built", a.Status, a.Body)
		}
		w.DeleteAccount(t, sam)
		if a := w.Call(t, sam, http.MethodGet, "/api/v1/session", nil); a.Status != http.StatusUnauthorized {
			t.Fatalf("Sam's session after the delete = %d %s, want 401", a.Status, a.Body)
		}
	})
}
