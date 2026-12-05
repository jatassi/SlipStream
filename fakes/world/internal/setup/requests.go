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

// Requests saves the Scenario's Requests settings, then makes its Requests
// on its controller Node, each as its Member would: signed in, posting the
// Request, then reading it back once the Member's own stream carries
// requests.my-changed. Each follower then follows it.
func Requests(ctx context.Context, c *http.Client, s scenario.Scenario, ready []node.Ready, apiKey string) error {
	i := slices.IndexFunc(s.Nodes, func(n scenario.Node) bool { return n.Setup == scenario.SetupController })
	base := url(ready[i])
	if rs := s.RequestSettings; rs != nil {
		if err := nodeapi.SetRequestSettings(ctx, c, base, apiKey, map[string]any{"requests.readyWait": int64(rs.ReadyWait.Seconds())}); err != nil {
			return err
		}
	}
	for _, r := range s.Requests {
		id, err := request(ctx, c, base, member(s, r.By), r)
		if err != nil {
			return err
		}
		for _, f := range r.Followers {
			if err := follow(ctx, c, base, member(s, f), id); err != nil {
				return err
			}
		}
	}
	return nil
}

func member(s scenario.Scenario, email string) scenario.Member {
	return s.Members[slices.IndexFunc(s.Members, func(m scenario.Member) bool { return strings.EqualFold(m.Email, email) })]
}

func request(ctx context.Context, c *http.Client, base string, m scenario.Member, r scenario.Request) (string, error) {
	session, err := nodeapi.SignIn(ctx, c, base, m.Email, m.PIN)
	if err != nil {
		return "", err
	}
	id, err := nodeapi.MakeRequest(ctx, c, base, session, r)
	if err != nil {
		return "", err
	}
	err = nodeapi.AwaitEvent(ctx, c, base, session, "requests.my-changed", func() (bool, error) {
		return nodeapi.ReadRequest(ctx, c, base, session, id) == nil, nil
	})
	if err != nil {
		return "", fmt.Errorf("wait for %s's Request %s: %w", m.Email, id, err)
	}
	return id, nodeapi.SignOut(ctx, c, base, session)
}

func follow(ctx context.Context, c *http.Client, base string, m scenario.Member, id string) error {
	session, err := nodeapi.SignIn(ctx, c, base, m.Email, m.PIN)
	if err != nil {
		return err
	}
	if err := nodeapi.Follow(ctx, c, base, session, id); err != nil {
		return err
	}
	return nodeapi.SignOut(ctx, c, base, session)
}
