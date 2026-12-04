package reachabilityapi

import (
	"net/netip"
	"time"

	"github.com/jatassi/slipstream/internal/api"
	"github.com/jatassi/slipstream/internal/netmodel"
	"github.com/jatassi/slipstream/internal/reachability"
	"github.com/jatassi/slipstream/internal/reachability/judge"
	"github.com/jatassi/slipstream/internal/role"
)

// checkID, fixID and factID are the judge's closed sets, so the web's
// unions of them follow judge.CheckIDs, FixIDs and FactIDs.
type (
	checkID struct{}
	fixID   struct{}
	factID  struct{}
)

func (checkID) Values() []string { return strings(judge.CheckIDs) }
func (fixID) Values() []string   { return strings(judge.FixIDs) }
func (factID) Values() []string  { return strings(judge.FactIDs) }

func strings[S ~string](ids []S) []string {
	out := make([]string, len(ids))
	for i, id := range ids {
		out[i] = string(id)
	}
	return out
}

type remoteAccess struct {
	NothingWanted bool                  `json:"nothingWanted" doc:"Nothing is set up for use away from home: the page shows its Empty state"`
	Status        status                `json:"status"`
	Card          api.Nullable[card]    `json:"card" doc:"The one recommendation, null when every route works and was tested"`
	Routes        []route               `json:"routes" nullable:"false"`
	LastRun       api.Nullable[lastRun] `json:"lastRun" doc:"Null before the first check"`
	Suggestions   []suggestionView      `json:"suggestions" nullable:"false"`
	Nodes         []classLine           `json:"nodes" nullable:"false" doc:"One line per Node, the Controller first; empty while nothing is set up"`
}

type status struct {
	Counts counts       `json:"counts"`
	Parts  []statusPart `json:"parts" nullable:"false" doc:"The status sentence's parts, joined with · on screen"`
}

type counts struct {
	Work      int `json:"work" doc:"Reachable and tested from outside"`
	LookRight int `json:"lookRight" doc:"Reachable by what SlipStream sees here, not tested from outside"`
	Untested  int `json:"untested" doc:"Fixable, resting on Not tested"`
	Fix       int `json:"fix" doc:"Fixable, resting on a failing check"`
	Relay     int `json:"relay" doc:"Needs a relay"`
}

type statusPart struct {
	Tone       string `json:"tone" enum:"ok,neutral,warn,fail"`
	Text       string `json:"text"`
	ExposureID string `json:"exposureId,omitempty" format:"uuid" doc:"The route the part is about, which it links to"`
}

type card struct {
	Kind       string  `json:"kind" enum:"untested,warn,fail"`
	ExposureID string  `json:"exposureId" format:"uuid"`
	Subject    string  `json:"subject"`
	Verdict    string  `json:"verdict" enum:"reachable,fixable,needs-relay"`
	Fix        fixView `json:"fix"`
	Note       string  `json:"note,omitempty" doc:"A line under the step while the Origin hop offers IPv6 is enough"`
}

type exposureView struct {
	ID         string                 `json:"id" format:"uuid"`
	Kind       string                 `json:"kind" enum:"ui-portal,media-server,named-port"`
	Subject    string                 `json:"subject" doc:"SlipStream UI and portal, the Media Server's name, or the named port"`
	Public     string                 `json:"public" doc:"The address players outside the home use; the UI and portal's is Address, and a named port has none"`
	Relayed    bool                   `json:"relayed" doc:"The route goes through the Relay Node, always for a named port"`
	Port       api.Nullable[portView] `json:"port" doc:"Null unless the kind is named-port"`
	IPv6Enough bool                   `json:"ipv6Enough" doc:"Players who reach IPv6 are enough, so the route needs no IPv4"`
	Notice     string                 `json:"notice,omitempty" enum:"ipv6-enough-off" doc:"On a write's answer only. ipv6-enough-off: turning Through the Relay Node on turned IPv6 is enough off"`
}

