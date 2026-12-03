package handover

import (
	"context"

	"github.com/jatassi/slipstream/internal/link"
	linkv1 "github.com/jatassi/slipstream/internal/pb/slipstream/link/v1"
	"github.com/jatassi/slipstream/internal/role"
)

// PausedTrust is a paused half's peers: it pins the record's peer and
// refuses every other key at TLS. It welcomes with generation 0 and
// refuses every Pair.
type PausedTrust struct{ Peer link.Key }

func (t PausedTrust) Admit(k link.Key) link.Admission {
	if k == t.Peer {
		return link.Pinned{}
	}
	return link.Refused{}
}

func (PausedTrust) Pair(context.Context, link.Key, *linkv1.PairRequest) (*linkv1.PairResponse, error) {
	return &linkv1.PairResponse{Outcome: &linkv1.PairResponse_Refused{
		Refused: &linkv1.Refused{Reason: linkv1.RefusedReason_REFUSED_REASON_NOT_A_CONTROLLER},
	}}, nil
}

func (PausedTrust) Told(link.Key, link.Superseded) {}

func (PausedTrust) Redirected(link.Key, link.Redirect) {}

// OneRow is a paused half's rpc.Roster: the peer only, serving no Role.
type OneRow struct {
	ID   role.NodeID
	Peer link.Key
}

func (o OneRow) Key(id role.NodeID) (link.Key, bool) {
	if id != o.ID {
		return link.Key{}, false
	}
	return o.Peer, true
}

func (OneRow) Serves(role.Name, role.NodeID) bool { return false }
