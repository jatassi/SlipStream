package judge_test

import (
	"errors"
	"fmt"
	"maps"
	"net/netip"
	"reflect"
	"slices"
	"testing"

	"github.com/jatassi/slipstream/internal/netmodel"
	"github.com/jatassi/slipstream/internal/reachability/judge"
	jt "github.com/jatassi/slipstream/internal/reachability/judge/judgetest"
	"github.com/jatassi/slipstream/internal/role"
)

func TestJudge(t *testing.T) {
	for _, r := range jt.Rows() {
		jt.Check(t, r)
		properties(t, r.Name, r.Facts)
	}
}

func FuzzJudge(f *testing.F) {
	for _, s := range jt.Seeds() {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, b []byte) {
		properties(t, "generated", jt.Gen(b))
	})
}

var localGuesses = []judge.CheckID{judge.CheckOriginBind, judge.CheckOriginFirewall, judge.CheckOriginClass, judge.CheckOriginClass6, judge.CheckOriginPinhole}

// properties are what holds for every Judged, whatever the facts.
func properties(t *testing.T, name string, f judge.Facts) {
	t.Helper()
	j := judge.Judge(f)
	decidingProps(t, name, j)
	checkProps(t, name, j)
	recordProps(t, name, j)
	switchedOffProps(t, name, f, j)
	mappingProps(t, name, f, j)
	cutOffProps(t, name, f, j)
	if j.Forward != nil && !slices.Contains(j.Offered, netmodel.IPv4) {
		t.Errorf("%s: wants an IPv4 forward with IPv4 not offered", name)
	}
	if f.Relay != nil {
		relayProps(t, name, f, j)
	}
	if again := judge.Judge(f); !reflect.DeepEqual(again, j) {
		t.Errorf("%s: Judge isn't stable", name)
	}
	if pl := judge.Place(f); !reflect.DeepEqual(pl, j.Placement) {
		t.Errorf("%s: Place = %+v; Judge placed %+v", name, pl, j.Placement)
	}
	b, err := judge.Encode(j)
	if err != nil {
		t.Fatalf("%s: Encode: %v", name, err)
	}
	if back, err := judge.Decode(b); err != nil || !reflect.DeepEqual(back, j) {
		t.Errorf("%s: Decode(Encode(j)) = %+v, %v", name, back, err)
	}
}

func decidingProps(t *testing.T, name string, j judge.Judged) {
	t.Helper()
	if (j.Deciding == nil) != (j.Verdict == judge.Reachable && j.Tested) {
		t.Errorf("%s: deciding %v with %v tested=%v", name, j.Deciding, j.Verdict, j.Tested)
	}
	if j.Deciding != nil {
		c := j.Check(*j.Deciding)
		if c.ID == "" || c.Points != j.Verdict || c.Fix == nil || j.Fix() != c.Fix {
			t.Errorf("%s: deciding %s points %v with fix %v; the verdict is %v", name, c.ID, c.Points, c.Fix, j.Verdict)
		}
	}
	if j.Failing() && (j.Check(*j.Deciding).Result != judge.Fails || j.Card() != judge.Warn && j.Card() != judge.Fail) {
		t.Errorf("%s: failing with card %v", name, j.Card())
	}
}

func checkProps(t *testing.T, name string, j judge.Judged) {
	t.Helper()
	oneFixPointsOneWay(t, name, j)
	for _, h := range j.Hops {
		for _, c := range h.Checks {
			if c.Family == nil {
				continue
			}
			if *c.Family != j.Required && c.Points > judge.Fixable {
				t.Errorf("%s: %v check %s points %v with %v required", name, *c.Family, c.ID, c.Points, j.Required)
			}
			if slices.Contains(localGuesses, c.ID) && !c.Fact && proven(j, *c.Family) {
				t.Errorf("%s: %s of a proven family isn't a fact", name, c.ID)
			}
		}
	}
}

// recordProps: no step offers removing a record of the required family;
// while IPv6 is required each IPv6 step says so, and with IPv4 required no
// step carries a record at all.
func recordProps(t *testing.T, name string, j judge.Judged) {
	t.Helper()
	for _, h := range j.Hops {
		for _, c := range h.Checks {
			if c.Fact || c.Fix == nil || c.Result != judge.Fails && c.Result != judge.NotTested {
				continue
			}
			p := c.Fix.Params
			required := c.Family != nil && *c.Family == j.Required
			switch {
			case required && (p.Drop != judge.Drop{} || c.Fix.ID == judge.FixDropRecord):
				t.Errorf("%s: %s of the required family offers removing its record", name, c.ID)
			case required && j.Required == netmodel.IPv6 && !p.KeepRecord:
				t.Errorf("%s: %s of required IPv6 may offer removing the AAAA", name, c.ID)
			case j.Required == netmodel.IPv4 && (p.Drop != judge.Drop{} || p.KeepRecord || c.Fix.ID == judge.FixDropRecord):
				t.Errorf("%s: %s carries a record with IPv4 required: %+v", name, c.ID, p)
			}
		}
	}
}

