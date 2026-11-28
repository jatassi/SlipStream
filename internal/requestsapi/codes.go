package requestsapi

import (
	"context"
	"net/http"

	"github.com/jatassi/slipstream/internal/api"
)

var (
	alreadyRequested   = api.NewCarrying[[]followable](http.StatusConflict, "already_requested", "Already asked for", "requests")
	alreadyAvailable   = api.NewCarrying[[]followable](http.StatusConflict, "already_available", "This is ready to watch", "requests")
	notPending         = api.NewCarrying[string](http.StatusConflict, "not_pending", "Not Pending any more", "decision")
	notYours           = api.NewCode(http.StatusForbidden, "not_yours", "Not your Request")
	requestsClosed     = api.NewCode(http.StatusConflict, "requests_closed", "Requests are off")
	searchingTooOften  = api.NewCarrying[int](http.StatusTooManyRequests, "searching_too_often", "Too many searches", "seconds")
	notRequestable     = api.NewCode(http.StatusUnprocessableEntity, "not_requestable", "Can't be asked for")
	adminAccount       = api.NewCode(http.StatusConflict, "admin_account", "An Admin's Requests never wait")
	gapTooLong         = api.NewCode(http.StatusUnprocessableEntity, "request_gap_too_long", "Must be shorter than the Delayed time")
	requestNotFound    = api.NewCode(http.StatusNotFound, "not_found", "No Request has this id")
	accountNotFound    = api.NewCode(http.StatusNotFound, "not_found", "No Account has this id")
	notActive          = api.NewCode(http.StatusConflict, "not_active", "This Request is no longer active")
	ownRequest         = api.NewCode(http.StatusConflict, "own_request", "You made this Request")
	catalogUnreachable = api.NewCode(http.StatusBadGateway, "catalog_unreachable", "The metadata source didn't respond")
	typeOff            = api.NewCode(http.StatusConflict, "type_off", "This kind of media is turned off")
	noRoot             = api.NewCode(http.StatusConflict, "no_root", "No root is set for this kind of media")
	noProfile          = api.NewCode(http.StatusUnprocessableEntity, "no_profile", "This kind of media can't use that Profile")
	notAPick           = api.NewCode(http.StatusUnprocessableEntity, "not_a_pick", "Not one of the Request's picks")
	notNew             = api.NewCode(http.StatusUnprocessableEntity, "not_new", "The Work is already in the library")
	requestLimitRange  = api.NewCode(http.StatusUnprocessableEntity, "request_limit_out_of_range", "A weekly Request limit is from 0 to 100")
	// notBuiltYet answers an operation whose notyet_ file still stands.
	notBuiltYet = api.NewCode(http.StatusNotImplemented, "not_built_yet", "This isn't built yet")
)

func notBuilt[P, I, O any](context.Context, P, *I) (*O, error) { return nil, notBuiltYet }
