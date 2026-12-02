package reachabilityapi

import (
	"context"

	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/reachability"
	"github.com/jatassi/slipstream/internal/reachability/judge"
)

func (handlers) editPort(context.Context, identity.Admin, judge.ExposureID, judge.PortSpec) (reachability.Named, error) {
	return reachability.Named{}, notBuiltYet
}