// switchedOffProps: Needs a relay never decides while turning IPv6 is
// enough off would read better.
func switchedOffProps(t *testing.T, name string, f judge.Facts, j judge.Judged) {
	t.Helper()
	if !f.Exposure.IPv6Enough || j.Verdict != judge.NeedsRelay {
		return
	}
	f.Exposure.IPv6Enough = false
	if off := judge.Judge(f); off.Verdict != judge.NeedsRelay {
		t.Errorf("%s: Needs a relay with IPv6 is enough on, %v with it off", name, off.Verdict)
	}
}

// mappingProps: an IPv4 mapping never passes origin.pinhole, and a pinhole
// never passes origin.class. Dropping the other family's mappings changes
// neither check.
func mappingProps(t *testing.T, name string, f judge.Facts, j judge.Judged) {
	t.Helper()
	for _, c := range []struct {
		check       judge.CheckID
		fam, others netmodel.Family
	}{{judge.CheckOriginPinhole, netmodel.IPv6, netmodel.IPv4}, {judge.CheckOriginClass, netmodel.IPv4, netmodel.IPv6}} {
		g := f
		g.Nodes = maps.Clone(f.Nodes)
		nf := g.Nodes[j.Origin]
		nf.Mappings = slices.DeleteFunc(slices.Clone(nf.Mappings), func(m netmodel.Mapping) bool { return m.Family == c.others })
		g.Nodes[j.Origin] = nf
		ref := judge.CheckRef{ID: c.check, Family: &c.fam}
		if got, want := judge.Judge(g).Check(ref), j.Check(ref); got.Result != want.Result || got.Fact != want.Fact {
			t.Errorf("%s: %s reads %v without %v mappings, %v with them", name, c.check, got.Result, c.others, want.Result)
		}
	}
}

// cutOffProps: someone is listed as cut off exactly when the Exposure's
// kind has players without IPv6 and IPv4 wouldn't be offered with IPv6 is
// enough on or doesn't read Reachable; the Player hop lists them only while
// IPv6 is required.
func cutOffProps(t *testing.T, name string, f judge.Facts, j judge.Judged) {
	t.Helper()
	on := f
	on.Exposure.IPv6Enough = true
	if pl := judge.Place(on); pl.Required == netmodel.IPv6 {
		reachable4 := slices.ContainsFunc(j.Families, func(fv judge.FamilyVerdict) bool {
			return fv.Family == netmodel.IPv4 && fv.Verdict == judge.Reachable
		})
		want := f.Exposure.Kind != judge.NamedPort && (!slices.Contains(pl.Offered, netmodel.IPv4) || !reachable4)
		if got := len(j.CutOff) > 0; got != want {
			t.Errorf("%s: cut-off %v with IPv4 offered %v and Reachable %v", name, j.CutOff, slices.Contains(pl.Offered, netmodel.IPv4), reachable4)
		}
	}
	for _, h := range j.Hops {
		listed := slices.ContainsFunc(h.Facts, func(x judge.Fact) bool { return slices.Contains(j.CutOff, x) })
		if want := h.Kind == judge.PlayerHop && j.Required == netmodel.IPv6 && len(j.CutOff) > 0; listed != want {
			t.Errorf("%s: the %v hop lists the cut-off %v: %v; IPv6 required %v", name, h.Kind, j.CutOff, listed, j.Required == netmodel.IPv6)
		}
	}
}

// oneFixPointsOneWay: two checks naming one fix point to one verdict.
func oneFixPointsOneWay(t *testing.T, name string, j judge.Judged) {
	t.Helper()
	points := map[string]judge.Verdict{}
	for _, h := range j.Hops {
		for _, c := range h.Checks {
			if c.Fact || c.Fix == nil || c.Result != judge.Fails && c.Result != judge.NotTested {
				continue
			}
			key := fmt.Sprintf("%v %s %+v", c.Family != nil && *c.Family == netmodel.IPv6, c.Fix.ID, c.Fix.Params)
			if v, ok := points[key]; ok && v != c.Points {
				t.Errorf("%s: %s points %v, and another check with its fix %s points %v", name, c.ID, c.Points, c.Fix.ID, v)
			}
			points[key] = c.Points
		}
	}
}

