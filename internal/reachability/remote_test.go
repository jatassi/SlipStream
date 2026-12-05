package reachability_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"reflect"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"google.golang.org/protobuf/proto"

	"github.com/jatassi/slipstream/internal/health"
	"github.com/jatassi/slipstream/internal/netmodel"
	"github.com/jatassi/slipstream/internal/nodes"
	"github.com/jatassi/slipstream/internal/providers/plextv"
	"github.com/jatassi/slipstream/internal/reachability"
	"github.com/jatassi/slipstream/internal/reachability/judge"
	"github.com/jatassi/slipstream/internal/reachability/judge/judgetest"
	"github.com/jatassi/slipstream/internal/reachability/reachabilitytest"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/setting"
	"github.com/jatassi/slipstream/internal/storage"
)

// wantPlex wants the Plex on runsOn at b's public address and waits for
// its first check.
func wantPlex(t *testing.T, w *reachabilitytest.World, b *judgetest.B, runsOn role.NodeID) reachability.Exposure {
	t.Helper()
	id := plex(t, w, "Plex", runsOn)
	synctest.Wait()
	e, err := w.Reach.Want(t.Context(), w.Admin, reachability.Wanted{Kind: judge.MediaServer, Server: id, Public: b.Facts().Exposure.Public.String()})
	if err != nil {
		t.Fatal(err)
	}
	synctest.Wait()
	return e.Exposure
}

func sent(calls []reachabilitytest.Call, node role.NodeID, method string) int {
	n := 0
	for _, c := range calls {
		if c.Node == node && c.Method == method {
			n++
		}
	}
	return n
}

// stamp makes node's Read answers claim at as their observed time.
func stamp(node role.NodeID, at time.Time) func(*reachabilitytest.World) {
	return func(w *reachabilitytest.World) {
		w.Site(node, func(s *reachabilitytest.Site) { s.Stamp = &at })
	}
}

// unwatched makes node's Read answer as before it follows its watch
// intent: interfaces alone, with no STUN answer.
func unwatched(node role.NodeID) func(*reachabilitytest.World) {
	return func(w *reachabilitytest.World) {
		w.Site(node, func(s *reachabilitytest.Site) { s.Facts.STUN, s.Facts.Watched = nil, false })
	}
}

func runNow(t *testing.T, w *reachabilitytest.World) {
	t.Helper()
	if _, err := w.Reach.RunNow(t.Context(), storage.NewUUID(), nil); err != nil {
		t.Fatal(err)
	}
	synctest.Wait()
}

func TestAUnitJudgesTheRouteFromTheNodesThatMayTestIt(t *testing.T) {
	for _, c := range []struct {
		name     string
		shape    func() *judgetest.B
		play     func(*reachabilitytest.World)
		verdict  judge.Verdict
		tested   bool
		testedBy role.NodeID
		// never are Nodes no Dial may reach.
		never []role.NodeID
	}{
		{name: "Jackson's shape is tested from atlas", shape: judgetest.OwnProxy, verdict: judge.Reachable, tested: true, testedBy: judgetest.Atlas},
		{name: "an open home is tested from seedbox", shape: judgetest.Open, verdict: judge.Reachable, tested: true, testedBy: judgetest.Seedbox, never: []role.NodeID{judgetest.Atlas}},
		{name: "den at home never tests", shape: func() *judgetest.B { return judgetest.Open().Inside() }, verdict: judge.Reachable, tested: true, testedBy: judgetest.Seedbox, never: []role.NodeID{judgetest.Den}},
		{
			name: "den never tests before atlas's network is read", shape: func() *judgetest.B { return judgetest.Open().Inside() }, verdict: judge.Fixable,
			play:  unwatched(judgetest.Atlas),
			never: []role.NodeID{judgetest.Den},
		},
		{name: "a single machine stays untested", shape: judgetest.SingleMachine, verdict: judge.Fixable},
		{
			name: "an offline tester leaves it untested", shape: judgetest.Open, verdict: judge.Reachable,
			play:  func(w *reachabilitytest.World) { w.Away(judgetest.Seedbox, true) },
			never: []role.NodeID{judgetest.Seedbox},
		},
		{
			name: "a tester claiming no observed time isn't read", shape: judgetest.Open, verdict: judge.Reachable,
			play:  stamp(judgetest.Seedbox, time.Time{}),
			never: []role.NodeID{judgetest.Seedbox},
		},
		{
			name: "a port closed from outside fails, tested", shape: judgetest.Open, verdict: judge.Fixable, tested: true, testedBy: judgetest.Seedbox,
			play: func(w *reachabilitytest.World) {
				w.Site(judgetest.Seedbox, func(s *reachabilitytest.Site) { s.Player = judgetest.Closed })
			},
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				b := c.shape()
				w := world(t, b)
				if c.play != nil {
					c.play(w)
				}
				wantPlex(t, w, b, judgetest.Atlas)
				rt := w.Route(t, "Plex")
				if !rt.Judged || rt.Result.Verdict != c.verdict || rt.Result.Tested != c.tested || rt.TestedBy != c.testedBy {
					t.Fatalf("judged %v, verdict %v, tested %v by %s; want verdict %v, tested %v by %s",
						rt.Judged, rt.Result.Verdict, rt.Result.Tested, judgetest.Names[rt.TestedBy], c.verdict, c.tested, judgetest.Names[c.testedBy])
				}
				calls := w.Calls()
				for _, n := range c.never {
					if sent(calls, n, "Dial") > 0 {
						t.Fatalf("%s was asked to connect", judgetest.Names[n])
					}
				}
			})
		})
	}
}

