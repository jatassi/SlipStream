package updates

import (
	"context"

	"github.com/jatassi/slipstream/internal/nodes"
)

// Build is a Node's build from its Hello.
type Build struct {
	// Version is the stamp, with its v.
	Version  string
	Platform Platform
}

func (u *Updates) NodeBuilt(context.Context, nodes.ID, Build) error { return errNotBuilt }
