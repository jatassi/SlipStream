package updates

import (
	"context"

	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/semver"
)

// Preview is what Update now would stop and queue again, and the streams
// it would drop.
type Preview struct{}

func (u *Updates) Preview(context.Context) (Preview, error) { return Preview{}, nil }

func (u *Updates) Install(context.Context, identity.Account, semver.Version) error {
	return errNotBuilt
}
