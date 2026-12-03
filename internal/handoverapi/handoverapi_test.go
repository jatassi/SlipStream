package handoverapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jatassi/slipstream/internal/api"
	"github.com/jatassi/slipstream/internal/handover"
	"github.com/jatassi/slipstream/internal/handoverapi"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/identity/identitytest"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/secret"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/storage/storagetest"
)

// stub is the running change: each op answers its error, and records
// what it was asked.
type stub struct {
	preview   handover.Preview
	err       error
	progress  *handover.Progress
	started   handover.StartRequest
	target    role.NodeID
	by, typed string
}

func (s *stub) Preview(_ context.Context, target role.NodeID) (handover.Preview, error) {
	s.target = target
	return s.preview, s.err
}

func (s *stub) Start(_ context.Context, target role.NodeID, r handover.StartRequest) (string, error) {
	s.target, s.started = target, r
	if s.err != nil {
		return "", s.err
	}
	return "c0ffee", nil
}

func (s *stub) Progress() (handover.Progress, bool) {
	if s.progress == nil {
		return handover.Progress{}, false
	}
	return *s.progress, true
}

func (s *stub) Cancel(_ context.Context, by string) error {
	s.by = by
	return s.err
}

func (s *stub) Abandon(_ context.Context, by, typed string) error {
	s.by, s.typed = by, typed
	return s.err
}

type reply struct {
	Code    string `json:"code"`
	Case    string `json:"case"`
	ID      string `json:"id"`
	Sent    int64  `json:"sent"`
	Stage   string `json:"stage"`
	Self    string `json:"self"`
	Refusal *struct {
		Reason string `json:"reason"`
		Need   int64  `json:"need"`
	} `json:"refusal"`
}

// TestTheOperationsAnswerTheChange calls each operation against a running
// change that answers each outcome, as an Admin, a Member and a session
// past its re-confirm window, while running and while paused.
func TestTheOperationsAnswerTheChange(t *testing.T) {
	lib := storagetest.Library(t, secret.Schema(), identity.Schema())
	svc, err := identity.New(t.Context(), identity.Config{Library: lib, Pepper: make([]byte, 32), Hub: identitytest.Hub(t)})
	if err != nil {
		t.Fatal(err)
	}
	admin := identitytest.Admin(t, lib, "ada@example.com")
	sessions := map[string]string{
		"admin":  identitytest.Session(t, lib, admin),
		"member": identitytest.Session(t, lib, identitytest.Member(t, lib, "max@example.com")),
		"lapsed": identitytest.LapsedSession(t, lib, admin),
	}
	var paused atomic.Bool
	current := &atomic.Pointer[stub]{}
	r := api.NewRouter(api.Services{
		Node:   identitytest.Controller{Node: identitytest.Node{Service: svc}},
		Moving: func() (time.Time, bool) { return time.Now().Add(time.Minute), paused.Load() },
		Log:    slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil)),
	})
	handoverapi.Routes(r, nodeFunc(func() *stub { return current.Load() }))
	h := r.Handler()

	nas := storage.NewUUID().String()
	seedbox := storage.NewUUID().String()
	shipping := &handover.Progress{ID: "c0ffee", Side: "sender", Stage: "shipping", Peer: "nas", Self: "home", Sent: 64, Total: 100}
	for _, c := range []struct {
		name         string
		as           string
		paused       bool
		stub         *stub
		method, path string
		body         string
		status       int
		check        func(t *testing.T, got reply, s *stub)
	}{
		{name: "preview ready", as: "admin", stub: &stub{preview: handover.Preview{Case: handover.CaseReady}},
			method: http.MethodGet, path: "/nodes/" + nas + "/handover/preview", status: 200,
			check: previewed(nas)},
		{name: "preview of no Node", as: "admin", stub: &stub{err: handover.ErrNoNode},
			method: http.MethodGet, path: "/nodes/" + nas + "/handover/preview", status: 404, check: code("node_not_found")},
		{name: "preview while paused", as: "admin", paused: true, stub: &stub{},
			method: http.MethodGet, path: "/nodes/" + nas + "/handover/preview", status: 503, check: code("controller_moving")},
		{name: "start", as: "admin", stub: &stub{},
			method: http.MethodPost, path: "/nodes/" + nas + "/handover", body: `{"continueWithout":["` + seedbox + `"],"timeZone":"Europe/London"}`, status: 202,
			check: startedWithout(seedbox)},
		{name: "start while busy", as: "admin", stub: &stub{err: handover.ErrBusy},
			method: http.MethodPost, path: "/nodes/" + nas + "/handover", body: `{"continueWithout":[]}`, status: 409, check: code("lifecycle_busy")},
		{name: "start refused", as: "admin", stub: &stub{err: &handover.RefusedError{Refusal: handover.Refusal{Reason: handover.RefuseSpace, Need: 900, Free: 100}}},
			method: http.MethodPost, path: "/nodes/" + nas + "/handover", body: `{"continueWithout":[]}`, status: 409,
			check: refusal("space", 900)},
		{name: "start with an ask unanswered", as: "admin", stub: &stub{err: &handover.RefusedError{Refusal: handover.Refusal{Reason: handover.RefuseUnanswered}}},
			method: http.MethodPost, path: "/nodes/" + nas + "/handover", body: `{"continueWithout":[]}`, status: 409,
			check: refusal("unanswered", 0)},
		{name: "start in no time zone", as: "admin", stub: &stub{},
			method: http.MethodPost, path: "/nodes/" + nas + "/handover", body: `{"continueWithout":[],"timeZone":"Mars/Olympus"}`, status: 422, check: notStarted},
		{name: "start past the re-confirm window", as: "lapsed", stub: &stub{},
			method: http.MethodPost, path: "/nodes/" + nas + "/handover", body: `{"continueWithout":[]}`, status: 403, check: code("needs_reconfirm")},
		{name: "progress to an Admin while paused", as: "admin", paused: true, stub: &stub{progress: shipping},
			method: http.MethodGet, path: "/handover", status: 200,
			check: shippingSent(64)},
		{name: "progress to an Admin past the re-confirm window", as: "lapsed", paused: true, stub: &stub{progress: shipping},
			method: http.MethodGet, path: "/handover", status: 200,
			check: shippingSent(64)},
		{name: "progress to a Member", as: "member", stub: &stub{progress: shipping},
			method: http.MethodGet, path: "/handover", status: 200,
			check: shippingSent(0)},
		{name: "progress with none running", as: "admin", stub: &stub{},
			method: http.MethodGet, path: "/handover", status: 404, check: code("handover_not_running")},
		{name: "progress with no service", as: "admin",
			method: http.MethodGet, path: "/handover", status: 404, check: code("handover_not_running")},
		{name: "cancel", as: "admin", paused: true, stub: &stub{},
			method: http.MethodPost, path: "/handover/cancel", status: 202,
			check: ended("")},
		{name: "cancel once committed", as: "admin", paused: true, stub: &stub{err: handover.ErrCommitted},
			method: http.MethodPost, path: "/handover/cancel", status: 409, check: code("handover_committed")},
		{name: "cancel with none running", as: "admin", stub: &stub{err: handover.ErrNoRun},
			method: http.MethodPost, path: "/handover/cancel", status: 404, check: code("handover_not_running")},
		{name: "abandon", as: "admin", paused: true, stub: &stub{},
			method: http.MethodPost, path: "/handover/abandon", body: `{"typed":"nas is off"}`, status: 202,
			check: ended("nas is off")},
		{name: "abandon within the wait", as: "admin", paused: true, stub: &stub{err: handover.ErrNotAbandonable},
			method: http.MethodPost, path: "/handover/abandon", body: `{"typed":"nas is off"}`, status: 409, check: code("handover_not_abandonable")},
		{name: "abandon mistyped", as: "admin", paused: true, stub: &stub{err: handover.ErrTyped},
			method: http.MethodPost, path: "/handover/abandon", body: `{"typed":"nas is of"}`, status: 422, check: code("typed_mismatch")},
	} {
		t.Run(c.name, func(t *testing.T) {
			current.Store(c.stub)
			paused.Store(c.paused)
			c.check(t, call(t, h, c.method, c.path, c.body, sessions[c.as], c.status), c.stub)
		})
	}
}

