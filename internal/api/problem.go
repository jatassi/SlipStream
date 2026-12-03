package api

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"strconv"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/jatassi/slipstream/internal/identity"
)

// Code is one error an operation may answer: a status, a stable snake_case
// name the client branches on, and a title a person reads. Owners declare
// codes as package-level values and list the ones an operation returns in
// its Op. A handler returns a Code as its error.
type Code struct {
	status int
	name   string
	title  string
	// member is the name of the one member a Carrying code's problem adds,
	// whose value is a carries. It is empty for a plain code, and for a
	// code that adds each member of carries, a struct.
	member  string
	carries reflect.Type
}

func NewCode(status int, name, title string) *Code {
	return &Code{status: status, name: name, title: title}
}

// Carrying is a code whose problem carries one more member, a T, so a
// refusal answers with what the client needs next without a second call.
type Carrying[T any] struct{ *Code }

// NewCarrying declares a code whose problem carries member, a T, which the
// document describes beside the code.
func NewCarrying[T any](status int, name, title, member string) Carrying[T] {
	c := NewCode(status, name, title)
	c.member, c.carries = member, reflect.TypeFor[T]()
	return Carrying[T]{c}
}

// NewCarryingMembers declares a code whose problem carries each member of
// T, a struct, beside its own, which the document describes beside the
// code.
func NewCarryingMembers[T any](status int, name, title string) Carrying[T] {
	c := NewCode(status, name, title)
	c.carries = reflect.TypeFor[T]()
	return Carrying[T]{c}
}

// With answers c with v as its member.
func (c Carrying[T]) With(v T) error { return &explained{code: c.Code, carried: v} }

// Explained answers c with detail, and v as its member.
func (c Carrying[T]) Explained(detail string, v T) error {
	return &explained{code: c.Code, detail: detail, carried: v}
}

// RetryIn answers c with detail and v as its member, and Retry-After
// as wait from now.
func (c Carrying[T]) RetryIn(detail string, v T, wait time.Duration) error {
	return &explained{code: c.Code, detail: detail, carried: v, retryAfter: time.Now().Add(wait)}
}

func (c *Code) Error() string { return c.name }

// ServeHTTP answers c as the problem, for a handler that is no operation.
func (c *Code) ServeHTTP(w http.ResponseWriter, _ *http.Request) { writeProblem(w, c.problem()) }

func (c *Code) problem() *Problem {
	return &Problem{Status: c.status, Code: c.name, Title: c.title}
}

// Because answers c with detail, a reason a person reads beside the title.
func (c *Code) Because(detail string) error { return &explained{code: c, detail: detail} }

// Logged answers c with detail, and logs cause beside the operation: the
// error a person never reads.
func (c *Code) Logged(cause error, detail string) error {
	return &explained{code: c, detail: detail, cause: cause}
}

// At answers c with the detail that words makes of t, which it gets as a
// person reads a time in the Node's zone.
func (c *Code) At(t time.Time, words func(at string) string) error {
	return &explained{code: c, at: t, words: words}
}

// Waiting is a code whose problem says when to try again: in words in its
// detail, as a time in its until member, and in Retry-After.
type Waiting struct{ *Code }

func NewWaiting(status int, name, title string) Waiting {
	return Waiting{NewCarrying[time.Time](status, name, title, "until").Code}
}

// Until answers c with t as the time to try again.
func (c Waiting) Until(t time.Time) error { return c.until(t) }

func (c Waiting) until(t time.Time) *explained {
	return &explained{
		code: c.Code, at: t, retryAfter: t, carried: t.UTC(),
		words: func(at string) string { return "Try again at " + at + "." },
	}
}

// ServeUntil answers c as the problem with t as the time to try again,
// for a handler that is no operation.
func (c Waiting) ServeUntil(w http.ResponseWriter, t time.Time) {
	writeProblem(w, c.until(t).answer(c.Code, time.Local))
}

// On answers c about the request body's member field: the problem's
// detail and its one field error, at body.<field>, are detail.
func (c *Code) On(field, detail string) error {
	return &explained{code: c, detail: detail, fields: []FieldError{{Location: "body." + field, Message: detail}}}
}

// Fields answers c with one field error per entry, for a check the
// operation's schema can't express.
func (c *Code) Fields(errs ...FieldError) error { return &explained{code: c, fields: errs} }

type explained struct {
	code   *Code
	detail string
	// words makes the detail of at once the zone is known, when it is set.
	at         time.Time
	words      func(at string) string
	retryAfter time.Time
	fields     []FieldError
	carried    any
	cause      error
}

func (e *explained) Error() string {
	if e.words != nil {
		return e.code.name + ": " + e.words(TimeWords(e.at, time.Now(), time.Local))
	}
	return e.code.name + ": " + e.detail
}

