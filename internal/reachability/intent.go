package reachability

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/netip"
	"slices"
	"time"

	"google.golang.org/protobuf/types/known/emptypb"

	"github.com/jatassi/slipstream/internal/netmodel"
	netv1 "github.com/jatassi/slipstream/internal/pb/slipstream/network/v1"
	"github.com/jatassi/slipstream/internal/reachability/internal/db"
	"github.com/jatassi/slipstream/internal/reachability/judge"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/tasks"
)

// Intent is one Node's network intent: the relays, the forwards it is the
// target of, its Stable IPv6 address and its connection address family;
// then whether it watches, how often, how long a change must hold, the
// STUN servers it asks (absent: its own), the IPv6 addresses its Direct
// routes dial, and with "Open router ports automatically" on, the forwards
// it maps. A Node watches while it is the
// origin of a wanted Exposure or may test one, so with nothing wanted no
// Node sends anything.
func (r *Reachability) Intent(ctx context.Context, rd storage.Reader[storage.Library], node role.NodeID) (*netv1.Intent, error) {
	in, err := r.relayIntent(ctx, rd, node)
	if err != nil {
		return nil, err
	}
	wanted, err := wantedIn(ctx, rd)
	if err != nil || len(wanted) == 0 {
		return in, err
	}
	o, err := originsIn(ctx, rd, r.cfg.Roster.Self())
	if err != nil {
		return nil, err
	}
	if !r.watches(o, wanted, node) {
		return in, nil
	}
	s, _, err := settingsIn(ctx, rd)
	if err != nil {
		return nil, err
	}
	in.Watch, in.IntervalMs, in.WaitMs = true, s.watchEvery.Milliseconds(), s.changeWait.Milliseconds()
	if s.stun != nil {
		in.Stun = &netv1.StunList{Servers: *s.stun}
	}
	if in.Named6, err = named6In(ctx, rd, node); err != nil {
		return nil, err
	}
	in.Map, err = mapsIn(ctx, rd, node)
	return in, err
}

// named6In is each address a Direct IPv6 route from node dials, as node
// holds it.
func named6In(ctx context.Context, rd storage.Reader[storage.Library], node role.NodeID) ([][]byte, error) {
	q := db.New(rd)
	nf, ok, err := factsIn(ctx, q, node)
	if err != nil || !ok {
		return nil, err
	}
	rows, err := q.ListResults(ctx)
	if err != nil {
		return nil, err
	}
	var named []netip.Addr
	for _, row := range rows {
		res, err := resultOf(row)
		if err != nil {
			return nil, err
		}
		if r6, ok := res.judged.Routes[netmodel.IPv6]; ok && res.origin == node && r6.Kind == judge.Direct {
			for _, a := range r6.Dialed {
				if h, ok := held(nf, a); ok && !slices.Contains(named, h) {
					named = append(named, h)
				}
			}
		}
	}
	out := make([][]byte, 0, len(named))
	for _, a := range named {
		out = append(out, a.AsSlice())
	}
	return out, nil
}

// held is a as nf's Node holds it: a itself, or under NPTv6 the source
// whose STUN answer mapped to it.
func held(nf netmodel.NetworkFacts, a netip.Addr) (netip.Addr, bool) {
	if nf.Holds(a) {
		return a, true
	}
	return nf.Internal6(a)
}

var linkFamilies = map[string]netv1.LinkFamily{
	"auto": netv1.LinkFamily_LINK_FAMILY_AUTO, "ipv6": netv1.LinkFamily_LINK_FAMILY_IPV6, "ipv4": netv1.LinkFamily_LINK_FAMILY_IPV4,
}

var transportsOnWire = map[judge.Transport]netv1.Transport{judge.TCP: netv1.Transport_TRANSPORT_TCP, judge.UDP: netv1.Transport_TRANSPORT_UDP}

// relayIntent is the part of node's intent every Node gets whether or not
// it watches: the relays, the forwards whose target it is (the UI and
// portal's, on the Controller, with no local address), its Stable IPv6
// address and its connection address family.
func (r *Reachability) relayIntent(ctx context.Context, rd storage.Reader[storage.Library], node role.NodeID) (*netv1.Intent, error) {
	in := &netv1.Intent{LinkFamily: netv1.LinkFamily_LINK_FAMILY_AUTO}
	set, err := db.New(rd).GetNodeSetting(ctx, node)
	switch {
	case errors.Is(err, storage.ErrNoRows):
	case err != nil:
		return nil, err
	default:
		in.LinkFamily = linkFamilies[set.LinkFamily]
		if set.StableIpv6 != nil {
			a, err := netip.ParseAddr(*set.StableIpv6)
			if err != nil {
				return nil, fmt.Errorf("read the stable IPv6 address: %w", err)
			}
			in.StableIpv6 = a.AsSlice()
		}
	}
	holder, draining := r.relaySeats()
	if holder.IsZero() {
		return in, nil
	}
	for _, seat := range []struct {
		node role.NodeID
		into **netv1.Relay
	}{{holder, &in.Relay}, {draining, &in.DrainingRelay}} {
		if seat.node.IsZero() {
			continue
		}
		end, err := r.relayEndIn(ctx, rd, seat.node)
		if err != nil {
			return nil, err
		}
		*seat.into = end.wire()
	}
	t, err := r.Table(ctx, rd)
	if err != nil {
		return nil, err
	}
	for _, f := range t.Forwards {
		if f.Target == node {
			in.Targets = append(in.Targets, &netv1.Target{ForwardId: f.Exposure.Bytes(), Transport: transportsOnWire[f.Transport], Local: f.Local})
		}
	}
	return in, nil
}

