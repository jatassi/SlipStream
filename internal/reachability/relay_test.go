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

// pairRelay records relay-fra's link address and gives it Relaying.
func pairRelay(t *testing.T, w *reachabilitytest.World) {
	t.Helper()
	err := w.Lib.Write(t.Context(), func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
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
	w.RelayUp(judgetest.RelayFra, e.ID)
	if _, err := w.Reach.SetRelayed(t.Context(), w.Admin, e.ID, true); err != nil {
		t.Fatal(err)
	}
	synctest.Wait()
	return w, e
}

func TestARelayedRouteIsATargetOfItsNodesIntent(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w, e := relayedPlex(t)
		if got := w.Intent(t, judgetest.Atlas).GetTargets(); len(got) != 1 || !targets(got, e.ID, netv1.Transport_TRANSPORT_TCP, "192.168.1.20:32400") {
			t.Fatalf("atlas's targets are %v, want Plex's to 192.168.1.20:32400", got)
		}
		relay := w.Intent(t, judgetest.RelayFra).GetRelay()
		if !slices.Contains(endpoints(relay), relayLink) || len(relay.GetKey()) != 32 {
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

func endpoints(r *netv1.Relay) []netip.AddrPort {
	var out []netip.AddrPort
	for _, a := range r.GetAddresses() {
		ip, _ := netip.AddrFromSlice(a.GetIp())
		out = append(out, netip.AddrPortFrom(ip, uint16(a.GetPort()))) //nolint:gosec // G115: a port fits
	}
	return out
}

func TestANamedPortIsCheckedOnItsTarget(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w, e := relayedPlex(t)
		port, err := w.Reach.WantPort(t.Context(), w.Admin, judge.PortSpec{Transport: judge.UDP, Public: 2456, Target: judgetest.Atlas, Local: "127.0.0.1:2457"})
		if err != nil {
			t.Fatal(err)
		}
		w.RelayUp(judgetest.RelayFra, e.ID, port.ID)
		synctest.Wait()
		if got := w.Intent(t, judgetest.Atlas).GetTargets(); !targets(got, port.ID, netv1.Transport_TRANSPORT_UDP, "127.0.0.1:2457") {
			t.Fatalf("atlas's targets are %v, want the UDP port to 127.0.0.1:2457", got)
		}
		if rt := w.Route(t, "UDP port 2456"); !rt.Judged || rt.Origin != judgetest.Atlas {
			t.Fatalf("the named port judged %v from %s, want judged from atlas", rt.Judged, judgetest.Names[rt.Origin])
		}
	})
}

// targets is whether got lists id's forward with transport to local.
func targets(got []*netv1.Target, id judge.ExposureID, transport netv1.Transport, local string) bool {
	return slices.ContainsFunc(got, func(x *netv1.Target) bool {
		return slices.Equal(x.GetForwardId(), id.Bytes()) && x.GetTransport() == transport && x.GetLocal() == local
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
		w.Away(judgetest.RelayFra, true)
		roster()
		if sent(w.Calls(), judgetest.Atlas, "Read") == 0 {
			t.Fatal("Plex wasn't checked again once relay-fra went offline")
		}
		if calls := w.PlexCalls(); len(calls) != 0 {
			t.Fatalf("Plex was given %v while the same Node has Relaying", calls)
		}
		if a, err := w.Reach.HealthSource().Answer(t.Context()); err != nil || len(a.Unsure) != 1 || len(a.Items) != 0 {
			t.Fatalf("Health has %d unsure and %d items, %v; want Plex unsure while relay-fra is offline", len(a.Unsure), len(a.Items), err)
		}
		roster()
		if calls := w.Calls(); sent(calls, judgetest.Atlas, "Read") != 0 {
			t.Fatalf("checked again with nothing about relay-fra changed: %v", calls)
		}
		w.Away(judgetest.RelayFra, false)
		roster()
		applied, err := w.Reach.SyncPlexURLs(t.Context(), e.ID)
		if err != nil || !slices.Equal(applied.Manual, want) {
			t.Fatalf("added %v by hand, %v; want %v", applied.Manual, err, want)
		}
		if rt := w.Route(t, "Plex"); rt.Public != judgetest.RelayPlexURL {
			t.Fatalf("Plex is published at %s, want %s", rt.Public, judgetest.RelayPlexURL)
		}
	})
}

func TestTheRelaySetupReadsEachStep(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w, e := relayedPlex(t)
		const name = "slipstream.example.com"
		w.Cert(name, true)
		s, err := w.Reach.RelaySetup(t.Context(), w.Admin)
		if err != nil {
			t.Fatal(err)
		}
		want := []string{judgetest.RelayPlexURL, judgetest.RelayPlexURL6}
		switch {
		case s.Holder == nil || s.Holder.Node != judgetest.RelayFra || !s.Holder.InStep || s.Holder.Public4 != judgetest.RelayIP:
			t.Fatalf("the Relay Node reads %+v, want relay-fra online at %s", s.Holder, judgetest.RelayIP)
		case !slices.ContainsFunc(s.Candidates, func(c reachability.RelaySeat) bool { return c.Node == judgetest.RelayFra }):
			t.Fatalf("the candidates %v leave out relay-fra", s.Candidates)
		case len(s.Listeners) != 2:
			t.Fatalf("listeners %v, want Plex's on both families", s.Listeners)
		case len(s.Plex) != 1 || s.Plex[0].Exposure != e.ID || !slices.Equal(s.Plex[0].URLs, want) || s.Plex[0].Listed || !s.Writes:
			t.Fatalf("the Plex step reads %+v writes %v, want %v unlisted and written by SlipStream", s.Plex, s.Writes, want)
		case s.DNS == nil || s.DNS.Name != name || s.DNS.Failed:
			t.Fatalf("the DNS step reads %+v, want a lookup of %s", s.DNS, name)
		case s.Offer != "https://"+name:
			t.Fatalf("offers %q as the Address, want https://%s", s.Offer, name)
		}
		w.Relays()
		if s, err := w.Reach.RelaySetup(t.Context(), w.Admin); err != nil || s.Holder != nil || s.DNS != nil {
			t.Fatalf("with no Node having Relaying the dialog reads %+v, %v", s, err)
		}
	})
}

