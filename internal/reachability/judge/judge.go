package judge

import (
	"cmp"
	"slices"

	"github.com/jatassi/slipstream/internal/netmodel"
)

// Judge is the diagnostic: one pure function over the facts a run gathered.
func Judge(f Facts) Judged {
	pl := Place(f)
	var g judging
	var fams []FamilyVerdict
	tested := true
	for _, fam := range pl.Offered {
		fv := g.family(newFamilyIn(f, pl, fam))
		tested = tested && fv.Tested
		fams = append(fams, fv)
	}
	if in6 := newFamilyIn(f, pl, netmodel.IPv6); !slices.Contains(pl.Offered, netmodel.IPv6) && rowDNSAAAA.Applies(in6) {
		g.run(in6, rowDNSAAAA, true)
	}
	j := Judged{V: Version, Exposure: f.Exposure.ID, Placement: pl, Tested: tested, Wants: Wants{
		Forward:  newFamilyIn(f, pl, netmodel.IPv4).forward(),
		Pinholes: newFamilyIn(f, pl, netmodel.IPv6).pinholes(),
	}}
	inRequired := newFamilyIn(f, pl, pl.Required)
	for _, r := range exposureRows {
		if r.Applies(inRequired) {
			g.run(inRequired, r, false)
		}
	}
	j.Verdict, j.Deciding = decide(g.checks, tested, pl.Required)
	verdicts := map[netmodel.Family]Verdict{}
	for i := range fams {
		fams[i].Verdict = worst(g.checks, &fams[i].Family)
		verdicts[fams[i].Family] = fams[i].Verdict
	}
	j.Families = fams
	on := placedOn(f, pl)
	v4, offered4 := verdicts[netmodel.IPv4]
	j.CutOff = cutOff(f.Exposure.Kind, slices.Contains(on.Offered, netmodel.IPv4), offered4 && v4 == Reachable)
	if pl.Required == netmodel.IPv6 {
		for _, x := range j.CutOff {
			g.facts = append(g.facts, placedFact{PlayerHop, x})
		}
	}
	g.facts = append(g.facts, offer6(f, pl, on, verdicts)...)
	for _, n := range pl.Notes {
		g.facts = append(g.facts, placedFact{DNSHop, n})
	}
	j.Hops = assemble(pl, g.checks, g.facts)
	return j
}

// placedOn is the placement with IPv6 is enough on.
func placedOn(f Facts, pl Placement) Placement {
	if f.Exposure.IPv6Enough {
		return pl
	}
	f.Exposure.IPv6Enough = true
	return Place(f)
}

// cutOff is who can't connect while IPv6 is enough: nobody while IPv4
// would stay offered with it on and reads Reachable.
func cutOff(kind Kind, offered4On, reachable4 bool) []Fact {
	if offered4On && reachable4 {
		return nil
	}
	switch kind {
	case MediaServer:
		return []Fact{{ID: FactCutOffNoIPv6}}
	case UIPortal:
		return []Fact{{ID: FactCutOffMembers}}
	case NamedPort:
	}
	return nil
}

// offer6 is the Origin hop's IPv6 fact. While IPv4 needs a relay, the
// origin has a public IPv6 address and IPv6 is enough would apply, it
// offers the switch; else IPv6 reaching players that IPv4 doesn't is a
// fact.
func offer6(f Facts, pl, on Placement, verdicts map[netmodel.Family]Verdict) []placedFact {
	v4, ok4 := verdicts[netmodel.IPv4]
	v6, ok6 := verdicts[netmodel.IPv6]
	place := func(id FactID, reason string) []placedFact {
		return []placedFact{{OriginHop, Fact{ID: id, Family: ptr(netmodel.IPv6), Params: Params{Node: pl.Origin, Reason: reason}}}}
	}
	switch {
	case !f.Exposure.IPv6Enough && ok4 && v4 == NeedsRelay && f.Nodes[pl.Origin].Class6.Public() && on.Required == netmodel.IPv6:
		if ok6 && v6 == Reachable {
			return place(FactIPv6EnoughOffer, "reachable")
		}
		return place(FactIPv6EnoughOffer, "public")
	case ok4 && ok6 && v6 == Reachable && v4 != Reachable:
		return place(FactIPv6ViewersDirect, "")
	}
	return nil
}