type nodeFunc func() *stub

func (f nodeFunc) Handover() (handoverapi.Handover, bool) {
	s := f()
	if s == nil {
		return nil, false
	}
	return s, true
}

func code(want string) func(*testing.T, reply, *stub) {
	return func(t *testing.T, got reply, _ *stub) {
		if got.Code != want {
			t.Errorf("code %q, want %q", got.Code, want)
		}
	}
}

func refusal(reason string, need int64) func(*testing.T, reply, *stub) {
	return func(t *testing.T, got reply, _ *stub) {
		if got.Code != "handover_refused" || got.Refusal == nil || got.Refusal.Reason != reason || got.Refusal.Need != need {
			t.Errorf("code %q refusal %+v, want handover_refused %s needing %d", got.Code, got.Refusal, reason, need)
		}
	}
}

func notStarted(t *testing.T, got reply, s *stub) {
	if got.Code != "invalid" || s.started.By != "" {
		t.Errorf("code %q, started %+v, want invalid and no start", got.Code, s.started)
	}
}

// call serves one request with session and decodes the reply, failing
// unless it answers status.
func call(t *testing.T, h http.Handler, method, path, body, session string, status int) reply {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, "/api/v1"+path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Cookie", identity.CookieName+"="+session)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != status {
		t.Fatalf("%s %s = %d %s, want %d", method, path, w.Code, w.Body, status)
	}
	var got reply
	if w.Body.Len() > 0 {
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
	}
	return got
}

func previewed(target string) func(*testing.T, reply, *stub) {
	return func(t *testing.T, got reply, s *stub) {
		if got.Case != "ready" || s.target.String() != target {
			t.Errorf("case %q for %s, want ready for %s", got.Case, s.target, target)
		}
	}
}

func startedWithout(worker string) func(*testing.T, reply, *stub) {
	return func(t *testing.T, got reply, s *stub) {
		r := s.started
		if got.ID != "c0ffee" || r.By != "Member" || len(r.ContinueWithout) != 1 || r.ContinueWithout[0].String() != worker || r.TimeZone == nil || *r.TimeZone != "Europe/London" {
			t.Errorf("id %q, request %+v", got.ID, r)
		}
	}
}

// shippingSent is the progress at shipping with sent bytes, 0 when the
// caller gets no figures.
func shippingSent(sent int64) func(*testing.T, reply, *stub) {
	return func(t *testing.T, got reply, _ *stub) {
		if got.Stage != "shipping" || got.Self != "home" || got.Sent != sent {
			t.Errorf("stage %q on %q sent %d, want shipping on home and %d", got.Stage, got.Self, got.Sent, sent)
		}
	}
}

// ended is a Cancel or Abandon by the signed-in Admin, typing typed.
func ended(typed string) func(*testing.T, reply, *stub) {
	return func(t *testing.T, _ reply, s *stub) {
		if s.by != "Member" || s.typed != typed {
			t.Errorf("ended by %q typing %q", s.by, s.typed)
		}
	}
}
