package requestsapi_test

import (
	"encoding/json"
	"net/http"
	"slices"
	"testing"
	"testing/synctest"

	"github.com/jatassi/slipstream/internal/requests/requeststest"
)

const (
	hour = 3600
	day  = 24 * hour
)

type field struct {
	Key       string          `json:"key"`
	Value     json.RawMessage `json:"value"`
	IsDefault bool            `json:"isDefault"`
}

func settingsOf(t *testing.T, a requeststest.Answer) map[string]field {
	t.Helper()
	got := requeststest.Decode[struct {
		Settings []field `json:"settings"`
	}](t, a, http.StatusOK)
	out := map[string]field{}
	for _, f := range got.Settings {
		out[f.Key] = f
	}
	return out
}

// patch is one change to the Requests settings, what it answers, and the
// values read back after it with whether each is its default.
type patch struct {
	name     string
	values   map[string]any
	status   int
	code     string
	location string
	read     map[string]string
	def      bool
}

func (c patch) check(t *testing.T, w *requeststest.World, by requeststest.Person) {
	t.Helper()
	a := w.Call(t, by, http.MethodPut, "/api/v1/requests/settings", map[string]any{"values": c.values})
	ok := a.Status == c.status
	if c.code != "" {
		ok = refused(t, a, c.status, c.code, c.location)
	}
	if !ok {
		t.Errorf("%s: answered %d %s, want %d %s at %q", c.name, a.Status, a.Body, c.status, c.code, c.location)
	}
	got := settingsOf(t, w.Call(t, by, http.MethodGet, "/api/v1/requests/settings", nil))
	for key, want := range c.read {
		if f := got[key]; string(f.Value) != want || f.IsDefault != c.def {
			t.Errorf("%s: %s reads %s (default %v), want %s", c.name, key, f.Value, f.IsDefault, want)
		}
	}
}

// Each patch to the Requests settings stores what it sets or refuses on
// the key that broke a range, and the longest gap stays shorter than the
// Delayed time whichever of the two moves.
func TestRequestSettingsPatches(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := requeststest.New(t)
		ada := w.Admin(t, "Ada Okafor")
		one, many := typeIDs(t, w, ada)
		limitOne, limitMany := "requests.limit."+one, "requests.limit."+many
		defaults := map[string]string{
			"requests.open": `true`, "requests.delayedAfter": jsonInt(3 * day), "requests.longestGap": jsonInt(day),
			"requests.searches": `60`, "requests.readyWait": jsonInt(15 * 60), limitOne: `{"count":5}`, limitMany: `{"count":5}`,
		}
		if got := settingsOf(t, w.Call(t, ada, http.MethodGet, "/api/v1/requests/settings", nil)); len(got) != len(defaults) {
			t.Fatalf("the settings are %v, want one each of %v", got, defaults)
		}
		cases := []patch{
			{"every default", map[string]any{}, 200, "", "", defaults, true},
			{"off and the longest of each", map[string]any{"requests.open": false, "requests.delayedAfter": 30 * day, "requests.longestGap": 7 * day, "requests.searches": 600},
				200, "", "", map[string]string{"requests.open": `false`, "requests.delayedAfter": jsonInt(30 * day), "requests.longestGap": jsonInt(7 * day), "requests.searches": `600`}, false},
			{"a Delayed time past 30 days", map[string]any{"requests.delayedAfter": 31 * day}, 422, "setting_out_of_range", "", map[string]string{"requests.delayedAfter": jsonInt(30 * day)}, false},
			{"a gap under an hour", map[string]any{"requests.longestGap": 30 * 60}, 422, "setting_out_of_range", "", map[string]string{"requests.longestGap": jsonInt(7 * day)}, false},
			{"no searches", map[string]any{"requests.searches": 0}, 422, "setting_out_of_range", "", map[string]string{"requests.searches": `600`}, false},
			{"No limit and Approve each one myself", map[string]any{limitOne: map[string]bool{"noLimit": true}, limitMany: map[string]int{"count": 0}}, 200, "", "",
				map[string]string{limitOne: `{"count":0,"noLimit":true}`, limitMany: `{"count":0}`}, false},
			{"a limit past 100", map[string]any{limitMany: map[string]int{"count": 101}}, 422, "setting_out_of_range", "", map[string]string{limitMany: `{"count":0}`}, false},
			{"a Delayed time at the gap", map[string]any{"requests.delayedAfter": 7 * day}, 422, "request_gap_too_long", "body.values.requests.delayedAfter", map[string]string{"requests.delayedAfter": jsonInt(30 * day)}, false},
			{"a gap at the Delayed time", map[string]any{"requests.delayedAfter": 2 * day, "requests.longestGap": 2 * day}, 422, "request_gap_too_long", "body.values.requests.longestGap",
				map[string]string{"requests.delayedAfter": jsonInt(30 * day), "requests.longestGap": jsonInt(7 * day)}, false},
			{"both moved in step", map[string]any{"requests.delayedAfter": 2 * day, "requests.longestGap": 47 * hour}, 200, "", "",
				map[string]string{"requests.delayedAfter": jsonInt(2 * day), "requests.longestGap": jsonInt(47 * hour)}, false},
			{"an unknown key", map[string]any{"requests.limit.nothing": map[string]int{"count": 1}}, 422, "unknown_setting", "", map[string]string{}, false},
			{"null resets", map[string]any{"requests.open": nil, "requests.delayedAfter": nil, "requests.longestGap": nil, "requests.searches": nil, limitOne: nil, limitMany: nil}, 200, "", "", defaults, true},
		}
		for _, c := range cases {
			c.check(t, w, ada)
		}
	})
}

