package setup

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"

	"github.com/jatassi/slipstream/fakes/scenario"
	"github.com/jatassi/slipstream/fakes/world/internal/nodeapi"
	"github.com/jatassi/slipstream/internal/node"
	"github.com/jatassi/slipstream/internal/role"
)

// Member is what the setup steps made of a Node: its id and Roles, both
// zero for an Unclaimed Node.
type Member struct {
	ID    string
	Roles []string
}

// Claims is what the setup steps made of a world: the Controller's API key
// and each Node's Member, in Scenario order.
type Claims struct {
	APIKey  string
	Members []Member
}

// Steps sets up every ready Node as its Scenario Node says, over c, ready
// holding each Node's readiness in Scenario order. 9a claims the
// controller Node with the Scenario's Admin and finishes its first setup,
// so recipes land in the app. 9b joins each join Node in
// order through its own Setup code with a Join Code the Controller mints.
// Then one set gives every Node that lists Roles its Roles. 9c fails
// unless each Node the set names is linked and has applied its new
// Roles. claimWorker answers once the link is live and setRoles once the
// Nodes in step it changed hold their Roles. A joined Node's first
// Holdings can be adopted after that, which sends it one more intent, so
// 9c then waits on the Admin's event stream until that one is applied.
func Steps(ctx context.Context, c *http.Client, s scenario.Scenario, ready []node.Ready) (Claims, error) {
	return steps(ctx, c, s, ready, true)
}

// StepsOpen is Steps leaving the Controller's first setup open, as an
// Admin who claimed it and hasn't finished it would.
func StepsOpen(ctx context.Context, c *http.Client, s scenario.Scenario, ready []node.Ready) (Claims, error) {
	return steps(ctx, c, s, ready, false)
}

func steps(ctx context.Context, c *http.Client, s scenario.Scenario, ready []node.Ready, finish bool) (Claims, error) {
	claims := Claims{Members: make([]Member, len(s.Nodes))}
	var (
		controller string
		set        []nodeapi.Assignment
	)
	for i, n := range s.Nodes {
		var err error
		switch n.Setup {
		case scenario.SetupController:
			controller = url(ready[i])
			claims.APIKey, claims.Members[i].ID, err = claimController(ctx, c, s, ready[i], finish)
		case scenario.SetupJoin:
			claims.Members[i].ID, err = join(ctx, c, controller, claims.APIKey, ready[i])
		case scenario.SetupNone:
		}
		if err != nil {
			return Claims{}, fmt.Errorf("node %s: %w", n.Name, err)
		}
		if len(n.Roles) > 0 {
			set = append(set, nodeapi.Assignment{NodeID: claims.Members[i].ID, Roles: names(n.Roles)})
		}
	}
	if controller == "" {
		return claims, nil
	}
	if len(set) > 0 {
		if err := nodeapi.SetRoles(ctx, c, controller, claims.APIKey, set); err != nil {
			return Claims{}, err
		}
	}
	err := members(ctx, c, s, controller, claims, set)
	if !errors.Is(err, errUnapplied) {
		return claims, err
	}
	return claims, adopted(ctx, c, s, controller, claims, set)
}

// adopted waits on the Admin's event stream until every Node set names
// has applied its newest intent, which a joined Node's adoption can send
// after setRoles answered.
func adopted(ctx context.Context, c *http.Client, s scenario.Scenario, controller string, claims Claims, set []nodeapi.Assignment) error {
	if s.Admin == nil {
		return errors.New("wait for the joined Nodes' adoption: the Scenario has no Admin to read the event stream as")
	}
	session, err := nodeapi.SignIn(ctx, c, controller, s.Admin.Email, s.Admin.PIN)
	if err != nil {
		return err
	}
	var last error
	err = nodeapi.AwaitEvent(ctx, c, controller, session, "nodes.changed", func() (bool, error) {
		last = members(ctx, c, s, controller, claims, set)
		if errors.Is(last, errUnapplied) {
			return false, nil
		}
		return true, last
	})
	if last != nil {
		return last
	}
	if err != nil {
		return fmt.Errorf("wait for the joined Nodes' adoption: %w", err)
	}
	return nodeapi.SignOut(ctx, c, controller, session)
}

