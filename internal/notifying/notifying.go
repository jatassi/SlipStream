// Package notifying is the Notifying Role's wire: the link service that
// sends mail, posts HTTP requests and runs scripts from the Node with the
// Role, the Client the Controller calls it through, and the courier that
// hands the Controller's mail to that Node.
package notifying

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/netip"

	"github.com/jatassi/slipstream/internal/mail"
	"github.com/jatassi/slipstream/internal/netmodel"
	"github.com/jatassi/slipstream/internal/nodes"
	notifyv1 "github.com/jatassi/slipstream/internal/pb/slipstream/notify/v1"
	"github.com/jatassi/slipstream/internal/pb/slipstream/notify/v1/notifyv1connect"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/rpc"
)

// Dial reaches a host from the Node.
type Dial func(ctx context.Context, network, address string) (net.Conn, error)

// Endpoints is endpoints.notifying in a Node's config.
type Endpoints struct {
	// Public are prefixes Public reaches as if they were global: the Fake
	// world's sink. Empty in a real Node.
	Public []netip.Prefix `yaml:"public"`
}

// Reach is what Public reads: which addresses are global.
type Reach struct {
	Rules  netmodel.Rules
	Public []netip.Prefix
}

// Serve is NotifyingService on a Node: Send and Post dial through dial, a
// Public Post only to what reach allows, and Run runs scripts through run.
func Serve(t mail.Timings, dial Dial, run Runner, reach Reach) notifyv1connect.NotifyingServiceHandler {
	return server{timings: t, dial: dial, run: run, clients: map[DialRule]*http.Client{
		AnyAddress: postClient(dial),
		Public:     postClient(publicDial(dial, reach)),
	}}
}

type server struct {
	timings mail.Timings
	dial    Dial
	run     Runner
	clients map[DialRule]*http.Client
}

func (s server) Send(ctx context.Context, req *notifyv1.SendRequest) (*notifyv1.SendResponse, error) {
	out, err := mail.SMTP{Server: serverOf(req.GetServer()), Timings: s.timings, Dial: s.dial}.Send(ctx, messageOf(req.GetMessage()))
	if err != nil {
		return nil, err
	}
	return &notifyv1.SendResponse{Kind: string(out.Kind), Reply: out.Reply, Permanent: out.Permanent, Step: string(out.Step)}, nil
}

func (s server) Post(ctx context.Context, req *notifyv1.PostRequest) (*notifyv1.PostResponse, error) {
	r, err := requestOf(req)
	if err != nil {
		return nil, rpc.Errorf(rpc.CodeInvalidArgument, "%v", err)
	}
	return responseToWire(post(ctx, s.clients[r.Dial], r)), nil
}

func (s server) Run(ctx context.Context, req *notifyv1.RunRequest) (*notifyv1.RunResponse, error) {
	return ranToWire(s.run.Run(ctx, scriptOf(req))), nil
}

// Roster is the board the courier picks a Node from.
type Roster interface {
	Board() *nodes.Board
}

// Courier hands each message to the Node that sends notifications and
// mail: the Controller while it may, else the first other Node that may,
// over the link.
type Courier struct {
	Roster  Roster
	Self    role.NodeID
	Cluster *rpc.Cluster
}

var _ mail.Courier = Courier{}

// Deliver fails the message, with why, while no Node may send it or the
// one picked doesn't answer.
func (c Courier) Deliver(ctx context.Context, s mail.Server, m mail.Message) (mail.Outcome, error) {
	board := c.Roster.Board()
	who := board.Who(role.Notifying)
	node, ok := who.Pick(c.Self)
	if !ok {
		return mail.Outcome{Kind: mail.Failed, Reply: who.Why()}, nil
	}
	out, err := Client{Cluster: c.Cluster}.Send(ctx, node, s, m)
	if err != nil {
		v, _ := board.Node(node)
		return mail.Outcome{Kind: mail.Failed, Reply: fmt.Sprintf("%s, which sends notifications, didn't respond: %v", v.Name, err)}, nil
	}
	return out, nil
}
