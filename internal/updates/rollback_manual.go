package updates

import (
	"context"

	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/semver"
)

func (u *Updates) RollBack(context.Context, identity.Account, semver.Version, semver.Version) error {
	return errNotBuilt
}
