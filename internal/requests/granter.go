package requests

import (
	"context"

	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/storage"
)

// Granter takes a Signup link's request grant.
func (s *Requests) Granter() identity.Granter { return granter{} }

type granter struct{}

func (g granter) CheckGrants(_ context.Context, _ storage.Reader[storage.Library], gr identity.Grants) error {
	if gr.Requests != nil {
		return errNotBuilt
	}
	return nil
}

func (g granter) Describe(context.Context, storage.Reader[storage.Library], identity.Grants) (identity.Described, error) {
	return identity.Described{}, nil
}

func (g granter) Redeemed(context.Context, *storage.Tx[storage.Library], identity.Redemption) (func(context.Context), error) {
	return func(context.Context) {}, nil
}

func (g granter) Leaving(context.Context, identity.AccountID) (func(), error) { return func() {}, nil }
