package reachability

import (
	"context"
	"errors"
	"net/netip"
	"slices"

	"github.com/jatassi/slipstream/internal/mediaservers"
	"github.com/jatassi/slipstream/internal/reachability/internal/db"
	"github.com/jatassi/slipstream/internal/reachability/judge"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/tasks"
)

// plexAddrs is where a relay serves a Plex on its public port, IPv4 first
// and IPv6 where the relay has one.
func plexAddrs(end relayEnd, port uint16) []netip.AddrPort {
	var out []netip.AddrPort
	for _, a := range []netip.Addr{end.public4, end.global6} {
		if a.IsValid() {
			out = append(out, netip.AddrPortFrom(a, port))
		}
	}
	return out
}

// plexURLs is a relay's URLs for Plex's custom server access URLs.
func plexURLs(end relayEnd, port uint16) []string {
	var out []string
	for _, a := range plexAddrs(end, port) {
		out = append(out, "http://"+a.String())
	}
	return out
}

// relayedPlex is a relayed Plex server's Exposure and what its custom URLs
// should be: the Relay Node's, then the draining relay's, with public the
// address it is published at, empty while the Relay Node has no IPv4.
type relayedPlex struct {
	exposure Exposure
	want     []string
	public   string
}

// relayedPlexIn is every relayed Plex server's Exposure in rd with the
// URLs the relays named now give it.
func (r *Reachability) relayedPlexIn(ctx context.Context, rd storage.Reader[storage.Library]) ([]relayedPlex, error) {
	wanted, err := wantedIn(ctx, rd)
	if err != nil {
		return nil, err
	}
	recs, err := mediaservers.ServersIn(ctx, rd)
	if err != nil {
		return nil, err
	}
	var ends []relayEnd
	holder, draining := r.relaySeats()
	for _, n := range []role.NodeID{holder, draining} {
		if n.IsZero() {
			continue
		}
		end, err := r.relayEndIn(ctx, rd, n)
		if err != nil {
			return nil, err
		}
		ends = append(ends, end)
	}
	var out []relayedPlex
	for _, e := range wanted {
		i := slices.IndexFunc(recs, func(rec mediaservers.Record) bool { return rec.ID == e.Server })
		if !e.Relayed || i < 0 || recs[i].Kind != judge.Plex {
			continue
		}
		port := judge.Exposure{Public: e.Public}.PublicPort()
		p := relayedPlex{exposure: e}
		for _, end := range ends {
			p.want = append(p.want, plexURLs(end, port)...)
		}
		if len(ends) > 0 && ends[0].public4.IsValid() {
			p.public = plexURLs(ends[0], port)[0]
		}
		out = append(out, p)
	}
	return out, nil
}

// SyncPlexURLs sets a relayed Plex server's custom URLs to the relays',
// and publishes it at the Relay Node's IPv4 address in the same Write.
func (r *Reachability) SyncPlexURLs(ctx context.Context, id judge.ExposureID) (PlexApplied, error) {
	if holder, _ := r.relaySeats(); holder.IsZero() {
		return PlexApplied{}, ErrRelayNotAssigned
	}
	var plex []relayedPlex
	err := r.cfg.Library.Read(ctx, func(ctx context.Context, rd storage.Reader[storage.Library]) error {
		var err error
		plex, err = r.relayedPlexIn(ctx, rd)
		return err
	})
	if err != nil {
		return PlexApplied{}, err
	}
	i := slices.IndexFunc(plex, func(p relayedPlex) bool { return p.exposure.ID == id })
	if i < 0 {
		return PlexApplied{}, ErrNotFound
	}
	return r.publishPlex(ctx, plex[i])
}

// publishRelayed sets every relayed Plex server's custom URLs to the
// relays named now.
func (r *Reachability) publishRelayed(ctx context.Context) {
	var plex []relayedPlex
	err := r.cfg.Library.Read(ctx, func(ctx context.Context, rd storage.Reader[storage.Library]) error {
		var err error
		plex, err = r.relayedPlexIn(ctx, rd)
		return err
	})
	if err != nil {
		r.cfg.Log.WarnContext(ctx, "read the relayed Plex servers", "err", err)
		return
	}
	for _, p := range plex {
		if _, err := r.publishPlex(ctx, p); err != nil {
			r.cfg.Log.WarnContext(ctx, "set a Plex server's custom URLs to the Relay Node's", "server", p.exposure.Server, "err", err)
		}
	}
}

func (r *Reachability) publishPlex(ctx context.Context, p relayedPlex) (PlexApplied, error) {
	also := func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		if p.public == "" {
			return nil
		}
		_, err := db.New(tx).SetPublic(ctx, db.SetPublicParams{ID: p.exposure.ID, Public: new(p.public)})
		return err
	}
	applied, err := r.cfg.PlexURLs(ctx, p.exposure.Server, p.want, also)
	if err != nil {
		return applied, err
	}
	r.changed(ctx, p.exposure.ID.UUID)
	r.start(ctx, p.exposure.Unit())
	return applied, nil
}

// RecheckRelayedPlex checks again each relayed Plex server whose last
// check didn't find node's URLs among plex.tv's connections, so a relay
// move sees plex.tv list the new relay.
func (r *Reachability) RecheckRelayedPlex(ctx context.Context, node role.NodeID) error {
	var units []tasks.UnitKey
	err := r.cfg.Library.Read(ctx, func(ctx context.Context, rd storage.Reader[storage.Library]) error {
		plex, err := r.relayedPlexIn(ctx, rd)
		if err != nil {
			return err
		}
		end, err := r.relayEndIn(ctx, rd, node)
		if err != nil {
			return err
		}
		q := db.New(rd)
		for _, p := range plex {
			row, err := q.GetExposure(ctx, p.exposure.ID)
			if errors.Is(err, storage.ErrNoRows) {
				continue
			}
			if err != nil {
				return err
			}
			if !lists(row, plexAddrs(end, judge.Exposure{Public: p.exposure.Public}.PublicPort())) {
				units = append(units, p.exposure.Unit())
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	r.start(ctx, units...)
	return nil
}

// lists is whether row's stored plex.tv connections list every one of
// addrs.
func lists(row db.ReachabilityExposure, addrs []netip.AddrPort) bool {
	doc, ok := serverDocOf(row)
	if !ok || len(addrs) == 0 {
		return false
	}
	for _, a := range addrs {
		if !slices.ContainsFunc(doc.Facts.Published, func(c judge.Connection) bool { return netip.AddrPortFrom(c.Addr, c.Port) == a }) {
			return false
		}
	}
	return true
}
