package relaying

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/jatassi/slipstream/internal/link"
	"github.com/jatassi/slipstream/internal/mediaservers"
	"github.com/jatassi/slipstream/internal/nodes"
	"github.com/jatassi/slipstream/internal/nodes/nodestest"
	relayingv1 "github.com/jatassi/slipstream/internal/pb/slipstream/relaying/v1"
	"github.com/jatassi/slipstream/internal/reachability"
	"github.com/jatassi/slipstream/internal/reachability/judge"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/storage/storagetest"
)

// TestSettle reads each row of the move's end in the constants' order:
// the first that holds wins, Reconnecting never ends a move, and DNS
// alone doesn't while a relayed Plex server isn't listed yet.
func TestSettle(t *testing.T) {
	fra, ams := role.NodeID{UUID: storage.NewUUID()}, role.NodeID{UUID: storage.NewUUID()}
	moving := Assignment{Holder: &Seat{Node: ams}, Draining: &Seat{Node: fra}, Move: &Move{From: fra, To: ams}}
	noHeir := Assignment{Draining: &Seat{Node: fra}, Move: &Move{From: fra}}
	for _, tc := range []struct {
		name  string
		a     Assignment
		f     MoveFacts
		clear Clear
	}{
		{"no move", Assignment{Holder: &Seat{Node: ams}}, MoveFacts{OldGone: true, NamesNew: true, PlexListsNew: true}, 0},
		{"no heir", noHeir, MoveFacts{}, NoHolder},
		{"no heir and the old relay removed", noHeir, MoveFacts{OldGone: true}, NoHolder},
		{"old relay removed", moving, MoveFacts{OldGone: true, WrittenOff: true}, OldGone},
		{"stopped", moving, MoveFacts{WrittenOff: true, OldStanding: nodes.Offline}, Stopped},
		{"old relay offline", moving, MoveFacts{OldStanding: nodes.Offline}, OldOffline},
		{"old relay lapsed", moving, MoveFacts{OldStanding: nodes.LapsedNode}, OldOffline},
		{"old relay reconnecting", moving, MoveFacts{OldStanding: nodes.Reconnecting}, 0},
		{"old relay mismatched", moving, MoveFacts{OldStanding: nodes.MismatchedNode}, 0},
		{"DNS names the new relay, plex.tv doesn't list it", moving, MoveFacts{NamesNew: true}, 0},
		{"plex.tv lists the new relay, DNS doesn't name it", moving, MoveFacts{PlexListsNew: true}, 0},
		{"DNS and plex.tv name the new relay", moving, MoveFacts{NamesNew: true, PlexListsNew: true}, NamesNew},
	} {
		why, ok := Settle(tc.a, tc.f)
		if why != tc.clear || ok != (tc.clear != 0) {
			t.Errorf("%s: Settle = %v, %v; want %v", tc.name, why, ok, tc.clear)
		}
	}
}

type moveStep struct {
	do func(w *moveWorld) nodes.Change
	// dns is the Node every relayed name looks up to from here on.
	dns string
	// after lets the clock run before the check.
	after time.Duration
	// states is each relay's Relaying state, and forwarding the relays
	// with a non-empty intent.
	states     map[string]nodes.RoleState
	forwarding []string
}

