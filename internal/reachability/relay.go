package reachability

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"slices"

	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/nodes"
	netv1 "github.com/jatassi/slipstream/internal/pb/slipstream/network/v1"
	"github.com/jatassi/slipstream/internal/reachability/internal/db"
	"github.com/jatassi/slipstream/internal/reachability/judge"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/tasks"
)

var (
	ErrRelayNotAssigned = errors.New("no Node has the Relaying Role")
	ErrAlwaysRelayed    = errors.New("a named port always goes through the Relay Node")
	ErrRelayedIPv6      = errors.New("the route goes through the Relay Node, so IPv6 is enough doesn't apply")
)

// CollisionError refuses a save whose forward's transport and public port
// something already has on the Relay Node.
type CollisionError struct {
	judge.Collision
	// Relay is the Relay Node's name, and With the route that has the
	// port, empty unless Kind is CollidesForward.
	Relay, With string
}

func (e *CollisionError) Error() string {
	return fmt.Sprintf("port %d on %s is taken", e.Port, e.Relay)
}

// relaySeats is the Relay Node and the Node draining Relaying during a
// move, zero for none: the roster lists the holder first.
func (r *Reachability) relaySeats() (holder, draining role.NodeID) {
	relays := r.cfg.Roster.Serving(role.Relaying)
	if len(relays) > 0 {
		holder = relays[0]
	}
	if len(relays) > 1 {
		draining = relays[1]
	}
	return holder, draining
}

// relayEnd is one relay as the Controller last saw it: its key and link
// addresses from the roster, its public addresses from its stored facts.
type relayEnd struct {
	name             string
	key              []byte
	links            []netip.AddrPort
	public4, global6 netip.Addr
	ports            judge.RelayPorts
}

func (r *Reachability) relayEndIn(ctx context.Context, rd storage.Reader[storage.Library], node role.NodeID) (relayEnd, error) {
	var e relayEnd
	peers, err := nodes.PeersIn(ctx, rd)
	if err != nil {
		return e, err
	}
	p := peers[node]
	e.name, e.key = p.Name, p.Key[:]
	for _, a := range p.Addresses {
		if ap, err := netip.ParseAddrPort(a); err == nil {
			e.links = append(e.links, ap)
		}
	}
	e.ports.Web = r.cfg.WebPort()
	if len(e.links) > 0 {
		e.ports.Link = e.links[0].Port()
	}
	addrs, err := r.relayAddrsIn(ctx, db.New(rd), node)
	e.public4, e.global6 = addrs.Public4, addrs.Global6
	return e, err
}

// wire is the relay as a Node's network intent names it: its key and the
// addresses its link takes, the public ones at its link port included.
func (e relayEnd) wire() *netv1.Relay {
	out := &netv1.Relay{Key: e.key}
	addrs := slices.Clone(e.links)
	for _, a := range []netip.Addr{e.public4, e.global6} {
		if ap := netip.AddrPortFrom(a, e.ports.Link); a.IsValid() && e.ports.Link != 0 && !slices.Contains(addrs, ap) {
			addrs = append(addrs, ap)
		}
	}
	for _, a := range addrs {
		out.Addresses = append(out.Addresses, &netv1.Endpoint{Ip: a.Addr().AsSlice(), Port: uint32(a.Port())})
	}
	return out
}

// collides refuses f when its transport and public port are taken on the
// Relay Node in t, the table as the same Write reads it.
func (r *Reachability) collides(ctx context.Context, tx *storage.Tx[storage.Library], t judge.Table, f judge.Forward) error {
	end, err := r.relayEndIn(ctx, tx, t.Holder)
	if err != nil {
		return err
	}
	c, hit := judge.Collides(t, f, end.ports)
	if !hit {
		return nil
	}
	ce := &CollisionError{Collision: c, Relay: end.name}
	if c.Kind == judge.CollidesForward {
		row, err := db.New(tx).GetExposure(ctx, c.With)
		if err != nil {
			return err
		}
		if ce.With, err = subjectIn(ctx, tx, exposureOf(row)); err != nil {
			return err
		}
	}
	return ce
}

