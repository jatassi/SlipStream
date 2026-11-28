package api

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync/atomic"
	"testing"

	"github.com/danielgtaylor/huma/v2"

	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/identity/identitytest"
	"github.com/jatassi/slipstream/internal/secret"
	"github.com/jatassi/slipstream/internal/storage/storagetest"
)

// TestASupersededControllerRefusesAllButItsOwnPage registers an Admin
// operation, one that says WhileSuperseded, an Account one and a Fenced
// Account one, then supersedes the Controller: only the Admin and the
// Fenced operations answer superseded, and they document the code while
// the others don't.
func TestASupersededControllerRefusesAllButItsOwnPage(t *testing.T) {
	lib := storagetest.Library(t, secret.Schema(), identity.Schema())
	svc, err := identity.New(t.Context(), identity.Config{Library: lib, Pepper: make([]byte, 32), Hub: identitytest.Hub(t)})
	if err != nil {
		t.Fatal(err)
	}
	var superseded atomic.Bool
	r := NewRouter(Services{
		Node:       identitytest.Controller{Node: identitytest.Node{Service: svc}},
		Superseded: superseded.Load,
		Log:        slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil)),
	})
	o := r.Owner("fixture", Account)
	ok := func(context.Context, identity.Admin, *struct{}) (*struct{}, error) { return &struct{}{}, nil }
	Register(o, Admin, Op{ID: "getFixture", Method: http.MethodGet, Path: "/fixture", Status: http.StatusOK}, ok)
	Register(o, Admin, Op{ID: "getPage", Method: http.MethodGet, Path: "/page", Status: http.StatusOK, WhileSuperseded: true}, ok)
	mine := func(context.Context, identity.Account, *struct{}) (*struct{}, error) { return &struct{}{}, nil }
	Register(o, Account, Op{ID: "getMine", Method: http.MethodGet, Path: "/mine", Status: http.StatusOK}, mine)
	Register(o, Account, Op{ID: "getFencedMine", Method: http.MethodGet, Path: "/fenced-mine", Status: http.StatusOK, Fenced: true}, mine)
	h := r.Handler()
	session := identitytest.Session(t, lib, identitytest.Admin(t, lib, "ada@example.com"))
	status := func(path string) (int, string) {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1"+path, http.NoBody)
		req.Header.Set("Cookie", identity.CookieName+"="+session)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		return w.Code, w.Body.String()
	}
	for _, path := range []string{"/fixture", "/page", "/mine", "/fenced-mine"} {
		if code, body := status(path); code != http.StatusOK {
			t.Fatalf("%s before the fence = %d %s, want 200", path, code, body)
		}
	}
	superseded.Store(true)
	want := `{"status":409,"code":"superseded","title":"This Controller was replaced"}` + "\n"
	for _, path := range []string{"/fixture", "/fenced-mine"} {
		if code, body := status(path); code != http.StatusConflict || body != want {
			t.Fatalf("%s on a Superseded Controller = %d %s, want 409 %s", path, code, body, want)
		}
	}
	for _, path := range []string{"/page", "/mine"} {
		if code, body := status(path); code != http.StatusOK {
			t.Fatalf("%s on a Superseded Controller = %d %s, want 200", path, code, body)
		}
	}
	session = ""
	if code, body := status("/fixture"); code != http.StatusUnauthorized {
		t.Fatalf("a signed-out caller on a Superseded Controller = %d %s, want 401 before superseded", code, body)
	}
	paths := r.huma.OpenAPI().Paths
	if !documents(paths["/fixture"].Get, "superseded") || !documents(paths["/fenced-mine"].Get, "superseded") ||
		documents(paths["/page"].Get, "superseded") || documents(paths["/mine"].Get, "superseded") {
		t.Fatal("want superseded documented on the Admin and Fenced operations only")
	}
}

func documents(op *huma.Operation, code string) bool {
	r, ok := op.Responses["409"]
	return ok && slices.Contains(r.Content[problemType].Schema.AllOf[1].Properties["code"].Enum, any(code))
}
