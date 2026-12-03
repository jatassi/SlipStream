package world_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/jatassi/slipstream/fakes/scenario"
	"github.com/jatassi/slipstream/fakes/world"
	"github.com/jatassi/slipstream/fakes/world/worldtest"
)

type doctorNode struct {
	name   string
	claim  world.Claim
	roles  []string
	moving string
	link   string
	holds  []string
}

func TestTheClusterCheckFollowsTheControllerClaim(t *testing.T) {
	controllerRoles := []string{"downloading", "storage", "media-server-link", "serving"}
	cases := []struct {
		name   string
		nodes  []doctorNode
		ok     bool
		noted  bool
		listed bool
	}{
		{
			name: "a world as set up",
			nodes: []doctorNode{
				{name: "home", claim: world.ClaimController, roles: controllerRoles, link: "local", holds: controllerRoles},
				{name: "nas", claim: world.ClaimWorker, roles: []string{"storage"}, link: "up", holds: []string{"storage"}},
			},
			ok: true, listed: true,
		},
		{
			name: "a world after a change",
			nodes: []doctorNode{
				{name: "home", claim: world.ClaimWorker, roles: controllerRoles, link: "up", holds: controllerRoles},
				{name: "nas", claim: world.ClaimController, roles: []string{"storage"}, link: "local", holds: []string{"storage", "media-server-link", "serving"}},
			},
			ok: true, listed: true,
		},
		{
			name: "a world after a change where nas lacks the Controller's Roles",
			nodes: []doctorNode{
				{name: "home", claim: world.ClaimWorker, roles: controllerRoles, link: "up", holds: controllerRoles},
				{name: "nas", claim: world.ClaimController, roles: []string{"storage"}, link: "local", holds: []string{"storage"}},
			},
			ok: false, listed: true,
		},
		{
			name: "a world during a change",
			nodes: []doctorNode{
				{name: "home", claim: world.ClaimController, roles: controllerRoles, moving: "sender", link: "local", holds: controllerRoles},
				{name: "nas", claim: world.ClaimWorker, roles: []string{"storage"}, moving: "receiver", link: "up", holds: []string{"storage"}},
			},
			ok: true, noted: true,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var listed atomic.Bool
			m := world.Manifest{APIKey: "key"}
			rows := []map[string]any{}
			for i, n := range c.nodes {
				id := n.name + "-id"
				views := []map[string]string{}
				for _, r := range n.holds {
					views = append(views, map[string]string{"role": r, "state": "holding"})
				}
				rows = append(rows, map[string]any{"id": id, "roles": views, "link": map[string]string{"state": n.link}})
				url := serveNode(t, n.moving, &rows, &listed)
				m.Nodes = append(m.Nodes, world.Node{Name: n.name, Setup: []scenario.Setup{scenario.SetupController, scenario.SetupJoin}[i], Claim: n.claim, URL: url, State: world.NodeRunning, NodeID: id, Roles: n.roles})
			}
			res := world.ClusterMatches(worldtest.Context(t), m)
			if ok := len(res.Failures) == 0; ok != c.ok || (len(res.Notes) > 0) != c.noted || listed.Load() != c.listed {
				t.Errorf("failures %v, notes %v, listed %t; want ok %t, a note %t, listed %t", res.Failures, res.Notes, listed.Load(), c.ok, c.noted, c.listed)
			}
		})
	}
}

// serveNode answers a Node's status, with its side of a change when
// moving names one, and, outside a change, rows to a listNodes with the
// API key.
func serveNode(t *testing.T, moving string, rows *[]map[string]any, listed *atomic.Bool) string {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/v1/status":
			body := map[string]any{"claim": "worker"}
			if moving != "" {
				body["handover"] = map[string]string{"side": moving, "stage": "shipping"}
			}
			_ = json.NewEncoder(w).Encode(body)
		case r.URL.Path == "/api/v1/nodes" && moving == "" && r.Header.Get("X-Api-Key") == "key":
			listed.Store(true)
			_ = json.NewEncoder(w).Encode(map[string]any{"nodes": *rows})
		default:
			w.WriteHeader(http.StatusServiceUnavailable)
		}
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}