func TestTheUIAndPortalIsProvedByItsEcho(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := judgetest.OpenUI()
		w := world(t, b)
		address(t, w, b.Facts().Exposure.Public.String())
		if _, err := w.Reach.Want(t.Context(), w.Admin, reachability.Wanted{Kind: judge.UIPortal}); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		rt := w.Route(t, "SlipStream UI and portal")
		if !rt.Judged || !rt.Result.Folded() || rt.TestedBy != judgetest.Seedbox {
			t.Fatalf("verdict %v, tested %v by %s, facts %v; want Reachable, tested by seedbox", rt.Result.Verdict, rt.Result.Tested, judgetest.Names[rt.TestedBy], judgetest.Shown(rt.Result))
		}
	})
}

func TestNothingWantedSendsNothing(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := world(t, judgetest.Open().Inside())
		plex(t, w, "Plex", judgetest.Atlas)
		synctest.Wait()
		w.Page(t)
		if calls := w.Calls(); len(calls) > 0 {
			t.Fatalf("sent %v", calls)
		}
		for _, n := range []role.NodeID{judgetest.Atlas, judgetest.Den, judgetest.Seedbox} {
			if w.Intent(t, n).GetWatch() {
				t.Fatalf("%s watches", judgetest.Names[n])
			}
		}
	})
}

// A Worker's Read answer that names another Node changes only its own
// row (T2).
func TestAWorkerChangesOnlyItsOwnRow(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := judgetest.Open().Inside()
		w := world(t, b)
		w.Site(judgetest.Seedbox, func(s *reachabilitytest.Site) { s.Claims = judgetest.Den })
		wantPlex(t, w, b, judgetest.Atlas)
		w.Away(judgetest.Den, true)
		w.Away(judgetest.Seedbox, true)
		for n, local := range map[role.NodeID]netip.Addr{judgetest.Den: netip.MustParseAddr("192.168.1.30"), judgetest.Seedbox: judgetest.SeedboxIP} {
			nn, err := w.Reach.NodeNetwork(t.Context(), w.Admin, n)
			if err != nil {
				t.Fatal(err)
			}
			if nn.Now || nn.Facts.Egress.Local != local {
				t.Fatalf("%s's stored egress is %v, want %v", judgetest.Names[n], nn.Facts.Egress.Local, local)
			}
		}
	})
}

func TestAnOfflineOriginIsCheckedOnItsReturn(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := judgetest.Open().Inside()
		w := world(t, b)
		w.Away(judgetest.Den, true)
		wantPlex(t, w, b, judgetest.Den)
		if rt := w.Route(t, "Plex"); rt.Judged {
			t.Fatal("judged while its origin is away")
		}
		w.Away(judgetest.Den, false)
		synctest.Wait()
		if rt := w.Route(t, "Plex"); !rt.Judged || rt.Origin != judgetest.Den {
			t.Fatalf("judged %v from %s, want judged from den", rt.Judged, judgetest.Names[rt.Origin])
		}
		w.Away(judgetest.Den, true)
		if rt := w.Route(t, "Plex"); !rt.Away {
			t.Fatal("the route doesn't show its origin away")
		}
	})
}

