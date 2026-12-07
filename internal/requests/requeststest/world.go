// Package requeststest is a running Controller for Requests' API tests:
// the home Scenario's Nodes in process, with movie and series roots, over
// the fakes, inside the caller's testing/synctest bubble.
package requeststest

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/jatassi/slipstream/fakes/scenario"
	"github.com/jatassi/slipstream/fakes/world/sim"
	"github.com/jatassi/slipstream/fakes/world/worldtest"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/live"
	"github.com/jatassi/slipstream/internal/mediaservers"
	"github.com/jatassi/slipstream/internal/node"
	"github.com/jatassi/slipstream/internal/requests"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/works"
)

// Settle is the World's Settle window, spelled out because only the
// Node's composition root reads defaults.
const Settle = 2 * time.Second

// controller is the Scenario's Node that holds the library.
const controller = "home"

// pin is every Account the World makes's PIN.
const pin = "1357"

// Person is an Account the World signed in.
type Person struct {
	Account string
	Name    string
	Email   string
	Session string
	Admin   bool
}

// Answer is one API reply.
type Answer = worldtest.Reply

// Option edits the Scenario before the World launches it.
type Option func(*scenario.Scenario)

type World struct {
	sim      *sim.World
	failNext atomic.Bool
	mu       sync.Mutex
	// streams is each Person's live stream on the running Controller.
	streams map[string]*stream
	people  []Person
	// schemas is the Controller's library schemas, to open a copy of its
	// library.db.
	schemas []storage.Schema[storage.Library]
	// openIns is the Open in each Account reads, by Account id, in place
	// of the Media Servers'.
	openIns map[string][]mediaservers.OpenIn
	// allIn: every Request reads as brought in by an Intake.
	allIn atomic.Bool
}

type stream struct {
	mu    sync.Mutex
	names []string
	stop  func()
}

// New launches the home Scenario with a root for each Content Type, with
// opts applied. Call it inside synctest.
func New(t *testing.T, opts ...Option) *World {
	t.Helper()
	s, err := scenario.Load("home")
	if err != nil {
		t.Fatal(err)
	}
	s.Library.Roots = scenario.RootEveryContentType(s.Library.Roots)
	s.Timings.Requests.Settle = Settle
	for _, o := range opts {
		o(&s)
	}
	w := &World{streams: map[string]*stream{}, openIns: map[string][]mediaservers.OpenIn{}}
	w.sim = sim.Launch(t, s, sim.WithWalk(), sim.Edit(func(name string, e *node.Env) {
		e.Environ = append(e.Environ, publicEnv)
		if name == controller {
			e.Test.BeforeRequestsPass = w.beforePass
			e.Test.OpenIn = w.openIn
			e.Test.BroughtIn = w.broughtIn
			w.schemas = append(node.LibrarySchemas(e.Types), e.Test.Library...)
		}
	}))
	if a := w.Keyed(t, http.MethodPut, "/api/v1/identity/address", map[string]string{"address": "https://home.example.test"}); a.Status != http.StatusOK {
		t.Fatalf("setting SlipStream's address = %d %s, want 200", a.Status, a.Body)
	}
	synctest.Wait()
	return w
}

func (w *World) beforePass() error {
	if w.failNext.CompareAndSwap(true, false) {
		return errors.New("the World failed this read")
	}
	return nil
}

// OpenIn gives every Work links as as's Open in.
func (w *World) OpenIn(as Person, links ...mediaservers.OpenIn) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.openIns[as.Account] = links
}

func (w *World) openIn(_ context.Context, who identity.AccountID, _ works.WorkID) ([]mediaservers.OpenIn, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.openIns[who.String()], nil
}

func (w *World) half() node.Half { return w.sim.Node(controller).Half() }

// Lib is the running Controller's library.
func (w *World) Lib() *storage.DB[storage.Library] { return w.half().Library }

// Requests is the running Controller's Requests.
func (w *World) Requests() *requests.Requests { return w.half().Requests }

// Hub is the running Controller's live events.
func (w *World) Hub() *live.Hub { return w.half().Hub }

