package systemapi_test

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/jatassi/slipstream/internal/api"
	"github.com/jatassi/slipstream/internal/buildinfo"
	"github.com/jatassi/slipstream/internal/handover"
	"github.com/jatassi/slipstream/internal/handoverapi"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/identity/identitytest"
	"github.com/jatassi/slipstream/internal/identityapi"
	"github.com/jatassi/slipstream/internal/nodesystem"
	"github.com/jatassi/slipstream/internal/pairing"
	"github.com/jatassi/slipstream/internal/secret"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/storage/storagetest"
	"github.com/jatassi/slipstream/internal/system"
	"github.com/jatassi/slipstream/internal/systemapi"
)

var facts = system.Facts{
	DataDir:        "/srv/slipstream",
	LogsDir:        "/srv/slipstream/logs",
	PID:            4242,
	Seed:           "fixed",
	StartedAt:      time.Date(2026, 10, 12, 9, 30, 0, 0, time.UTC),
	HTTPConfigured: netip.MustParseAddrPort("[::]:8484"),
	Listeners: system.Listeners{
		HTTP:    netip.MustParseAddrPort("127.0.0.1:8486"),
		Torrent: netip.MustParseAddrPort("0.0.0.0:6881"),
		Link:    netip.MustParseAddrPort("127.0.0.1:8485"),
		Control: "/srv/slipstream/run/control.sock",
	},
}

type node struct {
	t    *testing.T
	h    http.Handler
	code string
	lib  *storage.DB[storage.Library]
}

// controller is a Controller's claim, reaching Nodes through systems.
type controller struct {
	identitytest.Node
	systems *nodesystem.Nodes
}

func (c controller) Systems() (*nodesystem.Nodes, bool) { return c.systems, true }

func (controller) Removal() (pairing.Removal, bool) { return pairing.Removal{}, false }

func (controller) Superseded() bool { return false }

func (controller) Handover() (handoverapi.Handover, bool) { return nil, false }

func newNode(t *testing.T, f system.Facts) *node { return newController(t, f, nil) }

func newController(t *testing.T, f system.Facts, systems *nodesystem.Nodes) *node {
	t.Helper()
	ctx := t.Context()
	lib := storagetest.Library(t, secret.Schema(), identity.Schema())
	keys, err := secret.Open(ctx, lib, filepath.Join(t.TempDir(), secret.KeyFile))
	if err != nil {
		t.Fatal(err)
	}
	hub := identitytest.Hub(t)
	svc, err := identity.New(ctx, identity.Config{Library: lib, Pepper: keys.PINPepper(), Hub: hub})
	if err != nil {
		t.Fatal(err)
	}
	log := slog.New(slog.NewTextHandler(t.Output(), nil))
	gate, code, err := identity.NewGate(ctx, identitytest.Node{Service: svc}.Claim, log)
	if err != nil {
		t.Fatal(err)
	}
	r := api.NewRouter(api.Services{Node: identitytest.Node{Service: svc}, Gate: gate, Web: fstest.MapFS{}, Log: log})
	identityapi.Routes(r, identitytest.Node{Service: svc})
	systemapi.Routes(r, f, controller{identitytest.Node{Service: svc}, systems})
	return &node{t: t, h: r.Handler(), code: code, lib: lib}
}

