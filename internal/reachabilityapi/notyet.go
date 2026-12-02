package reachabilityapi

import (
	"net/http"

	"github.com/jatassi/slipstream/internal/api"
)

// notBuiltYet answers an operation, or a branch of one, that S52 (Relay
// Node) declares before a later lane builds it. Each lives in its own
// notyet_<op>.go, which that lane deletes; TestNotYetLedger lists them.
var notBuiltYet = api.NewCode(http.StatusNotImplemented, "not_built_yet", "This part of SlipStream isn't built yet")
