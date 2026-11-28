package requests

import (
	"context"

	"github.com/jatassi/slipstream/internal/identity"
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
	ScopeAll Scope = iota
	ScopeMine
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
}

func (s *Requests) List(context.Context, identity.Admin, Query) (Page, error) {
	return Page{}, errNotBuilt
}

func (s *Requests) Mine(context.Context, identity.Account, MemberQuery) (MemberPage, error) {
	return MemberPage{}, errNotBuilt
}