type portView struct {
	Transport  string `json:"transport" enum:"tcp,udp"`
	PublicPort int    `json:"publicPort" doc:"The port the Relay Node listens on"`
	Target     string `json:"target" format:"uuid" doc:"The Node the Relay Node forwards the port to"`
	Local      string `json:"local" doc:"Where the target Node delivers the port, as host:port"`
}

type route struct {
	Exposure           exposureView          `json:"exposure"`
	Checked            bool                  `json:"checked" doc:"False until the first check of this route finished"`
	Route              string                `json:"route,omitempty" enum:"direct,own-proxy,through-relay,unplaced"`
	Families           string                `json:"families,omitempty" doc:"The families the route offers, as its tag"`
	FamiliesDefinition string                `json:"familiesDefinition,omitempty" doc:"The tag's definition, for IPv6 only"`
	IPv6Enough         *ipv6EnoughView       `json:"ipv6Enough,omitempty" doc:"The route menu's IPv6 is enough; absent on a named port and a route through the Admin's own proxy"`
	Verdict            string                `json:"verdict,omitempty" enum:"reachable,fixable,needs-relay"`
	Tested             bool                  `json:"tested" doc:"Every offered family was tested from outside"`
	Folded             bool                  `json:"folded" doc:"Reachable and tested: the route shows as one line"`
	Card               string                `json:"card" enum:"none,untested,warn,fail"`
	Fix                api.Nullable[fixView] `json:"fix" doc:"The step that fixes the deciding check, null with none"`
	Skipped            *string               `json:"skipped" doc:"Why the route wasn't checked since its last result, null while the Node that serves it is online"`
	TestedBy           string                `json:"testedBy,omitempty"`
	JudgedAt           *time.Time            `json:"judgedAt"`
	Hops               []hopView             `json:"hops" nullable:"false"`
	Facts              []factView            `json:"facts" nullable:"false"`
}

type ipv6EnoughView struct {
	On          bool     `json:"on"`
	Relayed     bool     `json:"relayed" doc:"The route goes through the Relay Node, so the switch is disabled"`
	RelayedNote string   `json:"relayedNote,omitempty" doc:"Why the switch is disabled, while relayed"`
	CutOff      []string `json:"cutOff" nullable:"false" doc:"The confirm dialog's lines: who can't connect with the switch on, from the last check; empty turns it on with no dialog"`
}

type fixView struct {
	ID      api.Enum[fixID]          `json:"id"`
	Title   string                   `json:"title"`
	Step    string                   `json:"step"`
	Command string                   `json:"command,omitempty" doc:"The firewall command, when the fix carries one"`
	Details string                   `json:"details,omitempty"`
	Action  api.Nullable[actionView] `json:"action" doc:"The fix's button, null with none"`
}

type actionView struct {
	Kind   string `json:"kind" enum:"pair-node,map-ports,set-up-relay"`
	NodeID string `json:"nodeId,omitempty" format:"uuid"`
	Label  string `json:"label"`
}

type hopView struct {
	Kind   string      `json:"kind" enum:"player,dns,proxy,relay,tls,node-link,origin,media-server"`
	Worst  string      `json:"worst" enum:"passes,fails,not-tested,not-used,not-reached"`
	Checks []checkView `json:"checks" nullable:"false"`
	Facts  []factView  `json:"facts" nullable:"false"`
}

type checkView struct {
	ID       api.Enum[checkID]     `json:"id"`
	Family   string                `json:"family,omitempty" enum:"ipv4,ipv6"`
	Result   string                `json:"result" enum:"passes,fails,not-tested,not-used,not-reached"`
	Points   string                `json:"points,omitempty" enum:"reachable,fixable,needs-relay" doc:"What a failing or untested result points to"`
	Fact     bool                  `json:"fact" doc:"Shown, never pointing: an overruled local guess or a connect-back"`
	Meaning  string                `json:"meaning"`
	Found    string                `json:"found,omitempty" doc:"What a fact check that doesn't pass found"`
	Fix      api.Nullable[fixView] `json:"fix"`
	Observed string                `json:"observed,omitempty"`
	By       string                `json:"by,omitempty" doc:"The Node that saw it"`
}

type factView struct {
	ID   api.Enum[factID] `json:"id"`
	Text string           `json:"text"`
}