// A confirmed network change reruns the Node's routes at once; another
// inside the watch interval waits for its end and shows address-churn.
func TestANetworkChangeRerunsOncePerWatchInterval(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := judgetest.Open()
		w := world(t, b)
		wantPlex(t, w, b, judgetest.Atlas)
		w.Calls()
		w.Summarized(judgetest.Atlas, "a")
		synctest.Wait()
		if n := sent(w.Calls(), judgetest.Atlas, "Read"); n != 1 {
			t.Fatalf("the first change read atlas %d times, want 1", n)
		}
		w.Summarized(judgetest.Atlas, "b")
		w.Summarized(judgetest.Atlas, "c")
		synctest.Wait()
		if n := sent(w.Calls(), judgetest.Atlas, "Read"); n != 0 {
			t.Fatalf("a change inside the interval read atlas %d times, want 0", n)
		}
		time.Sleep(reachability.WatchEvery.Default)
		synctest.Wait()
		if n := sent(w.Calls(), judgetest.Atlas, "Read"); n != 1 {
			t.Fatalf("the interval's end read atlas %d times, want 1", n)
		}
		if shown := judgetest.Shown(w.Route(t, "Plex").Result); !slices.Contains(shown, judge.FactAddressChurn) {
			t.Fatalf("shown %v, want %s", shown, judge.FactAddressChurn)
		}
	})
}

// A Node's unwatched first facts, its first watched summary 67 s later
// and the same summary again are no churn: only a watched revision that
// changes counts.
func TestAFirstSummaryAndItsRepeatAreNoChurn(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := judgetest.Open()
		w := world(t, b)
		wantPlex(t, w, b, judgetest.Atlas)
		w.Calls()
		w.Summarized(judgetest.Atlas, "")
		time.Sleep(67 * time.Second)
		w.Summarized(judgetest.Atlas, "a")
		synctest.Wait()
		if n := sent(w.Calls(), judgetest.Atlas, "Read"); n != 2 {
			t.Fatalf("the first facts and the first watched summary read atlas %d times, want 2", n)
		}
		w.Summarized(judgetest.Atlas, "a")
		time.Sleep(reachability.WatchEvery.Default)
		synctest.Wait()
		if n := sent(w.Calls(), judgetest.Atlas, "Read"); n != 0 {
			t.Fatalf("the same summary again read atlas %d times, want 0", n)
		}
		if shown := judgetest.Shown(w.Route(t, "Plex").Result); slices.Contains(shown, judge.FactAddressChurn) {
			t.Fatalf("shown %v, want no %s", shown, judge.FactAddressChurn)
		}
	})
}

// A temporary address's rotation changes nothing the Controller sends
// atlas: its pinholes and the addresses its Direct IPv6 route dials stay as
// they were, so atlas has no new pass to run.
func TestATemporaryAddressChangeRerunsNothing(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		flagged := func(temporary string) *judgetest.B {
			return judgetest.IPv6().V6(temporary+"/64").Flags("2001:db8:1::20", netmodel.No, netmodel.No).Flags(temporary, netmodel.Yes, netmodel.No)
		}
		b := flagged("2001:db8:1::abcd")
		w := world(t, b)
		wantPlex(t, w, b, judgetest.Atlas)
		if err := w.Reach.NodePanel(judgetest.Atlas).Apply(t.Context(), setting.Patch{reachability.MapPorts.Key: json.RawMessage("true")}); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		before := w.Intent(t, judgetest.Atlas)
		if got := before.GetNamed6(); len(got) != 1 || !bytes.Equal(got[0], judgetest.AtlasV6.AsSlice()) {
			t.Fatalf("atlas is named %v, want %v", got, judgetest.AtlasV6)
		}
		w.Site(judgetest.Atlas, func(s *reachabilitytest.Site) { s.Facts = flagged("2001:db8:1::beef").Facts().Nodes[judgetest.Atlas] })
		time.Sleep(time.Second)
		runNow(t, w)
		if after := w.Intent(t, judgetest.Atlas); !proto.Equal(before, after) {
			t.Errorf("atlas's intent moved from %v to %v", before, after)
		}
	})
}

// After a Worker restart its facts carry no previous address, and the
// Controller's stored one still finds an A that names the old one.
func TestAStaleAOutlivesAWorkerRestart(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := judgetest.Open()
		w := world(t, b)
		wantPlex(t, w, b, judgetest.Atlas)
		moved := netip.MustParseAddr("203.0.113.50")
		w.Site(judgetest.Atlas, func(s *reachabilitytest.Site) {
			s.Facts.Interfaces[0].Addrs[0].Prefix = netip.PrefixFrom(moved, 24)
			s.Facts.Egress.Local = moved
			for i := range s.Facts.STUN {
				s.Facts.STUN[i].Mapped = netip.AddrPortFrom(moved, s.Facts.STUN[i].Mapped.Port())
			}
			s.Facts.Previous4 = netip.Addr{}
		})
		runNow(t, w)
		if fix := w.Route(t, "Plex").Result.Fix(); fix == nil || fix.ID != judge.FixStaleA || fix.Params.Addr != judgetest.HomeWAN {
			t.Fatalf("fix %+v, want %s naming %v", fix, judge.FixStaleA, judgetest.HomeWAN)
		}
	})
}

