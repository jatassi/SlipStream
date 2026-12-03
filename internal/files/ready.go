package files

import (
	"context"

	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/works"
)

type PageSort uint8

const (
	// PageAdded is added_at DESC, id DESC.
	PageAdded PageSort = iota
	// PageTitle is sort_label, id.
	PageTitle
)

type PageKey struct {
	AddedAt storage.Time
	Title   string
	Work    works.WorkID
}

type PageAsk struct {
	Types []works.TypeID
	// Only is nil for every Work; MatchIn's ids for a query.
	Only  []works.WorkID
	Sort  PageSort
	After *PageKey
	Limit int
}

type Shelf struct {
	Work    works.WorkID
	Type    works.TypeID
	Catalog works.Key
	// At is the cursor's key.
	At PageKey
}

// ReadyPage is a keyset page of Works with a live file: not gone, not in
// the holding folder, no probe error, in a root that isn't lost. The
// predicate is playable()'s, pinned by TestTheReadyPredicateIsPlayable.
func (f *Files) ReadyPage(context.Context, storage.Reader[file], PageAsk) ([]Shelf, error) {
	return nil, nil
}

// ReadyCount is how many Works of each type ReadyPage would walk.
func (f *Files) ReadyCount(context.Context, storage.Reader[file], []works.TypeID) (map[works.TypeID]int, error) {
	return map[works.TypeID]int{}, nil
}
