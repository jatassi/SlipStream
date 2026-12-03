package api

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/identity/identitytest"
	"github.com/jatassi/slipstream/internal/secret"
	"github.com/jatassi/slipstream/internal/storage/storagetest"
)

// TestAPausedControllerAnswersOnlyWhileMovingOperations pauses a
// Controller: an operation that says WhileMoving answers, at any level,
// and every other one answers controller_moving with Retry-After before
// any credential is read, and documents the code.
func TestAPausedControllerAnswersOnlyWhileMovingOperations(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		lib := storagetest.Library(t, secret.Schema(), identity.Schema())
		svc, err := identity.New(t.Context(), identity.Config{Library: lib, Pepper: make([]byte, 32), Hub: identitytest.Hub(t)})
		if err != nil {
			t.Fatal(err)
		}
		until := time.Now().Add(90 * time.Second)
		var paused atomic.Bool
		r := NewRouter(Services{
			Node:   identitytest.Controller{Node: identitytest.Node{Service: svc}},
			Moving: func() (time.Time, bool) { return until, paused.Load() },
			Log:    slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil)),
		})
		o := r.Owner("fixture", Public)
		anyone := func(context.Context, identity.Anyone, *struct{}) (*struct{}, error) { return &struct{}{}, nil }
		bearer := func(context.Context, identity.Bearer, *struct{}) (*struct{}, error) { return &struct{}{}, nil }
		admin := func(context.Context, identity.Admin, *struct{}) (*struct{}, error) { return &struct{}{}, nil }
		Register(o, Public, Op{ID: "getStatus", Method: http.MethodGet, Path: "/status", Status: http.StatusOK, WhileMoving: true}, anyone)
		Register(o, Bearer, Op{ID: "getSession", Method: http.MethodGet, Path: "/session", Status: http.StatusOK, WhileMoving: true}, bearer)
		Register(o, Admin, Op{ID: "getHandover", Method: http.MethodGet, Path: "/handover", Status: http.StatusOK, WhileMoving: true}, admin)
		Register(o, Public, Op{ID: "getHealth", Method: http.MethodGet, Path: "/health", Status: http.StatusOK}, anyone)
		Register(o, Bearer, Op{ID: "getKey", Method: http.MethodGet, Path: "/key", Status: http.StatusOK}, bearer)
		Register(o, Admin, Op{ID: "getFixture", Method: http.MethodGet, Path: "/fixture", Status: http.StatusOK}, admin)
		h := r.Handler()
		session := identitytest.Session(t, lib, identitytest.Admin(t, lib, "ada@example.com"))
		call := func(path string, signedIn bool) *httptest.ResponseRecorder {
			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1"+path, http.NoBody)
			if signedIn {
				req.Header.Set("Cookie", identity.CookieName+"="+session)
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, req)
			return w
		}

		paused.Store(true)
		for _, c := range []struct {
			path     string
			signedIn bool
			refused  bool
		}{
			{"/status", false, false},
			{"/session", true, false},
			{"/handover", true, false},
			{"/health", false, true},
			{"/key", true, true},
			{"/fixture", true, true},
			{"/fixture", false, true},
		} {
			w := call(c.path, c.signedIn)
			if got := movingOf(t, w); got != c.refused || (!c.refused && w.Code != http.StatusOK) {
				t.Errorf("%s signed in %v while paused = %d %s with Retry-After %q, want refused %v", c.path, c.signedIn, w.Code, w.Body, w.Header().Get("Retry-After"), c.refused)
			}
		}

		paused.Store(false)
		if w := call("/fixture", true); w.Code != http.StatusOK {
			t.Errorf("an Admin operation once the pause ended = %d %s, want 200", w.Code, w.Body)
		}
		paths := r.huma.OpenAPI().Paths
		for path, want := range map[string]bool{"/status": false, "/session": false, "/handover": false, "/health": true, "/key": true, "/fixture": true} {
			if got := documentsMoving(paths[path].Get); got != want {
				t.Errorf("%s documents controller_moving %v, want %v", path, got, want)
			}
		}
	})
}

// movingOf is whether w is controller_moving until 90 seconds from now,
// in its body and in Retry-After.
func movingOf(t *testing.T, w *httptest.ResponseRecorder) bool {
	t.Helper()
	if w.Code != http.StatusServiceUnavailable {
		return false
	}
	var p struct {
		Code  string    `json:"code"`
		Until time.Time `json:"until"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &p); err != nil {
		t.Fatal(err)
	}
	return p.Code == "controller_moving" && p.Until.Equal(time.Now().Add(90*time.Second)) && w.Header().Get("Retry-After") == "90"
}

func documentsMoving(op *huma.Operation) bool {
	r, ok := op.Responses["503"]
	return ok && slices.Contains(r.Content[problemType].Schema.AllOf[1].Properties["code"].Enum, any("controller_moving"))
}
