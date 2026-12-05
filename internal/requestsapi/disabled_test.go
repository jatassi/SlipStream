package requestsapi_test

import (
	"net/http"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/jatassi/slipstream/internal/requests/requeststest"
)

// Rae follows Sam's Request with a Webhook and her Email on, and Ada
// disables her before approving it. Sam's Webhook and Email hear the
// approval. Once enabled again, Rae's list holds it, and nothing reached
// her Webhook or her address, then or after.
func TestADisabledReaderGetsItsRowOnly(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := requeststest.New(t, quiet, hearingCatalog)
		sink, box := w.ServeSink(t), w.ServeMail(t)
		ada, sam, rae := w.Admin(t, "Ada Okafor"), w.Member(t, "Sam Reed", nil), w.Member(t, "Rae Quinn", nil)
		one, _ := w.Types(t, ada)
		w.Connect(t, sam, hook(sink, "/sam", nil))
		w.Connect(t, rae, hook(sink, "/rae", nil))
		id := memberAsks(t, w, sam, one, "Juniper Station")
		w.FollowAs(t, rae, id)
		w.Settled(t)
		invited := len(box.Letters())

		w.Disable(t, rae)
		approveAsMade(t, w, ada, id)
		w.Settled(t)
		if a := w.Keyed(t, http.MethodPatch, "/api/v1/accounts/"+rae.Account, map[string]bool{"disabled": false}); a.Status != http.StatusOK {
			t.Fatalf("enabling Rae = %d %s, want 200", a.Status, a.Body)
		}
		w.Advance(5 * time.Minute)

		rae.Session = w.API().SignInAs("home", rae.Email, "1357")
		var events []string
		for _, r := range w.Notifications(t, rae) {
			events = append(events, r.Event)
		}
		if !slices.Equal(events, []string{"request_approved"}) {
			t.Errorf("Rae's list holds %v, want the approval", events)
		}
		if got, want := hooked(sink.Received()), []string{"/sam request_approved"}; !slices.Equal(got, want) {
			t.Errorf("the Webhooks heard %v, want %v", got, want)
		}
		if got, want := mailedTo(t, box.Letters()[invited:]), []string{sam.Email}; !slices.Equal(got, want) {
			t.Errorf("the mail server received emails to %v, want %v", got, want)
		}
	})
}
