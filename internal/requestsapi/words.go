package requestsapi

import (
	"errors"
	"math"
	"strconv"

	"github.com/jatassi/slipstream/internal/api"
	"github.com/jatassi/slipstream/internal/library"
	"github.com/jatassi/slipstream/internal/requests"
	"github.com/jatassi/slipstream/internal/setting"
	"github.com/jatassi/slipstream/internal/settingapi"
	"github.com/jatassi/slipstream/internal/works"
)

func stageWord(s requests.Stage) string {
	switch s {
	case requests.StagePending:
		return "pending"
	case requests.StageApproved:
		return "approved"
	case requests.StageSearching:
		return "searching"
	case requests.StageDownloading:
		return "downloading"
	case requests.StageProcessing:
		return "processing"
	case requests.StageAvailable:
		return "available"
	case requests.StageDenied:
		return "denied"
	}
	panic("requestsapi: a Request has no stage")
}

// delayedWords is each Delayed reason in Why's bit order.
var delayedWords = []struct {
	why  requests.Why
	word string
}{
	{requests.DelayedNoFile, "no_file"},
	{requests.DelayedFailed, "failed"},
	{requests.DelayedUnmonitored, "unmonitored"},
}

func delayedOf(w requests.Why) []string {
	out := []string{}
	for _, d := range delayedWords {
		if w&d.why != 0 {
			out = append(out, d.word)
		}
	}
	return out
}

func outcomeWord(k requests.OutcomeKind) string {
	switch k {
	case requests.OutcomeApproved:
		return "approved"
	case requests.OutcomeDenied:
		return "denied"
	case requests.OutcomeDeleted:
		return "deleted"
	case requests.OutcomeNotPending:
		return "not_pending"
	case requests.OutcomeNotFound:
		return "not_found"
	case requests.OutcomeTypeOff:
		return "type_off"
	case requests.OutcomeNoRoot:
		return "no_root"
	case requests.OutcomeCatalogUnreachable:
		return "catalog_unreachable"
	}
	panic("requestsapi: a batch outcome has no kind")
}

// approvalWord is nil for a Request that isn't approved.
func approvalWord(a requests.Approval) *string {
	var w string
	switch a {
	case requests.NotApproved:
		return nil
	case requests.ByAdmin:
		w = "admin"
	case requests.ByAuto:
		w = "auto"
	case requests.ByOwn:
		w = "own"
	case requests.ByLibrary:
		w = "library"
	}
	return &w
}

// blockedWord is nil for a Request nothing blocked.
func blockedWord(b requests.Blocked) *string {
	var w string
	switch b {
	case requests.NotBlocked:
		return nil
	case requests.BlockedTypeOff:
		w = "type_off"
	case requests.BlockedNoRoot:
		w = "no_root"
	}
	return &w
}

func availabilityWord(a requests.Availability) string {
	switch a {
	case requests.AvailabilityNone:
		return "none"
	case requests.AvailabilityPartly:
		return "partly"
	case requests.AvailabilityRequested:
		return "requested"
	case requests.AvailabilityPlayable:
		return "playable"
	}
	panic("requestsapi: a search result has no availability")
}

func followablesOf(fs []requests.Followable) []followable {
	out := make([]followable, len(fs))
	for i, f := range fs {
		out[i] = followable{ID: f.ID.String(), Requester: f.Requester, Stage: stageWord(f.Stage), Following: f.Following, Covers: picksWire(f.Covers)}
	}
	return out
}

func alreadyRequestedWords(fs []requests.Followable) string {
	if len(fs) > 0 && fs[0].Requester != nil {
		return *fs[0].Requester + " already requested this. Follow their Request to hear when it's ready to watch."
	}
	return "Someone already requested this. Follow their Request to hear when it's ready to watch."
}

// gapWords words a gap refusal for the setting the Admin moved.
func gapWords(e *requests.GapTooLongError) string {
	if e.Key == requests.DelayedAfter.Key {
		return "Set it longer than " + setting.Words(e.Gap) + ", the longest a requested file goes between searches."
	}
	return "Set it shorter than the Delayed time of " + setting.Words(e.Delayed) + "."
}