// use is one type's row of a Member's request settings.
type use struct {
	used     int
	limit    *int
	override string
	def      *int
}

// memberCase is one read or change of a Member's request settings and
// what it answers: a code, or auto-approve and each type's row.
type memberCase struct {
	name   string
	method string
	body   any
	status int
	code   string
	auto   bool
	types  map[string]use
}

func (c memberCase) check(t *testing.T, a requeststest.Answer) {
	t.Helper()
	if c.code != "" {
		if !refused(t, a, c.status, c.code, "") {
			t.Errorf("%s: answered %d %s, want %d %s", c.name, a.Status, a.Body, c.status, c.code)
		}
		return
	}
	got := requeststest.Decode[struct {
		AutoApprove bool `json:"autoApprove"`
		Types       []struct {
			ContentType string          `json:"contentType"`
			Used        int             `json:"used"`
			Limit       *int            `json:"limit"`
			Override    json.RawMessage `json:"override"`
			Default     *int            `json:"default"`
		} `json:"types"`
	}](t, a, c.status)
	if got.AutoApprove != c.auto || len(got.Types) != len(c.types) {
		t.Errorf("%s: read %s, want auto-approve %v and %d types", c.name, a.Body, c.auto, len(c.types))
	}
	for _, ty := range got.Types {
		want := c.types[ty.ContentType]
		if ty.Used != want.used || !equal(ty.Limit, want.limit) || string(ty.Override) != want.override || !equal(ty.Default, want.def) {
			t.Errorf("%s: %s reads %s, want %+v", c.name, ty.ContentType, a.Body, want)
		}
	}
}