// TestTheServedRelayStaysDrainingThroughEveryMove commits each move over
// the real roster, the Relaying owner and the mover, then reads every
// relay's Relaying state and which relays the Controller gives a
// non-empty intent. A relay that forwards is the holder or Draining.
func TestTheServedRelayStaysDrainingThroughEveryMove(t *testing.T) {
	assign := func(names ...string) func(w *moveWorld) nodes.Change {
		return func(w *moveWorld) nodes.Change { return w.roles(names...) }
	}
	start := moveStep{states: map[string]nodes.RoleState{"fra": nodes.Away}, forwarding: []string{"fra"}}
	for _, tc := range []struct {
		name string
		// early runs before the mover starts.
		early []func(w *moveWorld) nodes.Change
		steps []moveStep
	}{
		{
			name:  "assign then move before the mover runs",
			early: []func(w *moveWorld) nodes.Change{assign("fra"), assign("ams")},
			steps: []moveStep{{states: map[string]nodes.RoleState{"fra": nodes.NoState, "ams": nodes.Away}, forwarding: []string{"ams"}}},
		},
		{
			name:  "assign, the mover starts, then move until DNS names the new relay",
			early: []func(w *moveWorld) nodes.Change{assign("fra")},
			steps: []moveStep{
				start,
				{do: assign("ams"), dns: "fra", states: map[string]nodes.RoleState{"fra": nodes.Draining, "ams": nodes.Away}, forwarding: []string{"fra", "ams"}},
				{dns: "ams", after: DefaultTimings().DNSRecheck, states: map[string]nodes.RoleState{"fra": nodes.NoState, "ams": nodes.Away}, forwarding: []string{"ams"}},
			},
		},
		{
			name:  "drag back",
			early: []func(w *moveWorld) nodes.Change{assign("fra")},
			steps: []moveStep{
				start,
				{do: assign("ams"), dns: "fra", states: map[string]nodes.RoleState{"fra": nodes.Draining, "ams": nodes.Away}, forwarding: []string{"fra", "ams"}},
				{do: assign("fra"), states: map[string]nodes.RoleState{"fra": nodes.Away, "ams": nodes.NoState}, forwarding: []string{"fra"}},
			},
		},
		{
			name:  "two moves",
			early: []func(w *moveWorld) nodes.Change{assign("fra")},
			steps: []moveStep{
				start,
				{do: assign("ams"), dns: "fra", states: map[string]nodes.RoleState{"fra": nodes.Draining, "ams": nodes.Away}, forwarding: []string{"fra", "ams"}},
				{do: assign("cpt"), states: map[string]nodes.RoleState{"fra": nodes.Draining, "ams": nodes.NoState, "cpt": nodes.Away}, forwarding: []string{"fra", "cpt"}},
			},
		},
		{
			name:  "write-off",
			early: []func(w *moveWorld) nodes.Change{assign("fra")},
			steps: []moveStep{
				start,
				{do: assign("ams"), dns: "fra", states: map[string]nodes.RoleState{"fra": nodes.Draining, "ams": nodes.Away}, forwarding: []string{"fra", "ams"}},
				{do: func(w *moveWorld) nodes.Change {
					return nodes.WriteOff{Node: w.ids["fra"], Roles: role.Of(role.Relaying)}
				}, states: map[string]nodes.RoleState{"fra": nodes.NoState, "ams": nodes.Away}, forwarding: []string{"ams"}},
			},
		},
		{
			name:  "old relay offline",
			early: []func(w *moveWorld) nodes.Change{assign("fra")},
			steps: []moveStep{
				start,
				{do: assign("ams"), dns: "fra", states: map[string]nodes.RoleState{"fra": nodes.Draining, "ams": nodes.Away}, forwarding: []string{"fra", "ams"}},
				{after: blip, states: map[string]nodes.RoleState{"fra": nodes.NoState, "ams": nodes.Away}, forwarding: []string{"ams"}},
			},
		},
		{
			name:  "old relay removed",
			early: []func(w *moveWorld) nodes.Change{assign("fra")},
			steps: []moveStep{
				start,
				{do: assign("ams"), dns: "fra", states: map[string]nodes.RoleState{"fra": nodes.Draining, "ams": nodes.Away}, forwarding: []string{"fra", "ams"}},
				{do: func(w *moveWorld) nodes.Change {
					return nodes.Remove{Node: w.ids["fra"], WriteOff: true}
				}, states: map[string]nodes.RoleState{"ams": nodes.Away}, forwarding: []string{"ams"}},
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				w := openMoveWorld(t)
				for _, c := range tc.early {
					w.apply(t, c(w))
				}
				w.run(t)
				for i, s := range tc.steps {
					w.step(t, s)
					w.check(t, i, s)
				}
			})
		})
	}
}

// blip is how long a relay that left reads Reconnecting, which never ends
// a move. It is shorter than the offline grace, so an old relay past it
// reads Offline.
const blip = 10 * time.Minute

type moveWorld struct {
	lib   *storage.DB[file]
	side  *nodes.Service
	c     *Control
	reach *moveReach
	ids   map[string]role.NodeID
}

