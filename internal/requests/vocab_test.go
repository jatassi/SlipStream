package requests_test

import (
	"errors"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jatassi/slipstream/internal/requests"
)

func TestVocab(t *testing.T) {
	london, err := time.LoadLocation("Europe/London")
	if err != nil {
		t.Fatal(err)
	}
	week := func(month time.Month, day, hour, minute, second int) func() (string, error) {
		return func() (string, error) {
			start, renews := requests.WeekOf(time.Date(2026, month, day, hour, minute, second, 0, london), london)
			return start.Format(time.RFC3339) + " " + renews.Format(time.RFC3339) + " " + renews.Sub(start).String(), nil
		}
	}
	reason := func(s string) func() (string, error) {
		return func() (string, error) {
			r, err := requests.ParseReason(s)
			return r.String(), err
		}
	}
	note := func(s string) func() (string, error) {
		return func() (string, error) {
			n, ok, err := requests.ParseNote(s)
			return n.String() + " " + strconv.FormatBool(ok), err
		}
	}
	weekly := func(n int) func() (string, error) {
		return func() (string, error) {
			l, err := requests.WeeklyOf(n)
			w, ok := l.Weekly()
			return strconv.Itoa(w) + " " + strconv.FormatBool(ok) + " " + strconv.FormatBool(l.Allows(0)) + " " + strconv.FormatBool(l.Allows(n)), err
		}
	}
	long := strings.Repeat("é", 200)

	cases := []struct {
		name string
		got  func() (string, error)
		want string
		err  error
	}{
		{name: "week with the spring change", got: week(time.March, 29, 12, 0, 0), want: "2026-03-23T00:00:00Z 2026-03-30T00:00:00+01:00 167h0m0s"},
		{name: "week with the autumn change", got: week(time.October, 25, 12, 0, 0), want: "2026-10-19T00:00:00+01:00 2026-10-26T00:00:00Z 169h0m0s"},
		{name: "Monday midnight starts a week", got: week(time.November, 30, 0, 0, 0), want: "2026-11-30T00:00:00Z 2026-12-07T00:00:00Z 168h0m0s"},
		{name: "Sunday night is the week before", got: week(time.November, 29, 23, 59, 59), want: "2026-11-23T00:00:00Z 2026-11-30T00:00:00Z 168h0m0s"},
		{name: "reason trimmed", got: reason("  too old \n"), want: "too old"},
		{name: "reason of 200 characters", got: reason(long), want: long},
		{name: "reason of 201 characters", got: reason(long + "a"), err: requests.ErrReasonLength},
		{name: "empty reason", got: reason(""), err: requests.ErrReasonLength},
		{name: "blank reason", got: reason(" \t "), err: requests.ErrReasonLength},
		{name: "note trimmed", got: note(" soon "), want: "soon true"},
		{name: "blank note is none", got: note("  "), want: " false"},
		{name: "note of 200 characters", got: note(long), want: long + " true"},
		{name: "note of 201 characters", got: note(long + "a"), err: requests.ErrNoteLength},
		{name: "limit of 0 allows none", got: weekly(0), want: "0 true false false"},
		{name: "limit of 100", got: weekly(100), want: "100 true true false"},
		{name: "limit of -1", got: weekly(-1), err: &requests.LimitRangeError{N: -1}},
		{name: "limit of 101", got: weekly(101), err: &requests.LimitRangeError{N: 101}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := c.got()
			var lr *requests.LimitRangeError
			switch {
			case errors.As(c.err, &lr):
				var gotLR *requests.LimitRangeError
				if !errors.As(err, &gotLR) || gotLR.N != lr.N {
					t.Fatalf("err = %v, want %v", err, c.err)
				}
			case !errors.Is(err, c.err):
				t.Fatalf("err = %v, want %v", err, c.err)
			}
			if c.err == nil && got != c.want {
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
	}
	if l := requests.NoLimit(); !l.Allows(1 << 20) {
		t.Error("No limit refuses a use")
	}
}