type lastRun struct {
	At      time.Time  `json:"at"`
	Testers []nodeName `json:"testers" nullable:"false"`
}

type nodeName struct {
	NodeID string `json:"nodeId" format:"uuid"`
	Name   string `json:"name"`
}

type suggestionView struct {
	Kind           string `json:"kind" enum:"ui-portal,media-server"`
	ServerID       string `json:"serverId,omitempty" format:"uuid"`
	Subject        string `json:"subject"`
	Public         string `json:"public" doc:"The prefilled public address, empty when none is known"`
	AddressPrivate bool   `json:"addressPrivate" doc:"The UI and portal has no Address outsiders can use: set one first"`
}

type classLine struct {
	NodeID string `json:"nodeId" format:"uuid"`
	Name   string `json:"name"`
	Line   string `json:"line"`
}

func exposureViewOf(e reachability.Exposure, subject string) exposureView {
	v := exposureView{ID: e.ID.String(), Kind: reachability.KindName(e.Kind), Subject: subject, Relayed: e.Relayed, IPv6Enough: e.IPv6Enough}
	if e.Public != nil {
		v.Public = e.Public.String()
	}
	if p := e.Port; p != nil {
		v.Port = api.Some(portView{Transport: map[judge.Transport]string{judge.TCP: "tcp", judge.UDP: "udp"}[p.Transport], PublicPort: int(p.Public), Target: p.Target.String(), Local: p.Local})
	}
	return v
}

func family(f *netmodel.Family) string {
	if f == nil {
		return ""
	}
	return map[netmodel.Family]string{netmodel.IPv4: "ipv4", netmodel.IPv6: "ipv6"}[*f]
}

func fixViewOf(w reachability.Words, f judge.Fix) fixView {
	v := fixView{ID: api.NewEnum[fixID](string(f.ID)), Title: w.Title(f), Step: w.Step(f), Command: reachability.Command(f), Details: w.Details(f)}
	if a := f.Action; a != nil {
		action := actionView{Kind: map[judge.ActionKind]string{judge.PairNode: "pair-node", judge.MapPorts: "map-ports", judge.SetUpRelay: "set-up-relay"}[a.Kind], Label: reachability.ActionLabel(a.Kind)}
		if !a.Node.IsZero() {
			action.NodeID = a.Node.String()
		}
		v.Action = api.Some(action)
	}
	return v
}

func factViews(w reachability.Words, fs []judge.Fact) []factView {
	out := make([]factView, len(fs))
	for i, f := range fs {
		out[i] = factView{ID: api.NewEnum[factID](string(f.ID)), Text: w.FactText(f)}
	}
	return out
}

func routeOf(p reachability.Page, rt reachability.Route) route {
	w := p.Words
	v := route{Exposure: exposureViewOf(rt.Exposure, rt.Subject), Checked: rt.Judged, Card: judge.NoCard.String(), Hops: []hopView{}, Facts: []factView{}}
	v.Exposure.Public = rt.Public
	if rt.Away {
		v.Skipped = new(w.Skipped(rt.Origin, rt.JudgedAt.In(p.Zone).Format("15:04")))
	}
	v.IPv6Enough = ipv6EnoughOf(w, rt)
	if !rt.Judged {
		return v
	}
	j := rt.Result
	v.JudgedAt = &rt.JudgedAt
	v.Route = j.Routes[j.Required].Kind.String()
	v.Families, v.FamiliesDefinition = reachability.Families(j.Offered), reachability.FamiliesDefinition(j.Offered)
	v.Verdict, v.Tested, v.Folded, v.Card = j.Verdict.String(), j.Tested, j.Folded(), j.Card().String()
	v.TestedBy = w.TestedBy(j, rt.TestedBy)
	if f := j.Fix(); f != nil {
		v.Fix = api.Some(fixViewOf(w, *f))
	}
	for _, h := range j.Hops {
		hv := hopView{Kind: h.Kind.String(), Worst: h.Worst.String(), Checks: []checkView{}, Facts: factViews(w, h.Facts)}
		for _, c := range h.Checks {
			cv := checkView{ID: api.NewEnum[checkID](string(c.ID)), Family: family(c.Family), Result: c.Result.String(), Fact: c.Fact, Meaning: reachability.CheckMeaning(c.ID), Observed: c.Observed.Text}
			if !c.Fact && (c.Result == judge.Fails || c.Result == judge.NotTested) {
				cv.Points = c.Points.String()
			}
			if c.Fix != nil {
				cv.Fix = api.Some(fixViewOf(w, *c.Fix))
			}
			if c.Found != nil {
				cv.Found = w.FactText(*c.Found)
			}
			if !c.By.IsZero() {
				cv.By = w.Node(c.By)
			}
			hv.Checks = append(hv.Checks, cv)
		}
		v.Hops = append(v.Hops, hv)
	}
	return v
}