// judging collects the checks and hop facts of one Judge.
type judging struct {
	checks []Check
	facts  []placedFact
}

func (g *judging) run(in *familyIn, r row, perFamily bool) outcome {
	o := r.Eval(in)
	c := in.check(r, o, perFamily)
	g.checks = append(g.checks, c)
	for _, x := range o.Facts {
		if perFamily && x.Family == nil {
			x.Family = c.Family
		}
		g.facts = append(g.facts, placedFact{c.Hop, x})
	}
	return o
}

// family runs one family's rows. A family is tested once a tester's test
// passes or fails, and only a passing one overrules every local guess of
// the family into a fact.
func (g *judging) family(in *familyIn) FamilyVerdict {
	start := len(g.checks)
	fv := FamilyVerdict{Family: in.fam}
	var proven bool
	fv.ByPlex, proven = g.rows(in, familyRows)
	fv.Tested = proven || failedForTester(g.checks[start:])
	if fv.Tested && !fv.ByPlex {
		fv.Tester = in.player.Tester
	}
	if proven {
		for i := range g.checks[start:] {
			c := &g.checks[start+i]
			c.Fact = c.Fact || slices.ContainsFunc(familyRows, func(r row) bool { return r.LocalGuess && r.ID == c.ID })
		}
	}
	records(in, g.checks[start:])
	g.facts = append(g.facts, in.hopFacts()...)
	return fv
}

// rows runs rs for one family: whether Plex's own check passed, and
// whether it or a tester proved the family.
func (g *judging) rows(in *familyIn, rs []row) (byPlex, proven bool) {
	start := len(g.checks)
	for _, r := range rs {
		if r.Only != nil && *r.Only != in.fam || !r.Applies(in) {
			continue
		}
		if g.run(in, r, true).byPlex {
			byPlex = true
		}
	}
	return byPlex, byPlex || provenByTester(g.checks[start:])
}

// records is the one place a step learns whether it may offer removing a
// record. While IPv6 is required, each open IPv4 fix offers removing IPv4's
// record, and each open IPv6 fix is told never to offer removing the AAAA.
// With IPv4 required it sets nothing.
func records(in *familyIn, cs []Check) {
	if in.pl.Required != netmodel.IPv6 {
		return
	}
	for i := range cs {
		if !open(cs[i]) || cs[i].Fix == nil {
			continue
		}
		fx := *cs[i].Fix
		if in.required() {
			fx.Params.KeepRecord = true
		} else {
			fx.Params.Drop = in.drop().Drop
		}
		cs[i].Fix = &fx
	}
}

// provenByTester is the spec's proof for a family: one tester's connection,
// TLS when https, and identity all pass.
func provenByTester(cs []Check) bool {
	result := func(id CheckID) (Result, bool) {
		i := slices.IndexFunc(cs, func(c Check) bool { return c.ID == id })
		if i < 0 {
			return 0, false
		}
		return cs[i].Result, true
	}
	connect, _ := result(CheckOutsideConnect)
	identity, _ := result(CheckIdentity)
	tls, https := result(CheckTLSCertificate)
	return connect == Passes && identity == Passes && (!https || tls == Passes)
}

// failedForTester is a tester's test that answered with a failure: the
// family was tested, and nothing overrules a local guess.
func failedForTester(cs []Check) bool {
	return slices.ContainsFunc(cs, func(c Check) bool {
		return c.Result == Fails && slices.Contains([]CheckID{CheckOutsideConnect, CheckTLSCertificate, CheckIdentity}, c.ID)
	})
}

// open is a check that points: not a fact, and neither passing nor out of
// play.
func open(c Check) bool {
	return !c.Fact && (c.Result == Fails || c.Result == NotTested)
}

// worst is the worst Points of the open checks of a family.
func worst(cs []Check, fam *netmodel.Family) Verdict {
	v := Reachable
	for _, c := range cs {
		if open(c) && sameFamily(c.Family, fam) {
			v = max(v, c.Points)
		}
	}
	return v
}

