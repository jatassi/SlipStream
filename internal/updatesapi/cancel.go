package updatesapi

import (
	"context"

	"github.com/jatassi/slipstream/internal/identity"
)

func cancelUpdate(n Owner) func(context.Context, identity.Admin, *struct{}) (*struct{}, error) {
	return func(ctx context.Context, _ identity.Admin, _ *struct{}) (*struct{}, error) {
		if err := open(n).Cancel(ctx); err != nil {
			return nil, answer(err)
		}
		return &struct{}{}, nil
	}
}