func openMoveWorld(t *testing.T) *moveWorld {
	t.Helper()
	lib := storagetest.Library(t, nodes.Schema(), role.LibrarySchema(), mediaservers.Schema(), reachability.Schema(), Schema())
	w := &moveWorld{lib: lib, reach: &moveReach{}, ids: map[string]role.NodeID{}}
	err := lib.Write(t.Context(), func(ctx context.Context, tx *storage.Tx[file]) error {
		for _, name := range []string{"fra", "ams", "cpt"} {
			w.ids[name] = role.NodeID{UUID: storage.NewUUID()}
			if err := nodestest.Insert(ctx, tx, w.ids[name], name); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	var relayed *role.Control[*relayingv1.Intent, *relayingv1.Facts, *relayingv1.Result]
	w.c = NewControl(ControlConfig{
		Library: lib,
		Roster:  sideRoster{&w.side},
		Reach:   w.reach,
		Touch:   func(ids ...role.NodeID) { relayed.Touch(ids...) },
		Facts:   func(role.NodeID) (*relayingv1.Facts, bool) { return nil, false },
		Changed: func(context.Context) <-chan struct{} { return nil },
		Timings: DefaultTimings(),
		Now:     time.Now,
		Log:     slog.New(slog.DiscardHandler),
	})
	relayed = Def.Serve(w.c.Derive, w.c.Apply)
	owners := nodestest.Unowned()
	for i, o := range owners {
		if o.Role == role.Relaying {
			owners[i] = Owner
		}
	}
	timings := nodes.DefaultTimings()
	timings.Blip = blip
	w.side, err = nodes.Open(t.Context(), nodes.Config{
		Library: lib, Name: "atlas", Link: unlinked{}, Changed: quiet{}, Traffic: unwatched{}, Served: []role.Served{relayed},
		Owners: owners, Timings: timings, Log: slog.New(slog.DiscardHandler),
	})
	if err != nil {
		t.Fatal(err)
	}
	return w
}

// run starts the roster and the mover until the test ends.
func (w *moveWorld) run(t *testing.T) {
	ctx, stop := context.WithCancel(t.Context())
	var wg sync.WaitGroup
	for _, run := range []func(context.Context) error{w.side.Run, w.c.Run} {
		wg.Go(func() {
			if err := run(ctx); err != nil && ctx.Err() == nil {
				t.Error(err)
			}
		})
	}
	t.Cleanup(func() {
		stop()
		wg.Wait()
	})
	synctest.Wait()
}

// roles gives Relaying to names and takes it off every other relay.
func (w *moveWorld) roles(names ...string) nodes.Change {
	want := nodes.Roles{}
	for name, id := range w.ids {
		want[id] = 0
		for _, n := range names {
			if n == name {
				want[id] = role.Of(role.Relaying)
			}
		}
	}
	return nodes.SetRoles{Want: want}
}

// step takes s's action and lets the roster and the mover settle.
func (w *moveWorld) step(t *testing.T, s moveStep) {
	t.Helper()
	if s.dns != "" {
		w.reach.setNames(w.ids[s.dns])
	}
	if s.do != nil {
		w.apply(t, s.do(w))
	}
	synctest.Wait()
	if s.after > 0 {
		time.Sleep(s.after)
		synctest.Wait()
	}
}

func (w *moveWorld) apply(t *testing.T, c nodes.Change) {
	t.Helper()
	if sr, ok := c.(nodes.SetRoles); ok {
		rb, err := w.side.RoleBoard(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		sr.Basis = rb.Basis()
		c = sr
	}
	if _, err := w.side.Apply(t.Context(), c); err != nil {
		t.Fatalf("apply %T: %v", c, err)
	}
}

func (w *moveWorld) check(t *testing.T, step int, s moveStep) {
	t.Helper()
	who := w.side.Who(role.Relaying)
	for name, want := range s.states {
		if got := who.State(w.ids[name]); got != want {
			t.Errorf("step %d: %s's Relaying state is %q, want %q", step, name, got, want)
		}
	}
	var forwarding []string
	err := w.lib.Read(t.Context(), func(ctx context.Context, rd storage.Reader[file]) error {
		for _, name := range []string{"fra", "ams", "cpt"} {
			in, err := w.c.Derive(ctx, rd, w.ids[name])
			if err != nil {
				return err
			}
			if len(in.GetAdmit()) > 0 {
				forwarding = append(forwarding, name)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{}
	for _, n := range s.forwarding {
		want[n] = true
	}
	if len(forwarding) != len(want) {
		t.Errorf("step %d: relays with an intent are %v, want %v", step, forwarding, s.forwarding)
		return
	}
	for _, n := range forwarding {
		if !want[n] {
			t.Errorf("step %d: relays with an intent are %v, want %v", step, forwarding, s.forwarding)
			return
		}
	}
}

type sideRoster struct{ side **nodes.Service }

func (r sideRoster) Board() *nodes.Board { return (*r.side).Board() }

func (r sideRoster) NodeOf(key link.Key) (role.NodeID, bool) { return (*r.side).NodeOf(key) }

// moveReach is reachability as the mover reads it: one relayed name, which
// looks up to the Node setNames named, and no relayed Plex server.
type moveReach struct {
	mu    sync.Mutex
	names role.NodeID
}

func (r *moveReach) setNames(id role.NodeID) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.names = id
}

func (*moveReach) Table(context.Context, storage.Reader[storage.Library]) (judge.Table, error) {
	return judge.Table{}, nil
}

func (*moveReach) RelayedNames(context.Context) ([]string, error) {
	return []string{"slipstream.example.com"}, nil
}

func (r *moveReach) NamesOnly(_ context.Context, node role.NodeID, _ []string) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.names == node, nil
}

func (*moveReach) RoutesThrough(role.NodeID) []string { return nil }

func (*moveReach) PlexListsNew(context.Context, role.NodeID) (bool, error) { return true, nil }

func (*moveReach) RecheckRelayedPlex(context.Context, role.NodeID) error {
	return errors.New("no relayed Plex server")
}

type unlinked struct{}

func (unlinked) State(link.Key) link.State { return link.Down{} }
func (unlinked) Subscribe(ctx context.Context) <-chan link.Change {
	c := make(chan link.Change)
	context.AfterFunc(ctx, func() { close(c) })
	return c
}
func (unlinked) Advertised() (link.Addresses, bool)        { return link.Addresses{}, false }
func (unlinked) Reset(link.Key)                            {}
func (unlinked) Keep(link.Target)                          {}
func (unlinked) Drop(link.Key)                             {}
func (unlinked) Invite(context.Context, link.Target) error { return nil }
func (unlinked) Stats(link.Key) (link.Stats, bool)         { return link.Stats{}, false }
func (unlinked) LaneBytes(link.Key) link.Stats             { return link.Stats{} }

type quiet struct{}

func (quiet) Publish(context.Context, nodes.Changed) {}

type unwatched struct{}

func (unwatched) Publish(context.Context, nodes.Traffic) {}
func (unwatched) Listening() bool                        { return false }
