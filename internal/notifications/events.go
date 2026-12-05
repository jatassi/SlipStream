package notifications

import (
	"context"

	"github.com/jatassi/slipstream/internal/live"
	"github.com/jatassi/slipstream/internal/storage"
)

// MyChanged is published to one Account after a commit that changed its
// list or one of its connections.
type MyChanged struct {
	Feed        bool `json:"feed"`
	Connections bool `json:"connections"`
}

var MyChangedEvent = live.AccountEvent[MyChanged]("notifications.my-changed")

// MyChangedPublisher is the notifications.my-changed event bound to the
// hub.
type MyChangedPublisher interface {
	Publish(ctx context.Context, account storage.UUID, v MyChanged)
}
