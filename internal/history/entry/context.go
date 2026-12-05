package entry

import "time"

// Context is what Render may read besides the facts.
type Context struct {
	Now  time.Time
	Zone *time.Location
	// Hour12 is the reader's hour cycle: "2:02 PM" rather than "14:02".
	Hour12 bool
	// Sender is the name of the Node that sends this message, for Test.
	Sender string
	// Reader is the Member the message is worded for, nil for the Admins.
	Reader *Reader
}

// Clock is t's time of day in the Zone, in the reader's hour cycle.
func (c Context) Clock(t time.Time) string {
	if c.Hour12 {
		return t.In(c.Zone).Format("3:04 PM")
	}
	return t.In(c.Zone).Format("15:04")
}

// At is t inside a sentence with its preposition, as the web's whenWords
// says it: "at 2:02 PM" today, "yesterday at 2:02 PM", "on Mon at 2:02 PM"
// within the week and "on Nov 19 at 2:02 PM" further off.
func (c Context) At(t time.Time) string {
	at, now := t.In(c.Zone), c.Now.In(c.Zone)
	clock := " at " + c.Clock(t)
	switch days := dayOf(at) - dayOf(now); {
	case days == 0:
		return clock[1:]
	case days == -1:
		return "yesterday" + clock
	case days == 1:
		return "tomorrow" + clock
	case days > -7 && days < 7:
		return "on " + at.Format("Mon") + clock
	case at.Year() != now.Year():
		return "on " + at.Format("Jan 2, 2006") + clock
	}
	return "on " + at.Format("Jan 2") + clock
}

// dayOf is t's calendar day on its own clock, counted from 1970.
func dayOf(t time.Time) int {
	return int(time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC).Unix() / 86400)
}
