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
	relay := func(t *testing.T, query string, args ...any) {
		t.Helper()
		err := lib.Write(t.Context(), func(ctx context.Context, tx *storage.Tx[file]) error {
			_, err := tx.ExecContext(ctx, query, args...)
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		name             string
		served           *role.NodeID
		relay            func(t *testing.T)
		wantFra, wantAms int64
	}{
		{"no Node served yet", nil, nil, 0, 0},
		{"relay-fra served with no route relayed", &fra, nil, 1, 0},
		{"relay-fra served with the UI and portal relayed", &fra, func(t *testing.T) {
			relay(t, "INSERT INTO reachability_exposure (id, kind, wanted_at, relayed) VALUES (?, 'ui-portal', 0, 1)", storage.NewUUID())
		}, 1, 0},
		{"relay-fra served with a named port relayed too", &fra, func(t *testing.T) {
			relay(t, `INSERT INTO reachability_exposure (id, kind, wanted_at, relayed, transport, public_port, target_node_id, local_addr)
				VALUES (?, 'named-port', 0, 1, 'tcp', 25565, ?, '127.0.0.1:25565')`, storage.NewUUID(), ams)
		}, 2, 0},
		{"relay-ams served", &ams, nil, 0, 2},
	} {
		if tc.relay != nil {
			tc.relay(t)
		}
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
