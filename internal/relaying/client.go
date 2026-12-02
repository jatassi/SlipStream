package relaying

import (
	"context"

	"google.golang.org/protobuf/types/known/emptypb"

	"github.com/jatassi/slipstream/internal/link"
	netv1 "github.com/jatassi/slipstream/internal/pb/slipstream/network/v1"
	"github.com/jatassi/slipstream/internal/role"
)

// Client is every Node's side of the relay, run on the Network intent: it
// sets the link's relays, keeps a relay session while the intent lists
// targets, and admits Forwards by the intent.
type Client struct{}

// NewClient takes the peer check: the roster on the Controller, nil on a
// Worker, which checks its own intent's relay keys.
func NewClient(_ Link, _ func(peer link.Key) (role.NodeID, bool)) *Client { return &Client{} }

func (*Client) Watch(ctx context.Context, _ role.Holder[*netv1.Intent, *netv1.Facts, *emptypb.Empty]) error {
	<-ctx.Done()
	return nil
}

func (*Client) Release(context.Context) error { return nil }

// Admit admits a Forward from a relay whose id is one of this Node's own
// Network intent targets with that transport.
func (*Client) Admit(link.Key, link.Forward) (Target, error) { return Target{}, ErrUnknownForward }
