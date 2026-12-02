package relaying

import (
	"context"
	"fmt"

	"github.com/jatassi/slipstream/internal/nodes"
	"github.com/jatassi/slipstream/internal/relaying/internal/db"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/storage"
)

// Owner is Relaying's nodes.Owner. A Node holds one route unit exactly
// while relaying_served names it, holder or not, so the Node DNS names
// stays Draining from the SetRoles commit that takes Relaying off it until
// the mover moves the row.
var Owner = nodes.Owner{Role: role.Relaying, Held: served}

var routeNoun = nodes.Noun{One: "route", Many: "routes"}

func served(ctx context.Context, r storage.Reader[file], node nodes.ID) (nodes.Held, error) {
	row, err := db.New(r).GetServed(ctx)
	if err != nil {
		return nodes.Held{}, fmt.Errorf("read the served relay: %w", err)
	}
	if row.NodeID == nil || *row.NodeID != node {
		return nodes.Held{}, nil
	}
	return nodes.Held{Units: 1, Noun: routeNoun}, nil
}
