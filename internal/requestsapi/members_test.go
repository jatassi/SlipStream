package requestsapi_test

import (
	"net/http"
	"reflect"
	"testing"
	"testing/synctest"

	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/requests/requeststest"
)

type issued struct {
	Link struct {
		ID       string `json:"id"`
		Requests *struct {
			AutoApprove bool `json:"autoApprove"`
			Limits      []struct {
				ContentType string `json:"contentType"`
				Weekly      *int   `json:"weekly"`
				Present     bool   `json:"present"`
			} `json:"limits"`
		} `json:"requests"`
	} `json:"link"`
}

func link(email string, g identity.RequestGrants) map[string]any {
	return map[string]any{"email": email, "requests": g}
}

// A Signup link refuses a request grant for a type Members can't ask for
// or a weekly limit outside 0 to 100, and Send again keeps the grant.
func TestSignupLinkRequestGrants(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := requeststest.New(t)
		ada := w.Admin(t, "Ada Okafor")
		one, many := w.Types(t, ada)
		for _, c := range []struct {
			name   string
			limit  identity.RequestLimit
			status int
			code   string
		}{
			{"a type no Content Type has", identity.RequestLimit{ContentType: "shelf", Weekly: new(2)}, http.StatusConflict, "request_type_unknown"},
			{"over 100 a week", identity.RequestLimit{ContentType: one.ID, Weekly: new(101)}, http.StatusUnprocessableEntity, "request_limit_out_of_range"},
			{"under 0 a week", identity.RequestLimit{ContentType: many.ID, Weekly: new(-1)}, http.StatusUnprocessableEntity, "request_limit_out_of_range"},
		} {
			a := w.Call(t, ada, http.MethodPost, "/api/v1/signup-links", link("lin@example.test", identity.RequestGrants{Limits: []identity.RequestLimit{c.limit}}))
			if got := requeststest.Decode[struct{ Code string }](t, a, c.status); got.Code != c.code {
				t.Errorf("%s: answered %s, want %s", c.name, got.Code, c.code)
			}
		}
		grant := identity.RequestGrants{AutoApprove: true, Limits: []identity.RequestLimit{{ContentType: one.ID, Weekly: new(3)}, {ContentType: many.ID}}}
		first := requeststest.Decode[issued](t, w.Call(t, ada, http.MethodPost, "/api/v1/signup-links", link("noor@example.test", grant)), http.StatusCreated)
		again := requeststest.Decode[issued](t, w.Call(t, ada, http.MethodPost, "/api/v1/signup-links/"+first.Link.ID+"/resend", nil), http.StatusCreated)
		for _, l := range []issued{first, again} {
			r := l.Link.Requests
			if r == nil || !r.AutoApprove || len(r.Limits) != len(grant.Limits) {
				t.Fatalf("the link offers %+v, want %+v", r, grant)
			}
			for i, got := range r.Limits {
				if want := grant.Limits[i]; got.ContentType != want.ContentType || !reflect.DeepEqual(got.Weekly, want.Weekly) || !got.Present {
					t.Errorf("limit %d reads %+v, want %+v present", i, got, want)
				}
			}
		}
	})
}
