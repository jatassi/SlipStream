// Package relayingapi is a Relay Node's Relay section, S52 (Relay Node):
// what it forwards, its traffic, its listeners and a pending move. Every
// operation translates HTTP; relaying decides.
package relayingapi

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/jatassi/slipstream/internal/api"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/link"
	"github.com/jatassi/slipstream/internal/netmodel"
	"github.com/jatassi/slipstream/internal/reachability/judge"
	"github.com/jatassi/slipstream/internal/relaying"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/storage"
)

var (
	nodeNotFound = api.NewCode(http.StatusNotFound, "node_not_found", "No Node has this id")
	notRelaying  = api.NewCode(http.StatusNotFound, "not_relaying", "This Node isn't a Relay Node")
)

type Owner interface {
	// Relaying is false unless the Node is a Controller.
	Relaying() (*relaying.Control, bool)
}

func Routes(r *api.Router, n Owner) {
	o := r.Owner("relaying", api.Admin)
	h := handlers{n}

	api.Register(o, api.Admin, api.Op{
		ID: "getNodeRelay", Method: http.MethodGet, Path: "/nodes/{id}/relay",
		Summary: "Get a Relay Node's Relay section: what it forwards, its traffic, its listeners and a pending move",
		Status:  http.StatusOK, Errors: []*api.Code{nodeNotFound, notRelaying},
	}, h.getNodeRelay)
}

type handlers struct{ n Owner }

func (h handlers) getNodeRelay(ctx context.Context, _ identity.Admin, in *idInput) (*relayOutput, error) {
	c, ok := h.n.Relaying()
	if !ok {
		panic("relayingapi: an Admin operation ran on a Node that is no Controller")
	}
	u, err := storage.ParseUUID(in.ID)
	if err != nil {
		return nil, nodeNotFound
	}
	f, err := c.Figures(ctx, role.NodeID{UUID: u})
	switch {
	case errors.Is(err, relaying.ErrNodeNotFound):
		return nil, nodeNotFound
	case errors.Is(err, relaying.ErrNotRelaying):
		return nil, notRelaying
	case err != nil:
		return nil, err
	}
	return &relayOutput{Body: relayOf(f)}, nil
}

var (
	transports = map[judge.Transport]string{judge.TCP: "tcp", judge.UDP: "udp"}
	linkNames  = map[link.Transport]string{link.TCP: "tcp", link.UDP: "udp"}
	familyName = map[netmodel.Family]string{netmodel.IPv4: "ipv4", netmodel.IPv6: "ipv6"}
	waitingOn  = map[relaying.Waiting]string{relaying.WaitingForDNS: "dns", relaying.WaitingForPlex: "plex"}
)

func relayOf(f relaying.Figures) relay {
	out := relay{
		Forwards:  []forward{},
		Listeners: []listener{},
		Month:     traffic{In: f.Month.In, Out: f.Month.Out},
		Last30:    traffic{In: f.Last30.In, Out: f.Last30.Out},
	}
	for _, fw := range f.Forwards {
		out.Forwards = append(out.Forwards, forward{
			Exposure: fw.Exposure.String(), Label: fw.Label, Transport: transports[fw.Transport], PublicPort: int(fw.Public),
			Target: fw.Target.String(), Open: fw.Open, InBps: fw.InBps, OutBps: fw.OutBps,
		})
	}
	for _, l := range f.Listeners {
		out.Listeners = append(out.Listeners, listener{
			Transport: linkNames[l.Transport], PublicPort: int(l.Public), Family: familyName[l.Family], Bound: l.Err == "", Problem: l.Err,
		})
	}
	if m := f.Move; m != nil {
		out.Move = &move{From: m.From.String(), Since: m.Since, WaitingOn: []string{}}
		if !m.To.IsZero() {
			out.Move.To = m.To.String()
		}
		for _, w := range m.Waiting {
			out.Move.WaitingOn = append(out.Move.WaitingOn, waitingOn[w])
		}
	}
	return out
}

type idInput struct {
	ID string `path:"id" format:"uuid"`
}

type relayOutput struct{ Body relay }

type relay struct {
	Forwards  []forward  `json:"forwards" nullable:"false" doc:"Each route the Relay Node forwards"`
	Month     traffic    `json:"month" doc:"Bytes through it this UTC calendar month"`
	Last30    traffic    `json:"last30" doc:"Bytes through it in the last 30 UTC days"`
	Listeners []listener `json:"listeners" nullable:"false" doc:"Each public port per address family"`
	Move      *move      `json:"move,omitempty" doc:"The pending move off this Relay Node or onto it; absent without one"`
}

type forward struct {
	Exposure   string `json:"exposure" format:"uuid"`
	Label      string `json:"label" doc:"The route's name, as Remote access shows it"`
	Transport  string `json:"transport" enum:"tcp,udp"`
	PublicPort int    `json:"publicPort"`
	Target     string `json:"target" format:"uuid" doc:"The Node it forwards to"`
	Open       int    `json:"open" doc:"Connections open now"`
	InBps      int64  `json:"inBps" doc:"Bytes per second from players, now"`
	OutBps     int64  `json:"outBps" doc:"Bytes per second to players, now"`
}

type traffic struct {
	In  int64 `json:"in" doc:"Bytes from players"`
	Out int64 `json:"out" doc:"Bytes to players"`
}

type listener struct {
	Transport  string `json:"transport" enum:"tcp,udp"`
	PublicPort int    `json:"publicPort"`
	Family     string `json:"family" enum:"ipv4,ipv6"`
	Bound      bool   `json:"bound"`
	Problem    string `json:"problem,omitempty" doc:"Why it couldn't listen and what to do; absent while it listens"`
}

type move struct {
	From      string    `json:"from" format:"uuid" doc:"The old Relay Node, which keeps forwarding until the move ends"`
	To        string    `json:"to,omitempty" format:"uuid" doc:"The new Relay Node; absent when the Relaying Role was taken off with no other Node given it"`
	Since     time.Time `json:"since"`
	WaitingOn []string  `json:"waitingOn" enum:"dns,plex" nullable:"false" doc:"What the move still waits on: dns until DNS names only the new Relay Node, plex until plex.tv lists its URL"`
}
