package netfacts

import (
	"context"
	"crypto/rand"
	"embed"
	"errors"
	"fmt"
	"net/netip"
	"slices"
	"sync"
	"time"

	"github.com/jatassi/slipstream/internal/netfacts/gateway"
	"github.com/jatassi/slipstream/internal/netfacts/internal/db"
	"github.com/jatassi/slipstream/internal/netmodel"
	"github.com/jatassi/slipstream/internal/storage"
)

//go:embed schema/*.sql
var schemaFiles embed.FS

// Schema is netfacts' set in every Node's local.db: the router mappings
// the Node asked for.
func Schema() storage.Schema[storage.Local] {
	return storage.NewSchema[storage.Local]("netfacts", schemaFiles)
}

// Want is a port the network intent asks this Node to map: TCP from
// External on its router to Internal here, through the router's IPv6
// firewall to Addr for a pinhole.
type Want struct {
	Family             netmodel.Family
	Addr               netip.Addr
	External, Internal uint16
}

// mapper keeps this Node's router mappings and pinholes to its wants. Its
// rows in local.db are what it holds, so a restart still deletes what it
// mapped.
type mapper struct {
	// reconciling holds one reconcile at a time, so a pass and a Release
	// never both delete the same row's mapping. It guards epochs and lost.
	reconciling sync.Mutex
	local       *storage.DB[storage.Local]
	client      *gateway.Client
	// description names this Node's UPnP entries, by which it knows its
	// own when local.db lost their rows.
	description string
	timings     Timings
	// at is the router a row's gateway address names, as the row's
	// address reaches it.
	at func(ctx context.Context, family netmodel.Family, gw netip.AddrPort, local netip.Addr) (gateway.Target, error)
	// epochs is each router's last PCP epoch and lost when it last forgot
	// its mappings, by gateway address. A Node restart seeds them again.
	epochs map[string]gateway.Epoch
	lost   map[string]time.Time
}

// side is one family's router for one reconcile.
type side struct {
	family netmodel.Family
	// router is nil when unknown, and the reconcile only deletes.
	router *gateway.Target
	speaks map[netmodel.MapProtocol]netmodel.Tri
	// shut is an IGD:2 firewall that lets no program open a pinhole, which
	// refuses one without being asked.
	shut  bool
	epoch gateway.Epoch
	// listed is the IPv4 router's UPnP entries, for the sweep of this
	// Node's entries with no row.
	listed []netmodel.Forward
}

func side4(router *gateway.Target, g netmodel.Gateway, epoch gateway.Epoch) side {
	return side{
		family: netmodel.IPv4, router: router, epoch: epoch, listed: g.Forwards,
		speaks: map[netmodel.MapProtocol]netmodel.Tri{netmodel.MapPCP: g.Protocols.PCP, netmodel.MapNATPMP: g.Protocols.NATPMP, netmodel.MapUPnP: g.Protocols.UPnP},
	}
}

func side6(router *gateway.Target, r gateway.Read6) side {
	return side{
		family: netmodel.IPv6, router: router, epoch: r.Epoch, shut: r.Inbound == netmodel.No,
		speaks: map[netmodel.MapProtocol]netmodel.Tri{netmodel.MapPCP: r.Protocols.PCP, netmodel.MapIGD2Pinhole: r.Protocols.IGD2},
	}
}

// order is the protocols a new mapping of each family asks by, first
// choice first.
var order = map[netmodel.Family][]netmodel.MapProtocol{
	netmodel.IPv4: {netmodel.MapPCP, netmodel.MapNATPMP, netmodel.MapUPnP},
	netmodel.IPv6: {netmodel.MapPCP, netmodel.MapIGD2Pinhole},
}

// first is the protocol a new mapping asks s's router by, 0 when it
// answered none.
func (s side) first() netmodel.MapProtocol {
	for _, p := range order[s.family] {
		if s.speaks[p] == netmodel.Yes {
			return p
		}
	}
	return 0
}

// key is what a row holds: one port, and for a pinhole one address.
type key struct {
	family netmodel.Family
	addr   netip.Addr
	port   uint16
}

func (w Want) key() key { return key{w.Family, w.Addr, w.Internal} }

var methods = map[netmodel.MapProtocol]string{
	netmodel.MapPCP: "pcp", netmodel.MapNATPMP: "nat-pmp", netmodel.MapUPnP: "upnp", netmodel.MapIGD2Pinhole: "igd2-pinhole",
}

