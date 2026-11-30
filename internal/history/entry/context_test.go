package entry_test

import (
	"testing"
	"time"

	"github.com/jatassi/slipstream/internal/history/entry"
)

func TestAtNamesTheDayInTheReadersZone(t *testing.T) {
	london, err := time.LoadLocation("Europe/London")
	if err != nil {
		t.Fatal(err)
	}
	// now is Mon Nov 30 at 00:30 in London.
	now := time.Date(2026, 11, 30, 0, 30, 0, 0, time.UTC)
	c := entry.Context{Now: now, Zone: london, Hour12: true}
	for _, row := range []struct {
		name string
		at   time.Time
		want string
	}{
		{"earlier today", time.Date(2026, 11, 30, 0, 10, 0, 0, time.UTC), "at 12:10 AM"},
		{"before midnight", time.Date(2026, 11, 29, 23, 50, 0, 0, time.UTC), "yesterday at 11:50 PM"},
		{"within the week", time.Date(2026, 11, 26, 9, 12, 0, 0, time.UTC), "on Thu at 9:12 AM"},
		{"further off", time.Date(2026, 11, 19, 9, 12, 0, 0, time.UTC), "on Nov 19 at 9:12 AM"},
		{"another year", time.Date(2025, 11, 19, 9, 12, 0, 0, time.UTC), "on Nov 19, 2025 at 9:12 AM"},
		{"tomorrow", time.Date(2026, 12, 1, 16, 0, 0, 0, time.UTC), "tomorrow at 4:00 PM"},
	} {
		t.Run(row.name, func(t *testing.T) {
			if got := c.At(row.at); got != row.want {
				t.Errorf("At = %q, want %q", got, row.want)
			}
		})
	}
	if got := (entry.Context{Now: now, Zone: london}).At(now); got != "at 00:30" {
		t.Errorf("At on a 24-hour clock = %q, want at 00:30", got)
	}
}
