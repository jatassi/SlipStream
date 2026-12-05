package notificationsapi

import (
	"net/http"

	"github.com/jatassi/slipstream/internal/api"
)

var (
	notFound     = api.NewCode(http.StatusNotFound, "notification_connection_not_found", "No notification connection has this id")
	unknownEvent = api.NewCode(http.StatusUnprocessableEntity, "unknown_event", "One of the events isn't in the list")
	fieldRefused = api.NewCarrying[string](http.StatusUnprocessableEntity, "notification_field_refused", "A field of the connection can't be saved", "field")
	testFailed   = api.NewCarrying[string](http.StatusUnprocessableEntity, "notification_test_failed", "The Test failed", "field")
	notOffered   = api.NewCode(http.StatusUnprocessableEntity, "notification_provider_not_offered", "Members can't add this provider")
)
