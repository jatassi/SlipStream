// Package picks subtracts what is Playable or already asked for from a
// Request's picks. It is pure.
package picks

import (
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/works"
)

type Ask struct{ Levels, Items []works.Key }

// Named is one active Request's picks; empty is the whole Work.
type Named struct {
	Request storage.UUID
	Levels  map[works.Key]bool
	Items   map[works.Key]bool
}

type Have struct {
	// Playable is Item keys.
	Playable  map[works.Key]bool
	Monitored map[works.Key]bool
	Active    []Named
}

type Result struct {
	// Picks is what the new Request stores.
	Picks Ask
	// Items are its Items now.
	Items []works.Key
	// Covered is the Items dropped because that Request names them.
	Covered map[storage.UUID][]works.Key
	// Playable is the Items dropped because they are Playable.
	Playable     []works.Key
	AllMonitored bool
}

type Refusal uint8

const (
	None Refusal = iota
	// NotInWork is a key the tree doesn't have.
	NotInWork
	// AlreadyRequested: nothing left, and some Item was covered.
	AlreadyRequested
	// AlreadyAvailable: nothing left, all dropped as Playable.
	AlreadyAvailable
)

// Subtract resolves ask to the live Items of tree (a level is every live
// Item under it at any depth; an Item is itself), drops each Item Playable
// or named by an active Request, keeps a level pick only when it dropped
// none of its live Items, and replaces it with its remaining Items
// otherwise. An empty ask is the whole Work.
func Subtract(works.KeyTree, Ask, Have) (Result, Refusal) { return Result{}, None }
