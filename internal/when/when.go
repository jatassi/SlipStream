// Package when says a time inside a sentence as the web's whenWords does.
package when

import "time"

// Reader is whoever reads the words: their clock, zone and hour cycle.
type Reader struct {
	Now  time.Time
	Zone *time.Location
	// Hour12 is the reader's hour cycle: "2:02 PM" rather than "14:02".
	Hour12 bool
}

// Clock is t's time of day in the Zone, in the reader's hour cycle.
func (r Reader) Clock(t time.Time) string {
	if r.Hour12 {
		return t.In(r.Zone).Format("3:04 PM")
	}
	return t.In(r.Zone).Format("15:04")
}

// At is t with its preposition: "at 2:02 PM" today, "yesterday at
// 2:02 PM", "on Mon at 2:02 PM" within the week and "on Nov 19 at
// 2:02 PM" further off.
func (r Reader) At(t time.Time) string {
	day, named := r.day(t)
	switch {
	case day == "":
		return "at " + r.Clock(t)
	case named:
		return day + " at " + r.Clock(t)
	}
	return "on " + day + " at " + r.Clock(t)
}

// Since is "since 2:02 PM" today and "since yesterday at 2:02 PM" on
// another day.
func (r Reader) Since(t time.Time) string { return r.lead("since", t) }

// Until is "until 2:02 PM" today and "until Mon at 2:02 PM" on another
// day.
func (r Reader) Until(t time.Time) string { return r.lead("until", t) }

func (r Reader) lead(word string, t time.Time) string {
	if day, _ := r.day(t); day != "" {
		return word + " " + day + " at " + r.Clock(t)
	}
	return word + " " + r.Clock(t)
}

// day is t's day against Now, "" for today. named is a day said without
// "on": yesterday or tomorrow.
func (r Reader) day(t time.Time) (day string, named bool) {
	at, now := t.In(r.Zone), r.Now.In(r.Zone)
	switch days := dayOf(at) - dayOf(now); {
	case days == 0:
		return "", false
	case days == -1:
		return "yesterday", true
	case days == 1:
		return "tomorrow", true
	case days > -7 && days < 7:
		return at.Format("Mon"), false
	case at.Year() != now.Year():
		return at.Format("Jan 2, 2006"), false
	}
	return at.Format("Jan 2"), false
}

// dayOf is t's calendar day on its own clock, counted from 1970.
func dayOf(t time.Time) int {
	return int(time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC).Unix() / 86400)
}
