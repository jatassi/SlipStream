package requests

import (
	"time"

	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/metadata/artwork"
	"github.com/jatassi/slipstream/internal/works"
)

type Person struct {
	Account  identity.AccountID
	Name     string
	Disabled bool
}

type Watcher struct {
	Person
	At time.Time
}

// stored is one row with its picks and Watchers, as read.
type stored struct {
	ID   ID
	Type works.TypeID
	Key  works.Key
	Work *works.WorkID
	// Label is the catalog's at create.
	Label string
	// Poster is zero when the catalog had none.
	Poster artwork.Ref
	// Requester nil reads Former Member.
	Requester   *identity.AccountID
	Note        Note
	Future      bool
	MadeAt      time.Time
	Decision    Decision
	Approval    Approval
	DecidedBy   *identity.AccountID
	DecidedAt   time.Time
	Reason      Reason
	Blocked     Blocked
	PassedAt    time.Time
	AvailableAt time.Time
	DelayedAt   time.Time
	Picks       Picks
	// Watchers are earliest first.
	Watchers []Watcher
}