// SetRelayed turns Through the Relay Node on or off for the UI and portal
// or a Media Server, and checks it again. Turning it on turns IPv6 is
// enough off.
func (r *Reachability) SetRelayed(ctx context.Context, _ identity.Admin, id judge.ExposureID, on bool) (Named, error) {
	holder, _ := r.relaySeats()
	var (
		e       Exposure
		subject string
		ipv6Off bool
	)
	err := r.cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		q := db.New(tx)
		row, err := q.GetExposure(ctx, id)
		switch {
		case errors.Is(err, storage.ErrNoRows):
			return ErrNotFound
		case err != nil:
			return err
		case row.Kind == KindName(judge.NamedPort):
			return ErrAlwaysRelayed
		case on && holder.IsZero():
			return ErrRelayNotAssigned
		}
		if _, err := q.SetRelayed(ctx, db.SetRelayedParams{ID: id, Relayed: int64(btoi(on))}); err != nil {
			return err
		}
		t, err := r.Table(ctx, tx)
		if err != nil {
			return err
		}
		if f, ok := t.Find(id); ok {
			if err := r.collides(ctx, tx, t, f); err != nil {
				return err
			}
		}
		ipv6Off = relay(&row, on)
		e = exposureOf(row)
		subject, err = subjectIn(ctx, tx, e)
		return err
	})
	if err != nil {
		return Named{}, err
	}
	r.touch(ctx)
	if on && e.Kind == judge.MediaServer {
		_, err := r.SyncPlexURLs(ctx, id)
		if err == nil {
			n, err := r.namedNow(ctx, id, subject)
			n.IPv6EnoughOff = ipv6Off
			return n, err
		}
		if !errors.Is(err, ErrNotFound) {
			r.cfg.Log.WarnContext(ctx, "publish a relayed Plex server at the Relay Node", "server", e.Server, "err", err)
		}
	}
	r.changed(ctx, id.UUID)
	r.start(ctx, e.Unit())
	return Named{Exposure: e, Subject: subject, IPv6EnoughOff: ipv6Off}, nil
}

// relay is SetRelayed's write on row, answering whether it turned IPv6 is
// enough off.
func relay(row *db.ReachabilityExposure, on bool) bool {
	off := on && row.Ipv6Enough == 1
	row.Relayed = int64(btoi(on))
	if off {
		row.Ipv6Enough = 0
	}
	return off
}

// namedNow reads id back after a write that changed its public address.
func (r *Reachability) namedNow(ctx context.Context, id judge.ExposureID, subject string) (Named, error) {
	var e Exposure
	err := r.cfg.Library.Read(ctx, func(ctx context.Context, rd storage.Reader[storage.Library]) error {
		row, err := db.New(rd).GetExposure(ctx, id)
		e = exposureOf(row)
		return err
	})
	return Named{Exposure: e, Subject: subject}, err
}

// WantPort sets a named port up through the Relay Node and starts its
// first check.
func (r *Reachability) WantPort(ctx context.Context, _ identity.Admin, p judge.PortSpec) (Named, error) {
	e := Exposure{ID: judge.ExposureID{UUID: storage.NewUUID()}, Kind: judge.NamedPort, WantedAt: r.now(), Relayed: true, Port: &p}
	err := r.writePort(ctx, e.ID, p, func(q *db.Queries, a portArgs) error {
		return q.InsertPort(ctx, db.InsertPortParams{ID: e.ID, WantedAt: storage.FromTime(e.WantedAt), Transport: a.transport, PublicPort: a.public, TargetNodeID: p.Target, LocalAddr: a.local})
	})
	if err != nil {
		return Named{}, err
	}
	return r.portSaved(ctx, e), nil
}

