package e2e

import (
	"encoding/json"
	"net/http"
	"slices"
	"testing"

	"github.com/jatassi/slipstream/fakes/scenario"
	"github.com/jatassi/slipstream/fakes/world/worldtest"
)

// TestRequestsWithinTheLimitApproveAndLand signs Sam in on the requests
// Scenario, with its seeded Requests left out, and asks for The Quiet
// Orchard, which his weekly limit approves at once. The fake Indexer's
// Release is grabbed and imported, his own stream carries
// requests.my-changed, the Request reads Available, and History holds
// Request auto-approved and Request ready to watch for it.
func TestRequestsWithinTheLimitApproveAndLand(t *testing.T) {
	t.Parallel()
	s, err := scenario.Load("requests")
	if err != nil {
		t.Fatal(err)
	}
	s.Requests = nil
	run := worldtest.LaunchE2EScenario(t, s)
	sam := s.Members[slices.IndexFunc(s.Members, func(m scenario.Member) bool { return m.Requests != nil && m.Requests.AutoApprove })]
	if _, err := run.CaptureSSE(worldtest.Context(t), sam.Email, ""); err != nil {
		t.Fatal(err)
	}
	stream := worldtest.NewMessages(t, run.Manifest(), sam.Email)
	a := api(t, run)
	session := a.SignInAs("home", sam.Email, sam.PIN)

	made := a.Signed("home", session, http.MethodPost, "/api/v1/account/requests", `{"contentType":"movie","key":"9000001"}`)
	var answer struct {
		Request struct {
			ID    string `json:"id"`
			Stage string `json:"stage"`
		} `json:"request"`
	}
	if err := json.Unmarshal([]byte(made.Body), &answer); made.Status != http.StatusCreated || err != nil || answer.Request.Stage == "pending" {
		t.Fatalf("makeRequest as %s = %d %s, want 201 with the Request approved", sam.Email, made.Status, made.Body)
	}
	id := answer.Request.ID
	stream.Next("requests.my-changed")

	var detail struct {
		Stage    string `json:"stage"`
		Approval string `json:"approval"`
	}
	worldtest.Until(t, "Sam's Request reads Available", func() (bool, error) {
		decode(t, "getRequest", a.Admin("home", http.MethodGet, "/api/v1/requests/"+id, ""), &detail)
		return detail.Stage == "available", nil
	})
	if detail.Approval != "auto" {
		t.Fatalf("getRequest approval = %q, want auto", detail.Approval)
	}
	var history struct {
		Entries []struct {
			Kind string `json:"kind"`
		} `json:"entries"`
	}
	decode(t, "listHistory", a.Admin("home", http.MethodGet, "/api/v1/history?groups=requests", ""), &history)
	var kinds []string
	for _, e := range history.Entries {
		kinds = append(kinds, e.Kind)
	}
	if want := []string{"request_ready", "request_auto_approved"}; !slices.Equal(kinds, want) {
		t.Fatalf("History's requests group holds %v, newest first, want %v", kinds, want)
	}
}