// mapsIn is what node maps: with its "Open router ports automatically"
// on, the IPv4 forward and IPv6 pinholes each Exposure wants whose last
// check found a Direct route from node, once per family, address and
// external port.
func mapsIn(ctx context.Context, rd storage.Reader[storage.Library], node role.NodeID) ([]*netv1.MapWant, error) {
	q := db.New(rd)
	switch set, err := q.GetNodeSetting(ctx, node); {
	case errors.Is(err, storage.ErrNoRows):
		return nil, nil
	case err != nil:
		return nil, err
	case set.MapPorts == nil || *set.MapPorts == 0:
		return nil, nil
	}
	rows, err := q.ListResults(ctx)
	if err != nil {
		return nil, err
	}
	var out []*netv1.MapWant
	add := func(m *netv1.MapWant) {
		if !slices.ContainsFunc(out, func(o *netv1.MapWant) bool {
			return o.GetFamily() == m.GetFamily() && bytes.Equal(o.GetAddr(), m.GetAddr()) && o.GetExternal() == m.GetExternal()
		}) {
			out = append(out, m)
		}
	}
	for _, row := range rows {
		res, err := resultOf(row)
		if err != nil {
			return nil, err
		}
		if res.origin != node {
			continue
		}
		if fw := res.wants.Forward; fw != nil {
			add(&netv1.MapWant{Family: netv1.Family_FAMILY_IPV4, External: uint32(fw.External), Internal: uint32(fw.Internal)})
		}
		for _, p := range res.wants.Pinholes {
			add(&netv1.MapWant{Family: netv1.Family_FAMILY_IPV6, Addr: p.Addr.AsSlice(), External: uint32(p.Port), Internal: uint32(p.Port)})
		}
	}
	return out, nil
}

// watches is whether node is the origin of an Exposure or a candidate to
// test one: every Node but a Worker that serves it.
func (r *Reachability) watches(o origins, wanted []Exposure, node role.NodeID) bool {
	serving := r.cfg.Roster.Serving(role.Serving)
	for _, e := range wanted {
		origin, _ := o.of(e)
		if origin == node || node == o.self {
			return true
		}
		serves := contains(serving, node)
		if e.Kind == judge.MediaServer {
			rec := o.servers[e.Server]
			serves = node == rec.Reaching || node == rec.RunsOn
		}
		if !serves {
			return true
		}
	}
	return false
}

// Apply refuses every result: the network channel has none.
func (r *Reachability) Apply(context.Context, *storage.Tx[storage.Library], role.NodeID, *emptypb.Empty) error {
	return errors.New("the network channel has no results")
}

// Noted reruns the checks a Node's confirmed network change may move: the
// Exposures it is the origin of. Facts that keep the revision Noted last
// saw change nothing. At most one rerun per watch interval per Node; a
// watched revision that changes again inside it waits for the interval's
// end and marks the Node churning, which the next check shows.
func (r *Reachability) Noted(node role.NodeID, scope string) {
	if scope != string(role.Network) {
		return
	}
	f, ok := r.cfg.Facts(node)
	if !ok {
		return
	}
	r.mu.Lock()
	last, seen := r.revisions[node]
	r.revisions[node] = f.GetRevision()
	r.mu.Unlock()
	if seen && bytes.Equal(last, f.GetRevision()) {
		return
	}
	ctx := context.Background()
	var every time.Duration
	err := r.cfg.Library.Read(ctx, func(ctx context.Context, rd storage.Reader[storage.Library]) error {
		s, _, err := settingsIn(ctx, rd)
		every = s.watchEvery
		return err
	})
	if err != nil {
		r.cfg.Log.WarnContext(ctx, "read the watch interval", "err", err)
		return
	}
	now := r.now()
	r.mu.Lock()
	ranAt, ran := r.reruns[node]
	if ran && now.Sub(ranAt) < every && len(last) > 0 && len(f.GetRevision()) > 0 {
		r.churn[node] = true
		if !r.armed[node] {
			r.armed[node] = true
			time.AfterFunc(ranAt.Add(every).Sub(now), func() { r.rerun(node, true) })
		}
		r.mu.Unlock()
		return
	}
	r.mu.Unlock()
	r.rerun(node, false)
}

func (r *Reachability) rerun(node role.NodeID, churned bool) {
	ctx := context.Background()
	now := r.now()
	r.mu.Lock()
	r.reruns[node], r.freshAfter[node] = now, now
	r.armed[node] = false
	if !churned {
		delete(r.churn, node)
	}
	r.mu.Unlock()
	units, err := r.unitsOf(ctx, node)
	if err != nil {
		r.cfg.Log.WarnContext(ctx, "list the routes a network change moved", "err", err)
		return
	}
	r.start(ctx, units...)
}

// unitsOf is the units of the Exposures whose origin or last tester is
// node.
func (r *Reachability) unitsOf(ctx context.Context, node role.NodeID) ([]tasks.UnitKey, error) {
	var out []tasks.UnitKey
	err := r.cfg.Library.Read(ctx, func(ctx context.Context, rd storage.Reader[storage.Library]) error {
		wanted, err := wantedIn(ctx, rd)
		if err != nil {
			return err
		}
		o, err := originsIn(ctx, rd, r.cfg.Roster.Self())
		if err != nil {
			return err
		}
		testers, err := testersIn(ctx, rd)
		if err != nil {
			return err
		}
		for _, e := range wanted {
			if origin, _ := o.of(e); origin == node || testers[e.ID] == node {
				out = append(out, e.Unit())
			}
		}
		return nil
	})
	return out, err
}