// ProblemOf is the problem err answers when it is a code, or a code with
// its detail, and false for any other error.
func ProblemOf(err error) (*Problem, bool) {
	code, isCode := err.(*Code) //nolint:errorlint // a handler returns its code itself, never wrapped
	var e *explained
	if x, ok := err.(*explained); ok { //nolint:errorlint // as for a bare code
		code, isCode, e = x.code, true, x
	}
	if !isCode {
		return nil, false
	}
	return e.answer(code, time.Local), true
}

// answer is the problem e answers, with its detail's times in zone.
func (e *explained) answer(code *Code, zone *time.Location) *Problem {
	p := code.problem()
	if e == nil {
		return p
	}
	p.Detail, p.Errors = e.detail, e.fields
	if e.words != nil {
		p.Detail = e.words(TimeWords(e.at, time.Now(), zone))
	}
	if e.carried != nil {
		p.member, p.carried = code.member, e.carried
	}
	if e.retryAfter.IsZero() {
		return p
	}
	wait := max(time.Until(e.retryAfter), 0)
	seconds := int64((wait + time.Second - 1) / time.Second)
	p.headers = http.Header{"Retry-After": {strconv.FormatInt(seconds, 10)}}
	return p
}

// TimeWords is t as a person reads it in zone: "14:05" on now's day,
// "3 Oct, 14:05" on another day this year, and "3 Oct 2025, 14:05" in
// another year.
func TimeWords(t, now time.Time, zone *time.Location) string {
	t, now = t.In(zone), now.In(zone)
	switch {
	case t.Year() != now.Year():
		return t.Format("2 Jan 2006, 15:04")
	case t.YearDay() != now.YearDay():
		return t.Format("2 Jan, 15:04")
	}
	return t.Format("15:04")
}

var (
	BadRequest           = NewCode(http.StatusBadRequest, "bad_request", "The request is malformed")
	NotFound             = NewCode(http.StatusNotFound, "not_found", "Nothing exists at this path")
	BodyTimeout          = NewCode(http.StatusRequestTimeout, "body_timeout", "The request body took too long to arrive")
	TooLarge             = NewCode(http.StatusRequestEntityTooLarge, "too_large", "The request body is too large")
	UnsupportedMediaType = NewCode(http.StatusUnsupportedMediaType, "unsupported_media_type", "Send the request body as JSON")
	Invalid              = NewCode(http.StatusUnprocessableEntity, "invalid", "Some fields have values SlipStream can't accept")
	Internal             = NewCode(http.StatusInternalServerError, "internal", "SlipStream had an internal error. This Node's log has the details.")
)

var (
	SignedOut      = NewCode(http.StatusUnauthorized, "signed_out", "Sign in to continue")
	APIKeyWrong    = NewCode(http.StatusUnauthorized, "api_key_wrong", "The API key is wrong")
	NeedsAccount   = NewCode(http.StatusForbidden, "needs_account", "The API key can't do this. Sign in to an Account to do it.")
	NeedsAdmin     = NewCode(http.StatusForbidden, "needs_admin", "Only an Admin can do this")
	SetupCodeWrong = NewCode(http.StatusForbidden, "setup_code_wrong", "The Setup code is wrong")
	SetupBusy      = NewCode(http.StatusConflict, "setup_busy", "Another setup is running")
	AlreadyClaimed = NewCode(http.StatusConflict, "already_claimed", "This Node is already set up")
	JoinPending    = NewCode(http.StatusConflict, "join_pending", "This Node is waiting for its Controller to connect to it")
	CrossOrigin    = NewCode(http.StatusForbidden, "cross_origin", "SlipStream refused this request because it came from another site")
	WorkerNode     = NewCode(http.StatusConflict, "worker_node", "This Node is a Worker. Manage it from its Controller.")
	PINRequired    = NewCode(http.StatusForbidden, "pin_required", "Set a new PIN to continue")
	NeedsReconfirm = NewCode(http.StatusForbidden, "needs_reconfirm", "Confirm it's you to continue")
	// Reconciling refuses a press while a restored Controller is
	// Reconciling. A handler returns it bare, and its detail names what
	// Reconciling waits on, from Services.Reconciling.
	Reconciling = NewCode(http.StatusConflict, "reconciling", "SlipStream is Reconciling after a restore")
	// Updating refuses a start while this Node updates.
	Updating = NewCode(http.StatusConflict, "updating", "SlipStream is updating. Try again once it restarts.")
	// Superseded refuses every Admin operation on a Controller a restore
	// on another machine replaced, but those that say WhileSuperseded, and
	// every Fenced one.
	Superseded = NewCode(http.StatusConflict, "superseded", "This Controller was replaced")
	// ControllerMoving refuses every operation but those that say
	// WhileMoving while S50 (Handover) pauses this Controller.
	ControllerMoving = NewWaiting(http.StatusServiceUnavailable, "controller_moving", "SlipStream is restarting on another machine. Try again in about 2 minutes.")
	// NotBuiltYet answers an operation whose handler a later wave of a
	// feature branch builds. It is never declared, so the document is
	// final before the handler is.
	NotBuiltYet = NewCode(http.StatusNotImplemented, "not_built_yet", "This operation isn't built yet")
)

