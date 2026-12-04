// Package trashapi is TRaSH Guides over the API: where the library stands
// against it, the quality profiles it offers, adding one as a Target, its
// file names, first-run setup's step and what waits for the Admin.
package trashapi

import (
	"errors"
	"net/http"
	"strings"

	"github.com/jatassi/slipstream/internal/api"
	"github.com/jatassi/slipstream/internal/naming"
	"github.com/jatassi/slipstream/internal/settingapi"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/targets"
	"github.com/jatassi/slipstream/internal/targetsapi"
	"github.com/jatassi/slipstream/internal/trash"
)

type Guides interface {
	// Trash is what came from TRaSH Guides, false unless the Node is a
	// Controller.
	Trash() (*trash.Trash, bool)
}

func open(g Guides) *trash.Trash {
	t, ok := g.Trash()
	if !ok {
		panic("trashapi: an operation ran on a Node that is no Controller")
	}
	return t
}

var (
	alreadyTracked   = api.NewCode(http.StatusConflict, "already_tracked", "That TRaSH Guides quality profile is already a Target")
	notInSnapshot    = api.NewCode(http.StatusUnprocessableEntity, "trash_not_in_snapshot", "This version of TRaSH Guides doesn't have that quality profile")
	pickRefused      = api.NewCode(http.StatusUnprocessableEntity, "trash_pick_refused", "The pick doesn't fit the quality profile")
	noTRaSH          = api.NewCode(http.StatusUnprocessableEntity, "content_type_without_trash", "The Content Type doesn't read TRaSH Guides' data")
	profileNotFound  = api.NewCode(http.StatusUnprocessableEntity, "profile_not_found", "No Profile has that id")
	profileWrongApp  = api.NewCode(http.StatusUnprocessableEntity, "profile_wrong_app", "The Profile is for a Content Type that reads another app's data")
	trackingNotFound = api.NewCode(http.StatusNotFound, "tracking_not_found", "Nothing from TRaSH Guides has that id")
	choiceRefused    = api.NewCode(http.StatusUnprocessableEntity, "trash_choice_refused", "That choice doesn't fit what is waiting")
	namesRefused     = api.NewCode(http.StatusUnprocessableEntity, "naming_template_refused", "A naming setting has a problem")
	checkOff         = api.NewCode(http.StatusConflict, "trash_check_off", "The TRaSH Guides check isn't listed")
	checkRunning     = api.NewCode(http.StatusConflict, "trash_check_running", "The TRaSH Guides check is already running")
)

// saveErrors are the codes every save may be refused with.
var saveErrors = append([]*api.Code{namesRefused}, targetsapi.ChangeErrors...)

