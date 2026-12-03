package requests

import (
	"context"
	"errors"
	"time"

	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/works"
)

type LibrarySort uint8

const (
	LibraryAdded LibrarySort = iota
	LibraryTitle
)

type LibraryAsk struct {
	Type *works.TypeID
	// Query matches stored titles, never the catalog.
	Query string
	Sort  LibrarySort
	// Limit is 1 to 50.
	Limit int
	// After is the opaque cursor, ErrBadCursor when this sort didn't make it.
	After string
}

// Shelved is one library row.
type Shelved struct {
	Ref     WorkRef
	Row     works.Row
	AddedAt time.Time
	// Cuts are the Edition names beyond Standard with a Playable file.
	Cuts     []string
	Standing Standing
}

type LibraryPage struct {
	Rows []Shelved
	// Next is "" on the last page.
	Next string
}

var ErrBadCursor = errors.New("the cursor is not from this list")

func (s *Requests) Library(context.Context, identity.Account, LibraryAsk) (LibraryPage, error) {
	return LibraryPage{}, nil
}