// originBlame is the fixes that blame the origin's bind or firewall, or a
// proxy the Admin runs.
var originBlame = []judge.FixID{
	judge.FixBind, judge.FixBindProgram, judge.FixBindFamily, judge.FixBindUnknown, judge.FixFirewall,
	judge.FixFirewallUnknown, judge.FixFirewallDocker, judge.FixProxyPort, judge.FixProxyForward,
}

// relayProps are the spec's judge rules with a Relay Node assigned.
func relayProps(t *testing.T, name string, f judge.Facts, j judge.Judged) {
	t.Helper()
	failsAAAA := relayChecks(t, name, j)
	if r6, ok := j.Routes[netmodel.IPv6]; ok && r6.Kind == judge.ThroughRelay && !failsAAAA &&
		slices.ContainsFunc(r6.Dialed, func(a netip.Addr) bool { return a != f.Relay.Global6 }) {
		t.Errorf("%s: IPv6 players reach %v through the Relay Node at %s, and dns.aaaa passes", name, r6.Dialed, f.Relay.Global6)
	}
	for _, fv := range j.Families {
		if fv.Verdict == judge.Reachable && !fv.Tested && j.Routes[fv.Family].Kind == judge.ThroughRelay {
			untestedStands(t, name, f, j, fv.Family)
		}
	}
}

// relayChecks: nothing reads Needs a relay, and no check of a relayed
// family blames the origin or a proxy. It reports whether dns.aaaa fails.
func relayChecks(t *testing.T, name string, j judge.Judged) (failsAAAA bool) {
	t.Helper()
	for _, h := range j.Hops {
		for _, c := range h.Checks {
			if c.Points == judge.NeedsRelay {
				t.Errorf("%s: %s reads Needs a relay with a Relay Node assigned", name, c.ID)
			}
			if c.Family == nil || j.Routes[*c.Family].Kind != judge.ThroughRelay || c.Fact || c.Fix == nil {
				continue
			}
			if c.Result != judge.Passes && slices.Contains(originBlame, c.Fix.ID) {
				t.Errorf("%s: %s on a relayed route points to %s", name, c.ID, c.Fix.ID)
			}
			failsAAAA = failsAAAA || c.ID == judge.CheckDNSAAAA && c.Result == judge.Fails
		}
	}
	return failsAAAA
}

// untestedStands: a relayed family reads Reachable untested only when no
// Node can test it and its local facts pass.
func untestedStands(t *testing.T, name string, f judge.Facts, j judge.Judged, fam netmodel.Family) {
	t.Helper()
	r := f.Relay
	fw, ok := r.Forwards[f.Exposure.ID]
	bound := slices.ContainsFunc(r.Listeners, func(l judge.RelayListener) bool {
		return l.Forward == f.Exposure.ID && l.Family == fam && l.Bound
	})
	testers, _ := judge.Testers(f, j.Placement, fam)
	cert := f.Exposure.Kind != judge.UIPortal || r.Cert != nil && r.Cert.Valid
	if len(testers) > 0 || r.Standing != judge.RelayInStep || !ok || !bound || !r.Links[fw.Target].Live || !cert {
		t.Errorf("%s: %v reads Reachable untested with testers %v, standing %v, forward %v, bound %v, session %v, certificate %v",
			name, fam, testers, r.Standing, ok, bound, r.Links[fw.Target].Live, cert)
	}
}

// proven is a family tested from outside with none of the tester's checks failing.
func proven(j judge.Judged, fam netmodel.Family) bool {
	i := slices.IndexFunc(j.Families, func(f judge.FamilyVerdict) bool { return f.Family == fam })
	if i < 0 || !j.Families[i].Tested {
		return false
	}
	for _, h := range j.Hops {
		for _, c := range h.Checks {
			tester := c.ID == judge.CheckOutsideConnect || c.ID == judge.CheckTLSCertificate || c.ID == judge.CheckIdentity
			if tester && c.Result == judge.Fails && c.Family != nil && *c.Family == fam {
				return false
			}
		}
	}
	return true
}

func TestDecodeOtherVersion(t *testing.T) {
	if _, err := judge.Decode([]byte(`{"V":0,"Verdict":2}`)); !errors.Is(err, judge.ErrOtherVersion) {
		t.Errorf("Decode of version 0 = %v; want ErrOtherVersion", err)
	}
}

