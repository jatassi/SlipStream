// Package acme is fake-acme: Let's Encrypt's ACME directory, which the
// Node's certificates client reads. It plays in every Scenario, so
// endpoints.certificates.lets_encrypt never names Let's Encrypt. Until
// S52 (Relay Node) builds the CA behind it, the directory answers 503.
package acme

import (
	"net/http"

	"github.com/jatassi/slipstream/fakes/fake"
	"github.com/jatassi/slipstream/fakes/scenario"
	"github.com/jatassi/slipstream/internal/node"
	"github.com/jatassi/slipstream/internal/node/endpoint"
)

var Fake = fake.Spec{
	Name: "acme",
	TLS:  fake.FrontTLS,
	New:  newServer,
	Endpoints: func(e *node.EndpointsBlock, at fake.Address) {
		e.Certificates.LetsEncrypt = endpoint.MustParseURL(at.URL("/directory"))
	},
	Online: fake.NoOnlineRun("Let's Encrypt issues only for a name its validation reaches on the public internet, which the Fake world's TEST-NET sites can't be"),
}

func newServer(_ scenario.Scenario, env fake.Env) (fake.Server, error) {
	return fake.HTTP(env, fake.Routes{"directory": {Pattern: "GET /directory", Handler: func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}}}), nil
}