var errorCodes = []struct {
	err  error
	code error
}{
	{requests.ErrNotRequestable, notRequestable.Because("Members can't request this kind of media.")},
	{requests.ErrNotInCatalog, notRequestable.Because("The metadata source doesn't list some of what you picked. Reload the page and pick again.")},
	{requests.ErrClosed, requestsClosed.Because("An Admin has turned Requests off. You can't request anything right now.")},
	{requests.ErrNotFound, requestNotFound},
	{requests.ErrNotYours, notYours.Because("Another Account made this Request, so only they can cancel it.")},
	{requests.ErrAlreadyAvailable, alreadyAvailable.Explained("Everything you requested is ready to watch.", []followable{})},
	{requests.ErrAdminAccount, adminAccount.Because("An Admin's Requests are approved when they're made, so they have no limit.")},
	{requests.ErrNotActive, notActive.Because("This Request was denied, is ready to watch or is no longer in the library. You can request it again.")},
	{requests.ErrOwnRequest, ownRequest.Because("You can't follow your own Request.")},
	{requests.ErrNotNew, notNew.Because("It keeps its own Profile and root. Change them on its page.")},
	{requests.ErrEmptyTrim, api.Invalid.On("picks", "Keep at least one pick, or deny the Request.")},
	{requests.ErrLimitNotRequestable, api.Invalid.On("limits", "Members can't request one of these kinds of media. Set limits only for the ones they can.")},
	{works.ErrUnavailable, catalogUnreachable.Because("The metadata source didn't respond. Try again later.")},
	{works.ErrRefused, catalogUnreachable.Because("The metadata source refused SlipStream's key. An Admin can check it in Settings under Metadata.")},
}

var refusalCodes = map[library.Refusal]error{
	library.RefusedTypeOff:   typeOff.Because("Turn this kind of media on in Settings first."),
	library.RefusedNoRoot:    noRoot.Because("Set a default root for this kind of media in Settings first."),
	library.RefusedNoProfile: noProfile.Because("Pick a Profile made for this kind of media."),
}

// answer is the one map from requests' errors to codes. An operation lists
// in its Op the codes it may produce.
func answer(err error) error {
	if e, ok := errors.AsType[*requests.AlreadyRequestedError](err); ok {
		return alreadyRequested.Explained(alreadyRequestedWords(e.Follow), followablesOf(e.Follow))
	}
	if e, ok := errors.AsType[*requests.NotPendingError](err); ok {
		word := "approved"
		if e.Decision == requests.Denied {
			word = "denied"
		}
		return notPending.Explained("This Request was already "+word+".", word)
	}
	if e, ok := errors.AsType[*requests.TooOftenError](err); ok {
		n := int(math.Ceil(e.Wait.Seconds()))
		seconds := strconv.Itoa(n) + " seconds"
		if n == 1 {
			seconds = "1 second"
		}
		return searchingTooOften.RetryIn("That's more searches than a minute allows. Try again in "+seconds+".", n, e.Wait)
	}
	if e, ok := errors.AsType[*requests.LimitRangeError](err); ok {
		return requestLimitRange.Because("A weekly limit of " + strconv.Itoa(e.N) + " is outside 0 to 100. Set it from 0 to 100, or pick No limit.")
	}
	if _, ok := errors.AsType[*requests.NotAPickError](err); ok {
		return notAPick.Because("That isn't one of the Request's picks. Keep only the picks it has.")
	}
	if e, ok := errors.AsType[*requests.GapTooLongError](err); ok {
		return gapTooLong.On("values."+e.Key, gapWords(e))
	}
	if e, ok := errors.AsType[*library.RefusedError](err); ok {
		return refusalCodes[e.Why]
	}
	for _, c := range errorCodes {
		if errors.Is(err, c.err) {
			return c.code
		}
	}
	return settingapi.Refused(err)
}
