// Package updatesapi is the Updates API: what the Updates section reads,
// Check now, Update now, Cancel, Retry, Roll back and the Update settings.
package updatesapi

import (
	"net/http"

	"github.com/jatassi/slipstream/internal/api"
	"github.com/jatassi/slipstream/internal/settingapi"
	"github.com/jatassi/slipstream/internal/updates"
)

type Owner interface {
	// Updates is false unless the Node is a Controller.
	Updates() (*updates.Updates, bool)
}

func Routes(r *api.Router, n Owner) {
	o := r.Owner("updates", api.Admin)
	api.Register(o, api.Admin, api.Op{
		ID: "getUpdates", Method: http.MethodGet, Path: "/updates",
		Summary: "Get the version of every Node, the newest version and how an update or rollback stands",
		Status:  http.StatusOK,
		Errors:  []*api.Code{notBuiltYet},
	}, getUpdates(n))
	api.Register(o, api.Admin, api.Op{
		ID: "checkForUpdates", Method: http.MethodPost, Path: "/updates/check",
		Summary: "Ask GitHub for new versions now. The Update check task's run shows how it went",
		Status:  http.StatusAccepted,
		Errors:  []*api.Code{developmentBuild, notBuiltYet},
	}, checkForUpdates(n))
	api.Register(o, api.Admin, api.Op{
		ID: "previewUpdate", Method: http.MethodGet, Path: "/updates/install/preview",
		Summary: "Get what Update now installs and what it stops",
		Status:  http.StatusOK,
		Errors:  []*api.Code{noUpdate, dockerInstall, notBuiltYet},
	}, previewUpdate(n))
	api.Register(o, api.Admin, api.Op{
		ID: "installUpdate", Method: http.MethodPost, Path: "/updates/install",
		Summary: "Install the newest version now, on every Node, ignoring the Maintenance window and the wait",
		Status:  http.StatusAccepted,
		Errors:  []*api.Code{noUpdate, updateRunning, api.LifecycleBusy, dockerInstall, notBuiltYet},
	}, installUpdate(n))
	api.Register(o, api.Admin, api.Op{
		ID: "cancelUpdate", Method: http.MethodPost, Path: "/updates/cancel",
		Summary: "Cancel the running update before SlipStream replaces its files",
		Status:  http.StatusNoContent,
		Errors:  []*api.Code{tooLateToCancel, noUpdate, notBuiltYet},
	}, cancelUpdate(n))
	api.Register(o, api.Admin, api.Op{
		ID: "retryNodeUpdate", Method: http.MethodPost, Path: "/updates/nodes/{node}/retry",
		Summary: "Try a Node's failed update again now",
		Status:  http.StatusNoContent,
		Errors:  []*api.Code{nodeNotFound, notBuiltYet},
	}, retryNodeUpdate(n))
	api.Register(o, api.Admin, api.Op{
		ID: "previewRollback", Method: http.MethodGet, Path: "/updates/rollback/preview",
		Summary: "Get the version Roll back returns to, the Backup it restores and what that undoes",
		Status:  http.StatusOK,
		Errors:  []*api.Code{rollbackUnavailable.Code, notBuiltYet},
	}, previewRollback(n))
	api.Register(o, api.Admin, api.Op{
		ID: "rollBack", Method: http.MethodPost, Path: "/updates/rollback",
		Summary: "Go back to the previous version and restore the Backup taken before the update",
		Status:  http.StatusAccepted,
		Errors:  []*api.Code{rollbackUnavailable.Code, typedMismatch, updateRunning, api.LifecycleBusy, notBuiltYet},
	}, rollBack(n))
	api.Register(o, api.Admin, api.Op{
		ID: "getUpdateSettings", Method: http.MethodGet, Path: "/update-settings",
		Summary: "Get the Updates settings",
		Status:  http.StatusOK,
		Errors:  []*api.Code{notBuiltYet},
	}, getUpdateSettings(n))
	api.Register(o, api.Admin, api.Op{
		ID: "updateUpdateSettings", Method: http.MethodPatch, Path: "/update-settings",
		Summary: "Change Updates settings by key, all or none",
		Status:  http.StatusOK,
		Errors:  []*api.Code{settingapi.ErrOutOfRange, settingapi.ErrUnknown, notBuiltYet},
	}, updateUpdateSettings(n))
}