// EditPort changes a named port and checks it again.
func (r *Reachability) EditPort(ctx context.Context, _ identity.Admin, id judge.ExposureID, p judge.PortSpec) (Named, error) {
	var e Exposure
	err := r.writePort(ctx, id, p, func(q *db.Queries, a portArgs) error {
		n, err := q.UpdatePort(ctx, db.UpdatePortParams{ID: id, Transport: a.transport, PublicPort: a.public, TargetNodeID: p.Target, LocalAddr: a.local})
		if err == nil && n == 0 {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		row, err := q.GetExposure(ctx, id)
		e = exposureOf(row)
		return err
	})
	if err != nil {
		return Named{}, err
	}
	return r.portSaved(ctx, e), nil
}

type portArgs struct {
	transport, local *string
	public           *int64
}

// writePort saves a named port with save in one Write, refused while no
// Node has Relaying, when its target isn't a paired Node, or when its port
// is taken on the Relay Node.
func (r *Reachability) writePort(ctx context.Context, id judge.ExposureID, p judge.PortSpec, save func(*db.Queries, portArgs) error) error {
	if holder, _ := r.relaySeats(); holder.IsZero() {
		return ErrRelayNotAssigned
	}
	if err := r.live(ctx, p.Target); err != nil {
		return err
	}
	a := portArgs{transport: new(transportNames[p.Transport]), public: new(int64(p.Public)), local: new(p.Local)}
	return r.cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		t, err := r.Table(ctx, tx)
		if err != nil {
			return err
		}
		if err := r.collides(ctx, tx, t, judge.Forward{Exposure: id, Transport: p.Transport, Public: p.Public}); err != nil {
			return err
		}
		return save(db.New(tx), a)
	})
}

func (r *Reachability) portSaved(ctx context.Context, e Exposure) Named {
	r.touch(ctx)
	r.changed(ctx, e.ID.UUID)
	r.start(ctx, e.Unit())
	return Named{Exposure: e, Subject: forwardSubject(judge.Exposure{Kind: e.Kind, Port: e.Port}, nil)}
}

// relayView is what of the Relay Node moves its routes: who has Relaying,
// whether it is online, and who drains it.
type relayView struct {
	holder, draining role.NodeID
	online           bool
}

func (r *Reachability) relayViewNow() relayView {
	holder, draining := r.relaySeats()
	return relayView{holder: holder, draining: draining, online: !holder.IsZero() && r.cfg.Roster.InStep(holder)}
}

// relayChanged checks again every route through the relay when the relay
// view moved from was, and sets each relayed Plex server's custom URLs to
// the relays now named. It answers the view it acted on.
func (r *Reachability) relayChanged(ctx context.Context, was relayView) relayView {
	now := r.relayViewNow()
	if now == was {
		return now
	}
	var units []tasks.UnitKey
	err := r.cfg.Library.Read(ctx, func(ctx context.Context, rd storage.Reader[storage.Library]) error {
		var err error
		units, err = relayedUnitsIn(ctx, rd)
		return err
	})
	if err != nil {
		r.cfg.Log.WarnContext(ctx, "list the routes through the Relay Node", "err", err)
		return was
	}
	r.touch(ctx)
	r.start(ctx, units...)
	if now.holder != was.holder || now.draining != was.draining {
		r.publishRelayed(ctx)
	}
	return now
}

// relayedUnitsIn is the unit of every Exposure through the relay or whose
// last result placed a route through it.
func relayedUnitsIn(ctx context.Context, rd storage.Reader[storage.Library]) ([]tasks.UnitKey, error) {
	wanted, err := wantedIn(ctx, rd)
	if err != nil {
		return nil, err
	}
	results, err := resultsIn(ctx, db.New(rd))
	if err != nil {
		return nil, err
	}
	var out []tasks.UnitKey
	for _, e := range wanted {
		if res, ok := results[e.ID]; e.Relayed || ok && res.read && !relayNodeOf(res.judged).IsZero() {
			out = append(out, e.Unit())
		}
	}
	return out, nil
}

// relayNodeOf is the Node j's route through a relay goes through, zero
// when none does.
func relayNodeOf(j judge.Judged) role.NodeID {
	for _, fam := range j.Offered {
		if rt := j.Routes[fam]; rt.Kind == judge.ThroughRelay {
			return rt.ProxyNode
		}
	}
	return role.NodeID{}
}

// RelayedRoutes is how many routes go through the Relay Node.
func RelayedRoutes(ctx context.Context, rd storage.Reader[storage.Library]) (int64, error) {
	n, err := db.New(rd).CountRelayed(ctx)
	if err != nil {
		return 0, fmt.Errorf("count the relayed routes: %w", err)
	}
	return n, nil
}