func (n *node) do(method, target, body string, headers map[string]string) *httptest.ResponseRecorder {
	n.t.Helper()
	req := httptest.NewRequestWithContext(n.t.Context(), method, target, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	n.h.ServeHTTP(w, req)
	return w
}

func (n *node) claim() (apiKey string) {
	n.t.Helper()
	w := n.do(http.MethodPost, "/api/v1/setup/controller", `{"email":"admin@example.com","displayName":"Admin","pin":"1234"}`, map[string]string{"X-Setup-Code": n.code})
	if w.Code != http.StatusCreated {
		n.t.Fatalf("claimController = %d %s", w.Code, w.Body)
	}
	return identitytest.APIKey(n.t, n.lib)
}

func expect(t *testing.T, w *httptest.ResponseRecorder, status int, body string) {
	t.Helper()
	if w.Code != status || w.Body.String() != body {
		t.Fatalf("got %d %q, want %d %q", w.Code, w.Body, status, body)
	}
}

const plainHTTP = `"passkeys":{"available":false,"reason":"plain_http"}`

func TestHealthAndStatusArePublic(t *testing.T) {
	n := newNode(t, facts)
	expect(t, n.do(http.MethodGet, "/api/v1/health", "", nil), 200, `{"status":"ok"}`+"\n")
	expect(t, n.do(http.MethodGet, "/api/v1/status", "", nil), 200, `{"claim":"unclaimed","startedAt":"2026-10-12T09:30:00Z",`+plainHTTP+`}`+"\n")
	n.claim()
	expect(t, n.do(http.MethodGet, "/api/v1/status", "", nil), 200, `{"claim":"controller","startedAt":"2026-10-12T09:30:00Z",`+plainHTTP+`}`+"\n")
}

func TestStatusSaysWhetherThisAddressCanHoldAPasskey(t *testing.T) {
	n := newNode(t, facts)
	for target, passkeys := range map[string]string{
		"http://home.localhost:8484":     `{"available":true}`,
		"http://localhost:8484":          `{"available":true}`,
		"https://media.example.com":      `{"available":true}`,
		"https://media.example.com:8443": `{"available":true}`,
		"http://media.example.com":       `{"available":false,"reason":"plain_http"}`,
		"https://192.168.1.20:8484":      `{"available":false,"reason":"ip_address"}`,
		"http://[::1]:8484":              `{"available":false,"reason":"ip_address"}`,
		"https://nas:8484":               `{"available":false,"reason":"not_a_domain"}`,
	} {
		expect(t, n.do(http.MethodGet, target+"/api/v1/status", "", nil), 200, `{"claim":"unclaimed","startedAt":"2026-10-12T09:30:00Z","passkeys":`+passkeys+`}`+"\n")
	}
}

func TestSystemReportsTheFactsToTheAPIKey(t *testing.T) {
	stamped := facts
	stamped.Build = &buildinfo.Stamp{
		Version:      "2.0.0",
		Commit:       "0123456789abcdef0123456789abcdef01234567",
		Fingerprint:  "sha256:00ff",
		Target:       "linux/amd64",
		NativeBundle: "lt-2.0.11-1",
		Libtorrent:   "2.0.11",
	}
	for _, tc := range []struct {
		facts system.Facts
		build string
	}{
		{facts, `{"stamped":false}`},
		{stamped, `{"stamped":true,"version":"2.0.0","commit":"0123456789abcdef0123456789abcdef01234567","fingerprint":"sha256:00ff","target":"linux/amd64","nativeBundle":"lt-2.0.11-1","libtorrent":"2.0.11"}`},
	} {
		n := newNode(t, tc.facts)
		key := n.claim()
		expect(t, n.do(http.MethodGet, "/api/v1/system", "", map[string]string{"X-Api-Key": key}), 200,
			`{"build":`+tc.build+`,"dataDir":"/srv/slipstream","logsDir":"/srv/slipstream/logs","pid":4242,"seed":"fixed","startedAt":"2026-10-12T09:30:00Z","http":{"configured":"[::]:8484"},"listeners":{"http":"127.0.0.1:8486","torrent":"0.0.0.0:6881","link":"127.0.0.1:8485","control":"/srv/slipstream/run/control.sock"}}`+"\n")
		expect(t, n.do(http.MethodGet, "/api/v1/system", "", nil), 401, `{"status":401,"code":"signed_out","title":"Sign in to continue"}`+"\n")
	}
}

// worker is a Worker's claim: no library.db, so no identity service.
type worker struct{}

func (worker) Claim(context.Context) (system.Claim, error) { return system.Worker, nil }
func (worker) Identity() (*identity.Service, bool)         { return nil, false }
func (worker) Systems() (*nodesystem.Nodes, bool)          { return nil, false }
func (worker) Removal() (pairing.Removal, bool)            { return pairing.Removal{}, false }
func (worker) Superseded() bool                            { return false }
func (worker) Handover() (handoverapi.Handover, bool)      { return nil, false }

func TestAWorkerReportsItsClaimAndSendsAdminsToItsController(t *testing.T) {
	log := slog.New(slog.DiscardHandler)
	gate, code, err := identity.NewGate(t.Context(), worker{}.Claim, log)
	if err != nil || code != "" {
		t.Fatalf("NewGate = %q, %v; want a closed gate", code, err)
	}
	r := api.NewRouter(api.Services{Node: worker{}, Gate: gate, Web: fstest.MapFS{}, Log: log})
	systemapi.Routes(r, facts, worker{})
	n := &node{t: t, h: r.Handler()}
	expect(t, n.do(http.MethodGet, "/api/v1/status", "", nil), 200, `{"claim":"worker","startedAt":"2026-10-12T09:30:00Z",`+plainHTTP+`}`+"\n")
	expect(t, n.do(http.MethodGet, "/api/v1/system", "", map[string]string{"X-Api-Key": "ssk_made-up"}), 409,
		`{"status":409,"code":"worker_node","title":"This Node is a Worker. Manage it from its Controller."}`+"\n")
}

// removedWorker is a Node its Controller home removed: Unclaimed, with the
// removal on its record.
type removedWorker struct{}

func (removedWorker) Claim(context.Context) (system.Claim, error) { return system.Unclaimed, nil }
func (removedWorker) Identity() (*identity.Service, bool)         { return nil, false }
func (removedWorker) Systems() (*nodesystem.Nodes, bool)          { return nil, false }
func (removedWorker) Removal() (pairing.Removal, bool) {
	return pairing.Removal{At: time.Date(2026, 10, 17, 21, 31, 0, 0, time.UTC), ControllerName: "home"}, true
}

func (removedWorker) Superseded() bool { return false }

func (removedWorker) Handover() (handoverapi.Handover, bool) { return nil, false }

func TestARemovedNodeReportsWhoRemovedIt(t *testing.T) {
	log := slog.New(slog.DiscardHandler)
	gate, _, err := identity.NewGate(t.Context(), removedWorker{}.Claim, log)
	if err != nil {
		t.Fatal(err)
	}
	r := api.NewRouter(api.Services{Node: removedWorker{}, Gate: gate, Web: fstest.MapFS{}, Log: log})
	systemapi.Routes(r, facts, removedWorker{})
	n := &node{t: t, h: r.Handler()}
	expect(t, n.do(http.MethodGet, "/api/v1/status", "", nil), 200,
		`{"claim":"unclaimed","startedAt":"2026-10-12T09:30:00Z",`+plainHTTP+`,"removed":{"at":"2026-10-17T21:31:00Z","controller":"home"}}`+"\n")
}

// pausedHome is home paused at shipping while it makes nas the
// Controller.
type pausedHome struct{ change }

// change is a running change that only reports its progress.
type change struct{ handoverapi.Handover }

func (pausedHome) Claim(context.Context) (system.Claim, error) { return system.Controller, nil }
func (pausedHome) Identity() (*identity.Service, bool)         { return nil, false }
func (pausedHome) Systems() (*nodesystem.Nodes, bool)          { return nil, false }
func (pausedHome) Removal() (pairing.Removal, bool)            { return pairing.Removal{}, false }
func (pausedHome) Superseded() bool                            { return false }
func (h pausedHome) Handover() (handoverapi.Handover, bool)    { return h.change, true }

func (change) Progress() (handover.Progress, bool) {
	return handover.Progress{ID: "00ff", Side: "sender", Stage: "shipping", Peer: "nas", Sent: 1 << 20, Total: 4 << 20, Until: time.Date(2026, 10, 17, 21, 33, 0, 0, time.UTC)}, true
}

func TestAPausedControllersStatusCarriesItsChange(t *testing.T) {
	log := slog.New(slog.DiscardHandler)
	gate, _, err := identity.NewGate(t.Context(), pausedHome{}.Claim, log)
	if err != nil {
		t.Fatal(err)
	}
	r := api.NewRouter(api.Services{Node: pausedHome{}, Gate: gate, Web: fstest.MapFS{}, Log: log})
	systemapi.Routes(r, facts, pausedHome{})
	n := &node{t: t, h: r.Handler()}
	expect(t, n.do(http.MethodGet, "/api/v1/status", "", nil), 200,
		`{"claim":"controller","startedAt":"2026-10-12T09:30:00Z",`+plainHTTP+`,"handover":{"side":"sender","stage":"shipping","peer":"nas","until":"2026-10-17T21:33:00Z"}}`+"\n")
}