// decide is the verdict and the deciding check in one pass, the only place
// either is chosen. The verdict is the worst Points of the open checks;
// the deciding check is the first of those with that Points, Fails before
// Not tested, then the required family, then no family, then the other
// family, then hop order, then table order. Reachable has a deciding check only while untested: the
// one pointing to Reachable carries the step that confirms it.
func decide(cs []Check, tested bool, required netmodel.Family) (Verdict, *CheckRef) {
	var pointing []Check
	v := Reachable
	for _, c := range cs {
		if open(c) {
			pointing = append(pointing, c)
			v = max(v, c.Points)
		}
	}
	if v == Reachable && tested {
		return v, nil
	}
	slices.SortStableFunc(pointing, func(a, b Check) int {
		return cmp.Or(
			cmp.Compare(resultRank(a.Result), resultRank(b.Result)),
			cmp.Compare(familyRank(required, a.Family), familyRank(required, b.Family)),
			cmp.Compare(a.Hop, b.Hop),
		)
	})
	for _, c := range pointing {
		if c.Points == v {
			return v, &CheckRef{ID: c.ID, Family: c.Family}
		}
	}
	panic("judge: no check points to the verdict")
}

func resultRank(r Result) int {
	if r == Fails {
		return 0
	}
	return 1
}

func familyRank(required netmodel.Family, f *netmodel.Family) int {
	switch {
	case f == nil:
		return 1
	case *f == required:
		return 0
	}
	return 2
}

// shownRank orders a hop's results for its worst: Fails, then Not tested,
// then Not reached, then Passes.
func shownRank(r Result) int {
	return [...]int{Passes: 1, Fails: 4, NotTested: 3, NotUsed: 0, NotReached: 2}[r]
}

// assemble lays the checks and facts on the routes' hops. A hop past a
// failing one reads Not reached, except the Media Server's report.
func assemble(pl Placement, cs []Check, facts []placedFact) []Hop {
	var kinds []HopKind
	for _, fam := range pl.Offered {
		kinds = append(kinds, pl.Routes[fam].Hops...)
	}
	slices.Sort(kinds)
	kinds = slices.Compact(kinds)
	hops := make([]Hop, len(kinds))
	failed := false
	for i, k := range kinds {
		h := hopOf(pl, k, cs, facts)
		if failed && (h.Worst == NotUsed || h.Worst == Passes && k != MediaServerHop) {
			h.Worst = NotReached
		}
		failed = failed || h.Worst == Fails && k != PlayerHop
		hops[i] = h
	}
	return hops
}

// on is whether c reads on hop k. The connection a tester makes on an own
// proxy route is what a player sees at the proxy, so it reads on both the
// Player and the Proxy hop.
func (c Check) on(pl Placement, k HopKind) bool {
	if k == ProxyHop && c.ID == CheckOutsideConnect && c.Family != nil {
		return pl.Routes[*c.Family].Kind == OwnProxy
	}
	return c.Hop == k
}

func hopOf(pl Placement, k HopKind, cs []Check, facts []placedFact) Hop {
	h := Hop{Kind: k, Worst: NotUsed}
	for _, c := range cs {
		if !c.on(pl, k) {
			continue
		}
		h.Checks = append(h.Checks, c)
		r := c.Result
		if c.Fact {
			r = Passes
		}
		if shownRank(r) > shownRank(h.Worst) {
			h.Worst = r
		}
	}
	for _, f := range facts {
		if f.hop == k {
			h.Facts = append(h.Facts, f.fact)
		}
	}
	return h
}

// Status is every Exposure by the card its verdict shows, for the status
// sentence and the Nodes summary line.
type Status struct {
	Work      []ExposureID // Reachable and tested
	LookRight []ExposureID // Reachable, not tested from outside
	Untested  []ExposureID // Fixable, resting on Not tested
	Fix       []ExposureID // Fixable, resting on a failing check
	Relay     []ExposureID // Needs a relay
}

func Count(js []Judged) Status {
	var s Status
	for _, j := range js {
		switch j.Card() {
		case NoCard:
			s.Work = append(s.Work, j.Exposure)
		case Untested:
			if j.Verdict == Reachable {
				s.LookRight = append(s.LookRight, j.Exposure)
			} else {
				s.Untested = append(s.Untested, j.Exposure)
			}
		case Warn:
			s.Fix = append(s.Fix, j.Exposure)
		case Fail:
			s.Relay = append(s.Relay, j.Exposure)
		}
	}
	return s
}
