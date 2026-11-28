package requests

import (
	"context"
	"time"

	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/works"
)

// Sheet is the request sheet: a Work's tree with what the library has of
// each Item and the active Request naming it.
type Sheet struct {
	Type  works.TypeID
	Key   works.Key
	Label string
	// Work is nil when it isn't in the library.
	Work *works.WorkID
	// Grows: a Work of the type gains Items, so future means something.
	Grows  bool
	Levels []SheetLevel
	Items  []SheetItem
}

type SheetLevel struct {
	Key   works.Key
	Label string
	Aside bool
	Items []SheetItem
}

type SheetItem struct {
	Key       works.Key
	Label     string
	Playable  bool
	Monitored bool
	Released  bool
	// ReleaseDay is zero when unknown.
	ReleaseDay time.Time
	// Request is nil when no active Request names it.
	Request *Brief
}

func (s *Requests) Sheet(context.Context, identity.Account, works.TypeID, works.Key) (Sheet, error) {
	return Sheet{}, errNotBuilt
}
