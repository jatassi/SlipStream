package updatesapi

import (
	"context"

	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/storage"
)

func checkForUpdates(n Owner) func(context.Context, identity.Admin, *struct{}) (*struct{}, error) {
	return func(ctx context.Context, admin identity.Admin, _ *struct{}) (*struct{}, error) {
		var by storage.UUID
		if account, ok := admin.Account(); ok {
			by = account.Profile().ID.UUID
		}
		if err := open(n).Check(ctx, by); err != nil {
			return nil, answer(err)
		}
		return &struct{}{}, nil
	}
}
