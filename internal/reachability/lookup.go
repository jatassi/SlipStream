package reachability

import (
	"context"
	"errors"
	"net/netip"

	"github.com/jatassi/slipstream/internal/netmodel"
	"github.com/jatassi/slipstream/internal/reachability/internal/db"
	"github.com/jatassi/slipstream/internal/reachability/judge"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/storage"
)

// LookupFrom is node's lookup of host, its CAA set included.
func (r *Reachability) LookupFrom(ctx context.Context, node role.NodeID, host string) (judge.DNSAnswer, error) {
	return r.lookup(ctx, node, host, true)
}

// CheckName judges node's lookup of name against node's own addresses. ca
// is the CA's CAA identity, empty for a certificate from files.
func (r *Reachability) CheckName(ctx context.Context, node role.NodeID, name, ca string) (judge.NameCheck, error) {
	want, err := r.relayAddrs(ctx, node)
	if err != nil {
		return judge.NameCheck{}, err
	}
	a, err := r.lookup(ctx, node, name, ca != "")
	if err != nil {
		return judge.NameCheck{}, err
	}
	return judge.NameCheckOf(a, want, ca), nil
}

func (r *Reachability) relayAddrs(ctx context.Context, node role.NodeID) (judge.RelayAddrs, error) {
	var want judge.RelayAddrs
	err := r.cfg.Library.Read(ctx, func(ctx context.Context, rd storage.Reader[storage.Library]) error {
		var err error
		want, err = r.relayAddrsIn(ctx, db.New(rd), node)
		return err
	})
	return want, err
}

// relayAddrsIn is node's Public4 and Global6 from its stored facts, zero
// before a unit read them.
func (r *Reachability) relayAddrsIn(ctx context.Context, q *db.Queries, node role.NodeID) (judge.RelayAddrs, error) {
	row, err := q.GetNode(ctx, node)
	if errors.Is(err, storage.ErrNoRows) {
		return judge.RelayAddrs{}, nil
	} else if err != nil {
		return judge.RelayAddrs{}, err
	}
	s, err := storedOf(row)
	if err != nil || !s.read {
		return judge.RelayAddrs{}, err
	}
	pins, err := pinsIn(ctx, q)
	if err != nil {
		return judge.RelayAddrs{}, err
	}
	return addrsOf(r.cfg.Rules, s.facts, pins[node]), nil
}

// addrsOf is the addresses players reach a Node at: its Public4 unless
// it sits behind CGNAT, and its Stable IPv6 address or else its first
// stable Global IPv6 one.
func addrsOf(rules netmodel.Rules, nf netmodel.NetworkFacts, pin netip.Addr) judge.RelayAddrs {
	a := judge.RelayAddrs{Global6: pin}
	if c, _ := rules.Classify(nf.Observed()); c != netmodel.CGNAT {
		a.Public4 = rules.Public4(nf.Observed())
	}
	for _, i := range nf.Interfaces {
		for _, x := range i.Addrs {
			if ad := x.Prefix.Addr(); !a.Global6.IsValid() && !i.Tunnel && ad.Is6() && rules.Global(ad) && x.Temporary != netmodel.Yes {
				a.Global6 = ad
			}
		}
	}
	return a
}
