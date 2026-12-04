package requestsapi_test

import (
	"net/http"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/jatassi/slipstream/fakes/scenario"
	"github.com/jatassi/slipstream/internal/requests/requeststest"
)

// hearingTitles are movies with no release, so an approved Request for
// one stays approved.
var hearingTitles = []string{"Juniper Station", "Wren Hollow", "Cobalt Ferry", "Marigold Line", "Ashgrove Fair", "Linden Quay", "Paper Lantern Club"}

func hearingCatalog(s *scenario.Scenario) {
	for i, title := range hearingTitles {
		s.TMDB.Movies = append(s.TMDB.Movies, scenario.Feature(9000401+int64(i), title, "2020-06-01", 90*time.Minute))
	}
}

// heardRow is one notifications list row as a Member reads it.
type heardRow struct{ event, title, line string }

// hook is a createMyConnection body for a Webhook to sink at path with
// events on, or every switch that starts on when events is nil.
func hook(sink *requeststest.Sink, path string, events []string) map[string]any {
	c := map[string]any{"name": "Hook", "provider": "webhook", "on": true, "secrets": map[string]string{"url": sink.URL(path)}}
	if events != nil {
		c["events"] = events
	}
	return c
}

// Each flow names its readers in the Write that records it: the requester
// and the followers, never the Account that acted, and nobody for the
// approvals and deletes the spec leaves silent. Ada follows the Request
// she trims and deletes. Sam has every switch on,
// Lin every switch off, and Noor is a bystander. Each reader gets exactly
// one list row per notice whatever their switches, and only Sam's
// Webhook hears, for every kind but Delayed. Ready to watch goes out with
// no wait.
func TestWhoHearsEachKind(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := requeststest.New(t, quiet, hearingCatalog)
		sink := w.ServeSink(t)
		ada := w.Admin(t, "Ada Okafor")
		sam, lin, noor, ivo := w.Member(t, "Sam Reed", nil), w.Member(t, "Lin Park", nil), w.Member(t, "Noor Haddad", nil), w.Member(t, "Ivo Marsh", nil)
		one, many := w.Types(t, ada)
		w.Connect(t, sam, hook(sink, "/sam", nil))
		w.Connect(t, lin, hook(sink, "/lin", []string{}))
		w.Connect(t, noor, hook(sink, "/noor", nil))
		if a := w.Call(t, lin, http.MethodPatch, "/api/v1/account/notifications/email", map[string][]string{"events": {}}); a.Status != http.StatusOK {
			t.Fatalf("Lin turning every Email switch off = %d %s, want 200", a.Status, a.Body)
		}
		readyWait(t, w, ada, 0)

		ok := func(t *testing.T, what string, a requeststest.Answer) requeststest.Answer {
			t.Helper()
			if a.Status >= http.StatusMultipleChoices {
				t.Fatalf("%s = %d %s", what, a.Status, a.Body)
			}
			return a
		}
		ask := func(t *testing.T, as requeststest.Person, a asked) string {
			t.Helper()
			return requeststest.Decode[struct {
				Request memberRequest `json:"request"`
			}](t, w.Call(t, as, http.MethodPost, mine, a), http.StatusCreated).Request.ID
		}
		single := func(title string) asked { return asked{ContentType: one.ID, Key: w.Key(t, one, title)} }
		// followed is Sam's Request for title, which Lin follows.
		followed := func(t *testing.T, title string) string {
			t.Helper()
			id := ask(t, sam, single(title))
			w.FollowAs(t, lin, id)
			return id
		}
		approve := func(t *testing.T, id string, body any) string {
			t.Helper()
			return requeststest.Decode[struct {
				WorkID string `json:"workId"`
			}](t, ok(t, "approving "+id, w.Call(t, ada, http.MethodPost, "/api/v1/requests/"+id+"/approve", body)), http.StatusOK).WorkID
		}
		del := func(t *testing.T, id string) {
			t.Helper()
			ok(t, "deleting "+id, w.Call(t, ada, http.MethodDelete, "/api/v1/requests/"+id, nil))
		}

		tin := w.Key(t, many, "The Tin Signal")
		levels := w.Record(t, many.ID, tin).Levels
		var trimmed, keyed, denied, ready, former string
		heard := func(event, title, line string) []heardRow { return []heardRow{{event, title, line}} }
		cases := []struct {
			name string
			do   func(t *testing.T)
			// sam and lin are the rows each reads, newest first.
			sam, lin []heardRow
		}{
			{
				name: "an Admin's approval, trimmed with a note",
				do: func(t *testing.T) {
					trimmed = ask(t, sam, asked{ContentType: many.ID, Key: tin, Levels: []string{levels[0].Key, levels[1].Key}})
					w.FollowAs(t, lin, trimmed)
					w.FollowAs(t, ada, trimmed)
					approve(t, trimmed, map[string]any{"picks": map[string]any{"levels": []string{levels[0].Key}, "items": []string{}}, "reason": "Season 2 is a re-cut"})
				},
				sam: heard("request_approved", "Ada Okafor approved your Request for The Tin Signal", "Ada Okafor left out season 2."),
				lin: heard("request_approved", "Ada Okafor approved Sam Reed's Request for The Tin Signal", "Ada Okafor left out season 2."),
			},
			{
				name: "an approval by the API key",
				do: func(t *testing.T) {
					keyed = followed(t, "Lanterns at Low Tide")
					ok(t, "approving by the API key", w.Keyed(t, http.MethodPost, "/api/v1/requests/"+keyed+"/approve", map[string]any{}))
				},
				sam: heard("request_approved", "An Admin approved your Request for Lanterns at Low Tide", ""),
				lin: heard("request_approved", "An Admin approved Sam Reed's Request for Lanterns at Low Tide", ""),
			},
			{
				name: "a denial",
				do: func(t *testing.T) {
					denied = followed(t, "Saltmarsh Radio")
					ok(t, "denying", w.Call(t, ada, http.MethodPost, "/api/v1/requests/"+denied+"/deny", map[string]string{"reason": "Not this week"}))
				},
				sam: heard("request_denied", "Ada Okafor denied your Request for Saltmarsh Radio", "Not this week"),
				lin: heard("request_denied", "Ada Okafor denied Sam Reed's Request for Saltmarsh Radio", "Not this week"),
			},
			{
				name: "an Admin's own Request",
				do:   func(t *testing.T) { ask(t, ada, single("Copper Kettle")) },
			},
			{
				name: "a Request the library already monitors",
				do: func(t *testing.T) {
					ok(t, "adding Juniper Station", w.Keyed(t, http.MethodPost, "/api/v1/works", map[string]string{"contentType": one.ID, "key": w.Key(t, one, "Juniper Station"), "preset": "all"}))
					ask(t, sam, single("Juniper Station"))
				},
			},
			{
				name: "an approved Request that becomes ready to watch",
				do: func(t *testing.T) {
					ready = followed(t, "The Quiet Orchard")
					approve(t, ready, map[string]any{})
					w.Until(t, "The Quiet Orchard is ready to watch", 3*time.Minute, func() bool {
						return requeststest.Decode[staged](t, w.Call(t, ada, http.MethodGet, "/api/v1/requests/"+ready, nil), http.StatusOK).AvailableAt != nil
					})
				},
				sam: []heardRow{
					{"request_ready", "The Quiet Orchard is ready to watch", ""},
					{"request_approved", "Ada Okafor approved your Request for The Quiet Orchard", ""},
				},
				lin: []heardRow{
					{"request_ready", "The Quiet Orchard is ready to watch", ""},
					{"request_approved", "Ada Okafor approved Sam Reed's Request for The Quiet Orchard", ""},
				},
			},
			{
				name: "an approved Request Delayed when its Work is unmonitored",
				do: func(t *testing.T) {
					work := requeststest.Decode[staged](t, w.Call(t, ada, http.MethodGet, "/api/v1/requests/"+keyed, nil), http.StatusOK).WorkID
					unmonitor := map[string]any{"workIds": []string{*work}, "preset": "none", "monitorNew": false, "includeAsides": false, "preview": false}
					ok(t, "unmonitoring", w.Call(t, ada, http.MethodPut, "/api/v1/works/monitoring", unmonitor))
				},
				sam: heard("request_delayed", "Lanterns at Low Tide is taking longer than usual", "SlipStream keeps searching."),
				lin: heard("request_delayed", "Lanterns at Low Tide is taking longer than usual", "SlipStream keeps searching."),
			},
			{
				name: "an Admin's delete of an approved Request",
				do:   func(t *testing.T) { del(t, trimmed) },
				sam:  heard("request_deleted", "Ada Okafor removed your Request for The Tin Signal", "You can request it again."),
				lin:  heard("request_deleted", "Ada Okafor removed Sam Reed's Request for The Tin Signal", "You can request it yourself."),
			},
			{
				name: "an Admin's delete of a Pending Request",
				do:   func(t *testing.T) { del(t, followed(t, "Wren Hollow")) },
				sam:  heard("request_deleted", "Ada Okafor removed your Request for Wren Hollow", "You can request it again."),
				lin:  heard("request_deleted", "Ada Okafor removed Sam Reed's Request for Wren Hollow", "You can request it yourself."),
			},
			{name: "an Admin's delete of an Available Request", do: func(t *testing.T) { del(t, ready) }},
			{name: "an Admin's delete of a Denied Request", do: func(t *testing.T) { del(t, denied) }},
			{
				name: "a Member's cancel with no follower",
				do: func(t *testing.T) {
					ok(t, "canceling", w.Call(t, sam, http.MethodDelete, mine+"/"+ask(t, sam, single("Cobalt Ferry")), nil))
				},
			},
			{
				name: "a Member's cancel with a follower",
				do: func(t *testing.T) {
					ok(t, "canceling", w.Call(t, sam, http.MethodDelete, mine+"/"+followed(t, "Marigold Line"), nil))
				},
				lin: heard("request_passed_on", "The Request for Marigold Line is now yours", "Sam Reed canceled it."),
			},
			{
				name: "the loop's delete of a deleted Account's Pending Request",
				do: func(t *testing.T) {
					ask(t, ivo, single("Ashgrove Fair"))
					former = ask(t, ivo, single("Linden Quay"))
					approve(t, former, map[string]any{})
					w.DeleteAccount(t, ivo)
				},
			},
			{
				name: "a follow that passes a Former Member's Request on",
				do:   func(t *testing.T) { w.FollowAs(t, sam, former) },
				sam:  heard("request_passed_on", "The Request for Linden Quay is now yours", "The Account that requested it was deleted."),
			},
			{
				name: "an automatic approval",
				do: func(t *testing.T) {
					w.AutoApprove(t, ada, sam, map[string]int{one.ID: 5})
					ask(t, sam, single("Paper Lantern Club"))
				},
			},
		}
		people := []requeststest.Person{ada, sam, lin, noor}
		for _, c := range cases {
			seen := map[string]int64{}
			for _, p := range people {
				seen[p.Name] = newest(w.Notifications(t, p))
			}
			posted := len(sink.Received())
			c.do(t)
			w.Settled(t)
			want := map[string][]heardRow{sam.Name: c.sam, lin.Name: c.lin}
			for _, p := range people {
				if got := rowsAfter(w.Notifications(t, p), seen[p.Name]); !slices.Equal(got, want[p.Name]) {
					t.Errorf("%s: %s reads %+v, want %+v", c.name, p.Name, got, want[p.Name])
				}
			}
			if got, want := hooked(sink.Received()[posted:]), samsPosts(c.sam); !slices.Equal(got, want) {
				t.Errorf("%s: the Webhooks heard %v, want %v", c.name, got, want)
			}
		}
	})
}

func newest(rows []requeststest.Notification) int64 {
	if len(rows) == 0 {
		return 0
	}
	return rows[0].Seq
}

// rowsAfter is each row of rows after seq, newest first.
func rowsAfter(rows []requeststest.Notification, seq int64) []heardRow {
	var out []heardRow
	for _, r := range rows {
		if r.Seq > seq {
			out = append(out, heardRow{r.Event, r.Title, r.Line})
		}
	}
	return out
}

// hooked is the path and event of each post, sorted.
func hooked(posts []requeststest.Post) []string {
	var out []string
	for _, p := range posts {
		out = append(out, p.Path+" "+p.Event)
	}
	slices.Sort(out)
	return out
}

// samsPosts is what Sam's Webhook, with every switch on, hears of rows:
// every kind but Delayed, which only the list gets.
func samsPosts(rows []heardRow) []string {
	var out []string
	for _, r := range rows {
		if r.event != "request_delayed" {
			out = append(out, "/sam "+r.event)
		}
	}
	slices.Sort(out)
	return out
}
