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

// Redirect is a redirector's list after a Write changed it, for
// Config.Following.
type Redirect struct {
	Redirector ID
	Remaining  []ID
}

// DropFollowing deletes ids' rows and answers each affected redirector's
// remaining list.
func (s *Service) DropFollowing(ctx context.Context, ids []ID) (map[ID][]ID, error) {
	out := map[ID][]ID{}
	err := s.cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[file]) error {
		for _, id := range ids {
			redirector, remaining, ok, err := Followed(ctx, tx, id)
			if err != nil {
				return err
			}
			if ok {
				out[redirector] = remaining
			}
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("drop the Nodes yet to connect: %w", err)
	}
	for _, id := range ids {
		s.changed(id)
	}
	return out, nil
}

// connected deletes the row of node, now Live, and pushes its redirector's
// remaining list.
func (s *Service) connected(ctx context.Context, node ID) error {
	var r Redirect
	var ok bool
	err := s.cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[file]) error {
		var err error
		r.Redirector, r.Remaining, ok, err = Followed(ctx, tx, node)
		return err
	})
	if err != nil {
		return err
	}
	if ok {
		s.cfg.Following(r.Redirector, r.Remaining)
	}
	return nil
}

// unfollow deletes every row naming node, as a Node yet to connect or as
// its redirector, and answers the list of the redirector node followed.
func unfollow(ctx context.Context, tx *storage.Tx[file], node ID) (Redirect, bool, error) {
	redirector, remaining, ok, err := Followed(ctx, tx, node)
	if err != nil {
		return Redirect{}, false, err
	}
	if err := db.New(tx).DeleteFollowingOf(ctx, node); err != nil {
		return Redirect{}, false, fmt.Errorf("delete the Nodes node %s redirects: %w", node, err)
	}
	return Redirect{Redirector: redirector, Remaining: remaining}, ok, nil
}
