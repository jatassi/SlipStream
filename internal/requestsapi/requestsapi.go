// Package requestsapi is the Requests API: what Members ask for under
// /account/requests, and the Admin's queue and decisions under /requests.
package requestsapi

import (
	"net/http"

	"github.com/jatassi/slipstream/internal/api"
	"github.com/jatassi/slipstream/internal/requests"
	"github.com/jatassi/slipstream/internal/settingapi"
)

type Owner interface {
	// Requests is false unless the Node is a Controller.
	Requests() (*requests.Requests, bool)
}

func Routes(r *api.Router, n Owner) {
	o := r.Owner("requests", api.Account)
	memberRoutes(o, n)
	adminRoutes(o, n)
}

func memberRoutes(o *api.Owner, n Owner) {
	api.Register(o, api.Account, api.Op{
		ID: "getMyRequestsStatus", Method: http.MethodGet, Path: "/account/requests/status",
		Summary: "Get whether you can ask for anything, and this week's Requests against your limit for each Content Type",
		Status:  http.StatusOK,
		Errors:  []*api.Code{notBuiltYet},
	}, getMyRequestsStatus(n))

	api.Register(o, api.Account, api.Op{
		ID: "searchRequestable", Method: http.MethodGet, Path: "/account/requests/search",
		Summary: "Search the catalog of a Content Type for something to ask for",
		Status:  http.StatusOK,
		Errors:  []*api.Code{notRequestable, searchingTooOften.Code, catalogUnreachable, notBuiltYet},
	}, searchRequestable(n))

	api.Register(o, api.Account, api.Op{
		ID: "getRequestable", Method: http.MethodGet, Path: "/account/requests/catalog/{contentType}/{key}",
		Summary: "Get the request sheet of a Work: its levels and Items with what the library has of each",
		Status:  http.StatusOK,
		Errors:  []*api.Code{notRequestable, searchingTooOften.Code, catalogUnreachable, requestNotFound, notBuiltYet},
	}, getRequestable(n))

	api.Register(o, api.Account, api.Op{
		ID: "makeRequest", Method: http.MethodPost, Path: "/account/requests",
		Summary: "Ask for a Work, or some of its levels and Items",
		Status:  http.StatusCreated,
		Fenced:  true,
		Errors:  []*api.Code{alreadyRequested.Code, alreadyAvailable.Code, requestsClosed, notRequestable, searchingTooOften.Code, catalogUnreachable, notBuiltYet},
	}, makeRequest(n))

	api.Register(o, api.Account, api.Op{
		ID: "listMyRequests", Method: http.MethodGet, Path: "/account/requests",
		Summary: "List your Requests and the ones you follow, or every Member's",
		Status:  http.StatusOK,
		Errors:  []*api.Code{requestNotFound, notBuiltYet},
	}, listMyRequests(n))

	api.Register(o, api.Account, api.Op{
		ID: "getMyRequest", Method: http.MethodGet, Path: "/account/requests/{id}",
		Summary: "Get one Request",
		Status:  http.StatusOK,
		Errors:  []*api.Code{requestNotFound, notBuiltYet},
	}, getMyRequest(n))

	api.Register(o, api.Account, api.Op{
		ID: "cancelRequest", Method: http.MethodDelete, Path: "/account/requests/{id}",
		Summary: "Cancel your Pending Request. An Account that follows it takes it over",
		Status:  http.StatusNoContent,
		Fenced:  true,
		Errors:  []*api.Code{requestNotFound, notYours, notPending.Code, notBuiltYet},
	}, cancelRequest(n))

	api.Register(o, api.Account, api.Op{
		ID: "followRequest", Method: http.MethodPut, Path: "/account/requests/{id}/following",
		Summary: "Follow another Member's Request to hear when it's ready to watch",
		Status:  http.StatusNoContent,
		Fenced:  true,
		Errors:  []*api.Code{requestNotFound, requestsClosed, notActive, ownRequest, notBuiltYet},
	}, followRequest(n))

	api.Register(o, api.Account, api.Op{
		ID: "unfollowRequest", Method: http.MethodDelete, Path: "/account/requests/{id}/following",
		Summary: "Stop following a Request",
		Status:  http.StatusNoContent,
		Fenced:  true,
		Errors:  []*api.Code{requestNotFound, notActive, ownRequest, notBuiltYet},
	}, unfollowRequest(n))
}

