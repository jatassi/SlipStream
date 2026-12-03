// Package ownertest serves one owner's operations on a claimed Controller
// for its in-process tests.
package ownertest

import (
	"bytes"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/jatassi/slipstream/internal/api"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/identity/identitytest"
	"github.com/jatassi/slipstream/internal/secret"
	"github.com/jatassi/slipstream/internal/storage"
)

// Owner is one owner's operations served on a claimed Controller, called
// with its Admin's API key or signed-in session.
type Owner struct {
	handler http.Handler
	apiKey  string
	session *http.Cookie
	Log     *bytes.Buffer
}

// logTo logs to logged without times, so a test can compare it.
func logTo(logged *bytes.Buffer) *slog.Logger {
	return slog.New(slog.NewTextHandler(logged, &slog.HandlerOptions{ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
		if a.Key == slog.TimeKey {
			return slog.Attr{}
		}
		return a
	}}))
}

// Serve claims a Controller in UTC over lib, which holds at least the
// secret and identity schemas, and mounts the owner's Routes.
func Serve(t *testing.T, lib *storage.DB[storage.Library], routes func(*api.Router)) *Owner {
	t.Helper()
	return ServeIn(t, lib, time.UTC, routes)
}

// ServeIn is Serve on a Controller in zone.
func ServeIn(t *testing.T, lib *storage.DB[storage.Library], zone *time.Location, routes func(*api.Router)) *Owner {
	t.Helper()
	keys, err := secret.Open(t.Context(), lib, filepath.Join(t.TempDir(), secret.KeyFile))
	if err != nil {
		t.Fatal(err)
	}
	svc, err := identity.New(t.Context(), identity.Config{Library: lib, Pepper: keys.PINPepper(), Hub: identitytest.Hub(t)})
	if err != nil {
		t.Fatal(err)
	}
	svc.SetGranter(identity.NoGrants{})
	return claim(t, lib, svc, zone, routes)
}

// ServeOver is Serve in UTC over the identity service a fixture already
// opened on lib, since lib's secret key opens once.
func ServeOver(t *testing.T, lib *storage.DB[storage.Library], svc *identity.Service, routes func(*api.Router)) *Owner {
	t.Helper()
	return claim(t, lib, svc, time.UTC, routes)
}

func claim(t *testing.T, lib *storage.DB[storage.Library], svc *identity.Service, zone *time.Location, routes func(*api.Router)) *Owner {
	t.Helper()
	logged := &bytes.Buffer{}
	log := logTo(logged)
	gate, code, err := identity.NewGate(t.Context(), identitytest.Node{Service: svc}.Claim, log)
	if err != nil {
		t.Fatal(err)
	}
	pin, err := identity.ParsePIN("2468")
	if err != nil {
		t.Fatal(err)
	}
	var admin identity.SignedIn
	err = gate.Run(t.Context(), identity.Caller{}, code, func(c identity.Claim) {
		admin, err = svc.ClaimController(t.Context(), c, "ada@example.test", "Ada", pin)
	})
	if err != nil {
		t.Fatal(err)
	}
	r := api.NewRouter(api.Services{Node: identitytest.Controller{Node: identitytest.Node{Service: svc}}, Gate: gate, Web: fstest.MapFS{"index.html": {Data: []byte("<!doctype html>")}}, Zone: func() *time.Location { return zone }, Log: log})
	routes(r)
	return &Owner{handler: r.Handler(), apiKey: identitytest.APIKey(t, lib), session: admin.Cookie, Log: logged}
}

func (o *Owner) Call(t *testing.T, method, path, body string) (status int, reply string) {
	t.Helper()
	w := o.serve(t, method, path, body, func(r *http.Request) { r.Header.Set("X-Api-Key", o.apiKey) })
	return w.Code, w.Body.String()
}

// CallSignedIn calls as the Admin's signed-in session, Ada's.
func (o *Owner) CallSignedIn(t *testing.T, method, path, body string) (status int, reply string) {
	t.Helper()
	w := o.serve(t, method, path, body, func(r *http.Request) { r.AddCookie(o.session) })
	return w.Code, w.Body.String()
}

// CallAs calls with session, such as a Member's from identitytest.Session,
// or with no credential when session is empty.
func (o *Owner) CallAs(t *testing.T, method, path, body, session string) (status int, reply string) {
	t.Helper()
	w := o.serve(t, method, path, body, func(r *http.Request) {
		if session != "" {
			r.Header.Set("Cookie", identity.CookieName+"="+session)
		}
	})
	return w.Code, w.Body.String()
}

// Send serves req as it was built, with its own context, peer and
// headers, as one that came in on a listener.
func (o *Owner) Send(req *http.Request) (status int, reply string) {
	w := httptest.NewRecorder()
	o.handler.ServeHTTP(w, req)
	return w.Code, w.Body.String()
}

// Browse GETs path as the Admin's signed-in browser does, answering the
// whole response.
func (o *Owner) Browse(t *testing.T, path string) *http.Response {
	t.Helper()
	return o.serve(t, http.MethodGet, path, "", func(r *http.Request) { r.AddCookie(o.session) }).Result()
}

func (o *Owner) serve(t *testing.T, method, path, body string, as func(*http.Request)) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, path, strings.NewReader(body))
	as(req)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	w := httptest.NewRecorder()
	o.handler.ServeHTTP(w, req)
	return w
}

// Expect calls and compares the reply, masked, to want.
func (o *Owner) Expect(t *testing.T, method, path, body string, status int, want string) {
	t.Helper()
	code, got := o.Call(t, method, path, body)
	if code != status || Masked(got) != want+"\n" {
		t.Fatalf("%s %s = %d %s, want %d %s", method, path, code, Masked(got), status, want)
	}
}

var (
	uuids = regexp.MustCompile(`[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`)
	times = regexp.MustCompile(`"\d{4}-\d{2}-\d{2}T[0-9:.]+Z"`)
)

// Masked numbers each distinct UUID id1, id2, ... in order of appearance
// and replaces every time with "T".
func Masked(body string) string {
	seen := map[string]string{}
	body = uuids.ReplaceAllStringFunc(body, func(id string) string {
		if _, ok := seen[id]; !ok {
			seen[id] = fmt.Sprintf("id%d", len(seen)+1)
		}
		return seen[id]
	})
	return times.ReplaceAllString(body, `"T"`)
}

// FirstID is the first UUID in body.
func FirstID(body string) string { return uuids.FindString(body) }
