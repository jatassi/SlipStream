package reachability

import (
	"bytes"
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"net/http"
	"net/netip"
	"slices"
	"time"

	"github.com/jatassi/slipstream/internal/netmodel"
	netv1 "github.com/jatassi/slipstream/internal/pb/slipstream/network/v1"
	"github.com/jatassi/slipstream/internal/reachability/judge"
	"github.com/jatassi/slipstream/internal/role"
)

// EchoPath is where a tester fetches the echo of the UI and portal.
const EchoPath = "/api/v1/remote-access/echo/"

func (r *Reachability) resolve(ctx context.Context, node role.NodeID, host string) (judge.DNSAnswer, error) {
	return r.lookup(ctx, node, host, false)
}

// lookup is node's lookup of host, with caa its CAA set.
func (r *Reachability) lookup(ctx context.Context, node role.NodeID, host string, caa bool) (judge.DNSAnswer, error) {
	resp, err := r.cfg.Network(node).Resolve(ctx, &netv1.ResolveRequest{Host: host, WantCaa: caa})
	if err != nil {
		return judge.DNSAnswer{}, err
	}
	errA, err1 := netmodel.Enum(int32(resp.GetErrorA()), judge.NoResolver)
	errAAAA, err2 := netmodel.Enum(int32(resp.GetErrorAaaa()), judge.NoResolver)
	if err := errors.Join(err1, err2); err != nil {
		return judge.DNSAnswer{}, fmt.Errorf("read the lookup error: %w", err)
	}
	a := judge.DNSAnswer{By: node, ErrA: errA, ErrAAAA: errAAAA, At: r.now()}
	a.A, a.TTLA = answersOf(resp.GetA(), resp.GetTtlA())
	a.AAAA, a.TTLAAAA = answersOf(resp.GetAaaa(), resp.GetTtlAaaa())
	for _, c := range resp.GetCaa() {
		a.CAA = append(a.CAA, judge.CAA{Tag: c.GetTag(), Value: c.GetValue()})
	}
	return a, nil
}

// answersOf is each address that parses, with its TTL when the Node
// reported one per address.
func answersOf(raw [][]byte, ttls []uint32) (as []netip.Addr, ts []uint32) {
	for i, b := range raw {
		x, err := netmodel.ParseAddr(b)
		if err != nil {
			continue
		}
		as = append(as, x)
		if len(ttls) == len(raw) {
			ts = append(ts, ttls[i])
		}
	}
	return as, ts
}

// test has the first eligible tester of each offered family connect to the
// public address as a player would, then connect back to the origin on a
// Direct route and to the origin from a paired proxy on an own-proxy one.
// A tester that can't be asked becomes a tester-away fact and the next is
// tried. No tester can play a UDP named port. The Relay Node then connects
// through its own forward and to each home IPv6 address offered beside it.
func (g *gathered) test(ctx context.Context, r *Reachability) {
	pl := judge.Place(g.f)
	for _, fam := range pl.Offered {
		if g.udp() {
			break
		}
		testers, _ := judge.Testers(g.f, pl, fam)
		for _, t := range testers {
			d, err := g.player(ctx, r, pl, t, fam)
			if err != nil {
				g.f.Skipped = append(g.f.Skipped, judge.Fact{ID: judge.FactTesterAway, Family: &fam, Params: judge.Params{Tester: t}})
				continue
			}
			g.f.Dials = append(g.f.Dials, d)
			g.legs(ctx, r, pl, t, fam)
			break
		}
	}
	if rel := g.f.Relay; rel != nil && r.cfg.Roster.InStep(rel.Node) {
		g.relayLeg(ctx, r)
		g.bypass(ctx, r, pl)
	}
}

func (g *gathered) udp() bool {
	return g.f.Exposure.Port != nil && g.f.Exposure.Port.Transport == judge.UDP
}

