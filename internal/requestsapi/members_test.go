package requestsapi_test

import (
	"fmt"
	"net/http"
	"reflect"
	"slices"
	"strings"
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

type typeUse struct {
	ContentType string `json:"contentType"`
	Used        int    `json:"used"`
	Limit       *int   `json:"limit"`
	Override    *struct {
		Weekly *int `json:"weekly"`
	} `json:"override"`
}

type memberUse struct {
	AutoApprove bool      `json:"autoApprove"`
	Types       []typeUse `json:"types"`
}

func (m memberUse) of(ct string) (typeUse, bool) {
	i := slices.IndexFunc(m.Types, func(u typeUse) bool { return u.ContentType == ct })
	if i < 0 {
		return typeUse{}, false
	}
	return m.Types[i], true
}

// A Signup link refuses a request grant for a type Members can't request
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

// The Member who uses a Signup link with a request grant reads it as their
// own settings, and their create within the limit is approved
// automatically.
func TestARedeemedGrantIsTheMembersSettings(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := requeststest.New(t)
		ada := w.Admin(t, "Ada Okafor")
		one, many := w.Types(t, ada)
		grant := identity.RequestGrants{AutoApprove: true, Limits: []identity.RequestLimit{{ContentType: one.ID, Weekly: new(3)}, {ContentType: many.ID}}}
		kit := w.Member(t, "Kit Moreno", &grant)
		settings := "/api/v1/accounts/" + kit.Account + "/requests"
		got := requeststest.Decode[memberUse](t, w.Call(t, ada, http.MethodGet, settings, nil), http.StatusOK)
		if !got.AutoApprove || len(got.Types) != len(grant.Limits) {
			t.Fatalf("Kit's settings read %+v, want auto-approve and %+v", got, grant.Limits)
		}
		for _, want := range grant.Limits {
			u, ok := got.of(want.ContentType)
			if !ok || !reflect.DeepEqual(u.Limit, want.Weekly) || u.Override == nil || !reflect.DeepEqual(u.Override.Weekly, want.Weekly) {
				t.Errorf("Kit's %s reads %+v, want the link's own limit %v", want.ContentType, got.Types, want.Weekly)
			}
		}
		made := requeststest.Decode[struct {
			Request memberRequest `json:"request"`
		}](t, w.Call(t, kit, http.MethodPost, mine, asked{ContentType: one.ID, Key: w.Key(t, one, "The Quiet Orchard")}), http.StatusCreated)
		detail := requeststest.Decode[struct {
			Approval *string `json:"approval"`
		}](t, w.Call(t, ada, http.MethodGet, "/api/v1/requests/"+made.Request.ID, nil), http.StatusOK)
		after := requeststest.Decode[memberUse](t, w.Call(t, ada, http.MethodGet, settings, nil), http.StatusOK)
		if u, _ := after.of(one.ID); detail.Approval == nil || *detail.Approval != "auto" || u.Used != 1 {
			t.Errorf("Kit's create was approved by %v with %+v this week, want auto and 1 used", detail.Approval, after)
		}
	})
}

// A Signup link shows, before the Account exists, that Members can
// request, how many Works of each type are ready to watch, and their
// posters.
func TestASignupLinkPreviewsTheLibraryReadyToWatch(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := requeststest.New(t, requeststest.ShelvesInRoots())
		ada := w.Admin(t, "Ada Okafor")
		setOpen(t, w, ada, true)
		w.Settled(t)
		sent := requeststest.Decode[struct {
			URL string `json:"url"`
		}](t, w.Call(t, ada, http.MethodPost, "/api/v1/signup-links", link("noor@example.test", identity.RequestGrants{})), http.StatusCreated)
		_, token, _ := strings.Cut(sent.URL, "#token=")
		got := requeststest.Decode[struct {
			Requests bool `json:"requests"`
			Library  []struct {
				ContentType string `json:"contentType"`
				Works       int    `json:"works"`
			} `json:"library"`
			Posters []string `json:"posters"`
		}](t, w.Call(t, requeststest.Person{}, http.MethodGet, "/api/v1/signup-links/by-token/"+token, nil), http.StatusOK)
		library := fmt.Sprintf("%+v", got.Library)
		if !got.Requests || library != "[{ContentType:movie Works:3} {ContentType:series Works:2}]" || len(got.Posters) != 5 {
			t.Fatalf("the link previews %+v, want Requests on, 3 movies and 2 series ready, and their 5 posters", got)
		}
		for _, p := range got.Posters {
			if !strings.HasPrefix(p, identity.PosterRoute) {
				t.Errorf("poster %s isn't under %s", p, identity.PosterRoute)
			}
		}
	})
}
