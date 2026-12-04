package nodes_test

import (
	"context"
	"testing"

	"github.com/jatassi/slipstream/internal/nodes"
	"github.com/jatassi/slipstream/internal/nodes/nodestest"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/storage"
)

// TestGetAndListCountWorkInOneSnapshot pairs a Node between two of an
// owner's reads while Get and List count its work: both reads still see
// the same roster, as an owner joining one table's rows to another's
// needs.
func TestGetAndListCountWorkInOneSnapshot(t *testing.T) {
	type viewing struct{}
	var lib *storage.DB[storage.Library]
	torn := 0
	count := func(ctx context.Context, r storage.Reader[storage.Library]) int {
		var n int
		if err := r.QueryRowContext(ctx, "SELECT count(*) FROM nodes_node").Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	held := func(ctx context.Context, r storage.Reader[storage.Library], node nodes.ID) (nodes.Held, error) {
		if ctx.Value(viewing{}) == nil {
			return nodes.HoldsNothing(ctx, r, node)
		}
		before := count(ctx, r)
		if err := lib.Write(context.WithoutCancel(ctx), func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
			id := role.NodeID{UUID: storage.NewUUID()}
			return nodestest.Insert(ctx, tx, id, id.String())
		}); err != nil {
			t.Fatal(err)
		}
		if count(ctx, r) != before {
			torn++
		}
		return nodes.HoldsNothing(ctx, r, node)
	}
	c := startController(t, func(cfg *nodes.Config) {
		for i, o := range cfg.Owners {
			if o.Role == role.Downloading {
				cfg.Owners[i].Held = held
			}
		}
	})
	lib = c.lib
	ctx := context.WithValue(t.Context(), viewing{}, true)
	if _, err := c.svc.Get(ctx, c.svc.Self()); err != nil {
		t.Fatal(err)
	}
	if _, err := c.svc.List(ctx); err != nil {
		t.Fatal(err)
	}
	if torn != 0 {
		t.Fatalf("%d of the views' counts saw a Node paired between two of its reads", torn)
	}
}