func (g *gathered) player(ctx context.Context, r *Reachability, pl judge.Placement, t role.NodeID, fam netmodel.Family) (judge.Dial, error) {
	req := &netv1.DialRequest{
		Target: &netv1.DialRequest_Host{Host: g.host}, Port: uint32(g.f.Exposure.PublicPort()),
		Family: netmodel.FamilyOnWire(fam), Scheme: schemeOnWire(g.scheme), Path: g.identityPath(),
	}
	if g.f.Exposure.Kind == judge.NamedPort {
		req.Target = &netv1.DialRequest_Addr{Addr: pl.Routes[fam].Proxy.AsSlice()}
	}
	var echoID, answer string
	if g.f.Exposure.Kind == judge.UIPortal {
		echoID, answer = r.echoes.issue(r.now(), r.cfg.Timings.Echo)
		req.Path = EchoPath + echoID
	}
	resp, err := r.cfg.Network(t).Dial(ctx, req)
	if echoID != "" {
		arrived := r.echoes.take(echoID)
		if err != nil {
			return judge.Dial{}, err
		}
		d, err := dialOf(judge.PlayerDial, t, fam, g.f.Exposure.PublicPort(), g.host, resp, func(body []byte) judge.IdentitySeen {
			if string(bytes.TrimSpace(body)) == answer {
				return judge.Matches
			}
			return judge.OtherIdentity
		})
		d.Echo = arrived
		return d, err
	}
	if err != nil {
		return judge.Dial{}, err
	}
	return dialOf(judge.PlayerDial, t, fam, g.f.Exposure.PublicPort(), g.host, resp, g.identity)
}

// relayLeg is the Relay Node's own connection to its public address on the
// forward's port, which proves the way from the relay to the service.
func (g *gathered) relayLeg(ctx context.Context, r *Reachability) {
	rel := g.f.Relay
	fwd, ok := rel.Forwards[g.f.Exposure.ID]
	if !ok || g.udp() {
		return
	}
	fam, at := netmodel.IPv4, rel.Public4
	if !at.IsValid() {
		fam, at = netmodel.IPv6, rel.Global6
	}
	if !at.IsValid() {
		return
	}
	resp, err := r.cfg.Network(rel.Node).Dial(ctx, &netv1.DialRequest{
		Target: &netv1.DialRequest_Addr{Addr: at.AsSlice()}, Port: uint32(fwd.Public), Family: netmodel.FamilyOnWire(fam),
		Scheme: schemeOnWire(g.scheme), Sni: g.host, Path: g.identityPath(),
	})
	if err != nil {
		return
	}
	if d, err := dialOf(judge.RelayLegDial, rel.Node, fam, fwd.Public, g.host, resp, g.identity); err == nil {
		rel.Leg[g.f.Exposure.ID] = judge.LegResult{Family: fam, Stage: d.Stage, TLS: d.TLS}
	}
}

// bypass has the Relay Node connect to each home IPv6 address a Media
// Server publishes beside its relayed route, on the port it publishes.
func (g *gathered) bypass(ctx context.Context, r *Reachability, pl judge.Placement) {
	for _, a := range pl.Bypass6 {
		port := g.f.Exposure.PublicPort()
		if i := slices.IndexFunc(g.f.Server.Published, func(c judge.Connection) bool { return c.Addr == a }); i >= 0 {
			port = g.f.Server.Published[i].Port
		}
		resp, err := r.cfg.Network(g.f.Relay.Node).Dial(ctx, &netv1.DialRequest{
			Target: &netv1.DialRequest_Addr{Addr: a.AsSlice()}, Port: uint32(port),
			Family: netmodel.FamilyOnWire(netmodel.IPv6), Scheme: netv1.Scheme_SCHEME_TCP,
		})
		if err != nil {
			continue
		}
		if d, err := dialOf(judge.BypassDial, g.f.Relay.Node, netmodel.IPv6, port, g.host, resp, g.identity); err == nil {
			g.f.Dials = append(g.f.Dials, d)
		}
	}
}

// legs are the connection back to the origin's public address from the
// tester on a Direct route, and from a paired proxy to the origin on an
// own-proxy route. Each target is derived here and vetted before it is
// sent.
func (g *gathered) legs(ctx context.Context, r *Reachability, pl judge.Placement, t role.NodeID, fam netmodel.Family) {
	fr := pl.Routes[fam]
	origin := g.f.Nodes[pl.Origin]
	public4 := r.cfg.Rules.Public4(origin.Observed())
	if fam != netmodel.IPv4 || !public4.IsValid() {
		return
	}
	switch {
	case fr.Kind == judge.Direct:
		target := netip.AddrPortFrom(public4, g.f.Exposure.PublicPort())
		if judge.Vet(g.f, pl, t, target, judge.FromPublic4) {
			g.connect(ctx, r, judge.ConnectBackDial, t, fam, target)
		}
	case fr.Kind == judge.OwnProxy && !fr.ProxyNode.IsZero() && r.cfg.Roster.InStep(fr.ProxyNode):
		target := netip.AddrPortFrom(public4, g.f.Exposure.Local)
		if judge.Vet(g.f, pl, fr.ProxyNode, target, judge.FromPublic4) {
			g.connect(ctx, r, judge.ProxyLegDial, fr.ProxyNode, fam, target)
		}
	}
}