func items(t *testing.T, w *reachabilitytest.World) health.Answer {
	t.Helper()
	a, err := w.Reach.HealthSource().Answer(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	return a
}

// Health warns once a route has failed for Warn in Health after, holds it
// unsure while the origin is away, and clears on a pass and on removal.
func TestHealthFollowsAFailingRoute(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := judgetest.Open().Inside()
		w := world(t, b)
		closed := func(s *reachabilitytest.Site) { s.Player = judgetest.Closed }
		w.Site(judgetest.Seedbox, closed)
		e := wantPlex(t, w, b, judgetest.Den)
		failing := time.Now()
		if a := items(t, w); len(a.Items) != 0 || !a.Next.Equal(failing.Add(reachability.WarnAfter.Default)) {
			t.Fatalf("items %v due %v, want none until %v", a.Items, a.Next, failing.Add(reachability.WarnAfter.Default))
		}
		time.Sleep(reachability.WarnAfter.Default)
		if a := items(t, w); len(a.Items) != 1 || a.Items[0].Level != health.Warn {
			t.Fatalf("items %v, want one warning", a.Items)
		}
		w.Away(judgetest.Den, true)
		if a := items(t, w); len(a.Items) != 0 || len(a.Unsure) != 1 {
			t.Fatalf("items %v unsure %v, want one unsure while den is away", a.Items, a.Unsure)
		}
		w.Away(judgetest.Den, false)
		w.Site(judgetest.Seedbox, func(s *reachabilitytest.Site) { s.Player = judgetest.Passed })
		runNow(t, w)
		if a := items(t, w); len(a.Items)+len(a.Unsure) != 0 || !a.Next.IsZero() {
			t.Fatalf("items %v unsure %v due %v after a pass, want none", a.Items, a.Unsure, a.Next)
		}
		w.Site(judgetest.Seedbox, closed)
		runNow(t, w)
		time.Sleep(reachability.WarnAfter.Default)
		if err := w.Reach.Unwant(t.Context(), w.Admin, e.ID); err != nil {
			t.Fatal(err)
		}
		if a := items(t, w); len(a.Items) != 0 {
			t.Fatalf("items %v after the Exposure's removal, want none", a.Items)
		}
	})
}

func TestRemovalsForgetWhatTheyTook(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := judgetest.Open().Inside()
		w := world(t, b)
		id := plex(t, w, "Plex", judgetest.Atlas)
		synctest.Wait()
		if _, err := w.Reach.Want(t.Context(), w.Admin, reachability.Wanted{Kind: judge.MediaServer, Server: id, Public: b.Facts().Exposure.Public.String()}); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		if n := count(t, w, "reachability_node"); n != 3 {
			t.Fatalf("%d Node rows, want 3", n)
		}
		removeNode(t, w, judgetest.Den)
		synctest.Wait()
		if n := count(t, w, "reachability_node WHERE node_id = ?", judgetest.Den); n != 0 {
			t.Fatal("den's row outlived its removal")
		}
		removeServer(t, w, id)
		synctest.Wait()
		if p := w.Page(t); !p.NothingWanted() || count(t, w, "reachability_result") != 0 {
			t.Fatalf("routes %v after the Media Server's removal, want none", p.Routes)
		}
		if w.Intent(t, judgetest.Atlas).GetWatch() {
			t.Fatal("atlas still watches with nothing wanted")
		}
	})
}

