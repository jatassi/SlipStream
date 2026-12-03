package requestsapi_test

import (
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"testing"
	"testing/synctest"
	"time"

	"github.com/jatassi/slipstream/internal/requests/requeststest"
)

type shelved struct {
	ContentType string    `json:"contentType"`
	Label       string    `json:"label"`
	Cuts        []string  `json:"cuts"`
	AddedAt     time.Time `json:"addedAt"`
	Standing    struct {
		WorkID       *string `json:"workId"`
		Availability string  `json:"availability"`
	} `json:"standing"`
}

type libraryPage struct {
	Rows []shelved `json:"rows"`
	Next string    `json:"next"`
}

func library(t *testing.T, w *requeststest.World, as requeststest.Person, q url.Values) requeststest.Answer {
	t.Helper()
	return w.Call(t, as, http.MethodGet, "/api/v1/account/library?"+q.Encode(), nil)
}

// walkLibrary reads every page of the library as as, limit Works a page, and
// answers the rows in order.
func walkLibrary(t *testing.T, w *requeststest.World, as requeststest.Person, q url.Values, limit int) []shelved {
	t.Helper()
	q = cloned(q)
	q.Set("limit", strconv.Itoa(limit))
	var out []shelved
	for range 100 {
		page := requeststest.Decode[libraryPage](t, library(t, w, as, q), http.StatusOK)
		out = append(out, page.Rows...)
		if page.Next == "" {
			return out
		}
		q.Set("cursor", page.Next)
	}
	t.Fatalf("the walk of %v at %d a page didn't end", q, limit)
	return nil
}

func cloned(q url.Values) url.Values {
	out := url.Values{}
	for k, v := range q {
		out[k] = slices.Clone(v)
	}
	return out
}

// libraryStep changes the World, then walks the library as Sam with q:
// every walk, at each limit and in both sorts, names exactly labels, each
// once, by title in the title sort and newest first in the added one.
type libraryStep struct {
	name   string
	change func(t *testing.T)
	q      url.Values
	labels []string
}

func (s libraryStep) check(t *testing.T, w *requeststest.World, sam requeststest.Person) {
	t.Helper()
	for _, sort := range []string{"title", "added"} {
		for _, limit := range []int{1, 2, 50} {
			q := cloned(s.q)
			q.Set("sort", sort)
			rows := walkLibrary(t, w, sam, q, limit)
			var got []string
			for _, r := range rows {
				got = append(got, r.Label)
			}
			want := s.labels
			if sort == "added" {
				want = slices.Sorted(slices.Values(s.labels))
				got = slices.Sorted(slices.Values(got))
				if !slices.IsSortedFunc(rows, func(a, b shelved) int { return b.AddedAt.Compare(a.AddedAt) }) {
					t.Errorf("%s: the added walk at %d a page reads %v, not newest first", s.name, limit, rows)
				}
			}
			if !slices.Equal(got, want) {
				t.Errorf("%s: the %s walk at %d a page names %v, want %v", s.name, sort, limit, got, want)
			}
		}
	}
}

// A walk of the library names each Work a Member can watch once, at any
// page size and in either sort: exactly the Works with a Playable Item
// of a requestable type that is on. A Work in the library with no file,
// a Work removed drops out, and a type turned off answers not_requestable; q matches stored titles;
// a cursor from another sort or no cursor at all is invalid.
func TestLibraryWalk(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := requeststest.New(t, extendedLanterns, requeststest.ShelvesInRoots())
		ada := w.Admin(t, "Ada Okafor")
		sam := w.Member(t, "Sam Reed", nil)
		one, many := w.Types(t, ada)
		every := []string{"Brass Meridian", "Copper Kettle", "Lanterns at Low Tide", "Saltmarsh Radio", "The Tin Signal"}
		for _, s := range []libraryStep{
			{name: "the shelves as walked", labels: every},
			{name: "a Work added with no file", change: func(t *testing.T) { w.Add(t, one, w.Key(t, one, "The Quiet Orchard")) }, labels: every},
			{name: "one type", q: url.Values{"contentType": {many.ID}}, labels: []string{"Brass Meridian", "The Tin Signal"}},
			{name: "a title's word", q: url.Values{"q": {"salt"}}, labels: []string{"Saltmarsh Radio"}},
			{name: "a title's words out of order", q: url.Values{"q": {"signal tin"}}, labels: []string{"The Tin Signal"}},
			{name: "a held title with no file", q: url.Values{"q": {"orchard"}}},
			{name: "no word", q: url.Values{"q": {"!!"}}},
			{name: "a Work removed", change: func(t *testing.T) {
				w.Remove(t, *walkLibrary(t, w, sam, url.Values{"q": {"saltmarsh radio"}}, 50)[0].Standing.WorkID)
			}, labels: []string{"Brass Meridian", "Copper Kettle", "Lanterns at Low Tide", "The Tin Signal"}},
			{name: "the series removed and turned off", change: func(t *testing.T) {
				for _, r := range walkLibrary(t, w, sam, url.Values{"contentType": {many.ID}}, 50) {
					w.Remove(t, *r.Standing.WorkID)
				}
				if a := w.Keyed(t, http.MethodPut, "/api/v1/content-types/"+many.ID+"/enabled", map[string]bool{"enabled": false}); a.Status != http.StatusOK {
					t.Fatalf("turning the series off = %d %s", a.Status, a.Body)
				}
			}, labels: []string{"Copper Kettle", "Lanterns at Low Tide"}},
		} {
			if s.change != nil {
				s.change(t)
				w.Settled(t)
			}
			s.check(t, w, sam)
		}
		refusals(t, w, sam, many)
	})
}

// refusals checks, once the series are off, that Lanterns at Low Tide
// lists its Extended cut, that the series answer not_requestable, and
// that a cursor from another sort or none at all is invalid.
func refusals(t *testing.T, w *requeststest.World, sam requeststest.Person, many requeststest.Type) {
	t.Helper()
	lanterns := walkLibrary(t, w, sam, url.Values{"q": {"lanterns"}}, 50)
	if len(lanterns) != 1 || !slices.Equal(lanterns[0].Cuts, []string{"Extended"}) || lanterns[0].Standing.Availability != "playable" {
		t.Errorf("Lanterns at Low Tide reads %+v, want playable with the Extended cut", lanterns)
	}
	if a := library(t, w, sam, url.Values{"contentType": {many.ID}}); codeOf(t, a) != "not_requestable" {
		t.Errorf("the library of a type turned off = %d %s, want not_requestable", a.Status, a.Body)
	}
	title := requeststest.Decode[libraryPage](t, library(t, w, sam, url.Values{"sort": {"title"}, "limit": {"1"}}), http.StatusOK).Next
	for name, cursor := range map[string]string{"another sort's cursor": title, "no cursor": "nonsense"} {
		if a := library(t, w, sam, url.Values{"sort": {"added"}, "cursor": {cursor}}); !refused(t, a, http.StatusUnprocessableEntity, "invalid", "query.cursor") {
			t.Errorf("%s = %d %s, want 422 invalid at query.cursor", name, a.Status, a.Body)
		}
	}
}
