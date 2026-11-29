package updatesapi

import (
	"context"
	"errors"

	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/updates"
)

func retryNodeUpdate(n Owner) func(context.Context, identity.Admin, *nodeInput) (*struct{}, error) {
	return func(ctx context.Context, _ identity.Admin, in *nodeInput) (*struct{}, error) {
		id, err := storage.ParseUUID(in.Node)
		if err != nil {
			return nil, nodeNotFound
		}
		err = open(n).Retry(ctx, role.NodeID{UUID: id})
		if errors.Is(err, updates.ErrNoNode) {
			return nil, nodeNotFound
		}
		if err != nil {
			return nil, err
		}
		return &struct{}{}, nil
	}
}