// API calls the World's Nodes as they run now.
func (w *World) API() *worldtest.API { return w.sim.API() }

// Call calls the Controller's path as p, sending body as JSON unless it
// is nil, or as is when it is a string.
func (w *World) Call(t *testing.T, as Person, method, path string, body any) Answer {
	t.Helper()
	return w.API().Signed(controller, as.Session, method, path, jsonOf(t, body))
}

// Keyed calls the Controller's path with the run's API key.
func (w *World) Keyed(t *testing.T, method, path string, body any) Answer {
	t.Helper()
	return w.API().Admin(controller, method, path, jsonOf(t, body))
}

func jsonOf(t *testing.T, body any) string {
	t.Helper()
	switch b := body.(type) {
	case nil:
		return ""
	case string:
		return b
	}
	out, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

// Decode is a's body as T, failing unless a answers status.
func Decode[T any](t *testing.T, a Answer, status int) T {
	t.Helper()
	var v T
	if a.Status != status {
		t.Fatalf("answered %d %s, want %d", a.Status, a.Body, status)
	}
	if err := json.Unmarshal([]byte(a.Body), &v); err != nil {
		t.Fatalf("answered %s: %v", a.Body, err)
	}
	return v
}

// Admin is the Scenario's Admin, Ada Okafor, when name is hers, else a new
// Account named name made an Admin.
func (w *World) Admin(t *testing.T, name string) Person {
	t.Helper()
	m := w.sim.Manifest().Admin
	if name == m.DisplayName {
		return w.signIn(t, name, m.Email, m.PIN)
	}
	p := w.Member(t, name, nil)
	w.Keyed(t, http.MethodPatch, "/api/v1/accounts/"+p.Account, map[string]bool{"admin": true})
	return w.signIn(t, name, p.Email, pin)
}

// Member is a new Account named name, made through a Signup link with
// grants, and signed in.
func (w *World) Member(t *testing.T, name string, grants *identity.RequestGrants) Person {
	t.Helper()
	email := strings.ToLower(strings.ReplaceAll(name, " ", ".")) + "@example.test"
	issued := Decode[struct {
		URL string `json:"url"`
	}](t, w.Keyed(t, http.MethodPost, "/api/v1/signup-links", struct {
		Email    string                  `json:"email"`
		Requests *identity.RequestGrants `json:"requests,omitempty"`
	}{email, grants}), http.StatusCreated)
	_, token, ok := strings.Cut(issued.URL, "#token=")
	if !ok {
		t.Fatalf("the Signup link %s has no token", issued.URL)
	}
	redeemed := w.API().Anyone(controller, http.MethodPost, "/api/v1/signup-links/by-token/"+token+"/account", jsonOf(t, map[string]string{"displayName": name, "pin": pin}))
	if redeemed.Status != http.StatusOK {
		t.Fatalf("redeeming %s's Signup link = %d %s", name, redeemed.Status, redeemed.Body)
	}
	return w.signIn(t, name, email, pin)
}

func (w *World) signIn(t *testing.T, name, email, pin string) Person {
	t.Helper()
	session := w.API().SignInAs(controller, email, pin)
	me := Decode[struct {
		Account struct {
			ID    string `json:"id"`
			Admin bool   `json:"admin"`
		} `json:"account"`
	}](t, w.API().Signed(controller, session, http.MethodGet, "/api/v1/session", ""), http.StatusOK)
	p := Person{Account: me.Account.ID, Name: name, Email: email, Session: session, Admin: me.Account.Admin}
	w.mu.Lock()
	w.people = append(w.people, p)
	w.mu.Unlock()
	w.listen(t, p)
	return p
}

// listen opens p's live stream on the running Controller, as its browser
// would, and keeps the name of each event it receives.
func (w *World) listen(t *testing.T, p Person) {
	account, err := storage.ParseUUID(p.Account)
	if err != nil {
		t.Fatal(err)
	}
	sub := w.Hub().Subscribe(live.Viewer{Account: account, Admin: p.Admin}, "")
	ctx, cancel := context.WithCancel(t.Context())
	s := &stream{stop: func() { cancel(); sub.Close() }}
	w.mu.Lock()
	if old := w.streams[p.Account]; old != nil {
		old.stop()
		s.names = old.names
	}
	w.streams[p.Account] = s
	w.mu.Unlock()
	go func() {
		for {
			msg, err := sub.Next(ctx)
			if err != nil {
				return
			}
			s.mu.Lock()
			s.names = append(s.names, msg.Name)
			s.mu.Unlock()
		}
	}()
}

// Events is the name of each live event as's stream received, across
// restarts, oldest first.
func (w *World) Events(t *testing.T, as Person) []string {
	t.Helper()
	synctest.Wait()
	w.mu.Lock()
	s := w.streams[as.Account]
	w.mu.Unlock()
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.names)
}

