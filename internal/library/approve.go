package library

import (
	"context"
	"errors"

	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/roots"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/targets"
	"github.com/jatassi/slipstream/internal/works"
)

var errNotBuilt = errors.New("approving a Request isn't built yet")

// Prepared is a Work an approval can add: works.Prepared with its tree as
// keys and the type's add defaults.
type Prepared struct{}

// Prepare is works.Prepare plus the type's add defaults, read in its own
// Read.
func (l *Library) Prepare(context.Context, works.TypeID, works.Key) (Prepared, error) {
	return Prepared{}, errNotBuilt
}

// TreeIn is p's tree as keys in r: the live outline and its Summary when
// the key is in the library, else the record and nil.
func (l *Library) TreeIn(context.Context, storage.Reader[storage.Library], Prepared) (works.KeyTree, *works.Summary, error) {
	return works.KeyTree{}, nil, errNotBuilt
}

// Picks are an approval's picks as keys; none is the whole Work.
type Picks struct{ Levels, Items []works.Key }

func (p Picks) HasAside(works.KeyTree) bool { return false }

// Resolve is p as live ids in t, and the keys t no longer has.
func (p Picks) Resolve(works.Tree) (within works.Within, gone []works.Key) {
	return works.Within{}, nil
}

type Approval struct {
	Picks  Picks
	Future bool
	// Profile is for a new Work only; nil is the type's default.
	Profile *targets.ProfileID
	// Root is for a new Work only; nil is the type's default root.
	Root *roots.ID
	// Search queues searches.Request.
	Search bool
}

// Actor is who approved: an Admin or the API key, or an automatic
// approval for a named Member. The zero Actor is invalid and panics.
type Actor struct {
	admin identity.Admin
	auto  string
	set   bool
}

func ByAdmin(a identity.Admin) Actor { return Actor{admin: a, set: true} }

func Automatic(member string) Actor { return Actor{auto: member, set: true} }

// Account is the Admin's Account, nil for the API key and automatic.
func (a Actor) Account() *identity.AccountID {
	if !a.set {
		panic("library: a zero Actor")
	}
	if a.auto != "" {
		return nil
	}
	acc, ok := a.admin.Account()
	if !ok {
		return nil
	}
	id := acc.Profile().ID
	return &id
}

type Approved struct {
	Work    works.Summary
	Created bool
	Items   []works.ItemID
	Gone    []works.Key
}

type Refusal uint8

const (
	RefusedTypeOff Refusal = iota + 1
	RefusedNoRoot
	RefusedNoProfile
)

// RefusedError is an approval refused before it wrote anything.
type RefusedError struct{ Why Refusal }

func (e *RefusedError) Error() string {
	switch e.Why {
	case RefusedTypeOff:
		return "the Content Type is turned off"
	case RefusedNoRoot:
		return "the Content Type has no root"
	case RefusedNoProfile:
	}
	return "the Profile isn't one this Content Type can use"
}

// ApproveIn adds or finds p's Work in tx, monitors a's picks and, with
// a.Search, queues their search.
func (l *Library) ApproveIn(context.Context, *storage.Tx[storage.Library], Actor, Prepared, Approval) (Approved, error) {
	return Approved{}, errNotBuilt
}

// Settled publishes what each of ap changed, after commit.
func (l *Library) Settled(context.Context, ...Approved) {}

func (l *Library) PreviewForMember(context.Context, identity.Account, works.TypeID, works.Key) (Previewed, error) {
	return Previewed{}, errNotBuilt
}
