package reachability_test

import (
	"context"
	"errors"
	"net/netip"
	"slices"
	"testing"
	"testing/synctest"

	"github.com/jatassi/slipstream/internal/nodes"
	"github.com/jatassi/slipstream/internal/nodes/nodestest"
	netv1 "github.com/jatassi/slipstream/internal/pb/slipstream/network/v1"
	"github.com/jatassi/slipstream/internal/reachability"
	"github.com/jatassi/slipstream/internal/reachability/judge"
	"github.com/jatassi/slipstream/internal/reachability/judge/judgetest"
	"github.com/jatassi/slipstream/internal/reachability/reachabilitytest"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/storage"
)

// relayLink is relay-fra's link address.
var relayLink = netip.AddrPortFrom(judgetest.RelayIP, 8485)

// pairRelay pairs relay-fra at relayLink and gives it Relaying.
func pairRelay(t *testing.T, w *reachabilitytest.World) {
	t.Helper()
	err := w.Lib.Write(t.Context(), func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		if err := nodestest.Insert(ctx, tx, judgetest.RelayFra, judgetest.Names[judgetest.RelayFra]); err != nil {
			return err
		}
		return nodestest.Address(ctx, tx, judgetest.RelayFra, 0, relayLink.String())
	})
	if err != nil {
		t.Fatal(err)
	}
	w.Relays(judgetest.RelayFra)
}

// relayedPlex is remote-relay with relay-fra paired and Plex wanted
// through it, its first check done.
func relayedPlex(t *testing.T) (*reachabilitytest.World, reachability.Exposure) {
	t.Helper()
	b := judgetest.RelayedPlex()
	w := world(t, b)
	synctest.Wait()
	pairRelay(t, w)
	e := wantPlex(t, w, b, judgetest.Atlas)
	if _, err := w.Reach.SetRelayed(t.Context(), w.Admin, e.ID, true); err != nil {
		t.Fatal(err)
	}
	synctest.Wait()
	return w, e
}

func TestARelayedRouteIsATargetOfItsNodesIntent(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w, e := relayedPlex(t)
		atlas := w.Intent(t, judgetest.Atlas)
		want := []*netv1.Target{{ForwardId: e.ID.Bytes(), Transport: netv1.Transport_TRANSPORT_TCP, Local: "192.168.1.20:32400"}}
		if got := atlas.GetTargets(); len(got) != 1 || !slices.Equal(got[0].GetForwardId(), want[0].GetForwardId()) ||
			got[0].GetTransport() != want[0].GetTransport() || got[0].GetLocal() != want[0].GetLocal() {
			t.Fatalf("atlas's targets are %v, want %v", got, want)
		}
		relay := w.Intent(t, judgetest.RelayFra).GetRelay()
		if !slices.ContainsFunc(relay.GetAddresses(), func(a *netv1.Endpoint) bool {
			ip, _ := netip.AddrFromSlice(a.GetIp())
			return netip.AddrPortFrom(ip, uint16(a.GetPort())) == relayLink //nolint:gosec // G115: a port fits
		}) || len(relay.GetKey()) != 32 {
			t.Fatalf("the intent names relay-fra as %v, want its key and %v", relay, relayLink)
		}
		if got := w.Intent(t, judgetest.RelayFra).GetTargets(); len(got) != 0 {
			t.Fatalf("relay-fra is the target of %v", got)
		}
		if _, err := w.Reach.SetRelayed(t.Context(), w.Admin, e.ID, false); err != nil {
			t.Fatal(err)
		}
		if got := w.Intent(t, judgetest.Atlas).GetTargets(); len(got) != 0 {
			t.Fatalf("atlas is still the target of %v once Plex goes direct", got)
		}
		w.Relays()
		if in := w.Intent(t, judgetest.Atlas); in.GetRelay() != nil {
			t.Fatalf("atlas's intent names a relay with no Node having Relaying: %v", in.GetRelay())
		}
	})
}

func TestASaveThroughTheRelayIsRefusedWhenItsPortIsTaken(t *testing.T) {
	for _, c := range []struct {
		name    string
		noRelay bool
		port    judge.PortSpec
		refused func(error) bool
	}{
		{"no Node has Relaying", true, judge.PortSpec{Transport: judge.TCP, Public: 2456}, is(reachability.ErrRelayNotAssigned)},
		{"the relay's link port", false, judge.PortSpec{Transport: judge.TCP, Public: 8485}, taken(judge.CollidesLinkPort, "")},
		{"the relay's web port", false, judge.PortSpec{Transport: judge.TCP, Public: 8484}, taken(judge.CollidesWebPort, "")},
		{"the UI and portal's port", false, judge.PortSpec{Transport: judge.TCP, Public: 443}, taken(judge.CollidesHTTPS, "")},
		{"Plex's port", false, judge.PortSpec{Transport: judge.TCP, Public: 32400}, taken(judge.CollidesForward, "Plex")},
		{"a Node that isn't paired", false, judge.PortSpec{Transport: judge.UDP, Public: 2456, Target: role.NodeID{UUID: storage.NewUUID()}}, is(reachability.ErrNodeNotFound)},
	} {
		t.Run(c.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				var w *reachabilitytest.World
				if c.noRelay {
					w = world(t, judgetest.RelayedPlex())
				} else {
					w, _ = relayedPlex(t)
				}
				p := c.port
				if p.Target.IsZero() {
					p.Target = judgetest.Atlas
				}
				p.Local = "127.0.0.1:2456"
				_, err := w.Reach.WantPort(t.Context(), w.Admin, p)
				if !c.refused(err) {
					t.Fatalf("saved with %v", err)
				}
				if n := count(t, w, "reachability_exposure WHERE kind = 'named-port'"); n != 0 {
					t.Fatalf("%d named ports stored", n)
				}
			})
		})
	}
}

func is(want error) func(error) bool { return func(err error) bool { return errors.Is(err, want) } }

func taken(kind judge.CollisionKind, with string) func(error) bool {
	return func(err error) bool {
		var c *reachability.CollisionError
		return errors.As(err, &c) && c.Kind == kind && c.With == with && c.Relay == "relay-fra"
	}
}

func TestARelayChangeChecksRoutesThroughItAgain(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w, e := relayedPlex(t)
		w.Calls()
		w.PlexCalls()
		roster := func() {
			nodes.ChangedEvent.Bind(w.Hub).Publish(t.Context(), nodes.Changed{})
			synctest.Wait()
		}
		roster()
		want := []string{judgetest.RelayPlexURL, judgetest.RelayPlexURL6}
		if calls := w.PlexCalls(); len(calls) != 1 || calls[0].Server != e.Server || !slices.Equal(calls[0].Want, want) {
			t.Fatalf("Plex was given %v, want %v", calls, want)
		}
		if sent(w.Calls(), judgetest.Atlas, "Read") == 0 {
			t.Fatal("Plex wasn't checked again once relay-fra had Relaying")
		}
		roster()
		if calls := w.Calls(); sent(calls, judgetest.Atlas, "Read") != 0 {
			t.Fatalf("checked again with nothing about relay-fra changed: %v", calls)
		}
		applied, err := w.Reach.SyncPlexURLs(t.Context(), e.ID)
		if err != nil || !slices.Equal(applied.Manual, want) {
			t.Fatalf("added %v by hand, %v; want %v", applied.Manual, err, want)
		}
		if rt := w.Route(t, "Plex"); rt.Public != judgetest.RelayPlexURL {
			t.Fatalf("Plex is published at %s, want %s", rt.Public, judgetest.RelayPlexURL)
		}
	})
}