func Routes(r *api.Router, g Guides) {
	o := r.Owner("trash", api.Admin)
	h := handlers{g}

	api.Register(o, api.Admin, api.Op{
		ID:      "getTrashGuides",
		Method:  http.MethodGet,
		Path:    "/trash-guides",
		Summary: "Read where the library stands against TRaSH Guides: the snapshot it follows, the latest check, what it tracks, what waits for the Admin and the section's settings",
		Status:  http.StatusOK,
	}, h.status)

	api.Register(o, api.Admin, api.Op{
		ID:      "updateTrashSettings",
		Method:  http.MethodPatch,
		Path:    "/trash-guides/settings",
		Summary: "Change the TRaSH Guides settings by key, all or none",
		Status:  http.StatusOK,
		Errors:  []*api.Code{settingapi.ErrOutOfRange, settingapi.ErrUnknown},
	}, h.updateSettings)

	api.Register(o, api.Admin, api.Op{
		ID:      "checkTrashGuides",
		Method:  http.MethodPost,
		Path:    "/trash-guides/check",
		Summary: "Run the TRaSH Guides check now",
		Status:  http.StatusAccepted,
		Errors:  []*api.Code{checkOff, checkRunning},
	}, h.check)

	api.Register(o, api.Admin, api.Op{
		ID:      "listTrashQualityProfiles",
		Method:  http.MethodGet,
		Path:    "/trash-guides/quality-profiles",
		Summary: "List the quality profiles TRaSH Guides offers for an app, each as the Target it adds",
		Status:  http.StatusOK,
	}, h.qualityProfiles)

	api.Register(o, api.Admin, api.Op{
		ID:      "addTrashTarget",
		Method:  http.MethodPost,
		Path:    "/trash-guides/targets",
		Summary: "Add a TRaSH Guides quality profile as a Target, with the Custom Formats it needs, and follow it",
		Status:  http.StatusOK,
		Errors:  append([]*api.Code{alreadyTracked, notInSnapshot, pickRefused, profileNotFound, profileWrongApp}, saveErrors...),
	}, h.addTarget)

	api.Register(o, api.Admin, api.Op{
		ID:      "setTrashFileNames",
		Method:  http.MethodPost,
		Path:    "/trash-guides/file-names",
		Summary: "Set a Content Type's folder and file templates to TRaSH Guides' and follow them",
		Status:  http.StatusOK,
		Errors:  append([]*api.Code{noTRaSH}, saveErrors...),
	}, h.fileNames)

	api.Register(o, api.Admin, api.Op{
		ID:      "saveTrashFirstRun",
		Method:  http.MethodPost,
		Path:    "/trash-guides/first-run",
		Summary: "Save first-run setup's TRaSH Guides step: replace the starter Target in each row's default Profile and set the file names, as one save",
		Status:  http.StatusOK,
		Errors:  append([]*api.Code{noTRaSH, notInSnapshot}, saveErrors...),
	}, h.firstRun)

	api.Register(o, api.Admin, api.Op{
		ID:      "listTrashReviews",
		Method:  http.MethodGet,
		Path:    "/trash-guides/reviews",
		Summary: "List each tracked thing with changes from TRaSH Guides waiting for the Admin",
		Status:  http.StatusOK,
	}, h.reviews)

	api.Register(o, api.Admin, api.Op{
		ID:      "chooseTrashReviews",
		Method:  http.MethodPost,
		Path:    "/trash-guides/reviews",
		Summary: "Save the Admin's choices for waiting changes and tracked things as one save",
		Status:  http.StatusOK,
		Errors:  append([]*api.Code{trackingNotFound, choiceRefused}, saveErrors...),
	}, h.choose)

	api.Register(o, api.Admin, api.Op{
		ID:      "listTrashTracking",
		Method:  http.MethodGet,
		Path:    "/trash-guides/tracking",
		Summary: "List what follows TRaSH Guides, with each thing's fields changed here",
		Status:  http.StatusOK,
	}, h.tracking)

	api.Register(o, api.Admin, api.Op{
		ID:      "stopTrashTracking",
		Method:  http.MethodDelete,
		Path:    "/trash-guides/tracking/{trackingId}",
		Summary: "Keep a tracked thing as the Admin's own: it stops following TRaSH Guides and stays as it is",
		Status:  http.StatusNoContent,
		Errors:  []*api.Code{trackingNotFound},
	}, h.stopTracking)
}

type handlers struct{ guides Guides }

// refused answers err from a trash save.
func refused(err error) error {
	if tracked, ok := errors.AsType[*trash.TrackedError](err); ok {
		return alreadyTracked.Because("It's the Target " + tracked.Name + ". Edit it there.")
	}
	if pick, ok := errors.AsType[*trash.PickError](err); ok {
		if pick.Group != "" {
			return pickRefused.On("groups", "That Custom Format group doesn't apply to this quality profile. Pick another group.")
		}
		return pickRefused.On("optional", "That Custom Format isn't offered by a picked group. Pick its group first.")
	}
	if r, ok := errors.AsType[*naming.RefusedError](err); ok {
		words := make([]string, len(r.Problems))
		for i, p := range r.Problems {
			words[i] = p.Sentence
		}
		return namesRefused.Because("TRaSH Guides' file names don't pass this Content Type's naming check. " + strings.Join(words, " "))
	}
	switch {
	case errors.Is(err, trash.ErrNotInSnapshot):
		return notInSnapshot.Because("SlipStream reads TRaSH Guides again at its next check.")
	case errors.Is(err, trash.ErrNoTRaSH):
		return noTRaSH
	case errors.Is(err, targets.ErrNoProfile):
		return profileNotFound
	case errors.Is(err, trash.ErrProfileApp):
		return profileWrongApp
	case errors.Is(err, trash.ErrNoTracking):
		return trackingNotFound
	case errors.Is(err, trash.ErrChoice):
		return choiceRefused
	}
	return targetsapi.Refused(err)
}

func trackingID(s string) (trash.TrackingID, error) {
	u, err := storage.ParseUUID(s)
	if err != nil {
		return trash.TrackingID{}, trackingNotFound
	}
	return trash.TrackingID{UUID: u}, nil
}