var refusals = map[netmodel.MapRefusal]string{
	netmodel.OtherPort: "other-port", netmodel.NotAuthorized: "not-authorized", netmodel.NoAnswer: "refused", netmodel.AddressMismatch: "address-mismatch",
}

func methodOf(s string) netmodel.MapProtocol {
	for m, name := range methods {
		if name == s {
			return m
		}
	}
	panic("netfacts: a mapping row's method is " + s)
}

func refusalOf(s *string) netmodel.MapRefusal {
	if s == nil {
		return netmodel.RefusedNone
	}
	for r, name := range refusals {
		if name == *s {
			return r
		}
	}
	panic("netfacts: a mapping row's refusal is " + *s)
}

// rowFamily is a row's family, which a CHECK keeps to 4 or 6.
func rowFamily(row db.NetfactsMapping) netmodel.Family {
	if row.Family == int64(netmodel.IPv6) {
		return netmodel.IPv6
	}
	return netmodel.IPv4
}

// wantOf is the want row holds.
func wantOf(row db.NetfactsMapping) Want {
	w := Want{Family: rowFamily(row), External: uint16(row.ExternalPort), Internal: uint16(row.Port)} //nolint:gosec // G115: CHECKs keep both ports in 1-65535
	if w.Family == netmodel.IPv6 {
		w.Addr = netip.AddrFrom16([16]byte(row.Addr))
	}
	return w
}

// addrColumn is a row's addr: a pinhole's address, or 16 zero bytes for
// an IPv4 mapping, which names none.
func addrColumn(a netip.Addr) []byte {
	if !a.IsValid() {
		return make([]byte, 16)
	}
	return a.AsSlice()
}

// reconcile maps each wanted port of s's family on s's router, by the
// first protocol it speaks, renews what is due, and deletes every other
// mapping of that family this Node holds: each row's at the router it
// went to, and each UPnP entry s lists that carries this Node's
// description and has no row. Rows of the other family are left as they
// are. With no router it only deletes.
func (m *mapper) reconcile(ctx context.Context, s side, want []Want) error {
	m.reconciling.Lock()
	defer m.reconciling.Unlock()
	rows, err := m.rows(ctx)
	if err != nil {
		return err
	}
	rows = slices.DeleteFunc(rows, func(r db.NetfactsMapping) bool { return rowFamily(r) != s.family })
	want = slices.DeleteFunc(slices.Clone(want), func(w Want) bool { return w.Family != s.family })
	held, errs := m.keep(ctx, rows, s.router, want)
	if s.router == nil {
		return errors.Join(errs...)
	}
	m.observe(s.router.PCP.String(), s.epoch)
	for _, w := range want {
		if err := m.hold(ctx, s, w, held); err != nil {
			errs = append(errs, err)
		}
	}
	for _, f := range s.listed {
		if f.Description != m.description || slices.ContainsFunc(rows, func(r db.NetfactsMapping) bool { return r.ExternalPort == int64(f.External) }) ||
			slices.ContainsFunc(want, func(w Want) bool { return w.External == f.External }) {
			continue
		}
		if err := m.client.Unmap(ctx, *s.router, gateway.Ask{Method: netmodel.MapUPnP, External: f.External, Internal: f.Internal}); err != nil {
			errs = append(errs, fmt.Errorf("delete the router's entry for port %d: %w", f.External, err))
		}
	}
	return errors.Join(errs...)
}

// observe takes router's PCP epoch e, zero when it doesn't speak PCP, and
// notes when the router lost its mappings.
func (m *mapper) observe(router string, e gateway.Epoch) {
	if e.At.IsZero() {
		return
	}
	if m.epochs[router].Lost(e) {
		m.lost[router] = e.At
	}
	m.epochs[router] = e
}

// keep drops each row that isn't a want on router, and answers the rows
// still held: the kept ones and those whose drop failed.
func (m *mapper) keep(ctx context.Context, rows []db.NetfactsMapping, router *gateway.Target, want []Want) (map[key]db.NetfactsMapping, []error) {
	var errs []error
	held := map[key]db.NetfactsMapping{}
	for _, row := range rows {
		w := wantOf(row)
		if router != nil && row.Gateway == router.PCP.String() && slices.Contains(want, w) {
			held[w.key()] = row
			continue
		}
		if err := m.drop(ctx, row); err != nil {
			errs = append(errs, err)
			held[w.key()] = row
		}
	}
	return held, errs
}

