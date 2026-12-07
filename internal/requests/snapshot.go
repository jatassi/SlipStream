package requests

import (
	"cmp"
	"reflect"
	"slices"
	"time"

	"github.com/jatassi/slipstream/internal/grabs"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/works"
)

// Row is one Request as every read sees it.
type Row struct {
	stored
	Requester *Person
	Reading   Out
	// Progress is summed over Reading.Downloads, as last recorded.
	Progress *grabs.Progress
	// LevelProgress is by level key, absent while the level downloads
	// nothing.
	LevelProgress map[works.Key]*grabs.Progress
	GonePicks     []Pick
	// Items are the live Items its picks name.
	Items []works.ItemID
	// fetched is the top level, "" for a type with none, of each playable
	// Item of Items a Grab or a Conversion filled, nil for none.
	fetched map[works.Key]bool
}

type View uint8

const (
	ViewPending View = iota
	ViewInProgress
	ViewAvailable
	ViewDenied
)

type Counts struct{ Pending, InProgress, Available, Denied, Delayed int }

// settingsRead is requests_settings and requests_default_limit as the last
// pass read them, so a Member call reads no settings row.
type settingsRead struct {
	Open            bool
	DelayedAfter    time.Duration
	LongestGap      time.Duration
	SearchesAMinute int
	Defaults        Defaults
	ReadyWait       time.Duration
}

type deadline struct {
	At time.Time
	ID ID
}

// snapshot is immutable once stored; with returns a new one.
type snapshot struct {
	rows      map[ID]*Row
	views     [4][]*Row
	counts    Counts
	byWork    map[works.WorkID][]ID
	byAccount map[identity.AccountID][]ID
	// requested is the Items of each Work an approved Request that isn't
	// Available names.
	requested map[works.WorkID]map[works.ItemID]bool
	deadlines []deadline
	settings  settingsRead
	// byRef is every Request, active or ended, by its Work's catalog key,
	// earliest first.
	byRef map[WorkRef][]ID
}

// with is s with rows put in and gone taken out, and every index rebuilt.
func (s *snapshot) with(rows []*Row, gone []ID) *snapshot {
	next := &snapshot{
		rows:      make(map[ID]*Row, len(s.rows)+len(rows)),
		byWork:    map[works.WorkID][]ID{},
		byAccount: map[identity.AccountID][]ID{},
		requested: map[works.WorkID]map[works.ItemID]bool{},
		settings:  s.settings,
		byRef:     map[WorkRef][]ID{},
	}
	for id, r := range s.rows {
		next.rows[id] = r
	}
	for _, r := range rows {
		next.rows[r.ID] = r
	}
	for _, id := range gone {
		delete(next.rows, id)
	}
	for _, r := range next.rows {
		next.index(r)
	}
	for v := range next.views {
		slices.SortFunc(next.views[v], viewOrder[v])
	}
	for _, ids := range next.byWork {
		slices.SortFunc(ids, func(a, b ID) int { return byMade(next.rows[a], next.rows[b]) })
	}
	for _, ids := range next.byRef {
		slices.SortFunc(ids, func(a, b ID) int { return byMade(next.rows[a], next.rows[b]) })
	}
	slices.SortFunc(next.deadlines, func(a, b deadline) int { return cmp.Or(a.At.Compare(b.At), a.ID.Compare(b.ID.UUID)) })
	return next
}

func (s *snapshot) index(r *Row) {
	v := viewOf(r.Reading.Stage)
	s.views[v] = append(s.views[v], r)
	s.counts.add(v)
	if v == ViewInProgress && r.Reading.Delayed != 0 {
		s.counts.Delayed++
	}
	if r.Work != nil {
		s.byWork[*r.Work] = append(s.byWork[*r.Work], r.ID)
	}
	ref := WorkRef{Type: r.Type, Key: r.Key}
	s.byRef[ref] = append(s.byRef[ref], r.ID)
	if r.Requester != nil {
		s.byAccount[r.Requester.Account] = append(s.byAccount[r.Requester.Account], r.ID)
	}
	for _, w := range r.Watchers {
		s.byAccount[w.Account] = append(s.byAccount[w.Account], r.ID)
	}
	if r.Decision == Approved && v == ViewInProgress && r.Work != nil {
		items := s.requested[*r.Work]
		if items == nil {
			items = map[works.ItemID]bool{}
			s.requested[*r.Work] = items
		}
		for _, it := range r.Items {
			items[it] = true
		}
	}
	if !r.Reading.Deadline.IsZero() {
		s.deadlines = append(s.deadlines, deadline{At: r.Reading.Deadline, ID: r.ID})
	}
}

func (c *Counts) add(v View) {
	switch v {
	case ViewPending:
		c.Pending++
	case ViewInProgress:
		c.InProgress++
	case ViewAvailable:
		c.Available++
	case ViewDenied:
		c.Denied++
	}
}

func viewOf(st Stage) View {
	switch st {
	case StagePending:
		return ViewPending
	case StageApproved, StageSearching, StageDownloading, StageProcessing:
		return ViewInProgress
	case StageAvailable:
		return ViewAvailable
	case StageDenied:
		return ViewDenied
	}
	return ViewInProgress
}

// inProgressOrder is In progress's stages, Delayed ahead of them all.
var inProgressOrder = []Stage{StageApproved, StageSearching, StageDownloading, StageProcessing}

var viewOrder = [4]func(a, b *Row) int{
	ViewPending: byMade,
	ViewInProgress: func(a, b *Row) int {
		return cmp.Or(
			cmp.Compare(rankOf(a), rankOf(b)),
			a.DecidedAt.Compare(b.DecidedAt),
			a.ID.Compare(b.ID.UUID),
		)
	},
	ViewAvailable: func(a, b *Row) int {
		return cmp.Or(b.AvailableAt.Compare(a.AvailableAt), a.ID.Compare(b.ID.UUID))
	},
	ViewDenied: func(a, b *Row) int {
		return cmp.Or(b.DecidedAt.Compare(a.DecidedAt), a.ID.Compare(b.ID.UUID))
	},
}

func rankOf(r *Row) int {
	if r.Reading.Delayed != 0 {
		return -1
	}
	return slices.Index(inProgressOrder, r.Reading.Stage)
}

func byMade(a, b *Row) int { return cmp.Or(a.MadeAt.Compare(b.MadeAt), a.ID.Compare(b.ID.UUID)) }

// change is one Request that moved between two snapshots: old is nil when
// it was added and next nil when it was removed.
type change struct {
	old, next *Row
}

// moved is what moved between two snapshots. listed is whether the All
// list or the request gate moves: a Request added, removed, passed on or
// its stage moved, or settings.Open moved.
type moved struct {
	rows   []change
	listed bool
}

// diff is what moved from s to next, progress alone included.
func (s *snapshot) diff(next *snapshot) moved {
	out := moved{listed: s.settings.Open != next.settings.Open}
	for id, o := range s.rows {
		n, ok := next.rows[id]
		switch {
		case !ok:
			out.rows = append(out.rows, change{old: o})
			out.listed = true
		case !reflect.DeepEqual(o, n):
			out.rows = append(out.rows, change{old: o, next: n})
			out.listed = out.listed || o.Reading.Stage != n.Reading.Stage || !o.PassedAt.Equal(n.PassedAt)
		}
	}
	for id, n := range next.rows {
		if _, ok := s.rows[id]; !ok {
			out.rows = append(out.rows, change{next: n})
			out.listed = true
		}
	}
	return out
}
