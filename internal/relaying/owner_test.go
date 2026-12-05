package relaying

import (
	"context"
	"testing"

	"github.com/jatassi/slipstream/internal/mediaservers"
	"github.com/jatassi/slipstream/internal/nodes"
	"github.com/jatassi/slipstream/internal/nodes/nodestest"
	"github.com/jatassi/slipstream/internal/reachability"
	"github.com/jatassi/slipstream/internal/relaying/internal/db"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/storage/storagetest"
)

// TestOwnerHoldsTheRelayedRoutesOnTheServedNode reads Held for two Nodes
// under each state of relaying_served and the relayed routes: one unit per
// relayed route and at least one for the Node it names, and nothing for
// any other Node.
func TestOwnerHoldsTheRelayedRoutesOnTheServedNode(t *testing.T) {
	lib := storagetest.Library(t, nodes.Schema(), mediaservers.Schema(), reachability.Schema(), Schema())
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
	insert := func(query string, args ...any) func(context.Context, *storage.Tx[file]) error {
		return func(ctx context.Context, tx *storage.Tx[file]) error {
			_, err := tx.ExecContext(ctx, query, args...)
			return err
		}
	}
	held := func(node role.NodeID) int64 {
		var h nodes.Held
		err := lib.Read(t.Context(), func(ctx context.Context, r storage.Reader[file]) error {
			var err error
			h, err = Owner.Held(ctx, r, node)
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		return h.Units
	}
	for _, tc := range []struct {
		name             string
		served           *role.NodeID
		relay            func(context.Context, *storage.Tx[file]) error
		wantFra, wantAms int64
	}{
		{"no Node served yet", nil, nil, 0, 0},
		{"relay-fra served with no route relayed", &fra, nil, 1, 0},
		{"relay-fra served with the UI and portal relayed", &fra,
			insert("INSERT INTO reachability_exposure (id, kind, wanted_at, relayed) VALUES (?, 'ui-portal', 0, 1)", storage.NewUUID()), 1, 0},
		{"relay-fra served with a named port relayed too", &fra,
			insert(`INSERT INTO reachability_exposure (id, kind, wanted_at, relayed, transport, public_port, target_node_id, local_addr)
				VALUES (?, 'named-port', 0, 1, 'tcp', 25565, ?, '127.0.0.1:25565')`, storage.NewUUID(), ams), 2, 0},
		{"relay-ams served", &ams, nil, 0, 2},
	} {
		err := lib.Write(t.Context(), func(ctx context.Context, tx *storage.Tx[file]) error {
			if tc.relay != nil {
				if err := tc.relay(ctx, tx); err != nil {
					return err
				}
			}
			return db.New(tx).SetServed(ctx, db.SetServedParams{NodeID: tc.served, ServedAt: storage.Now()})
		})
		if err != nil {
			t.Fatal(err)
		}
		for node, want := range map[role.NodeID]int64{fra: tc.wantFra, ams: tc.wantAms} {
			if got := held(node); got != want {
				t.Errorf("%s: Held(%s) = %d units, want %d", tc.name, node, got, want)
			}
		}
	}
}