// hold maps w on s's router unless a row already holds it and isn't due,
// or a row for it waits to be deleted elsewhere. A row not refused keeps
// its protocol, nonce and pinhole; a refused one asks by the first
// protocol the router speaks.
func (m *mapper) hold(ctx context.Context, s side, w Want, held map[key]db.NetfactsMapping) error {
	row, ok := held[w.key()]
	if ok && (row.Gateway != s.router.PCP.String() || row.ExternalPort != int64(w.External) || !m.due(row, time.Now())) {
		return nil
	}
	a := gateway.Ask{Family: w.Family, Addr: w.Addr, External: w.External, Internal: w.Internal, Lifetime: m.timings.Mapping, Description: m.description}
	if ok && row.Refused == nil {
		a.Method = methodOf(row.Method)
		copy(a.Nonce[:], row.Nonce)
		if row.UniqueID != nil {
			a.UniqueID, a.Renew = uint16(*row.UniqueID), true //nolint:gosec // G115: a CHECK keeps unique_id in 0-65535
		}
	} else {
		a.Method = s.first()
		_, _ = rand.Read(a.Nonce[:])
	}
	if a.Method == 0 {
		return nil
	}
	return m.ask(ctx, s, a)
}

// due is whether row's mapping is asked again: a row still asking, a
// grant past its renewal point or on a router that lost it since, a
// refusal as old as a renewal, or a retry at its time.
func (m *mapper) due(row db.NetfactsMapping, now time.Time) bool {
	granted, expires := row.GrantedAt.Time(), row.ExpiresAt.Time()
	switch {
	case row.Refused != nil:
		return !now.Before(row.AskedAt.Time().Add(m.renewal(m.timings.Mapping)))
	case !row.RetryAt.IsZero():
		return !now.Before(row.RetryAt.Time())
	case granted.IsZero():
		return true
	case row.Method == methods[netmodel.MapPCP] && granted.Before(m.lost[row.Gateway]):
		return true
	case expires.IsZero():
		return false
	}
	return !now.Before(granted.Add(m.renewal(expires.Sub(granted))))
}

// renewal is how far into lifetime a grant is asked again.
func (m *mapper) renewal(lifetime time.Duration) time.Duration {
	return time.Duration(float64(lifetime) * m.timings.RenewFraction)
}

// ask maps a on s's router, its row written asking before the call and
// settled by the router's answer after it. An IGD:2 firewall that is shut
// refuses it unasked.
func (m *mapper) ask(ctx context.Context, s side, a gateway.Ask) error {
	var nonce []byte
	if a.Method == netmodel.MapPCP {
		nonce = a.Nonce[:]
	}
	var asking db.NetfactsMapping
	err := m.local.Write(ctx, func(ctx context.Context, tx *storage.Tx[storage.Local]) error {
		var err error
		asking, err = db.New(tx).AskMapping(ctx, db.AskMappingParams{
			Family: int64(a.Family), Addr: addrColumn(a.Addr), Port: int64(a.Internal), Method: methods[a.Method], Gateway: s.router.PCP.String(),
			ExternalPort: int64(a.External), Nonce: nonce, AskedAt: storage.FromTime(time.Now()),
		})
		return err
	})
	if err != nil {
		return fmt.Errorf("record the mapping of port %d: %w", a.External, err)
	}
	got := gateway.Answer{Kind: gateway.Refused, Refused: netmodel.NotAuthorized}
	if a.Method != netmodel.MapIGD2Pinhole || !s.shut {
		if got, err = m.client.Map(ctx, *s.router, a); err != nil {
			return fmt.Errorf("map port %d: %w", a.External, err)
		}
	}
	r := settle(asking, got, time.Now(), m.timings)
	return m.local.Write(ctx, func(ctx context.Context, tx *storage.Tx[storage.Local]) error {
		return db.New(tx).SettleMapping(ctx, db.SettleMappingParams{
			GrantedAt: r.GrantedAt, ExpiresAt: r.ExpiresAt, ExternalAddr: r.ExternalAddr, UniqueID: r.UniqueID, Refused: r.Refused,
			Tries: r.Tries, RetryAt: r.RetryAt, Family: r.Family, Addr: r.Addr, Port: r.Port,
		})
	})
}

