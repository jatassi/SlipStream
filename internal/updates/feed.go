package updates

import "github.com/jatassi/slipstream/internal/node/endpoint"

type Endpoints struct {
	// Feed is the GitHub repository whose releases SlipStream installs.
	Feed endpoint.URL `yaml:"feed"`
}

func DefaultEndpoints() Endpoints {
	return Endpoints{Feed: endpoint.MustParseURL("https://api.github.com/repos/jatassi/SlipStream")}
}