var humaStatusCodes = map[int]*Code{
	http.StatusBadRequest:            BadRequest,
	http.StatusNotFound:              NotFound,
	http.StatusRequestTimeout:        BodyTimeout,
	http.StatusRequestEntityTooLarge: TooLarge,
	http.StatusUnsupportedMediaType:  UnsupportedMediaType,
	http.StatusUnprocessableEntity:   Invalid,
	http.StatusInternalServerError:   Internal,
}

var identityCodes = []struct {
	err  error
	code *Code
}{
	{identity.ErrSignedOut, SignedOut},
	{identity.ErrAPIKeyWrong, APIKeyWrong},
	{identity.ErrNeedsAccount, NeedsAccount},
	{identity.ErrNeedsAdmin, NeedsAdmin},
	{identity.ErrSetupCodeWrong, SetupCodeWrong},
	{identity.ErrSetupBusy, SetupBusy},
	{identity.ErrAlreadyClaimed, AlreadyClaimed},
	{identity.ErrWorkerNode, WorkerNode},
	{identity.ErrPINRequired, PINRequired},
	{identity.ErrNeedsReconfirm, NeedsReconfirm},
}

func identityCode(err error) (*Code, bool) {
	for _, m := range identityCodes {
		if errors.Is(err, m.err) {
			return m.code, true
		}
	}
	return nil, false
}

// Problem is the one error body the API writes: an RFC 9457 problem with
// the extension member code. It has no value member, so a rejected input is
// never echoed.
type Problem struct {
	Status int          `json:"status"`
	Code   string       `json:"code"`
	Title  string       `json:"title"`
	Detail string       `json:"detail,omitempty"`
	Errors []FieldError `json:"errors,omitempty" nullable:"false"`

	headers http.Header
	member  string
	carried any
}

// MarshalJSON writes the problem's own members, then the member or members
// its code carries.
func (p *Problem) MarshalJSON() ([]byte, error) {
	type plain Problem
	own, err := marshal((*plain)(p))
	if err != nil {
		return nil, fmt.Errorf("api: encode the %s problem: %w", p.Code, err)
	}
	if p.carried == nil {
		return own, nil
	}
	carried, err := marshal(p.carried)
	if err != nil {
		return nil, fmt.Errorf("api: encode the %s problem's %s: %w", p.Code, cmp.Or(p.member, "members"), err)
	}
	var b bytes.Buffer
	b.Write(own[:len(own)-1])
	switch {
	case p.member != "":
		b.WriteString("," + strconv.Quote(p.member) + ":")
		b.Write(carried)
	case len(carried) > len("{}"):
		b.WriteByte(',')
		b.Write(carried[1 : len(carried)-1])
	}
	b.WriteByte('}')
	return b.Bytes(), nil
}

type FieldError struct {
	Location string `json:"location"`
	Message  string `json:"message"`
}

func (p *Problem) Error() string { return p.Code }

func (p *Problem) GetStatus() int { return p.Status }

func (p *Problem) GetHeaders() http.Header { return p.headers }

func (p *Problem) ContentType(string) string { return problemType }

const problemType = "application/problem+json"

func init() {
	huma.NewError = newError
}

// newError maps Huma's own errors to codes by status. Only 422 keeps its
// field errors; any status the map lacks answers internal.
func newError(status int, _ string, errs ...error) huma.StatusError {
	code, ok := humaStatusCodes[status]
	if !ok {
		code = Internal
	}
	p := code.problem()
	if code != Invalid {
		return p
	}
	for _, err := range errs {
		if d, ok := err.(huma.ErrorDetailer); ok {
			detail := d.ErrorDetail()
			p.Errors = append(p.Errors, FieldError{Location: detail.Location, Message: detail.Message})
		}
	}
	return p
}

func writeProblem(w http.ResponseWriter, p *Problem) {
	body, err := marshal(p)
	if err != nil {
		panic(fmt.Sprintf("api: marshal a problem: %v", err))
	}
	for name, values := range p.headers {
		w.Header()[name] = values
	}
	w.Header().Set("Content-Type", problemType)
	w.WriteHeader(p.Status)
	_, _ = w.Write(append(body, '\n'))
}