func (g *gathered) connect(ctx context.Context, r *Reachability, kind judge.DialKind, t role.NodeID, fam netmodel.Family, target netip.AddrPort) {
	req := &netv1.DialRequest{
		Target: &netv1.DialRequest_Addr{Addr: target.Addr().AsSlice()}, Port: uint32(target.Port()), Family: netmodel.FamilyOnWire(fam),
		Scheme: schemeOnWire(g.scheme), Sni: g.host, Path: g.identityPath(),
	}
	resp, err := r.cfg.Network(t).Dial(ctx, req)
	if err != nil {
		return
	}
	if d, err := dialOf(kind, t, fam, target.Port(), g.host, resp, g.identity); err == nil {
		g.f.Dials = append(g.f.Dials, d)
	}
}

func schemeOnWire(s string) netv1.Scheme {
	switch s {
	case "https":
		return netv1.Scheme_SCHEME_HTTPS
	case "tcp":
		return netv1.Scheme_SCHEME_TCP
	}
	return netv1.Scheme_SCHEME_HTTP
}

// identityPath is where a Media Server says who it is without a sign-in.
func (g *gathered) identityPath() string {
	if g.kind == string(judge.Plex) {
		return "/identity"
	}
	return "/System/Info/Public"
}

// dialOf is the attempt that got furthest. The body is weighed here on the
// Controller: a tester never interprets identity. An answer no tester
// could give is refused.
func dialOf(kind judge.DialKind, t role.NodeID, fam netmodel.Family, port uint16, host string, resp *netv1.DialResponse, identity func([]byte) judge.IdentitySeen) (judge.Dial, error) {
	d := judge.Dial{Kind: kind, Tester: t, Family: fam}
	var best *netv1.Attempt
	for _, a := range resp.GetAttempts() {
		if best == nil || a.GetStage() > best.GetStage() {
			best = a
		}
	}
	if best == nil {
		return d, nil
	}
	if a, err := netmodel.ParseAddr(best.GetAddr()); err == nil {
		d.Addr = netip.AddrPortFrom(a, port)
	}
	var err error
	if d.Stage, err = netmodel.Enum(int32(best.GetStage()), judge.HTTPDone); err != nil {
		return d, fmt.Errorf("read the stage: %w", err)
	}
	if c := best.GetTls(); c != nil {
		problem, err := netmodel.Enum(int32(c.GetProblem()), judge.Handshake)
		if err != nil {
			return d, fmt.Errorf("read the TLS problem: %w", err)
		}
		d.TLS = &judge.TLSFacts{Problem: problem, Names: c.GetNames(), NotAfter: time.UnixMilli(c.GetNotAfterMs()).UTC()}
	}
	if d.Stage < judge.HTTPDone {
		return d, nil
	}
	status := int(best.GetStatus())
	switch {
	case status == http.StatusUnauthorized, status == http.StatusForbidden,
		status >= 300 && status < 400 && best.GetLocationHost() != "" && best.GetLocationHost() != host:
		d.Identity = judge.SignIn
	case status >= 200 && status < 300:
		d.Identity = identity(best.GetBody())
	default:
		d.Identity = judge.OtherIdentity
	}
	return d, nil
}

// identity is whether body names the Media Server SlipStream added: Plex's
// machineIdentifier, or Jellyfin's and Emby's Id.
func (g *gathered) identity(body []byte) judge.IdentitySeen {
	if g.ident != "" && g.ident == identityIn(body) {
		return judge.Matches
	}
	return judge.OtherIdentity
}

func identityIn(body []byte) string {
	var j struct {
		MediaContainer struct {
			MachineIdentifier string `json:"machineIdentifier"`
		} `json:"MediaContainer"`
		ID string `json:"Id"`
	}
	if json.Unmarshal(body, &j) == nil {
		return j.MediaContainer.MachineIdentifier + j.ID
	}
	var x struct {
		MachineIdentifier string `xml:"machineIdentifier,attr"`
	}
	if xml.Unmarshal(body, &x) == nil {
		return x.MachineIdentifier
	}
	return ""
}
