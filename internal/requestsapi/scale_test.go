//go:build scale

package requestsapi_test

import (
	"fmt"
	"net/http"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/jatassi/slipstream/internal/imports"
	"github.com/jatassi/slipstream/internal/requests/requeststest"
)

// readBudget is the longest an In progress page or the counts may take
// at scale.
const readBudget = 500 * time.Millisecond

// trials is how many idle Settle windows, and how many full passes, the
// test times.
const trials = 5

// wallClock reads the wall clock from outside the synctest bubble, where
// time.Now is the bubble's.
type wallClock struct {
	ask    chan struct{}
	answer chan time.Time
}

func startWallClock(t *testing.T) wallClock {
	c := wallClock{ask: make(chan struct{}), answer: make(chan time.Time)}
	go func() {
		for range c.ask {
			c.answer <- time.Now()
		}
	}()
	t.Cleanup(func() { close(c.ask) })
	return c
}

func (c wallClock) took(f func()) time.Duration {
	c.ask <- struct{}{}
	start := <-c.answer
	f()
	c.ask <- struct{}{}
	return (<-c.answer).Sub(start)
}

// TestScaleRequests is the scale run of S40 (Requests and approval), run
// on demand and never in CI:
//
//	go test -tags scale -run Scale ./internal/requestsapi/ -v -timeout 1h
//
// It shelves 2,000 Works of one Item and 1,000 of three levels of eight
// Items, all monitored, and stores 5,000 Requests on them from 20
// Members: each Work approved whole or its first level, the second level
// of each many-Item Work Pending with a Watcher, and 1,000 denied. One
// approval in ten was decided five days ago, past the Delayed time. It
// times the Controller's start with and without them, full passes as
// imports.changed causes beside idle Settle windows, and the In progress
// page and the counts.
func TestScaleRequests(t *testing.T) {
	wall := startWallClock(t)
	synctest.Test(t, func(t *testing.T) {
		g := &requeststest.Generated{Ones: 2000, Manys: 1000, Levels: 3, Items: 8}
		w := requeststest.New(t, g.Option())
		ada := w.Admin(t, "Ada Okafor")
		var ones, manys []requeststest.Shelved
		shelved := wall.took(func() { ones, manys = w.Shelve(t, ada, g) })
		synctest.Wait()
		t.Logf("shelved %d Works of one Item and %d of %d levels of %d Items in %s (wall)", len(ones), len(manys), g.Levels, g.Items, shelved.Round(time.Millisecond))

		members := make([]requeststest.Person, 20)
		for i := range members {
			members[i] = w.Member(t, fmt.Sprintf("Member %d", i+1), nil)
		}
		rs := stored(members, ones, manys)
		bare := wall.took(func() { w.Restart(t) })
		w.Store(t, ada, rs)
		first := wall.took(func() { w.Restart(t) })
		again := wall.took(func() { w.Restart(t) })
		t.Logf("start: %s with no Request, %s with %d Requests stamped, %s with them again (wall)", bare.Round(time.Millisecond), first.Round(time.Millisecond), len(rs), again.Round(time.Millisecond))

		changed := imports.ChangedEvent.Bind(w.Hub())
		var idle, full []time.Duration
		for range trials {
			idle = append(idle, wall.took(func() { w.Settled(t) }))
			full = append(full, wall.took(func() {
				changed.Publish(t.Context(), imports.Changed{})
				w.Settled(t)
			}))
		}
		t.Logf("a Settle window of %s: idle %s, with a full pass after imports.changed %s (wall, %d each, sorted)", requeststest.Settle, sorted(idle), sorted(full), trials)

		var page adminList
		read := wall.took(func() {
			page = requeststest.Decode[adminList](t, w.Call(t, ada, http.MethodGet, "/api/v1/requests?view=in-progress", nil), http.StatusOK)
		})
		t.Logf("In progress: %d rows of %d in %s (wall)", len(page.Rows), page.Counts.InProgress, read.Round(time.Millisecond))
		if read > readBudget {
			t.Errorf("In progress took %s, over %s", read, readBudget)
		}
		if c := page.Counts; c.Pending != 1000 || c.InProgress != 3000 || c.Denied != 1000 || c.Available != 0 {
			t.Errorf("the counts are %+v, want 1000 Pending, 3000 In progress, 1000 denied and none Available", c)
		}

		type shellCounts struct {
			Pending int `json:"pendingRequests"`
			Delayed int `json:"delayedRequests"`
		}
		var counts shellCounts
		read = wall.took(func() {
			counts = requeststest.Decode[shellCounts](t, w.Call(t, ada, http.MethodGet, "/api/v1/counts", nil), http.StatusOK)
		})
		t.Logf("counts: %d Pending, %d Delayed in %s (wall)", counts.Pending, counts.Delayed, read.Round(time.Millisecond))
		if read > readBudget {
			t.Errorf("the counts took %s, over %s", read, readBudget)
		}
		if counts.Pending != 1000 {
			t.Errorf("pendingRequests = %d, want 1000", counts.Pending)
		}
	})
}

// stored is the run's 5,000 Requests: each Work's approval, by the
// Members in turn; a Pending second level with a Watcher on each many-Item
// Work; and a denial on the first 500 of each kind of Work.
func stored(members []requeststest.Person, ones, manys []requeststest.Shelved) []requeststest.Stored {
	var rs []requeststest.Stored
	ago := func(i int) time.Duration {
		if i%10 == 0 {
			return 5 * 24 * time.Hour
		}
		return time.Hour
	}
	by := func(i int) requeststest.Person { return members[i%len(members)] }
	for i, wk := range ones {
		rs = append(rs, requeststest.Stored{By: by(i), Work: wk, Decision: requeststest.Approved, Ago: ago(i)})
		if i < 500 {
			rs = append(rs, requeststest.Stored{By: by(i + 1), Work: wk, Decision: requeststest.Denied, Ago: 10 * 24 * time.Hour})
		}
	}
	for i, wk := range manys {
		rs = append(rs,
			requeststest.Stored{By: by(i), Work: wk, Levels: wk.Levels[:1], Decision: requeststest.Approved, Ago: ago(i)},
			requeststest.Stored{By: by(i + 1), Work: wk, Levels: wk.Levels[1:2], Decision: requeststest.Pending, Ago: time.Hour, Watchers: []requeststest.Person{by(i + 2)}},
		)
		if i < 500 {
			rs = append(rs, requeststest.Stored{By: by(i + 3), Work: wk, Levels: wk.Levels[2:3], Decision: requeststest.Denied, Ago: 10 * 24 * time.Hour})
		}
	}
	return rs
}

func sorted(ds []time.Duration) []time.Duration {
	out := make([]time.Duration, len(ds))
	for i, d := range ds {
		out[i] = d.Round(time.Millisecond)
	}
	slices.Sort(out)
	return out
}