func adminRoutes(o *api.Owner, n Owner) {
	api.Register(o, api.Admin, api.Op{
		ID: "listRequests", Method: http.MethodGet, Path: "/requests",
		Summary: "List one view of the Requests queue, with the count of every view",
		Status:  http.StatusOK,
		Errors:  []*api.Code{requestNotFound, notBuiltYet},
	}, listRequests(n))

	api.Register(o, api.Admin, api.Op{
		ID: "getRequest", Method: http.MethodGet, Path: "/requests/{id}",
		Summary: "Get one Request with what approving it would do",
		Status:  http.StatusOK,
		Errors:  []*api.Code{requestNotFound, notBuiltYet},
	}, getRequest(n))

	api.Register(o, api.Admin, api.Op{
		ID: "approveRequest", Method: http.MethodPost, Path: "/requests/{id}/approve",
		Summary: "Approve a Pending Request, or some of its picks, adding the Work when it isn't in the library",
		Status:  http.StatusOK,
		Errors:  []*api.Code{requestNotFound, notPending.Code, typeOff, noRoot, noProfile, catalogUnreachable, notAPick, notNew, notBuiltYet},
	}, approveRequest(n))

	api.Register(o, api.Admin, api.Op{
		ID: "denyRequest", Method: http.MethodPost, Path: "/requests/{id}/deny",
		Summary: "Deny a Pending Request with a reason the requester reads",
		Status:  http.StatusNoContent,
		Errors:  []*api.Code{requestNotFound, notPending.Code, notBuiltYet},
	}, denyRequest(n))

	api.Register(o, api.Admin, api.Op{
		ID: "deleteRequest", Method: http.MethodDelete, Path: "/requests/{id}",
		Summary: "Delete a Request. The Work and its files stay",
		Status:  http.StatusNoContent,
		Errors:  []*api.Code{requestNotFound, notBuiltYet},
	}, deleteRequest(n))

	api.Register(o, api.Admin, api.Op{
		ID: "approveRequests", Method: http.MethodPost, Path: "/requests/approve",
		Summary: "Approve up to 100 Pending Requests with every pick, answering how each went",
		Status:  http.StatusOK,
		Errors:  []*api.Code{notBuiltYet},
	}, approveRequests(n))

	api.Register(o, api.Admin, api.Op{
		ID: "denyRequests", Method: http.MethodPost, Path: "/requests/deny",
		Summary: "Deny up to 100 Pending Requests with one reason, answering how each went",
		Status:  http.StatusOK,
		Errors:  []*api.Code{notBuiltYet},
	}, denyRequests(n))

	api.Register(o, api.Admin, api.Op{
		ID: "deleteRequests", Method: http.MethodPost, Path: "/requests/delete",
		Summary: "Delete up to 100 Requests, answering how each went",
		Status:  http.StatusOK,
		Errors:  []*api.Code{notBuiltYet},
	}, deleteRequests(n))

	api.Register(o, api.Admin, api.Op{
		ID: "getRequestSettings", Method: http.MethodGet, Path: "/requests/settings",
		Summary: "Get the Requests settings",
		Status:  http.StatusOK,
		Errors:  []*api.Code{notBuiltYet},
	}, getRequestSettings(n))

	api.Register(o, api.Admin, api.Op{
		ID: "updateRequestSettings", Method: http.MethodPut, Path: "/requests/settings",
		Summary: "Change the Requests settings, all or none",
		Status:  http.StatusOK,
		Errors:  []*api.Code{settingapi.ErrOutOfRange, settingapi.ErrUnknown, gapTooLong, notBuiltYet},
	}, updateRequestSettings(n))

	api.Register(o, api.Admin, api.Op{
		ID: "getMemberRequests", Method: http.MethodGet, Path: "/accounts/{id}/requests",
		Summary: "Get a Member's auto-approve and Request limits, with this week's use",
		Status:  http.StatusOK,
		Errors:  []*api.Code{accountNotFound, adminAccount, notBuiltYet},
	}, getMemberRequests(n))

	api.Register(o, api.Admin, api.Op{
		ID: "updateMemberRequests", Method: http.MethodPut, Path: "/accounts/{id}/requests",
		Summary: "Change a Member's auto-approve and Request limits",
		Status:  http.StatusOK,
		Errors:  []*api.Code{accountNotFound, adminAccount, requestLimitRange, notBuiltYet},
	}, updateMemberRequests(n))

	api.Register(o, api.Admin, api.Op{
		ID: "listRequestUsage", Method: http.MethodGet, Path: "/requests/usage",
		Summary: "List each Member's Requests approved automatically this week",
		Status:  http.StatusOK,
		Errors:  []*api.Code{notBuiltYet},
	}, listRequestUsage(n))
}
