package reachabilityapi

import (
	"context"
	"net/netip"
	"strconv"
	"time"

	"github.com/jatassi/slipstream/internal/api"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/netmodel"
	"github.com/jatassi/slipstream/internal/reachability"
	"github.com/jatassi/slipstream/internal/reachability/judge"
)

func (h handlers) relaySetup(ctx context.Context, admin identity.Admin, _ *struct{}) (*relaySetupOutput, error) {
	s, err := h.open().RelaySetup(ctx, admin)
	if err != nil {
		return nil, err
	}
	return &relaySetupOutput{Body: relaySetupOf(s)}, nil
}

func relaySetupOf(s reachability.RelaySetup) relaySetup {
	out := relaySetup{
		Lead: "node-address", Candidates: []relayCandidate{}, Listeners: []relayListener{}, Exposures: []relayExposure{}, Plex: []plexStep{},
		Address: addressStep{Offer: s.Offer, Current: s.Address.String()}, Status: statusOf(s.Page), RecheckMs: s.RecheckEvery.Milliseconds(),
	}
	if s.ControllerOpen {
		out.Lead = "join-code"
	}
	for _, c := range s.Candidates {
		out.Candidates = append(out.Candidates, relayCandidate{NodeID: c.Node.String(), Name: c.Name, Public4: c.Public4.String(), Caveats: []string{}})
	}
	if s.Holder != nil {
		out.Holder = api.Some(seatOf(*s.Holder))
	}
	if s.Draining != nil {
		out.Draining = api.Some(seatOf(*s.Draining))
	}
	ports := map[judge.ExposureID]uint16{}
	for _, rt := range s.Page.Routes {
		e := rt.Exposure
		ports[e.ID] = judge.HTTPSPort
		if e.Kind != judge.UIPortal {
			ports[e.ID] = judge.Exposure{Public: e.Public, Port: e.Port}.PublicPort()
		}
		x := relayExposure{ID: e.ID.String(), Label: rt.Subject, Kind: reachability.KindName(e.Kind), Relayed: e.Relayed,
			NeedsRelay: rt.Judged && rt.Result.Verdict == judge.NeedsRelay, IPv6Enough: e.IPv6Enough, Port: exposureViewOf(e, rt.Subject).Port}
		out.Exposures = append(out.Exposures, x)
	}
	for _, l := range s.Listeners {
		v := relayListener{Forward: l.Forward.String(), Family: map[netmodel.Family]string{netmodel.IPv4: "ipv4", netmodel.IPv6: "ipv6"}[l.Family], Bound: l.Bound}
		if !l.Bound && s.Holder != nil {
			v.Problem = "Free port " + strconv.Itoa(int(ports[l.Forward])) + " on " + s.Holder.Name + ". Another program is using it."
		}
		out.Listeners = append(out.Listeners, v)
	}
	if s.DNS != nil {
		out.DNS = api.Some(nameCheckOf(*s.DNS, s.Holder.Name, s.RecheckEvery))
	}
	for _, p := range s.Plex {
		out.Plex = append(out.Plex, plexStep{Exposure: p.Exposure.String(), Server: p.Server, URLs: append([]string{}, p.URLs...), Listed: p.Listed, Writes: s.Writes})
	}
	return out
}

func seatOf(s reachability.RelaySeat) relaySeat {
	v := relaySeat{NodeID: s.Node.String(), Name: s.Name, Standing: "offline"}
	if s.InStep {
		v.Standing = "online"
	}
	if s.Public4.IsValid() {
		v.Public4 = s.Public4.String()
	}
	if s.Global6.IsValid() {
		v.Global6 = s.Global6.String()
	}
	return v
}

var verdictNames = map[judge.NameVerdict]string{
	judge.NamesOnlyRelay: "only", judge.NoRecord: "missing", judge.MixedA: "mixed",
	judge.AAAAElsewhere: "aaaa-elsewhere", judge.BehindCloudflare: "cloudflare", judge.CAALeavesOut: "caa",
}

func nameCheckOf(n reachability.NameLookup, relay string, recheck time.Duration) nameCheck {
	v := nameCheck{Name: n.Name, Verdict: "missing", Seen: []seenRecord{}}
	if n.Failed {
		v.Problem = relay + " couldn't look up " + n.Name + ". SlipStream looks it up again in " + strconv.Itoa(int(recheck.Seconds())) + " seconds."
		return v
	}
	c, a := n.Check, n.Answer
	v.Verdict = verdictNames[c.Verdict]
	if c.Want.Public4.IsValid() {
		v.Want.A = c.Want.Public4.String()
	}
	if c.Want.Global6.IsValid() {
		v.Want.AAAA = c.Want.Global6.String()
	}
	if !c.Until.IsZero() {
		v.Until = &c.Until
	}
	for _, set := range []struct {
		kind  string
		addrs []netip.Addr
		ttls  []uint32
		want  netip.Addr
	}{{"a", a.A, a.TTLA, c.Want.Public4}, {"aaaa", a.AAAA, a.TTLAAAA, c.Want.Global6}} {
		for i, x := range set.addrs {
			r := seenRecord{Type: set.kind, Value: x.String(), Relay: x == set.want}
			if i < len(set.ttls) {
				r.TTLSeconds = int64(set.ttls[i])
			}
			v.Seen = append(v.Seen, r)
		}
	}
	for _, r := range a.CAA {
		v.Seen = append(v.Seen, seenRecord{Type: "caa", Value: r.Tag + " " + r.Value})
	}
	return v
}