// Twenty Exposures over every Node of a shape are judged inside one
// unit's bound, on the real clock.
func TestManyRoutesAreJudgedInsideTheUnitBound(t *testing.T) {
	if testing.Short() {
		t.Skip("the scale test runs without -short")
	}
	b := judgetest.PairedProxy().Inside().Outside()
	w := world(t, b)
	for i := range 20 {
		id := plex(t, w, fmt.Sprintf("Plex %d", i), judgetest.Atlas)
		if _, err := w.Reach.Want(t.Context(), w.Admin, reachability.Wanted{Kind: judge.MediaServer, Server: id, Public: fmt.Sprintf("https://plex%d.example.org", i)}); err != nil {
			t.Fatal(err)
		}
	}
	start := time.Now()
	for bound := start.Add(reachability.DefaultTimings().Unit); ; {
		judged := 0
		for _, rt := range w.Page(t).Routes {
			if rt.Judged {
				judged++
			}
		}
		if judged == 20 {
			t.Logf("20 routes judged in %v", time.Since(start))
			return
		}
		if time.Now().After(bound) {
			t.Fatalf("%d of 20 routes judged after %v", judged, reachability.DefaultTimings().Unit)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// With "Open router ports automatically" on, the origin's intent maps the
// forward each Direct route needs, unless the route goes through a proxy
// or the origin only stands in for a Media Server on no Node. Turning it on checks the origin's routes again.
func TestTheIntentMapsWhatADirectRouteNeeds(t *testing.T) {
	for _, c := range []struct {
		name   string
		shape  func() *judgetest.B
		runsOn role.NodeID
		off    bool
		want   []string
	}{
		{name: "a Direct route", shape: judgetest.Mappable, runsOn: judgetest.Atlas, want: []string{"32400>32400"}},
		{name: "the setting off", shape: judgetest.Mappable, runsOn: judgetest.Atlas, off: true},
		{name: "a route through a proxy", shape: judgetest.PairedProxy, runsOn: judgetest.Atlas},
		{name: "a Media Server on no Node", shape: judgetest.Mappable},
	} {
		t.Run(c.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				b := c.shape()
				w := world(t, b)
				wantPlex(t, w, b, c.runsOn)
				w.Calls()
				on := map[bool]string{false: "true", true: "false"}[c.off]
				if err := w.Reach.NodePanel(judgetest.Atlas).Apply(t.Context(), setting.Patch{reachability.MapPorts.Key: json.RawMessage(on)}); err != nil {
					t.Fatal(err)
				}
				synctest.Wait()
				var got []string
				for _, m := range w.Intent(t, judgetest.Atlas).GetMap() {
					got = append(got, fmt.Sprintf("%d>%d", m.GetExternal(), m.GetInternal()))
				}
				if !slices.Equal(got, c.want) {
					t.Errorf("atlas maps %v, want %v", got, c.want)
				}
				if sent(w.Calls(), judgetest.Atlas, "Read") == 0 {
					t.Error("the setting's change didn't check atlas's routes again")
				}
			})
		})
	}
}

// With "Open router ports automatically" on, atlas's intent asks a pinhole
// for each address its Direct IPv6 route dials; once atlas reports it
// granted, origin.pinhole passes, and the want leaves when the route no
// longer dials atlas.
func TestTheIntentOpensWhatADirectIPv6RouteNeeds(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := judgetest.IPv6().PCP6()
		w := world(t, b)
		wantPlex(t, w, b, judgetest.Atlas)
		if err := w.Reach.NodePanel(judgetest.Atlas).Apply(t.Context(), setting.Patch{reachability.MapPorts.Key: json.RawMessage("true")}); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		pinholes := func() []string {
			var out []string
			for _, m := range w.Intent(t, judgetest.Atlas).GetMap() {
				if a, _ := netip.AddrFromSlice(m.GetAddr()); a.Is6() {
					out = append(out, fmt.Sprintf("%v %d>%d", a, m.GetExternal(), m.GetInternal()))
				}
			}
			return out
		}
		if got, want := pinholes(), []string{"2001:db8:1::20 32400>32400"}; !slices.Equal(got, want) {
			t.Fatalf("atlas opens %v, want %v", got, want)
		}
		w.Site(judgetest.Atlas, func(s *reachabilitytest.Site) {
			s.Facts = b.Pinhole("2001:db8:1::20", 32400).Facts().Nodes[judgetest.Atlas]
		})
		runNow(t, w)
		v6 := netmodel.IPv6
		if c := w.Route(t, "Plex").Result.Check(judge.CheckRef{ID: judge.CheckOriginPinhole, Family: &v6}); c.Result != judge.Passes {
			t.Fatalf("origin.pinhole reads %+v with the pinhole live, want it passing", c)
		}
		for _, n := range []role.NodeID{judgetest.Atlas, judgetest.Seedbox} {
			w.Site(n, func(s *reachabilitytest.Site) { s.AAAA = nil })
		}
		runNow(t, w)
		if got := pinholes(); len(got) != 0 {
			t.Errorf("atlas still opens %v with no AAAA naming it", got)
		}
	})
}

