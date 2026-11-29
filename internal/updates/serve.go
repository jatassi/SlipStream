package updates

import (
	"time"

	"github.com/jatassi/slipstream/internal/pb/slipstream/link/v1/linkv1connect"
	"github.com/jatassi/slipstream/internal/semver"
)

// fetch is a Worker's set the Controller is sending, held for display.
type fetch struct {
	Version semver.Version
	Sent    int64
	Total   int64
	// Done is zero while fetching.
	Done time.Time
}

// Service is the frozen handler every Node version calls.
func (u *Updates) Service() linkv1connect.UpdateServiceHandler {
	return linkv1connect.UnimplementedUpdateServiceHandler{}
}