// The wants of a row of any Version reach the origin's router: a Version
// bump never empties the want list.
func TestWantsDecodeAcrossVersions(t *testing.T) {
	forward := &judge.PortForward{External: 443, Internal: 8443}
	v4, err := judge.Encode(judge.Judged{Wants: judge.Wants{Forward: forward,
		Pinholes: []judge.Pinhole{{Addr: netip.MustParseAddr("2001:db8:1::10"), Port: 8443}}}})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name string
		row  []byte
		want judge.Wants
	}{
		{"Version 3", []byte(`{"V":3,"Verdict":1,"Tested":false,"Forward":{"External":443,"Internal":8443}}`), judge.Wants{Forward: forward}},
		{"this Version", v4, judge.Wants{Forward: forward, Pinholes: []judge.Pinhole{{Addr: netip.MustParseAddr("2001:db8:1::10"), Port: 8443}}}},
	} {
		got, err := judge.DecodeWants(c.row)
		if err != nil || !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: DecodeWants = %+v, %v; want %+v", c.name, got, err, c.want)
		}
	}
}

func TestTesters(t *testing.T) {
	for _, c := range []struct {
		name  string
		b     *jt.B
		fam   netmodel.Family
		want  []role.NodeID
		facts []judge.FactID
	}{
		{"an outside Worker tests a Direct route", jt.Open(), netmodel.IPv4, []role.NodeID{jt.Seedbox}, nil},
		{"an inside Worker is refused", jt.Open().Inside(), netmodel.IPv4, []role.NodeID{jt.Seedbox},
			[]judge.FactID{judge.FactSameNetwork}},
		{"an offline Worker is skipped", jt.Open().Away(jt.Seedbox), netmodel.IPv4, nil,
			[]judge.FactID{judge.FactTesterAway}},
		{"a Worker that serves the Exposure is skipped", jt.Open().Serves(jt.Seedbox), netmodel.IPv4, nil,
			[]judge.FactID{judge.FactServesIt}},
		{"a link that contradicts the claim", jt.Open().LinkFrom(jt.Seedbox, "198.51.100.20"), netmodel.IPv4, nil,
			[]judge.FactID{judge.FactClaimContradicted}},
		{"a link over a private network leaves the claim unconfirmed", jt.Open().LinkFrom(jt.Seedbox, "100.101.7.3"), netmodel.IPv4,
			[]role.NodeID{jt.Seedbox}, []judge.FactID{judge.FactLinkUnconfirmed}},
		{"an IPv4 link leaves an IPv6 claim unconfirmed", jt.IPv6(), netmodel.IPv6,
			[]role.NodeID{jt.Seedbox}, []judge.FactID{judge.FactLinkUnconfirmed}},
		{"an IPv6 link outside the claimed /64", jt.IPv6().LinkFrom(jt.Seedbox, "2001:db8:7::1"), netmodel.IPv6, nil,
			[]judge.FactID{judge.FactClaimContradicted}},
		{"the origin tests its own-proxy route", jt.OwnProxy().Outside(), netmodel.IPv4, []role.NodeID{jt.Atlas, jt.Seedbox}, nil},
		{"the proxy at the dialed address never tests", jt.PairedProxy().Outside(), netmodel.IPv4,
			[]role.NodeID{jt.Atlas, jt.Seedbox}, []judge.FactID{judge.FactAtAddress}},
		{"a tester whose DNS answers a private address", jt.Open().ResolvesAt(jt.Seedbox, "192.168.1.20"), netmodel.IPv4, nil,
			[]judge.FactID{judge.FactTesterDNS}},
		{"no tester on an Unplaced route", jt.SingleMachine().Resolves("192.168.1.20").Outside(), netmodel.IPv4, nil, nil},
		{"IPv6 needs a Global IPv6 address", jt.IPv6().Outside().Inside(), netmodel.IPv6,
			[]role.NodeID{jt.Seedbox}, []judge.FactID{judge.FactLinkUnconfirmed}},
		{"the Relay Node is part of its route", jt.RelayedPlex(), netmodel.IPv4,
			[]role.NodeID{jt.Atlas, jt.Seedbox}, []judge.FactID{judge.FactServesIt}},
		{"home Nodes test a relayed route", jt.RelayedPlex().Inside(), netmodel.IPv4,
			[]role.NodeID{jt.Atlas, jt.Den, jt.Seedbox}, []judge.FactID{judge.FactServesIt}},
		{"a Worker that serves a relayed route tests it", jt.RelayedPlex().Serves(jt.Seedbox), netmodel.IPv4,
			[]role.NodeID{jt.Atlas, jt.Seedbox}, []judge.FactID{judge.FactServesIt}},
		{"no Node tests a UDP port", jt.VoicePort(), netmodel.IPv4, nil, nil},
	} {
		f := c.b.Facts()
		got, facts := judge.Testers(f, judge.Place(f), c.fam)
		var ids []judge.FactID
		for _, x := range facts {
			ids = append(ids, x.ID)
		}
		if !slices.Equal(got, c.want) || !slices.Equal(ids, c.facts) {
			t.Errorf("%s: Testers = %v %v; want %v %v", c.name, got, ids, c.want, c.facts)
		}
	}
}