// A Member's auto-approve and limits read back with this week's use, a
// type left out using the default, and an Admin's or a missing Account
// refused.
func TestMemberRequestSettings(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := requeststest.New(t)
		ada := w.Admin(t, "Ada Okafor")
		one, many := typeIDs(t, w, ada)
		sam := w.Member(t, "Sam Reed", nil)
		w.Seed(t,
			requeststest.Asked{By: sam, ContentType: one, Key: "9000101", Label: "Lanterns at Low Tide", Auto: true},
			requeststest.Asked{By: sam, ContentType: one, Key: "9000102", Label: "Saltmarsh Radio", Auto: true},
			requeststest.Asked{By: sam, ContentType: one, Key: "9000103", Label: "Nightfall"},
		)
		if a := w.Call(t, ada, http.MethodPut, "/api/v1/requests/settings", map[string]any{"values": map[string]any{"requests.limit." + many: map[string]int{"count": 3}}}); a.Status != http.StatusOK {
			t.Fatalf("setting the default limit = %d %s", a.Status, a.Body)
		}
		n := func(v int) *int { return &v }
		path := "/api/v1/accounts/" + sam.Account + "/requests"
		cases := []memberCase{
			{"every default", http.MethodGet, nil, 200, "", false, map[string]use{one: {2, n(5), "null", n(5)}, many: {0, n(3), "null", n(3)}}},
			{"its own limits", http.MethodPut, map[string]any{"autoApprove": true, "limits": []map[string]any{{"contentType": one, "weekly": 1}, {"contentType": many, "weekly": nil}}}, 200, "", true,
				map[string]use{one: {2, n(1), `{"weekly":1}`, n(5)}, many: {0, nil, `{"weekly":null}`, n(3)}}},
			{"read back", http.MethodGet, nil, 200, "", true, map[string]use{one: {2, n(1), `{"weekly":1}`, n(5)}, many: {0, nil, `{"weekly":null}`, n(3)}}},
			{"a type left out uses the default", http.MethodPut, map[string]any{"autoApprove": true, "limits": []map[string]any{{"contentType": one, "weekly": 0}}}, 200, "", true,
				map[string]use{one: {2, n(0), `{"weekly":0}`, n(5)}, many: {0, n(3), "null", n(3)}}},
			{"a limit past 100", http.MethodPut, map[string]any{"autoApprove": true, "limits": []map[string]any{{"contentType": one, "weekly": 101}}}, 422, "request_limit_out_of_range", false, nil},
			{"a type Members can't request", http.MethodPut, map[string]any{"autoApprove": true, "limits": []map[string]any{{"contentType": "nothing", "weekly": 1}}}, 422, "invalid", false, nil},
		}
		for _, c := range cases {
			c.check(t, w.Call(t, ada, c.method, path, c.body))
		}
		adaHeard, samHeard := len(w.Events(t, ada)), len(w.Events(t, sam))
		if a := w.Call(t, ada, http.MethodPut, path, map[string]any{"autoApprove": false}); a.Status != http.StatusOK {
			t.Fatalf("saving Sam's settings = %d %s", a.Status, a.Body)
		}
		if !slices.Contains(w.Events(t, ada)[adaHeard:], "requests.changed") || !slices.Contains(w.Events(t, sam)[samHeard:], "requests.my-changed") {
			t.Errorf("after a save Ada heard %v and Sam %v, want requests.changed and requests.my-changed", w.Events(t, ada)[adaHeard:], w.Events(t, sam)[samHeard:])
		}
		refusals := []struct {
			name, account, code string
			status              int
		}{
			{"an Admin", ada.Account, "admin_account", http.StatusConflict},
			{"a missing Account", "0199f3c0-1111-7000-8000-00000000abcd", "not_found", http.StatusNotFound},
		}
		for _, c := range refusals {
			for method, body := range map[string]any{http.MethodGet: nil, http.MethodPut: map[string]any{"autoApprove": true}} {
				a := w.Call(t, ada, method, "/api/v1/accounts/"+c.account+"/requests", body)
				if !refused(t, a, c.status, c.code, "") {
					t.Errorf("%s of %s = %d %s, want %d %s", method, c.name, a.Status, a.Body, c.status, c.code)
				}
			}
		}
	})
}

func equal(a, b *int) bool { return (a == nil) == (b == nil) && (a == nil || *a == *b) }