func TestRelayingPlexPublishesItAtTheRelay(t *testing.T) {
	for _, tc := range []struct {
		name string
		// unread is whether relay-fra is out of step until Plex is
		// relayed, so SlipStream relays Plex before it has read the
		// relay's address.
		unread bool
	}{
		{"relay's address read first", false},
		{"relay's address read after relaying", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				b := judgetest.RelayedPlex()
				w := world(t, b)
				synctest.Wait()
				w.Away(judgetest.RelayFra, tc.unread)
				pairRelay(t, w)
				id := plex(t, w, "Plex", judgetest.Atlas)
				synctest.Wait()
				e, err := w.Reach.Want(t.Context(), w.Admin, reachability.Wanted{Kind: judge.MediaServer, Server: id, Public: "http://203.0.113.50:32400"})
				if err != nil {
					t.Fatal(err)
				}
				synctest.Wait()
				w.RelayUp(judgetest.RelayFra, e.ID)
				if _, err := w.Reach.SetRelayed(t.Context(), w.Admin, e.ID, true); err != nil {
					t.Fatal(err)
				}
				synctest.Wait()
				w.Away(judgetest.RelayFra, false)
				if _, err := w.Reach.RunNow(t.Context(), storage.NewUUID(), nil); err != nil {
					t.Fatal(err)
				}
				synctest.Wait()
				if rt := w.Route(t, "Plex"); rt.Public != judgetest.RelayPlexURL {
					t.Fatalf("Plex is published at %s, want %s", rt.Public, judgetest.RelayPlexURL)
				}
			})
		})
	}
}

func TestNamingTheCertificateChecksTheRelayedUIAgain(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w, _ := relayedPlex(t)
		address(t, w, "https://slipstream.example.com")
		named, err := w.Reach.Want(t.Context(), w.Admin, reachability.Wanted{Kind: judge.UIPortal})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Reach.SetRelayed(t.Context(), w.Admin, named.ID, true); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		w.Calls()
		w.Cert("slipstream.example.com", false)
		synctest.Wait()
		if calls := w.Calls(); sent(calls, judgetest.Atlas, "Read") == 0 {
			t.Fatalf("the UI wasn't checked again once the certificate was named: %v", calls)
		}
		w.Cert("slipstream.example.com", true)
		synctest.Wait()
		if calls := w.Calls(); sent(calls, judgetest.Atlas, "Read") != 0 {
			t.Fatalf("checked again with the certificate's name unchanged: %v", calls)
		}
	})
}