func TestVet(t *testing.T) {
	f := jt.IPv6().Facts()
	pl := judge.Place(f)
	ap := netip.MustParseAddrPort
	for _, c := range []struct {
		target string
		from   judge.TargetSource
		want   bool
	}{
		{"203.0.113.9:32400", judge.FromPublic4, true},
		{"192.168.1.20:32400", judge.FromPublic4, false},
		{"192.0.2.44:32400", judge.FromPublic4, false},
		{"192.0.2.45:32400", judge.FromPublic4, false},
		{"203.0.113.9:22", judge.FromPublic4, false},
		{"[2001:db8:1::99]:32400", judge.FromPublished, true},
		{"[2001:db8:5::1]:32400", judge.FromPublished, false},
		{"[fd72::20]:32400", judge.FromPublished, false},
		{"[2001:db8:9::1]:32400", judge.FromPublished, false},
	} {
		if got := judge.Vet(f, pl, jt.Seedbox, ap(c.target), c.from); got != c.want {
			t.Errorf("Vet(%s) = %v; want %v", c.target, got, c.want)
		}
	}
}

func TestAcceptEcho(t *testing.T) {
	for _, c := range []struct {
		name string
		b    *jt.B
		echo jt.Arrival
		ok   bool
		fact judge.FactID
	}{
		{"from the tester's public address", jt.OpenUI(), jt.Outside, true, ""},
		{"through Caddy on the origin", jt.OpenUI().Caddy(), jt.ThroughCaddy, true, judge.FactEchoThroughProgram},
		{"over loopback with no program in front", jt.OpenUI(), jt.ThroughCaddy, false, judge.FactEchoSource},
		{"through the tester's own Serve stream", jt.OpenUI(), jt.OwnStream, false, judge.FactEchoOwnStream},
		{"from a loopback on the tester", jt.OpenUI(), jt.TesterLoopback, false, judge.FactEchoTesterAddress},
		{"from another address on a Direct route", jt.OpenUI(), jt.OtherSource, false, judge.FactEchoSource},
		{"from another address through the Admin's proxy", jt.OwnProxy().Outside().UI("https://slipstream.proxy.fake.localhost"), jt.OtherSource, true, ""},
		{"from the tester through the Relay Node", jt.RelayedUI(), jt.Outside, true, ""},
		{"from another address through the Relay Node", jt.RelayedUI(), jt.OtherSource, false, judge.FactEchoSource},
		{"nothing arrived", jt.OpenUI(), jt.Dropped, false, ""},
	} {
		f := c.b.Tested(netmodel.IPv4, jt.Passed).Echo(c.echo).Facts()
		pl := judge.Place(f)
		ok, fact := judge.AcceptEcho(f, pl, f.Dials[0])
		if ok != c.ok || fact.ID != c.fact {
			t.Errorf("%s: AcceptEcho = %v %s; want %v %s", c.name, ok, fact.ID, c.ok, c.fact)
		}
	}
}

// Open router ports automatically maps Plex's port until Plex maps it
// itself, and then leaves the router to Plex.
func TestPlexMappingItsOwnPortDropsTheForward(t *testing.T) {
	plex := judge.PortForward{External: 32400, Internal: 32400}
	for _, c := range []struct {
		name string
		b    *jt.B
		want *judge.PortForward
	}{
		{"Plex maps nothing", jt.Mappable(), &plex},
		{"Plex's own mapping is pending", jt.Mappable().PlexMapping("mapped", true), &plex},
		{"Plex mapped its own port", jt.Mappable().PlexMapping("mapped", false), nil},
	} {
		got := judge.Judge(c.b.Facts()).Forward
		if (got == nil) != (c.want == nil) || got != nil && *got != *c.want {
			t.Errorf("%s: forward %v, want %v", c.name, got, c.want)
		}
	}
}
