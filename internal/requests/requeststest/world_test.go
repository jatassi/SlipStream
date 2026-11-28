package requeststest_test

import (
	"net/http"
	"slices"
	"testing"
	"testing/synctest"

	"github.com/jatassi/slipstream/internal/requests/requeststest"
)

func TestTheWorldRootsMovieAndSeriesAndDeletesAMemberWithTheGrantersBound(t *testing.T) {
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
		if !slices.Equal(types, []string{"movie", "series"}) {
			t.Fatalf("the roots are of %v, want movie and series", types)
		}
		ada := w.Admin(t, "Ada Okafor")
		if a := w.Call(t, ada, http.MethodGet, "/api/v1/counts", nil); a.Status != http.StatusOK {
			t.Fatalf("getCounts = %d %s, want 200", a.Status, a.Body)
		}
		sam := w.Member(t, "Sam Reed", nil)
		if a := w.Call(t, sam, http.MethodGet, "/api/v1/session", nil); a.Status != http.StatusOK {
			t.Fatalf("Sam's session = %d %s, want 200", a.Status, a.Body)
		}
		w.DeleteAccount(t, sam)
		if a := w.Call(t, sam, http.MethodGet, "/api/v1/session", nil); a.Status != http.StatusUnauthorized {
			t.Fatalf("Sam's session after the delete = %d %s, want 401", a.Status, a.Body)
		}
	})
}
