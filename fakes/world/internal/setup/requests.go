package setup

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/jatassi/slipstream/fakes/scenario"
	"github.com/jatassi/slipstream/fakes/world/internal/nodeapi"
	"github.com/jatassi/slipstream/internal/node"
)

// Requests makes the Scenario's Requests on its controller Node, each as
// its Member would: signed in, posting the Request, then reading it back
// once the Member's own stream carries requests.my-changed.
func Requests(ctx context.Context, c *http.Client, s scenario.Scenario, ready []node.Ready) error {
	if len(s.Requests) == 0 {
		return nil
	}
	i := slices.IndexFunc(s.Nodes, func(n scenario.Node) bool { return n.Setup == scenario.SetupController })
	base := url(ready[i])
	for _, r := range s.Requests {
		m := s.Members[slices.IndexFunc(s.Members, func(m scenario.Member) bool { return strings.EqualFold(m.Email, r.By) })]
		if err := request(ctx, c, base, m, r); err != nil {
			return err
		}
	}
	return nil
}

func request(ctx context.Context, c *http.Client, base string, m scenario.Member, r scenario.Request) error {
	session, err := nodeapi.SignIn(ctx, c, base, m.Email, m.PIN)
	if err != nil {
		return err
	}
	id, err := nodeapi.MakeRequest(ctx, c, base, session, r)
	if err != nil {
		return err
	}
	err = nodeapi.AwaitEvent(ctx, c, base, session, "requests.my-changed", func() (bool, error) {
		return nodeapi.ReadRequest(ctx, c, base, session, id) == nil, nil
	})
	if err != nil {
		return fmt.Errorf("wait for %s's Request %s: %w", m.Email, id, err)
	}
	return nodeapi.SignOut(ctx, c, base, session)
}
