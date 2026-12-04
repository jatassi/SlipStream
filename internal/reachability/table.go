package reachability

import (
	"context"
	"net"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/jatassi/slipstream/internal/mediaserverlink/link"
	"github.com/jatassi/slipstream/internal/mediaservers"
	"github.com/jatassi/slipstream/internal/reachability/internal/db"
	"github.com/jatassi/slipstream/internal/reachability/judge"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/storage"
)

var transportNames = map[judge.Transport]string{judge.TCP: "tcp", judge.UDP: "udp"}

// Table is the Relay Node's table as rd reads it. Every reader calls it
// inside its own transaction; nothing stores it.
func (r *Reachability) Table(ctx context.Context, rd storage.Reader[storage.Library]) (judge.Table, error) {
	rows, err := db.New(rd).ListRelayed(ctx)
	if err != nil {
		return judge.Table{}, err
	}
	name, err := r.cfg.Certs.Name(ctx, rd)
	if err != nil {
		return judge.Table{}, err
	}
	recs, err := mediaservers.ServersIn(ctx, rd)
	if err != nil {
		return judge.Table{}, err
	}
	in := judge.ForwardInputs{CertName: name, Servers: map[link.ServerID]judge.ServerAddr{}, Controller: r.cfg.Roster.Self()}
	if relays := r.cfg.Roster.Serving(role.Relaying); len(relays) > 0 {
		in.Holder = relays[0]
	}
	subjects := map[judge.ExposureID]string{}
	for _, rec := range recs {
		u, err := url.Parse(rec.Address)
		if err != nil {
			continue
		}
		in.Servers[rec.ID] = judge.ServerAddr{Reaching: rec.Reaching, Local: serverHostPort(u)}
	}
	for _, row := range rows {
		e := relayedOf(row)
		in.Exposures = append(in.Exposures, e)
		subjects[e.ID] = forwardSubject(e, recs)
	}
	t := judge.Forwards(in)
	through := make([]string, len(t.Forwards))
	for i, f := range t.Forwards {
		through[i] = subjects[f.Exposure]
	}
	r.mu.Lock()
	r.through = through
	r.mu.Unlock()
	return t, nil
}

// RoutesThrough is the names of the routes in the last derived table when
// node has Relaying or drains it. It never blocks on the library.
func (r *Reachability) RoutesThrough(node role.NodeID) []string {
	if !slices.Contains(r.cfg.Roster.Serving(role.Relaying), node) {
		return nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.through)
}

func relayedOf(row db.ReachabilityExposure) judge.Exposure {
	k, _ := ParseKind(row.Kind)
	e := judge.Exposure{ID: row.ID, Kind: k, Server: row.ServerID, Relayed: row.Relayed == 1, IPv6Enough: row.Ipv6Enough == 1}
	if row.Public != nil {
		e.Public, _ = url.Parse(*row.Public)
	}
	if k == judge.NamedPort {
		e.Port = &judge.PortSpec{Public: uint16(*row.PublicPort), Target: row.TargetNodeID, Local: *row.LocalAddr} //nolint:gosec // G115: the schema keeps public_port in 1..65535
		for tr, s := range transportNames {
			if s == *row.Transport {
				e.Port.Transport = tr
			}
		}
	}
	return e
}

// forwardSubject is how a route through the relay is named.
func forwardSubject(e judge.Exposure, recs []mediaservers.Record) string {
	switch e.Kind {
	case judge.MediaServer:
		if i := slices.IndexFunc(recs, func(s mediaservers.Record) bool { return s.ID == e.Server }); i >= 0 {
			return recs[i].Name
		}
	case judge.NamedPort:
		return strings.ToUpper(transportNames[e.Port.Transport]) + " port " + strconv.Itoa(int(e.Port.Public))
	case judge.UIPortal:
	}
	return uiSubject
}

// serverHostPort is u's host and port, the scheme's default port when it names
// none.
func serverHostPort(u *url.URL) string {
	if u.Port() != "" {
		return u.Host
	}
	port := "80"
	if u.Scheme == "https" {
		port = "443"
	}
	return net.JoinHostPort(u.Hostname(), port)
}
