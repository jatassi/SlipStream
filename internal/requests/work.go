package requests

import (
	"context"
	"time"

	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/works"
)

type MemberWork struct {
	Ref WorkRef
	// Tree is fields, ratings and artwork; requestsapi words them through worksapi.
	Tree     works.Tree
	Standing Standing
	// Grows: the type's Works gain Items, so future means something.
	Grows  bool
	Levels []WorkLevel
	// Items are the Items in no level.
	Items []WorkItem
	// Requests is each active Request touching the Work, as the caller may see it.
	Requests []Seen
	OpenIn   []OpenIn
}

type WorkLevel struct {
	Key   works.Key
	Label string
	Aside bool
	Items []WorkItem
}

type WorkItem struct {
	Key      works.Key
	Label    string
	Playable bool
	Released bool
	// ReleaseDay is zero when unknown.
	ReleaseDay time.Time
	Cuts       []string
	Request    *Brief
}

// Work errors: ErrNotRequestable, *TooOftenError (only outside the library),
// works.ErrNotFound and ErrNotOnSource, works.ErrUnavailable and ErrRefused.
func (s *Requests) Work(context.Context, identity.Account, WorkRef) (MemberWork, error) {
	return MemberWork{}, works.ErrNotFound
}
