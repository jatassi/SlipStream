package requests

import (
	"errors"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jatassi/slipstream/internal/requests/internal/db"
	"github.com/jatassi/slipstream/internal/works"
)

type ID = db.RequestID

// Decision is the one stored decision. Stages are never stored.
type Decision uint8

const (
	Pending Decision = iota + 1
	Approved
	Denied
)

// Approval is how an approved Request was approved. NotApproved only on a
// Pending or denied row (the column is NULL).
type Approval uint8

const (
	NotApproved Approval = iota
	// ByAdmin is an Admin's or the API key's approval.
	ByAdmin
	// ByAuto is auto-approve within the Member's limit.
	ByAuto
	// ByOwn is an Admin's own Request.
	ByOwn
	// ByLibrary is a Request whose every remaining Item was already
	// monitored.
	ByLibrary
)

// MarshalText is a's column word, which History's facts keep.
func (a Approval) MarshalText() ([]byte, error) { return []byte(approvalColumn[a]), nil }

func (a *Approval) UnmarshalText(b []byte) error {
	*a = columnValue[Approval](approvalColumn[:], new(string(b)))
	return nil
}

// Blocked is why an approval at create couldn't run. It is set only on a
// Pending row and cleared by the approval that follows.
type Blocked uint8

const (
	NotBlocked Blocked = iota
	BlockedTypeOff
	BlockedNoRoot
)

const maxLength = 200

var (
	ErrReasonLength = errors.New("a reason is 1 to 200 characters")
	ErrNoteLength   = errors.New("a note is at most 200 characters")
)

// Reason is a deny reason or the note on what approval left out: 1 to
// 200 characters, trimmed. ParseReason is the only constructor.
type Reason struct{ s string }

func ParseReason(s string) (Reason, error) {
	s = strings.TrimSpace(s)
	if s == "" || utf8.RuneCountInString(s) > maxLength {
		return Reason{}, ErrReasonLength
	}
	return Reason{s: s}, nil
}

func (r Reason) String() string { return r.s }

// Note is the Member's note, at most 200 characters, or none.
type Note struct{ s string }

// ParseNote is s trimmed, false when nothing is left.
func ParseNote(s string) (Note, bool, error) {
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) > maxLength {
		return Note{}, false, ErrNoteLength
	}
	return Note{s: s}, s != "", nil
}

func (n Note) String() string { return n.s }

// Limit is a weekly Request limit: a count from 0 to 100, or No limit.
// 0 reads "Approve each one myself".
type Limit struct {
	weekly int16
	none   bool
}

const (
	DefaultWeekly = 5
	maxWeekly     = 100
)

// LimitRangeError is a weekly limit outside 0 to 100.
type LimitRangeError struct{ N int }

func (e *LimitRangeError) Error() string {
	return "a weekly Request limit of " + strconv.Itoa(e.N) + " is outside 0 to 100"
}

func NoLimit() Limit { return Limit{none: true} }

func WeeklyOf(n int) (Limit, error) {
	if n < 0 || n > maxWeekly {
		return Limit{}, &LimitRangeError{N: n}
	}
	return Limit{weekly: int16(n)}, nil
}

func (l Limit) Allows(used int) bool { return l.none || used < int(l.weekly) }

// Weekly is the count, false for No limit.
func (l Limit) Weekly() (n int, ok bool) { return int(l.weekly), !l.none }

// Member is one Account's request settings. A missing type uses the default.
type Member struct {
	AutoApprove bool
	Limits      map[works.TypeID]Limit
}

func (m Member) LimitOf(t works.TypeID, d Defaults) Limit {
	if l, ok := m.Limits[t]; ok {
		return l
	}
	if l, ok := d[t]; ok {
		return l
	}
	return Limit{weekly: DefaultWeekly}
}

// Defaults is the default limit per type; a missing type is DefaultWeekly.
type Defaults map[works.TypeID]Limit

// WeekOf is the week now is in: from Monday 00:00 in zone to the next
// Monday 00:00 (AddDate, so a DST week is 167 or 169 hours).
func WeekOf(now time.Time, zone *time.Location) (start, renews time.Time) {
	local := now.In(zone)
	back := (int(local.Weekday()) + 6) % 7
	start = time.Date(local.Year(), local.Month(), local.Day()-back, 0, 0, 0, 0, zone)
	return start, start.AddDate(0, 0, 7)
}
