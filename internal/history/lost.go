package history

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jatassi/slipstream/internal/history/entry"
	"github.com/jatassi/slipstream/internal/history/internal/db"
	"github.com/jatassi/slipstream/internal/storage"
)

// Lost is what restoring a Backup undoes, as History counts it from the
// Backup's time.
type Lost struct {
	Grabs, Imports int
}

// lostKinds is each kind Lost counts, by the id grabs and imports record
// it with, which never changes once shipped.
var lostKinds = []struct {
	kind  entry.Kind
	count func(*Lost) *int
}{
	{"grabbed", func(l *Lost) *int { return &l.Grabs }},
	{"imported", func(l *Lost) *int { return &l.Imports }},
	{"upgraded", func(l *Lost) *int { return &l.Imports }},
}

// CountSince counts the Grabs and Imports History recorded at or after
// since, cleared entries among them.
func CountSince(ctx context.Context, r storage.Reader[storage.Library], since time.Time) (Lost, error) {
	var l Lost
	q := db.New(r)
	first, err := q.FirstIDFrom(ctx, storage.FromTime(since))
	if errors.Is(err, storage.ErrNoRows) {
		return l, nil
	}
	if err != nil {
		return l, fmt.Errorf("count History since %s: %w", since, err)
	}
	for _, k := range lostKinds {
		n, err := q.CountKindFrom(ctx, db.CountKindFromParams{Kind: k.kind, Floor: first})
		if err != nil {
			return l, fmt.Errorf("count History since %s: %w", since, err)
		}
		*k.count(&l) += int(n)
	}
	return l, nil
}