// ipv6EnoughOf is the route menu's switch, nil where it doesn't apply.
func ipv6EnoughOf(w reachability.Words, rt reachability.Route) *ipv6EnoughView {
	e := rt.Exposure
	if e.Kind == judge.NamedPort || rt.Judged && rt.Result.Routes[rt.Result.Required].Kind == judge.OwnProxy {
		return nil
	}
	v := &ipv6EnoughView{On: e.IPv6Enough, Relayed: e.Relayed, CutOff: []string{}}
	if e.Relayed {
		v.RelayedNote = rt.Subject + " goes through the Relay Node, so IPv6 is enough doesn't apply."
	}
	if rt.Judged {
		v.CutOff = w.CutOffLines(rt.Result.CutOff)
	}
	return v
}

// statusOf is p's status sentence.
func statusOf(p reachability.Page) status {
	s := p.Status
	out := status{Parts: []statusPart{}}
	out.Counts = counts{Work: len(s.Work), LookRight: len(s.LookRight), Untested: len(s.Untested), Fix: len(s.Fix), Relay: len(s.Relay)}
	subjects := map[judge.ExposureID]string{}
	for _, rt := range p.Routes {
		subjects[rt.Exposure.ID] = rt.Subject
	}
	for _, part := range reachability.StatusParts(s, func(id judge.ExposureID) string { return subjects[id] }) {
		sp := statusPart{Tone: string(part.Tone), Text: part.Text}
		if part.Exposure != nil {
			sp.ExposureID = part.Exposure.String()
		}
		out.Parts = append(out.Parts, sp)
	}
	return out
}

func pageOf(p reachability.Page) remoteAccess {
	w := p.Words
	out := remoteAccess{NothingWanted: p.NothingWanted(), Routes: []route{}, Suggestions: []suggestionView{}, Nodes: []classLine{}}
	for _, rt := range p.Routes {
		out.Routes = append(out.Routes, routeOf(p, rt))
	}
	out.Status = statusOf(p)
	out.Card = cardOf(p)
	if !p.LastRun.IsZero() {
		run := lastRun{At: p.LastRun, Testers: []nodeName{}}
		for _, t := range p.Testers {
			run.Testers = append(run.Testers, nodeName{NodeID: t.String(), Name: w.Node(t)})
		}
		out.LastRun = api.Some(run)
	}
	for _, sg := range p.Suggestions {
		v := suggestionView{Kind: reachability.KindName(sg.Kind), Subject: sg.Subject, Public: sg.Public, AddressPrivate: sg.AddressPrivate}
		if !sg.Server.IsZero() {
			v.ServerID = sg.Server.String()
		}
		out.Suggestions = append(out.Suggestions, v)
	}
	for _, n := range p.Nodes {
		out.Nodes = append(out.Nodes, classLine{NodeID: n.Node.String(), Name: n.Name, Line: lineOf(w, n)})
	}
	return out
}

func lineOf(w reachability.Words, n reachability.NodeLine) string {
	switch {
	case !n.Watched:
		return w.NotWatched(n.Node)
	case !n.Read:
		return w.NotReadYet(n.Node)
	}
	return w.ClassLine(n.Node, n.Class)
}