// A result stored by the Version before S60 (IPv6 direct reach) reads as
// not judged, and its forward still reaches the origin's intent before any
// rerun.
func TestAVersionBumpKeepsTheRoutersPorts(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := judgetest.Mappable()
		w := world(t, b)
		e := wantPlex(t, w, b, judgetest.Atlas)
		if err := w.Reach.NodePanel(judgetest.Atlas).Apply(t.Context(), setting.Patch{reachability.MapPorts.Key: json.RawMessage("true")}); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		exec(t, w, "UPDATE reachability_result SET judged = ? WHERE exposure_id = ?",
			`{"V":3,"Verdict":1,"Tested":false,"Forward":{"External":32400,"Internal":32400}}`, e.ID)
		var got []string
		for _, m := range w.Intent(t, judgetest.Atlas).GetMap() {
			got = append(got, fmt.Sprintf("%v %d>%d", m.GetFamily(), m.GetExternal(), m.GetInternal()))
		}
		if want := []string{"FAMILY_IPV4 32400>32400"}; !slices.Equal(got, want) {
			t.Errorf("atlas maps %v, want %v", got, want)
		}
	})
}

// A Stable IPv6 address inside the home is accepted only while atlas's
// router translates it by NPTv6, and then reaches atlas's intent.
func TestAULAPinNeedsNPTv6(t *testing.T) {
	ula := netip.MustParseAddr("fd00:1::20")
	for _, c := range []struct {
		name  string
		shape func() *judgetest.B
		pin   bool
	}{
		{"under NPTv6", func() *judgetest.B { return judgetest.IPv6().STUN6("fd00:1::20", "2001:db8:5::20", 50000) }, true},
		{"with no translation", judgetest.IPv6, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				b := c.shape().V6("fd00:1::20/64").Flags("fd00:1::20", netmodel.No, netmodel.No)
				w := world(t, b)
				wantPlex(t, w, b, judgetest.Atlas)
				err := w.Reach.NodePanel(judgetest.Atlas).Apply(t.Context(), setting.Patch{reachability.StableIPv6.Key: json.RawMessage(`"fd00:1::20"`)})
				var refused *setting.RangeError
				if errors.As(err, &refused) == c.pin {
					t.Fatalf("pinning %v answered %v, want accepted %t", ula, err, c.pin)
				}
				pinned, _ := netip.AddrFromSlice(w.Intent(t, judgetest.Atlas).GetStableIpv6())
				if pinned == ula != c.pin {
					t.Errorf("atlas's intent pins %v, want pinned %t", pinned, c.pin)
				}
			})
		})
	}
}

// A Relay Node whose OS reads no address flags picks no IPv6 address, and
// still gives Plex its Global IPv6 one.
func TestARelayWithUnknownFlagsKeepsItsIPv6Address(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w, e := relayedPlex(t)
		w.Site(judgetest.RelayFra, func(s *reachabilitytest.Site) {
			s.Facts.Interfaces = slices.Clone(s.Facts.Interfaces)
			for i := range s.Facts.Interfaces {
				as := slices.Clone(s.Facts.Interfaces[i].Addrs)
				for j := range as {
					as[j].Temporary, as[j].Deprecated = netmodel.Unknown, netmodel.Unknown
				}
				s.Facts.Interfaces[i].Addrs = as
			}
			s.Facts.Pick6 = netip.Addr{}
		})
		w.PlexCalls()
		time.Sleep(time.Second)
		runNow(t, w)
		nodes.ChangedEvent.Bind(w.Hub).Publish(t.Context(), nodes.Changed{})
		synctest.Wait()
		want := []string{judgetest.RelayPlexURL, judgetest.RelayPlexURL6}
		calls := w.PlexCalls()
		if len(calls) == 0 || slices.ContainsFunc(calls, func(c reachabilitytest.PlexCall) bool { return c.Server != e.Server || !slices.Equal(c.Want, want) }) {
			t.Fatalf("Plex was given %v, want %v", calls, want)
		}
	})
}

// conn is plex.tv's listing of a custom URL at a on Plex's port.
func conn(a netip.Addr) plextv.Connection {
	ap := netip.AddrPortFrom(a, 32400)
	return plextv.Connection{URI: &url.URL{Scheme: "https", Host: ap.String()}, Protocol: "https", Address: a.String(), Port: 32400, IPv6: a.Is6()}
}