// settle is an asking row once the router answered a at now: granted, it
// holds the grant and counts no tries; refused, the refusal; asked to
// retry, one more try and when to ask again, or once t.PinholeTries
// answers in a row asked that, a refusal it didn't name.
func settle(row db.NetfactsMapping, a gateway.Answer, now time.Time, t Timings) db.NetfactsMapping {
	row.GrantedAt, row.ExpiresAt, row.ExternalAddr, row.Refused, row.RetryAt = storage.Time{}, storage.Time{}, nil, nil, storage.Time{}
	switch a.Kind {
	case gateway.Granted:
		row.GrantedAt, row.Tries = storage.FromTime(now), 0
		if a.Lifetime > 0 {
			row.ExpiresAt = storage.FromTime(now.Add(a.Lifetime))
		}
		if a.ExternalAddr.IsValid() {
			ext := a.ExternalAddr.As16()
			row.ExternalAddr = ext[:]
		}
		if row.Method == methods[netmodel.MapIGD2Pinhole] {
			row.UniqueID = new(int64(a.UniqueID))
		}
	case gateway.Refused:
		row.Refused = new(refusals[a.Refused])
	case gateway.Retry:
		row.Tries++
		if row.Tries >= int64(t.PinholeTries) {
			row.Refused = new(refusals[netmodel.NoAnswer])
			break
		}
		row.RetryAt = storage.FromTime(now.Add(a.After))
	}
	return row
}

// holds is whether the router may hold row's mapping: it wasn't refused,
// isn't waiting to be asked again, and a pinhole IGD:2 opened has the
// UniqueID that names it. A pinhole AddPinhole opened before a crash
// can't be named, and lapses at its lease.
func holds(row db.NetfactsMapping) bool {
	return row.Refused == nil && row.RetryAt.IsZero() && (row.Method != methods[netmodel.MapIGD2Pinhole] || row.UniqueID != nil)
}

// drop deletes row's mapping at the router it went to, when the router
// may hold one, then the row.
func (m *mapper) drop(ctx context.Context, row db.NetfactsMapping) error {
	if holds(row) {
		at, err := netip.ParseAddrPort(row.Gateway)
		if err != nil {
			return fmt.Errorf("read a mapping's router: %w", err)
		}
		w := wantOf(row)
		gw, err := m.at(ctx, w.Family, at, w.Addr)
		if err != nil {
			return err
		}
		a := gateway.Ask{Method: methodOf(row.Method), Family: w.Family, Addr: w.Addr, External: w.External, Internal: w.Internal}
		copy(a.Nonce[:], row.Nonce)
		if row.UniqueID != nil {
			a.UniqueID = uint16(*row.UniqueID) //nolint:gosec // G115: a CHECK keeps unique_id in 0-65535
		}
		if err := m.client.Unmap(ctx, gw, a); err != nil {
			return fmt.Errorf("delete the mapping of port %d: %w", a.External, err)
		}
	}
	return m.local.Write(ctx, func(ctx context.Context, tx *storage.Tx[storage.Local]) error {
		return db.New(tx).DeleteMapping(ctx, db.DeleteMappingParams{Family: row.Family, Addr: row.Addr, Port: row.Port})
	})
}

func (m *mapper) rows(ctx context.Context) ([]db.NetfactsMapping, error) {
	var rows []db.NetfactsMapping
	err := m.local.Read(ctx, func(ctx context.Context, r storage.Reader[storage.Local]) error {
		var err error
		rows, err = db.New(r).ListMappings(ctx)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("read this Node's router mappings: %w", err)
	}
	return rows, nil
}

// mappings is what this Node holds as facts: each grant, each refusal,
// each mapping waiting to be asked again, and a mapping still asking as
// one the router didn't answer.
func (m *mapper) mappings(ctx context.Context) ([]netmodel.Mapping, error) {
	rows, err := m.rows(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]netmodel.Mapping, 0, len(rows))
	for _, row := range rows {
		w := wantOf(row)
		mp := netmodel.Mapping{Family: w.Family, Addr: w.Addr, Protocol: methodOf(row.Method), External: w.External, Internal: w.Internal, Refused: refusalOf(row.Refused)}
		if row.ExternalAddr != nil {
			mp.ExternalAddr = netip.AddrFrom16([16]byte(row.ExternalAddr)).Unmap()
		}
		granted, expires := row.GrantedAt.Time(), row.ExpiresAt.Time()
		switch {
		case !row.RetryAt.IsZero():
			mp.Retry = row.RetryAt.Time()
		case granted.IsZero() && mp.Refused == netmodel.RefusedNone:
			mp.Refused = netmodel.NoAnswer
		case !expires.IsZero():
			mp.Lifetime, mp.Expires = expires.Sub(granted), expires
		}
		out = append(out, mp)
	}
	return out, nil
}
