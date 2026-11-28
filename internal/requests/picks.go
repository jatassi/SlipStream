package requests

import (
	"github.com/jatassi/slipstream/internal/library"
	"github.com/jatassi/slipstream/internal/works"
)

// Pick is one stored pick with the catalog's words at create, so a
// Request for a Work not in the library still reads "Seasons 1 and 2" and
// "3 episodes of season 4", and History keeps them after the rows go.
type Pick struct {
	Key   works.Key `json:"key"`
	Label string    `json:"label"`
	// In is an Item pick's level, nil for a level pick or a type with no
	// levels.
	In *Parent `json:"in,omitempty"`
}

type Parent struct {
	Key   works.Key `json:"key"`
	Label string    `json:"label"`
}

// Picks are a Request's stored picks. No Levels and no Items means the
// whole Work, only for a type whose Works have one Item.
type Picks struct {
	Levels []Pick
	Items  []Pick
}

func (p Picks) Whole() bool { return len(p.Levels) == 0 && len(p.Items) == 0 }

// NotAPickError is a trim naming a key the Request doesn't pick.
type NotAPickError struct{ Key works.Key }

func (e *NotAPickError) Error() string { return string(e.Key) + " isn't one of the Request's picks" }

// Trim keeps the picks keep names, which must be a subset; removed is the
// rest. nil keep keeps every pick.
func (p Picks) Trim(*library.Picks) (kept, removed Picks, err error) {
	return Picks{}, Picks{}, errNotBuilt
}

// Within is p as library.Approval's key form.
func (p Picks) Within() library.Picks { return library.Picks{} }
