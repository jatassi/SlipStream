package reachability

import (
	"context"
	"slices"
	"time"

	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/mediaserverlink"
	"github.com/jatassi/slipstream/internal/mediaservers"
	"github.com/jatassi/slipstream/internal/nodes"
	"github.com/jatassi/slipstream/internal/reachability/internal/db"
	"github.com/jatassi/slipstream/internal/reachability/judge"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/storage"
)

// RelaySetup is what each step of the Set up a Relay Node dialog reads.
type RelaySetup struct {
	// Page is Remote access: its status and every route.
	Page Page
	// ControllerOpen is the Controller's network class reading Open, so a
	// new server can use a Join Code.
	ControllerOpen bool
	// Candidates is every paired Node with a public IPv4 address.
	Candidates       []RelaySeat
	Holder, Draining *RelaySeat
	Listeners        []judge.RelayListener
	DNS              *NameLookup
	Plex             []PlexStep
	// Writes is SlipStream adding the Relay Node's URLs to Plex itself.
	Writes  bool
	Address identity.Address
	// Offer is the https:// Address the certificate's name allows once the
	// certificate is valid, empty before.
	Offer        string
	RecheckEvery time.Duration
}

type RelaySeat struct {
	Node   role.NodeID
	Name   string
	InStep bool
	judge.RelayAddrs
}

// NameLookup is the certificate's name looked up from the Relay Node.
// Failed is the lookup not answering.
type NameLookup struct {
	Name   string
	Answer judge.DNSAnswer
	Check  judge.NameCheck
	Failed bool
}

// PlexStep is one relayed Plex server's custom URLs: the relays', and
// whether Plex lists every one.
type PlexStep struct {
	Exposure judge.ExposureID
	Server   string
	URLs     []string
	Listed   bool
}

// RelaySetup reads the dialog. Its DNS step looks the name up from the
// Relay Node now.
func (r *Reachability) RelaySetup(ctx context.Context, admin identity.Admin) (RelaySetup, error) {
	page, err := r.RemoteAccess(ctx, admin)
	if err != nil {
		return RelaySetup{}, err
	}
	named, err := r.cfg.Roster.Names(ctx)
	if err != nil {
		return RelaySetup{}, err
	}
	out := RelaySetup{Page: page, Writes: mediaserverlink.PlexPrefsWriteMeasured(), RecheckEvery: r.cfg.DNSRecheck}
	holder, _ := r.relaySeats()
	var name string
	err = r.cfg.Library.Read(ctx, func(ctx context.Context, rd storage.Reader[storage.Library]) error {
		open, err := r.OpenIn(ctx, rd)
		if err != nil {
			return err
		}
		out.ControllerOpen = open[r.cfg.Roster.Self()]
		if err := r.seatsIn(ctx, rd, named, &out); err != nil {
			return err
		}
		if out.Plex, err = r.plexStepsIn(ctx, rd); err != nil {
			return err
		}
		if out.Address, err = identity.AddressIn(ctx, rd); err != nil {
			return err
		}
		name, err = r.cfg.Certs.Name(ctx, rd)
		return err
	})
	if err != nil {
		return RelaySetup{}, err
	}
	if live, ok := r.cfg.Relay.Live(holder); ok {
		out.Listeners = live.Listeners
	}
	if c := r.cfg.Certs.State(name); name != "" && c != nil && c.Valid && c.Name == name {
		out.Offer = "https://" + name
	}
	if name != "" && out.Holder != nil {
		out.DNS = r.lookUpName(ctx, *out.Holder, name)
	}
	return out, nil
}

// seatsIn fills out's candidates, Relay Node and draining relay from
// their stored addresses.
func (r *Reachability) seatsIn(ctx context.Context, rd storage.Reader[storage.Library], named map[role.NodeID]nodes.Named, out *RelaySetup) error {
	q := db.New(rd)
	seat := func(n role.NodeID) (RelaySeat, error) {
		addrs, err := r.relayAddrsIn(ctx, q, n)
		return RelaySeat{Node: n, Name: named[n].Name, InStep: r.cfg.Roster.InStep(n), RelayAddrs: addrs}, err
	}
	for id, n := range named {
		if n.Removed || id == r.cfg.Roster.Self() {
			continue
		}
		s, err := seat(id)
		if err != nil {
			return err
		}
		if s.Public4.IsValid() {
			out.Candidates = append(out.Candidates, s)
		}
	}
	slices.SortFunc(out.Candidates, func(a, b RelaySeat) int { return a.Node.Compare(b.Node.UUID) })
	holder, draining := r.relaySeats()
	for _, n := range []struct {
		id   role.NodeID
		into **RelaySeat
	}{{holder, &out.Holder}, {draining, &out.Draining}} {
		if n.id.IsZero() {
			continue
		}
		s, err := seat(n.id)
		if err != nil {
			return err
		}
		*n.into = &s
	}
	return nil
}

// lookUpName judges relay's lookup of name against relay's addresses.
func (r *Reachability) lookUpName(ctx context.Context, relay RelaySeat, name string) *NameLookup {
	a, err := r.LookupFrom(ctx, relay.Node, name)
	if err != nil {
		r.cfg.Log.WarnContext(ctx, "look up the certificate's name from the Relay Node", "name", name, "err", err)
		return &NameLookup{Name: name, Failed: true}
	}
	return &NameLookup{Name: name, Answer: a, Check: judge.NameCheckOf(a, relay.RelayAddrs, "")}
}

// plexStepsIn is each relayed Plex server's step, Listed once its last
// check found every URL among Plex's custom URLs.
func (r *Reachability) plexStepsIn(ctx context.Context, rd storage.Reader[storage.Library]) ([]PlexStep, error) {
	plex, err := r.relayedPlexIn(ctx, rd)
	if err != nil {
		return nil, err
	}
	recs, err := mediaservers.ServersIn(ctx, rd)
	if err != nil {
		return nil, err
	}
	q := db.New(rd)
	out := make([]PlexStep, 0, len(plex))
	for _, p := range plex {
		row, err := q.GetExposure(ctx, p.exposure.ID)
		if err != nil {
			return nil, err
		}
		doc, _ := serverDocOf(row)
		s := PlexStep{Exposure: p.exposure.ID, URLs: p.want, Listed: len(p.want) > 0}
		if i := slices.IndexFunc(recs, func(rec mediaservers.Record) bool { return rec.ID == p.exposure.Server }); i >= 0 {
			s.Server = recs[i].Name
		}
		for _, u := range p.want {
			s.Listed = s.Listed && slices.Contains(doc.Facts.Custom, u)
		}
		out = append(out, s)
	}
	return out, nil
}
