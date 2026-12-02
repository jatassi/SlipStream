package relaying

import (
	"context"
	"testing"

	"github.com/jatassi/slipstream/internal/nodes"
	"github.com/jatassi/slipstream/internal/nodes/nodestest"
	"github.com/jatassi/slipstream/internal/relaying/internal/db"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/storage/storagetest"
)

// TestOwnerHoldsOneRouteOnTheServedNode reads Held for two Nodes under each
// state of relaying_served: one unit for the Node it names, and nothing
// for any other Node.
func TestOwnerHoldsOneRouteOnTheServedNode(t *testing.T) {
	lib := storagetest.Library(t, nodes.Schema(), Schema())
	fra, ams := role.NodeID{UUID: storage.NewUUID()}, role.NodeID{UUID: storage.NewUUID()}
	err := lib.Write(t.Context(), func(ctx context.Context, tx *storage.Tx[file]) error {
		if err := nodestest.Insert(ctx, tx, fra, "relay-fra"); err != nil {
			return err
		}
		return nodestest.Insert(ctx, tx, ams, "relay-ams")
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name             string
		served           *role.NodeID
		wantFra, wantAms int64
	}{
		{"no Node served yet", nil, 0, 0},
		{"relay-fra served", &fra, 1, 0},
		{"relay-ams served", &ams, 0, 1},
	} {
		err := lib.Write(t.Context(), func(ctx context.Context, tx *storage.Tx[file]) error {
			return db.New(tx).SetServed(ctx, db.SetServedParams{NodeID: tc.served, ServedAt: storage.Now()})
		})
		if err != nil {
			t.Fatal(err)
		}
		for node, want := range map[role.NodeID]int64{fra: tc.wantFra, ams: tc.wantAms} {
			err := lib.Read(t.Context(), func(ctx context.Context, r storage.Reader[file]) error {
				h, err := Owner.Held(ctx, r, node)
				if err != nil {
					return err
				}
				if h.Units != want {
					t.Errorf("%s: Held(%s) = %d units, want %d", tc.name, node, h.Units, want)
				}
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
		}
	}
}