// relayed wants b's Exposure through relay-fra, with the certificate valid
// for the UI and portal, and checks it again once relay-fra forwards it.
func relayed(t *testing.T, w *reachabilitytest.World, b *judgetest.B) judge.ExposureID {
	t.Helper()
	f := b.Facts()
	w.Relays(judgetest.RelayFra)
	var e reachability.Exposure
	switch f.Exposure.Kind {
	case judge.NamedPort:
		e.ID = f.Exposure.ID
		p := f.Exposure.Port
		exec(t, w, `INSERT INTO reachability_exposure (id, kind, wanted_at, relayed, transport, public_port, target_node_id, local_addr)
			VALUES (?, 'named-port', 1, 1, ?, ?, ?, ?)`, e.ID, map[judge.Transport]string{judge.TCP: "tcp", judge.UDP: "udp"}[p.Transport], p.Public, p.Target, p.Local)
	case judge.UIPortal:
		w.Cert(f.Exposure.Public.Hostname(), true)
		address(t, w, f.Exposure.Public.String())
		named, err := w.Reach.Want(t.Context(), w.Admin, reachability.Wanted{Kind: judge.UIPortal})
		if err != nil {
			t.Fatal(err)
		}
		e = named.Exposure
	case judge.MediaServer:
		e = wantPlex(t, w, b, judgetest.Atlas)
	}
	exec(t, w, "UPDATE reachability_exposure SET relayed = 1 WHERE id = ?", e.ID)
	w.RelayUp(judgetest.RelayFra, e.ID)
	runNow(t, w)
	return e.ID
}

// stored is id's stored result.
func stored(t *testing.T, w *reachabilitytest.World, id judge.ExposureID) (judge.Judged, bool) {
	t.Helper()
	var raw string
	err := w.Lib.QueryRowContext(t.Context(), "SELECT judged FROM reachability_result WHERE exposure_id = ?", id).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return judge.Judged{}, false
	}
	if err != nil {
		t.Fatal(err)
	}
	j, err := judge.Decode([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	return j, true
}

func TestARelayedRouteIsJudgedThroughTheRelay(t *testing.T) {
	home6 := netip.MustParseAddr("2001:db8:1::20")
	for _, c := range []struct {
		name  string
		shape func() *judgetest.B
		play  func(*reachabilitytest.World)
		// away is a Node that goes away after the first check.
		away role.NodeID
		// fix is the deciding fix, empty for a folded route.
		fix judge.FixID
	}{
		{
			name: "a relayed route stays judged with a Node away", shape: func() *judgetest.B { return judgetest.RelayedUI().Inside() },
			away: judgetest.Den,
		},
		{
			name: "a relayed UI and portal reads Reachable through a tester", shape: judgetest.RelayedUI,
		},
		{
			name: "the relay's own connection failing reads connection.leg", shape: judgetest.RelayedUI,
			play: func(w *reachabilitytest.World) {
				w.Site(judgetest.RelayFra, func(s *reachabilitytest.Site) { s.Player = judgetest.Closed })
			},
			fix: judge.FixConnectionLeg,
		},
		{
			name: "a published home IPv6 that connects reads dns.bypass6", shape: judgetest.RelayedPlex,
			play: func(w *reachabilitytest.World) {
				w.Published(conn(judgetest.RelayIP), conn(home6))
			},
			fix: judge.FixBypass6,
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				b := c.shape()
				w := world(t, b)
				if c.play != nil {
					c.play(w)
				}
				id := relayed(t, w, b)
				if !c.away.IsZero() {
					w.Away(c.away, true)
					runNow(t, w)
				}
				j, judged := stored(t, w, id)
				var fix judge.FixID
				if f := j.Fix(); f != nil {
					fix = f.ID
				}
				if !judged || fix != c.fix || j.Folded() != (c.fix == "") {
					t.Fatalf("judged %v, folded %v, fix %q; want fix %q", judged, j.Folded(), fix, c.fix)
				}
			})
		})
	}
}

// The Address goes to the Node its A names on the UI and portal's route:
// relay-fra while it is relayed there, atlas once the A names home.
func TestTheAddressGoesWhereItsRouteWent(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := judgetest.RelayedUI()
		w := world(t, b)
		e := relayed(t, w, b)
		at := func() role.NodeID {
			t.Helper()
			var node role.NodeID
			err := w.Lib.Read(t.Context(), func(ctx context.Context, rd storage.Reader[storage.Library]) error {
				addr, at, ok, err := w.Reach.AddressAt(ctx, rd)
				if err == nil && (!ok || addr != "https://slipstream.example.com") {
					t.Fatalf("AddressAt = %q, %v; want the Address", addr, ok)
				}
				node = at
				return err
			})
			if err != nil {
				t.Fatal(err)
			}
			return node
		}
		if got := at(); got != judgetest.RelayFra {
			t.Fatalf("the relayed Address goes to %s, want relay-fra", judgetest.Names[got])
		}
		exec(t, w, "UPDATE reachability_exposure SET relayed = 0 WHERE id = ?", e)
		for _, n := range []role.NodeID{judgetest.Atlas, judgetest.Seedbox, judgetest.RelayFra} {
			w.Site(n, func(s *reachabilitytest.Site) { s.A, s.AAAA = []netip.Addr{judgetest.HomeWAN}, nil })
		}
		runNow(t, w)
		if got := at(); got != judgetest.Atlas {
			t.Fatalf("the Address goes to %s, want atlas", judgetest.Names[got])
		}
	})
}

