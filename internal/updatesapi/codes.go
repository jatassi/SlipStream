package updatesapi

import (
	"context"
	"net/http"

	"github.com/jatassi/slipstream/internal/api"
)

var (
	updateRunning       = api.NewCode(http.StatusConflict, "update_running", "An update is already running. Try again once it finishes.")
	noUpdate            = api.NewCode(http.StatusConflict, "no_update", "SlipStream is up to date")
	tooLateToCancel     = api.NewCode(http.StatusConflict, "too_late_to_cancel", "SlipStream already replaced its files. The update can't be canceled now.")
	rollbackUnavailable = api.NewCarrying[api.Enum[rollbackReason]](http.StatusConflict, "rollback_unavailable", "Roll back isn't available", "reason")
	dockerInstall       = api.NewCode(http.StatusConflict, "docker_install", "This Node runs in Docker. Pull the new image and recreate the container.")
	typedMismatch       = api.NewCode(http.StatusUnprocessableEntity, "typed_mismatch", "Type the version to confirm")
	developmentBuild    = api.NewCode(http.StatusConflict, "development_build", "This is a development build. It doesn't update itself.")
	nodeNotFound        = api.NewCode(http.StatusNotFound, "not_found", "No Node has this id")
	// notBuiltYet answers an operation whose notyet_ file still stands.
	notBuiltYet = api.NewCode(http.StatusNotImplemented, "not_built_yet", "This isn't built yet")
)

func notBuilt[P, I, O any](context.Context, P, *I) (*O, error) { return nil, notBuiltYet }
