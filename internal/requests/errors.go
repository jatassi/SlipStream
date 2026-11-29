package requests

import "errors"

var (
	ErrNotRequestable   = errors.New("this can't be asked for")
	ErrNotInCatalog     = errors.New("the catalog doesn't list some of what was asked for")
	ErrClosed           = errors.New("taking Requests is turned off")
	ErrNotFound         = errors.New("no Request has this id")
	ErrNotYours         = errors.New("another Account made this Request")
	ErrAlreadyAvailable = errors.New("everything asked for is ready to watch")
	ErrAdminAccount     = errors.New("an Admin's Requests are approved when they're made")
	ErrNotActive        = errors.New("the Request is denied, ready to watch or gone from the library")
	ErrOwnRequest       = errors.New("an Account can't follow its own Request")
)

// AlreadyRequestedError is a create whose every Item another active
// Request already names. Follow is each of those Requests.
type AlreadyRequestedError struct{ Follow []Followable }

func (e *AlreadyRequestedError) Error() string { return "everything asked for is already in a Request" }

// NotPendingError is a decision on a Request already decided.
type NotPendingError struct{ Decision Decision }

func (e *NotPendingError) Error() string {
	if e.Decision == Denied {
		return "the Request was already denied"
	}
	return "the Request was already approved"
}