// A move reads the new relay's names and plex.tv's listing as they stand.
func TestAMoveReadsWhatNamesTheNewRelay(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ui, pl := judgetest.RelayedUI(), judgetest.RelayedPlex()
		w := world(t, ui)
		relayed(t, w, ui)
		relayed(t, w, pl)
		names, err := w.Reach.RelayedNames(t.Context())
		if err != nil || !slices.Equal(names, []string{"slipstream.example.com"}) {
			t.Fatalf("relayed names %v, %v; want only the certificate's", names, err)
		}
		for _, c := range []struct {
			name    string
			answers []netip.Addr
			want    bool
		}{
			{"the relay's address alone", []netip.Addr{judgetest.RelayIP}, true},
			{"an old address beside it", []netip.Addr{judgetest.RelayIP, judgetest.HomeWAN}, false},
		} {
			w.Site(judgetest.RelayFra, func(s *reachabilitytest.Site) { s.A, s.AAAA = c.answers, nil })
			if only, err := w.Reach.NamesOnly(t.Context(), judgetest.RelayFra, names); err != nil || only != c.want {
				t.Errorf("%s: names only the relay %v, %v; want %v", c.name, only, err, c.want)
			}
		}
		for _, c := range []struct {
			name   string
			listed []plextv.Connection
			want   bool
		}{
			{"plex.tv lists no relay URL", nil, false},
			{"plex.tv lists the relay's URL", []plextv.Connection{conn(judgetest.RelayIP)}, true},
		} {
			w.Published(c.listed...)
			runNow(t, w)
			if listed, err := w.Reach.PlexListsNew(t.Context(), judgetest.RelayFra); err != nil || listed != c.want {
				t.Errorf("%s: plex.tv lists relay-fra %v, %v; want %v", c.name, listed, err, c.want)
			}
		}
	})
}

// The certificate's name gate reads the relay's standing, its 443
// listener, the forward and its own lookup of the name.
func TestTheCertificateRouteReadsTheRelay(t *testing.T) {
	for _, c := range []struct {
		name string
		play func(*reachabilitytest.World)
		want judge.RouteCheck
	}{
		{name: "a relay that forwards the name", want: judge.RouteCheck{Assigned: true, Standing: judge.RelayInStep, Listening: true, Forward: true,
			Name: judge.NameCheck{Verdict: judge.NamesOnlyRelay}}},
		{name: "a relay offline", play: func(w *reachabilitytest.World) { w.Away(judgetest.RelayFra, true) },
			want: judge.RouteCheck{Assigned: true, Standing: judge.RelayAway, Listening: true, Forward: true}},
		{name: "a relay that binds nothing", play: func(w *reachabilitytest.World) { w.RelayUp(judgetest.RelayFra) },
			want: judge.RouteCheck{Assigned: true, Standing: judge.RelayInStep, Forward: true, Name: judge.NameCheck{Verdict: judge.NamesOnlyRelay}}},
		{name: "no relay", play: func(w *reachabilitytest.World) { w.Relays() }},
	} {
		t.Run(c.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				b := judgetest.RelayedUI()
				w := world(t, b)
				e := relayed(t, w, b)
				if c.want.Forward {
					c.want.Exposure = e
				}
				w.Site(judgetest.RelayFra, func(s *reachabilitytest.Site) { s.A, s.AAAA = []netip.Addr{judgetest.RelayIP}, nil })
				if c.play != nil {
					c.play(w)
				}
				got, err := w.Reach.CertificateRoute(t.Context(), "slipstream.example.com", "letsencrypt.org")
				got.Name.Want = judge.RelayAddrs{}
				if err != nil || !reflect.DeepEqual(got, c.want) {
					t.Fatalf("got %+v, %v; want %+v", got, err, c.want)
				}
			})
		})
	}
}
