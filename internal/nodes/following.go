package nodes

import (
	"context"
	"errors"
	"fmt"

	"github.com/jatassi/slipstream/internal/nodes/internal/db"
	"github.com/jatassi/slipstream/internal/storage"
)

// Following is a Node yet to connect after a change, and the Node whose
// notice moves it.
type Following struct {
	Node, Redirector ID
	Generation       uint64
}

// ListFollowing is every Node yet to connect, by id.
func ListFollowing(ctx context.Context, r storage.Reader[file]) ([]Following, error) {
	rows, err := db.New(r).ListFollowing(ctx)
	if err != nil {
		return nil, fmt.Errorf("list the Nodes yet to connect: %w", err)
	}
	out := make([]Following, len(rows))
	for i, row := range rows {
		out[i] = Following{Node: row.NodeID, Redirector: row.RedirectorID, Generation: uint64(row.Generation)} //nolint:gosec // the CHECK keeps it above 0
	}
	return out, nil
}

// Followed deletes node's row and answers its redirector's remaining list.
func Followed(ctx context.Context, tx *storage.Tx[file], node ID) (redirector ID, remaining []ID, ok bool, err error) {
	q := db.New(tx)
	redirector, err = q.DeleteFollowing(ctx, node)
	if errors.Is(err, storage.ErrNoRows) {
		return ID{}, nil, false, nil
	}
	if err != nil {
		return ID{}, nil, false, fmt.Errorf("record node %s as connected: %w", node, err)
	}
	remaining, err = q.ListFollowingFor(ctx, redirector)
	if err != nil {
		return ID{}, nil, false, fmt.Errorf("list the Nodes node %s still redirects: %w", redirector, err)
	}
	return redirector, remaining, true, nil
}