var errUnapplied = errors.New("its Roles aren't applied")

// TCPPeers is the database settings TCPOnly sets.
var TCPPeers = []string{"downloading.utp"}

// TCPOnly turns uTP off on every Node the setup steps set up, before any
// Grab: fronts carry TCP only, and a uTP attempt at one costs a leecher
// about 4 s before it falls back.
func TCPOnly(ctx context.Context, c *http.Client, s scenario.Scenario, ready []node.Ready, claims Claims) error {
	i := slices.IndexFunc(s.Nodes, func(n scenario.Node) bool { return n.Setup == scenario.SetupController })
	if i < 0 {
		return nil
	}
	off := false
	for _, m := range claims.Members {
		if m.ID == "" {
			continue
		}
		if err := nodeapi.SetClientSettings(ctx, c, url(ready[i]), claims.APIKey, m.ID, nodeapi.ClientSettings{UTP: &off}); err != nil {
			return err
		}
	}
	return nil
}

func claimController(ctx context.Context, c *http.Client, s scenario.Scenario, ready node.Ready, finish bool) (apiKey, id string, err error) {
	base := url(ready)
	admin := s.Admin
	session, err := nodeapi.ClaimController(ctx, c, base, ready.SetupCode, nodeapi.Admin{Email: admin.Email, DisplayName: admin.DisplayName, PIN: admin.PIN})
	if err != nil {
		return "", "", err
	}
	if apiKey, err = nodeapi.RegenerateAPIKey(ctx, c, base, session); err != nil {
		return "", "", err
	}
	if finish {
		if err := nodeapi.FinishFirstRun(ctx, c, base, apiKey); err != nil {
			return "", "", err
		}
	}
	rows, err := nodeapi.ListNodes(ctx, c, base, apiKey)
	if err != nil {
		return "", "", err
	}
	for _, r := range rows {
		if r.Self {
			return apiKey, r.ID, nil
		}
	}
	return "", "", errors.New("listNodes has no row for the Controller itself")
}

func join(ctx context.Context, c *http.Client, controller, apiKey string, ready node.Ready) (string, error) {
	code, err := nodeapi.CreateJoinCode(ctx, c, controller, apiKey)
	if err != nil {
		return "", err
	}
	return nodeapi.ClaimWorker(ctx, c, url(ready), ready.SetupCode, code)
}

// members fills each set-up Member's Roles from listNodes, checked as 9c
// says: each Node set names shows its link and the applied node-scope
// version equal to the committed one.
func members(ctx context.Context, c *http.Client, s scenario.Scenario, controller string, claims Claims, set []nodeapi.Assignment) error {
	rows, err := nodeapi.ListNodes(ctx, c, controller, claims.APIKey)
	if err != nil {
		return err
	}
	for i, n := range s.Nodes {
		m := &claims.Members[i]
		if n.Setup == scenario.SetupNone {
			continue
		}
		at := slices.IndexFunc(rows, func(r nodeapi.Node) bool { return r.ID == m.ID })
		if at < 0 {
			return fmt.Errorf("node %s: listNodes has no row %s", n.Name, m.ID)
		}
		row := rows[at]
		m.Roles = nodeapi.Assigned(row.Roles)
		if !slices.ContainsFunc(set, func(a nodeapi.Assignment) bool { return a.NodeID == m.ID }) {
			continue
		}
		link := "up"
		if n.Setup == scenario.SetupController {
			link = "local"
		}
		if row.Link.State != link || row.Facts == nil || row.Facts.AppliedVersion != row.IntentVersion {
			return fmt.Errorf("node %s: after setRoles listNodes shows %+v, want link %s: %w", n.Name, row, link, errUnapplied)
		}
	}
	return nil
}

func names(roles []role.Name) []string {
	out := make([]string, len(roles))
	for i, r := range roles {
		out[i] = string(r)
	}
	return out
}

func url(ready node.Ready) string { return "http://" + ready.Listeners.HTTP.String() }
