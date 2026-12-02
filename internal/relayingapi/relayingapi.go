// Package relayingapi is a Relay Node's Relay section, S52 (Relay Node):
// what it forwards, its traffic, its listeners and a pending move. Every
// operation translates HTTP; relaying decides.
package relayingapi

import (
	"net/http"
	"time"

	"github.com/jatassi/slipstream/internal/api"
)

var (
	nodeNotFound = api.NewCode(http.StatusNotFound, "node_not_found", "No Node has this id")
	notRelaying  = api.NewCode(http.StatusNotFound, "not_relaying", "This Node isn't a Relay Node")
)

func Routes(r *api.Router) {
	o := r.Owner("relaying", api.Admin)

	api.Register(o, api.Admin, api.Op{
		ID: "getNodeRelay", Method: http.MethodGet, Path: "/nodes/{id}/relay",
		Summary: "Get a Relay Node's Relay section: what it forwards, its traffic, its listeners and a pending move",
		Status:  http.StatusOK, Errors: []*api.Code{nodeNotFound, notRelaying, notBuiltYet},
	}, getNodeRelay)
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
