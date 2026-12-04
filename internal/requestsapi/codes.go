package requestsapi

import (
	"net/http"

	"github.com/jatassi/slipstream/internal/api"
)

var (
	alreadyRequested   = api.NewCarrying[[]followable](http.StatusConflict, "already_requested", "Someone already requested this", "requests")
	alreadyAvailable   = api.NewCarrying[[]followable](http.StatusConflict, "already_available", "This is ready to watch", "requests")
	notPending         = api.NewCarrying[string](http.StatusConflict, "not_pending", "This Request isn't Pending any more", "decision")
	notYours           = api.NewCode(http.StatusForbidden, "not_yours", "Another Account made this Request")
	requestsClosed     = api.NewCode(http.StatusConflict, "requests_closed", "Requests are off")
	searchingTooOften  = api.NewCarrying[int](http.StatusTooManyRequests, "searching_too_often", "Too many searches", "seconds")
	notRequestable     = api.NewCode(http.StatusUnprocessableEntity, "not_requestable", "This can't be requested")
	adminAccount       = api.NewCode(http.StatusConflict, "admin_account", "An Admin has no Request limit")
	gapTooLong         = api.NewCode(http.StatusUnprocessableEntity, "request_gap_too_long", "A requested file must be searched for before its Request turns Delayed")
	requestNotFound    = api.NewCode(http.StatusNotFound, "not_found", "No Request has this id")
	accountNotFound    = api.NewCode(http.StatusNotFound, "not_found", "No Account has this id")
	catalogNotFound    = api.NewCode(http.StatusNotFound, "not_found", "The metadata source has nothing with this key")
	notActive          = api.NewCode(http.StatusConflict, "not_active", "This Request is no longer active")
	ownRequest         = api.NewCode(http.StatusConflict, "own_request", "You made this Request")
	catalogUnreachable = api.NewCode(http.StatusBadGateway, "catalog_unreachable", "Couldn't get this from the metadata source")
	typeOff            = api.NewCode(http.StatusConflict, "type_off", "This kind of media is turned off")
	noRoot             = api.NewCode(http.StatusConflict, "no_root", "No root is set for this kind of media")
	noProfile          = api.NewCode(http.StatusUnprocessableEntity, "no_profile", "This kind of media can't use that Profile")
	notAPick           = api.NewCode(http.StatusUnprocessableEntity, "not_a_pick", "That isn't one of the Request's picks")
	notNew             = api.NewCode(http.StatusUnprocessableEntity, "not_new", "This is already in the library")
	requestLimitRange  = api.NewCode(http.StatusUnprocessableEntity, "request_limit_out_of_range", "A weekly Request limit must be from 0 to 100")
)