// cardOf is the one recommendation: a route that needs a relay, else one
// that needs a fix, else one that wasn't tested from outside.
func cardOf(p reachability.Page) api.Nullable[card] {
	for _, want := range []judge.Card{judge.Fail, judge.Warn, judge.Untested} {
		for _, rt := range p.Routes {
			if !rt.Judged || rt.Result.Card() != want {
				continue
			}
			return api.Some(card{Kind: want.String(), ExposureID: rt.Exposure.ID.String(), Subject: rt.Subject, Verdict: rt.Result.Verdict.String(), Fix: fixViewOf(p.Words, *rt.Result.Fix()), Note: p.Words.CardNote(rt.Result)})
		}
	}
	return api.Nullable[card]{}
}

type nodeNetwork struct {
	NodeID     string                    `json:"nodeId" format:"uuid"`
	Name       string                    `json:"name"`
	Line       string                    `json:"line" doc:"The Node's class, in no signal color"`
	Now        bool                      `json:"now" doc:"Read on opening; false is the last stored look, for a Node that is away"`
	ObservedAt *time.Time                `json:"observedAt"`
	Interfaces []ifaceView               `json:"interfaces" nullable:"false"`
	Listeners  []listenView              `json:"listeners" nullable:"false"`
	Firewall   []ruleView                `json:"firewall" nullable:"false"`
	Gateway    api.Nullable[gatewayView] `json:"gateway" doc:"Null when no router was asked"`
	Mappings   []mappingView             `json:"mappings" nullable:"false"`
	Class6     string                    `json:"class6,omitempty" enum:"none,local-only,global6,nptv6,nat66,nat66-upstream" doc:"The Node's IPv6 class; absent while unknown"`
	Picked6    string                    `json:"picked6,omitempty" doc:"The Stable IPv6 address field's hint naming the address SlipStream picked; absent with no pick"`
}

type ifaceView struct {
	Name      string        `json:"name"`
	Tunnel    bool          `json:"tunnel"`
	Addresses []addressView `json:"addresses" nullable:"false"`
}

type addressView struct {
	Value      string `json:"value" doc:"The address and its prefix length"`
	Temporary  bool   `json:"temporary" doc:"An IPv6 privacy address that changes over time"`
	Deprecated bool   `json:"deprecated" doc:"An IPv6 address the Node no longer uses for new connections"`
}

type listenView struct {
	Port     int    `json:"port"`
	Program  string `json:"program" doc:"Empty when SlipStream couldn't see the owner"`
	IPv4     string `json:"ipv4" enum:"unknown,yes,no"`
	IPv6     string `json:"ipv6" enum:"unknown,yes,no"`
	Loopback bool   `json:"loopback"`
}

type ruleView struct {
	Port   int    `json:"port"`
	Family string `json:"family" enum:"ipv4,ipv6"`
	Policy string `json:"policy" enum:"unknown,allows,blocks"`
}

type gatewayView struct {
	Address    string   `json:"address,omitempty" doc:"The IPv4 router, absent with none"`
	WAN        string   `json:"wan,omitempty" doc:"The address the router says it has on the internet, empty when it said none"`
	Address6   string   `json:"address6,omitempty" doc:"The IPv6 router, absent with none"`
	Protocols6 []string `json:"protocols6" nullable:"false" enum:"pcp,igd2" doc:"How the IPv6 router takes pinhole requests"`
}

type mappingView struct {
	Family    string     `json:"family" enum:"ipv4,ipv6"`
	Addr      string     `json:"addr,omitempty" doc:"The address an IPv6 pinhole opens, absent for IPv4"`
	External  int        `json:"external"`
	Internal  int        `json:"internal"`
	Permanent bool       `json:"permanent" doc:"The router took the mapping only with no expiry"`
	Expires   *time.Time `json:"expires"`
}

func tri(t netmodel.Tri) string { return [...]string{"unknown", "yes", "no"}[t] }

var class6Names = map[netmodel.Class6]string{
	netmodel.Class6None: "none", netmodel.LocalOnly: "local-only", netmodel.Global6: "global6",
	netmodel.NPTv6: "nptv6", netmodel.NAT66: "nat66", netmodel.NAT66Upstream: "nat66-upstream",
}

