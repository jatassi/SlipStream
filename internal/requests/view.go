package requests

import (
	"cmp"
	"context"
	"encoding/base64"
	"errors"
	"slices"
	"strconv"
	"strings"

	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/works"
)

// Query is one page of the Admin's queue.
type Query struct {
	View View
	// Type is zero for every type.
	Type works.TypeID
	// Account is nil for every Account.
	Account *identity.AccountID
	Cursor  string
}

type Page struct {
	Rows []Row
	// Next is "" on the last page.
	Next   string
	Counts Counts
}

type Scope uint8

const (
	ScopeMine Scope = iota
	ScopeAll
)

type Sort uint8

const (
	SortNewest Sort = iota
	SortRecentlyAvailable
	SortTitle
)

// MemberQuery is one page of a Member's list.
type MemberQuery struct {
	Scope Scope
	View  View
	// Type is zero for every type.
	Type   works.TypeID
	Sort   Sort
	Cursor string
}

type MemberPage struct {
	Rows []Seen
	// Next is "" on the last page.
	Next string
	// Counts is per view for ScopeMine, filtered by type, Delayed zero;
	// nil for ScopeAll.
	Counts *Counts
}

// ErrStaleCursor is a cursor this list didn't make: another view's or
// sort's, or not a cursor at all.
var ErrStaleCursor = errors.New("the cursor isn't one of this list")

const pageSize = 50

// List is one page of view q.View, in its order, with every view's count.
func (s *Requests) List(ctx context.Context, _ identity.Admin, q Query) (Page, error) {
	snap, err := s.wait(ctx)
	if err != nil {
		return Page{}, err
	}
	rows := slices.DeleteFunc(slices.Clone(snap.views[q.View]), func(r *Row) bool {
		return (q.Type != "" && r.Type != q.Type) || (q.Account != nil && (r.Requester == nil || r.Requester.Account != *q.Account))
	})
	page, next, err := after(snap, rows, viewOrder[q.View], viewTags[q.View], q.Cursor)
	if err != nil {
		return Page{}, err
	}
	out := Page{Rows: make([]Row, len(page)), Next: next, Counts: snap.counts}
	for i, r := range page {
		out.Rows[i] = *r
	}
	return out, nil
}

// Mine is one page of view q.View as by sees it: by's own and followed
// Requests, or every Member's, in q.Sort's order.
func (s *Requests) Mine(ctx context.Context, by identity.Account, q MemberQuery) (MemberPage, error) {
	snap, err := s.wait(ctx)
	if err != nil {
		return MemberPage{}, err
	}
	var (
		rows   []*Row
		counts *Counts
	)
	if q.Scope == ScopeMine {
		counts = &Counts{}
		for _, id := range snap.byAccount[by.Profile().ID] {
			r := snap.rows[id]
			if q.Type != "" && r.Type != q.Type {
				continue
			}
			v := viewOf(r.Reading.Stage)
			counts.add(v)
			if v == q.View {
				rows = append(rows, r)
			}
		}
	} else {
		rows = slices.DeleteFunc(slices.Clone(snap.views[q.View]), func(r *Row) bool { return q.Type != "" && r.Type != q.Type })
	}
	order := memberOrder[q.Sort]
	slices.SortFunc(rows, order)
	page, next, err := after(snap, rows, order, memberTag(q), q.Cursor)
	if err != nil {
		return MemberPage{}, err
	}
	out := MemberPage{Rows: make([]Seen, len(page)), Next: next, Counts: counts}
	for i, r := range page {
		out.Rows[i] = seenBy(by, r)
	}
	return out, nil
}

var viewTags = [4]string{ViewPending: "pending", ViewInProgress: "in-progress", ViewAvailable: "available", ViewDenied: "denied"}

func memberTag(q MemberQuery) string {
	return "member/" + strconv.Itoa(int(q.Scope)) + "/" + viewTags[q.View] + "/" + strconv.Itoa(int(q.Sort))
}

var memberOrder = [...]func(a, b *Row) int{
	SortNewest: func(a, b *Row) int { return cmp.Or(b.MadeAt.Compare(a.MadeAt), a.ID.Compare(b.ID.UUID)) },
	SortRecentlyAvailable: func(a, b *Row) int {
		return cmp.Or(b.AvailableAt.Compare(a.AvailableAt), b.MadeAt.Compare(a.MadeAt), a.ID.Compare(b.ID.UUID))
	},
	SortTitle: func(a, b *Row) int {
		return cmp.Or(strings.Compare(strings.ToLower(a.Label), strings.ToLower(b.Label)), a.ID.Compare(b.ID.UUID))
	},
}

// cursorOf names r as the last row of a page of the list tag names. The
// next page starts after where r sorts now, so a row added ahead of it
// repeats nothing.
func cursorOf(tag string, r *Row) string {
	return base64.RawURLEncoding.EncodeToString([]byte(tag + "|" + r.ID.String()))
}

// after is the page of rows, sorted by order, that follows the cursor's
// row, and the cursor of the page after it, "" on the last. A cursor whose
// row is gone is stale.
func after(snap *snapshot, rows []*Row, order func(a, b *Row) int, tag, from string) ([]*Row, string, error) {
	start := 0
	if from != "" {
		raw, err := base64.RawURLEncoding.DecodeString(from)
		if err != nil {
			return nil, "", ErrStaleCursor
		}
		named, id, ok := strings.Cut(string(raw), "|")
		u, err := storage.ParseUUID(id)
		if !ok || err != nil || named != tag {
			return nil, "", ErrStaleCursor
		}
		last, ok := snap.rows[ID{UUID: u}]
		if !ok {
			return nil, "", ErrStaleCursor
		}
		i, found := slices.BinarySearchFunc(rows, last, order)
		if found {
			i++
		}
		start = i
	}
	end := min(start+pageSize, len(rows))
	page := rows[start:end]
	if end == len(rows) {
		return page, "", nil
	}
	return page, cursorOf(tag, page[len(page)-1]), nil
}
