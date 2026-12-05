package reachability

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"slices"

	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/mediaservers"
	"github.com/jatassi/slipstream/internal/netmodel"
	"github.com/jatassi/slipstream/internal/reachability/internal/db"
	"github.com/jatassi/slipstream/internal/reachability/judge"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/storage"
)

// RelayedNames is every DNS name a relayed route depends on: the
// certificate's name and each relayed public address that isn't an IP
// literal.
func (r *Reachability) RelayedNames(ctx context.Context) ([]string, error) {
	var names []string
	err := r.cfg.Library.Read(ctx, func(ctx context.Context, rd storage.Reader[storage.Library]) error {
		t, err := r.Table(ctx, rd)
		if err != nil {
			return err
		}
		for _, f := range t.Forwards {
			if f.SNI != "" {
				names = append(names, f.SNI)
			}
		}
		rows, err := db.New(rd).ListRelayed(ctx)
		if err != nil {
			return err
		}
		for _, row := range rows {
			if e := relayedOf(row); e.Public != nil {
				if _, err := netip.ParseAddr(e.Public.Hostname()); err != nil {
					names = append(names, e.Public.Hostname())
				}
			}
		}
		return nil
	})
	slices.Sort(names)
	return slices.Compact(names), err
}

// NamesOnly is whether node's lookup of every host answers node's own
// addresses alone.
func (r *Reachability) NamesOnly(ctx context.Context, node role.NodeID, hosts []string) (bool, error) {
	want, err := r.relayAddrs(ctx, node)
	if err != nil {
		return false, err
	}
	for _, h := range hosts {
		a, err := r.lookup(ctx, node, h, false)
		if err != nil {
			return false, err
		}
		if judge.NameCheckOf(a, want, "").Verdict != judge.NamesOnlyRelay {
			return false, nil
		}
	}
	return true, nil
}

// PlexListsNew is whether plex.tv's stored listing of every relayed Plex
// holds node's IPv4 address on the route's public port. A Plex address is
// an IP literal, so DNS alone can't tell its viewers moved.
func (r *Reachability) PlexListsNew(ctx context.Context, node role.NodeID) (bool, error) {
	listed := true
	err := r.cfg.Library.Read(ctx, func(ctx context.Context, rd storage.Reader[storage.Library]) error {
		q := db.New(rd)
		want, err := r.relayAddrsIn(ctx, q, node)
		if err != nil {
			return err
		}
		recs, err := mediaservers.ServersIn(ctx, rd)
		if err != nil {
			return err
		}
		rows, err := q.ListRelayed(ctx)
		if err != nil {
			return err
		}
		for _, row := range rows {
			i := slices.IndexFunc(recs, func(s mediaservers.Record) bool { return s.ID == row.ServerID })
			if row.Public == nil || i < 0 || recs[i].Kind != judge.Plex {
				continue
			}
			u, err := url.Parse(*row.Public)
			if err != nil {
				return fmt.Errorf("read a relayed public address: %w", err)
			}
			port := judge.Exposure{Public: u}.PublicPort()
			doc, ok := serverDocOf(row)
			if !ok || !slices.ContainsFunc(doc.Facts.Published, func(c judge.Connection) bool {
				return c.Addr == want.Public4 && c.Port == port
			}) {
				listed = false
			}
		}
		return nil
	})
	return listed, err
}

// AddressAt is the Address and the paired Node its DNS names, as the UI
// and portal route's last check placed it in rd: the Relay Node or own
// proxy it goes through, else its origin. False while the UI and portal
// have no checked route.
func (r *Reachability) AddressAt(ctx context.Context, rd storage.Reader[storage.Library]) (address string, node role.NodeID, ok bool, err error) {
	wanted, err := wantedIn(ctx, rd)
	if err != nil {
		return "", role.NodeID{}, false, err
	}
	i := slices.IndexFunc(wanted, func(e Exposure) bool { return e.Kind == judge.UIPortal })
	if i < 0 {
		return "", role.NodeID{}, false, nil
	}
	addr, err := identity.AddressIn(ctx, rd)
	if err != nil || addr.IsZero() {
		return "", role.NodeID{}, false, err
	}
	row, err := db.New(rd).GetResult(ctx, wanted[i].ID)
	if errors.Is(err, storage.ErrNoRows) {
		return "", role.NodeID{}, false, nil
	}
	if err != nil {
		return "", role.NodeID{}, false, err
	}
	res, err := resultOf(row)
	if err != nil || !res.read {
		return "", role.NodeID{}, false, err
	}
	at := res.judged.Routes[netmodel.IPv4].ProxyNode
	if at.IsZero() {
		at = res.judged.Origin
	}
	return addr.String(), at, !at.IsZero(), nil
}