func addr(a netip.Addr) string {
	if !a.IsValid() {
		return ""
	}
	return a.String()
}

func nodeNetworkOf(n reachability.NodeNetwork) nodeNetwork {
	w := reachability.Words{Node: func(role.NodeID) string { return n.Name }}
	f := n.Facts
	out := nodeNetwork{
		NodeID: n.Node.String(), Name: n.Name, Line: lineOf(w, n.Line), Now: n.Now,
		Interfaces: []ifaceView{}, Listeners: []listenView{}, Firewall: []ruleView{}, Mappings: []mappingView{},
	}
	if !f.At.IsZero() {
		out.ObservedAt = &f.At
	}
	for _, i := range f.Interfaces {
		iv := ifaceView{Name: i.Name, Tunnel: i.Tunnel, Addresses: []addressView{}}
		for _, a := range i.Addrs {
			iv.Addresses = append(iv.Addresses, addressView{Value: a.Prefix.String(), Temporary: a.Temporary == netmodel.Yes, Deprecated: a.Deprecated == netmodel.Yes})
		}
		out.Interfaces = append(out.Interfaces, iv)
	}
	for _, l := range f.Listeners {
		out.Listeners = append(out.Listeners, listenView{Port: int(l.Port), Program: l.Program.Name, IPv4: tri(l.V4), IPv6: tri(l.V6), Loopback: l.Loopback})
	}
	for _, r := range f.Firewall {
		out.Firewall = append(out.Firewall, ruleView{Port: int(r.Port), Family: family(&r.Family), Policy: [...]string{"unknown", "allows", "blocks"}[r.Policy]})
	}
	if g := f.Gateway; g.Addr.IsValid() || g.Addr6.IsValid() {
		gv := gatewayView{Address: addr(g.Addr), WAN: addr(g.WAN), Address6: addr(g.Addr6), Protocols6: []string{}}
		for _, p := range []struct {
			name string
			on   netmodel.Tri
		}{{"pcp", g.Protocols6.PCP}, {"igd2", g.Protocols6.IGD2}} {
			if p.on == netmodel.Yes {
				gv.Protocols6 = append(gv.Protocols6, p.name)
			}
		}
		out.Gateway = api.Some(gv)
	}
	out.Class6 = class6Names[f.Class6]
	if f.Pick6.IsValid() {
		out.Picked6 = "Empty uses " + f.Pick6.String() + ", which SlipStream picked."
	}
	for _, m := range f.Mappings {
		if !m.Live() {
			continue
		}
		mv := mappingView{Family: family(&m.Family), Addr: addr(m.Addr), External: int(m.External), Internal: int(m.Internal), Permanent: m.Lifetime == 0}
		if !m.Expires.IsZero() {
			mv.Expires = &m.Expires
		}
		out.Mappings = append(out.Mappings, mv)
	}
	return out
}

type relaySetupOutput struct{ Body relaySetup }

// relaySetup is everything the Set up a Relay Node dialog shows. Each
// step's done is read from it, so closing and reopening the dialog resumes.
type relaySetup struct {
	Lead       string                  `json:"lead" enum:"join-code,node-address" doc:"How the server step offers to pair a new server: join-code when the Controller's network is open, node-address otherwise"`
	Candidates []relayCandidate        `json:"candidates" nullable:"false" doc:"Paired Nodes with a public IPv4 address"`
	Holder     api.Nullable[relaySeat] `json:"holder" doc:"The Node with the Relaying Role; null while no Node has it"`
	Draining   api.Nullable[relaySeat] `json:"draining" doc:"The old Relay Node while a move is pending; null without one"`
	Listeners  []relayListener         `json:"listeners" nullable:"false" doc:"Each public port of the Relay Node per address family"`
	Exposures  []relayExposure         `json:"exposures" nullable:"false" doc:"Everything set up for use away from home"`
	DNS        api.Nullable[nameCheck] `json:"dns" doc:"The certificate name looked up from the Relay Node; null while no name is set"`
	Plex       []plexStep              `json:"plex" nullable:"false" doc:"One entry per relayed Plex server"`
	Address    addressStep             `json:"address"`
	Status     status                  `json:"status" doc:"Remote access's status sentence"`
	RecheckMs  int64                   `json:"recheckMs" doc:"How often to read this again while the DNS step is open"`
}

