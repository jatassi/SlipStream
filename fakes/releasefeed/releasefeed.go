// Package releasefeed is fake-releasefeed: GitHub's release API for the
// SlipStream repository, which the Node's updates client reads. It plays
// in every Scenario, so endpoints.updates.feed never names GitHub, and
// lists no releases.
package releasefeed

import (
	"net/http"

	"github.com/jatassi/slipstream/fakes/fake"
	"github.com/jatassi/slipstream/fakes/scenario"
	"github.com/jatassi/slipstream/internal/node"
	"github.com/jatassi/slipstream/internal/node/endpoint"
)

var Fake = fake.Spec{
	Name: "releasefeed",
	TLS:  fake.FrontTLS,
	New:  newServer,
	Endpoints: func(e *node.EndpointsBlock, at fake.Address) {
		e.Updates.Feed = endpoint.MustParseURL(at.URL(""))
	},
	Online: fake.NoOnlineRun("GitHub's release API is read only by the Node's updates client; the conformance is its JSON shape, pinned by the fake's own test"),
}

func newServer(_ scenario.Scenario, env fake.Env) (fake.Server, error) {
	return fake.HTTP(env, fake.Routes{
		"releases":  {Pattern: "GET /releases", Handler: releases},
		"not-found": {Pattern: "/", Handler: http.NotFound},
	}), nil
}

func releases(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte("[]"))
}
