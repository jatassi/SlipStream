package targets

import (
	"time"

	"github.com/jatassi/slipstream/internal/encode"
	"github.com/jatassi/slipstream/internal/role"
)

// Steps is a Target's choices for its downloaded files, as stored.
type Steps struct {
	encode.Steps
	RunOn *role.NodeID
	// Version is Unix milliseconds at create, +1 on any change but RunOn.
	Version int
	// Since is when the choices were turned on, kept across changes.
	Since time.Time
}