type relayCandidate struct {
	NodeID  string   `json:"nodeId" format:"uuid"`
	Name    string   `json:"name"`
	Public4 string   `json:"public4" doc:"Its public IPv4 address"`
	Caveats []string `json:"caveats" nullable:"false" doc:"Sentences on what limits it as a Relay Node, such as needing someone signed in"`
}

type relaySeat struct {
	NodeID   string `json:"nodeId" format:"uuid"`
	Name     string `json:"name"`
	Standing string `json:"standing" enum:"online,reconnecting,offline,lapsed,mismatched"`
	Public4  string `json:"public4" doc:"Its public IPv4 address; empty when it has none"`
	Global6  string `json:"global6" doc:"Its global IPv6 address; empty when it has none"`
}

type relayListener struct {
	Forward string `json:"forward" format:"uuid" doc:"The route the port is for"`
	Family  string `json:"family" enum:"ipv4,ipv6"`
	Bound   bool   `json:"bound"`
	Problem string `json:"problem,omitempty" doc:"Why the Relay Node couldn't listen and what to do; absent while it listens"`
}

type relayExposure struct {
	ID         string                 `json:"id" format:"uuid"`
	Label      string                 `json:"label"`
	Kind       string                 `json:"kind" enum:"ui-portal,media-server,named-port"`
	Relayed    bool                   `json:"relayed"`
	NeedsRelay bool                   `json:"needsRelay" doc:"Its last verdict is Needs a relay, so the step ticks it unless IPv6 is enough is on"`
	IPv6Enough bool                   `json:"ipv6Enough"`
	Port       api.Nullable[portView] `json:"port" doc:"Null unless the kind is named-port"`
}

type nameCheck struct {
	Name    string       `json:"name"`
	Verdict string       `json:"verdict" enum:"only,missing,mixed,aaaa-elsewhere,cloudflare,caa"`
	Want    relayAddrs   `json:"want" doc:"The records the name needs"`
	Seen    []seenRecord `json:"seen" nullable:"false" doc:"What the Relay Node's lookup found"`
	Until   *time.Time   `json:"until,omitempty" doc:"When the last address that isn't the Relay Node's expires from caches; absent with none"`
	Problem string       `json:"problem,omitempty" doc:"Why the Relay Node's lookup of the name failed and when it looks again; absent when the lookup worked, and verdict then says what the records lack"`
}

type relayAddrs struct {
	A    string `json:"a" doc:"The Relay Node's public IPv4 address"`
	AAAA string `json:"aaaa" doc:"Its global IPv6 address; empty when it has none, and the name then needs no AAAA record"`
}

type seenRecord struct {
	Type       string `json:"type" enum:"a,aaaa,caa"`
	Value      string `json:"value"`
	TTLSeconds int64  `json:"ttlSeconds" doc:"0 when the lookup didn't report one"`
	Relay      bool   `json:"relay" doc:"The address is the Relay Node's"`
}

type plexStep struct {
	Exposure string   `json:"exposure" format:"uuid"`
	Server   string   `json:"server" doc:"The Plex server's name"`
	URLs     []string `json:"urls" nullable:"false" doc:"The Relay Node's URLs for Plex's custom server access URLs, IPv4 first"`
	Listed   bool     `json:"listed" doc:"Plex lists every one of them"`
	Writes   bool     `json:"writes" doc:"SlipStream can add them itself; false shows the value to add by hand"`
}

type addressStep struct {
	Offer   string `json:"offer,omitempty" doc:"The https:// Address to offer once the certificate for the name is valid; absent before"`
	Current string `json:"current" doc:"The Address today; empty while none is set"`
}

type plexURLsOutput struct{ Body plexURLs }

type plexURLs struct {
	Wrote  bool     `json:"wrote" doc:"SlipStream added the URLs to Plex"`
	Manual []string `json:"manual" nullable:"false" doc:"What to add in Plex by hand while SlipStream can't write it; empty once it wrote"`
}