// Advance moves the bubble's clock on by d and waits until every
// goroutine is blocked.
func (w *World) Advance(d time.Duration) {
	time.Sleep(d)
	synctest.Wait()
}

// Settled advances one Settle window.
func (w *World) Settled(t *testing.T) {
	t.Helper()
	w.Advance(Settle)
}

// FailNextRead fails the next Requests pass's read once.
func (w *World) FailNextRead(t *testing.T) {
	t.Helper()
	w.failNext.Store(true)
}

// Restart stops the Controller and starts it again over the same data
// dir, reopening each Person's stream.
func (w *World) Restart(t *testing.T) {
	t.Helper()
	n := w.sim.Node(controller)
	n.Stop()
	n.Start()
	synctest.Wait()
	w.mu.Lock()
	people := slices.Clone(w.people)
	w.mu.Unlock()
	for _, p := range people {
		w.listen(t, p)
	}
}

// DeleteAccount deletes p's Account as the run's Admin.
func (w *World) DeleteAccount(t *testing.T, p Person) {
	t.Helper()
	if a := w.Keyed(t, http.MethodDelete, "/api/v1/accounts/"+p.Account, nil); a.Status != http.StatusNoContent {
		t.Fatalf("deleting %s = %d %s, want 204", p.Name, a.Status, a.Body)
	}
}

// Disable disables p's Account as the run's Admin.
func (w *World) Disable(t *testing.T, p Person) {
	t.Helper()
	if a := w.Keyed(t, http.MethodPatch, "/api/v1/accounts/"+p.Account, map[string]bool{"disabled": true}); a.Status != http.StatusOK {
		t.Fatalf("disabling %s = %d %s, want 200", p.Name, a.Status, a.Body)
	}
}

// FollowAs has p follow Request id.
func (w *World) FollowAs(t *testing.T, p Person, id string) {
	t.Helper()
	if a := w.Call(t, p, http.MethodPut, "/api/v1/account/requests/"+id+"/following", nil); a.Status != http.StatusNoContent {
		t.Fatalf("%s following %s = %d %s, want 204", p.Name, id, a.Status, a.Body)
	}
}

// Notification is one row of a Member's notifications list.
type Notification struct {
	Seq   int64   `json:"seq"`
	Event string  `json:"event"`
	Title string  `json:"title"`
	Line  string  `json:"line"`
	Link  *string `json:"link"`
}

// Notifications is the newest 100 rows of as's notifications list, newest
// first.
func (w *World) Notifications(t *testing.T, as Person) []Notification {
	t.Helper()
	return Decode[struct {
		Rows []Notification `json:"rows"`
	}](t, w.Call(t, as, http.MethodGet, "/api/v1/account/notifications?limit=100", nil), http.StatusOK).Rows
}

// History is the kind of each History entry, newest first.
func (w *World) History(t *testing.T) []string {
	t.Helper()
	page := Decode[struct {
		Entries []struct {
			Kind string `json:"kind"`
		} `json:"entries"`
	}](t, w.Keyed(t, http.MethodGet, "/api/v1/history", nil), http.StatusOK)
	kinds := make([]string, len(page.Entries))
	for i, e := range page.Entries {
		kinds[i] = e.Kind
	}
	return kinds
}
