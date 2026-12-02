package reachability

import (
	"context"
	"slices"

	"github.com/jatassi/slipstream/internal/netmodel"
	"github.com/jatassi/slipstream/internal/reachability/internal/db"
	"github.com/jatassi/slipstream/internal/reachability/judge"
	"github.com/jatassi/slipstream/internal/storage"
)

// CertificateRoute is certificates' name gate: whether a CA reaching name
// arrives at the Relay Node's 443 forward. ca is the CA's CAA identity,
// empty for a certificate from files.
func (r *Reachability) CertificateRoute(ctx context.Context, name, ca string) (judge.RouteCheck, error) {
	var (
		t    judge.Table
		want judge.RelayAddrs
	)
	err := r.cfg.Library.Read(ctx, func(ctx context.Context, rd storage.Reader[storage.Library]) error {
		var err error
		if t, err = r.Table(ctx, rd); err != nil || t.Holder.IsZero() {
			return err
		}
		want, err = r.relayAddrsIn(ctx, db.New(rd), t.Holder)
		return err
	})
	if err != nil || t.Holder.IsZero() {
		return judge.RouteCheck{}, err
	}
	rc := judge.RouteCheck{Assigned: true, Standing: judge.RelayAway}
	i := slices.IndexFunc(t.Forwards, func(f judge.Forward) bool { return f.Public == judge.HTTPSPort && f.SNI == name })
	if rc.Forward = i >= 0; rc.Forward {
		rc.Exposure = t.Forwards[i].Exposure
		rc.Listening = listening(r.cfg.Relay, t, t.Forwards[i].Exposure, want)
	}
	if !r.cfg.Roster.InStep(t.Holder) {
		return rc, nil
	}
	rc.Standing = judge.RelayInStep
	a, err := r.lookup(ctx, t.Holder, name, ca != "")
	if err != nil {
		return rc, err
	}
	rc.Name = judge.NameCheckOf(a, want, ca)
	return rc, nil
}

// listening is whether the holder bound fwd for every family it has an
// address in.
func listening(src RelaySource, t judge.Table, fwd judge.ExposureID, want judge.RelayAddrs) bool {
	live, ok := src.Live(t.Holder)
	if !ok {
		return false
	}
	for fam, a := range map[netmodel.Family]bool{netmodel.IPv4: want.Public4.IsValid(), netmodel.IPv6: want.Global6.IsValid()} {
		if a && !slices.ContainsFunc(live.Listeners, func(l judge.RelayListener) bool {
			return l.Forward == fwd && l.Family == fam && l.Bound
		}) {
			return false
		}
	}
	return true
}
