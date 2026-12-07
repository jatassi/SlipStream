package notifications

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"time"

	"github.com/jatassi/slipstream/internal/health"
	"github.com/jatassi/slipstream/internal/history"
	"github.com/jatassi/slipstream/internal/history/entry"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/mail"
	"github.com/jatassi/slipstream/internal/notifications/internal/db"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/works"
)

// releaseBound is how many entries one pass releases, so a backlog is many
// short Writes.
const releaseBound = 200

// bellTarget is the bell's name among told targets; a connection's is its
// id.
const bellTarget = "bell"

// event is an entry as notifications sends it.
type event struct {
	ID      EventID
	Kind    entry.Kind
	At      time.Time
	Subject []byte
	// Work is the one Work it is about, zero for none or many.
	Work works.WorkID
	// Items are a Health entry's items.
	Items []history.Item
}

// cut is a Health entry with only the items keys names, as its subject.
// Other kinds keep their subject.
func (e event) cut(keys []string) (event, error) {
	if !history.IsHealth(e.Kind) {
		return e, nil
	}
	e.Items = slices.DeleteFunc(slices.Clone(e.Items), func(it history.Item) bool { return !slices.Contains(keys, it.Key) })
	subject, err := json.Marshal(history.HealthFacts{Items: e.Items})
	if err != nil {
		return event{}, fmt.Errorf("encode the Health items of entry %d: %w", e.ID, err)
	}
	e.Subject = subject
	return e, nil
}

// bellView is what a release reads of the bell for one kind.
type bellView struct {
	On       bool
	Warnings bool
}

// planned is one delivery a release makes.
type planned struct {
	Conn ConnectionID
	// Items are the Health keys it carries, nil for other kinds.
	Items []string
}

// released is what one event's release writes.
type released struct {
	Deliveries []planned
	Show       bool
	// Shown are the Health keys the bell row shows, nil for other kinds.
	Shown []string
	// Tell are the bell's told rows to upsert; Untell the keys to delete.
	Tell   []history.Item
	Untell []string
	// Listed are the readers that get a list row, every reader.
	Listed []identity.AccountID
	// Made are the readers whose built-in Email this release makes. Their
	// deliveries name it by the id it is made with.
	Made []identity.AccountID
}

// reader is one Account an entry is addressed to, as release reads it.
type reader struct {
	Account  identity.AccountID
	Disabled bool
	// SignedIn: it has signed in at least once.
	SignedIn bool
	// Email is "" for none.
	Email string
	// Conns are its own connections, the built-in Email among them once
	// made.
	Conns []Connection
}

// hears is whether r gets more than its list row: it is enabled and has
// signed in at least once.
func (r reader) hears() bool { return !r.Disabled && r.SignedIn }

// targetsOf is every filter of a release in one place. A connection gets
// an event when it is on, it was on before the event, and it sends the
// kind. A New Health item goes with the items that pass the connection's
// warnings switch and aren't about the connection itself. A Health item
// cleared ignores the warnings switch and goes with the items the
// connection was told, or has a due delivery carrying. The bell shows the
// kinds it is on for, New Health items through its own warnings switch,
// and clears of what it showed. An empty subset gets nothing. Every reader
// is listed. An enabled reader that has signed in gets more: its own
// connections get the kinds they send,
// its built-in Email only while mail is set up and it has an address; with
// no built-in Email, one is made with defaults when they hold the kind.
func targetsOf(e event, admins []Connection, bell bellView, readers []reader, mailSetUp bool, defaults []entry.Kind,
	told map[string]map[string]bool, carrying map[ConnectionID]map[string]bool,
) released {
	var out released
	for _, c := range admins {
		if d, ok := deliveryFor(e, c, told, carrying); ok {
			out.Deliveries = append(out.Deliveries, d)
		}
	}
	if bell.On {
		shownOn(&out, e, bell, told)
	}
	for _, r := range readers {
		out.Listed = append(out.Listed, r.Account)
		if !r.hears() {
			continue
		}
		mails := mailSetUp && r.Email != ""
		for _, c := range r.Conns {
			if c.Builtin() && !mails {
				continue
			}
			if d, ok := deliveryFor(e, c, told, carrying); ok {
				out.Deliveries = append(out.Deliveries, d)
			}
		}
		if mails && !slices.ContainsFunc(r.Conns, Connection.Builtin) && slices.Contains(defaults, e.Kind) {
			out.Made = append(out.Made, r.Account)
			out.Deliveries = append(out.Deliveries, planned{Conn: madeID(r.Account)})
		}
	}
	return out
}

// madeID is the id of the built-in Email a release makes for a.
func madeID(a identity.AccountID) ConnectionID { return ConnectionID{UUID: a.UUID} }

func deliveryFor(e event, c Connection, told map[string]map[string]bool, carrying map[ConnectionID]map[string]bool) (planned, bool) {
	if !c.On || !c.wants(e.Kind) {
		return planned{}, false
	}
	var keys []string
	switch e.Kind {
	case history.NewItemsRow.Kind:
		if c.OnAt.After(e.At) {
			return planned{}, false
		}
		own := history.ItemKey(HealthAbout.ID, health.KeyOf(c.ID.String()))
		keys = keysOf(e.Items, func(it history.Item) bool { return (it.Failing() || c.Warnings) && it.Key != own })
	case history.ClearedRow.Kind:
		id := c.ID.String()
		keys = keysOf(e.Items, func(it history.Item) bool { return told[id][it.Key] || carrying[c.ID][it.Key] })
	default:
		return planned{Conn: c.ID}, !c.OnAt.After(e.At)
	}
	return planned{Conn: c.ID, Items: keys}, len(keys) > 0
}

func shownOn(out *released, e event, bell bellView, told map[string]map[string]bool) {
	switch e.Kind {
	case history.NewItemsRow.Kind:
		for _, it := range e.Items {
			if it.Failing() || bell.Warnings {
				out.Tell = append(out.Tell, it)
				out.Shown = append(out.Shown, it.Key)
			}
		}
		out.Show = len(out.Shown) > 0
	case history.ClearedRow.Kind:
		out.Untell = keysOf(e.Items, func(it history.Item) bool { return told[bellTarget][it.Key] })
		out.Shown, out.Show = out.Untell, len(out.Untell) > 0
	default:
		out.Show = true
	}
}

func keysOf(items []history.Item, keep func(history.Item) bool) []string {
	var out []string
	for _, it := range items {
		if keep(it) {
			out = append(out, it.Key)
		}
	}
	return out
}

// narrow is a cleared delivery's items cut to the keys its connection was
// told, at claim.
func narrow(items []string, told map[string]bool) []string {
	var out []string
	for _, k := range items {
		if told[k] {
			out = append(out, k)
		}
	}
	return out
}

// release releases the entries due by now, at most releaseBound, and
// notes when the bound stopped it.
func (p *passing) release(ctx context.Context) error {
	due, err := p.q.ListDuePending(ctx, db.ListDuePendingParams{Now: storage.FromTime(p.now), Limit: releaseBound})
	if err != nil || len(due) == 0 {
		return err
	}
	p.hit = p.hit || len(due) == releaseBound
	bell, err := p.s.bellIn(ctx, p.q)
	if err != nil {
		return err
	}
	heads := make([]head, len(due))
	for i, row := range due {
		heads[i] = head{ID: row.EventID, Kind: row.Kind, At: row.At.Time()}
	}
	events, err := eventsOf(ctx, p.tx, heads)
	if err != nil {
		return err
	}
	a, err := p.audienceOf(ctx, heads)
	if err != nil {
		return err
	}
	for _, row := range due {
		keys, err := keysFrom(row.Items)
		if err != nil {
			return err
		}
		e, err := events[row.EventID].cut(keys)
		if err != nil {
			return err
		}
		told, carrying, err := pairing(ctx, p.q, e)
		if err != nil {
			return err
		}
		r := targetsOf(e, p.admins, bellView{On: bell.has(e.Kind, p.s), Warnings: bell.warnings}, a.of(e.ID), a.mailSetUp, a.defaults, told, carrying)
		if err := p.makeEmails(ctx, r.Made, a); err != nil {
			return err
		}
		if err := p.write(ctx, e, r); err != nil {
			return err
		}
	}
	return nil
}

// audience is what a release reads of its entries' readers.
type audience struct {
	readers   map[EventID][]identity.AccountID
	contacts  map[identity.AccountID]identity.Contacted
	owned     map[identity.AccountID][]Connection
	mailSetUp bool
	// defaults are the kinds a new built-in Email sends.
	defaults []entry.Kind
}

func (a audience) of(id EventID) []reader {
	out := make([]reader, len(a.readers[id]))
	for i, account := range a.readers[id] {
		c := a.contacts[account]
		out[i] = reader{Account: account, Disabled: c.Disabled, SignedIn: c.SignedIn, Email: c.Email, Conns: a.owned[account]}
	}
	return out
}

// audienceOf reads the readers of heads, and adopts their connections.
func (p *passing) audienceOf(ctx context.Context, heads []head) (audience, error) {
	ids := make([]EventID, len(heads))
	for i, h := range heads {
		ids[i] = h.ID
	}
	rows, err := p.q.ListPendingReaders(ctx, ids)
	if err != nil || len(rows) == 0 {
		return audience{}, err
	}
	a := audience{readers: map[EventID][]identity.AccountID{}, owned: map[identity.AccountID][]Connection{}}
	var accounts []identity.AccountID
	for _, row := range rows {
		a.readers[row.EventID] = append(a.readers[row.EventID], row.AccountID)
		if !slices.Contains(accounts, row.AccountID) {
			accounts = append(accounts, row.AccountID)
		}
	}
	if a.contacts, err = identity.Contacts(ctx, p.tx, accounts); err != nil {
		return audience{}, err
	}
	owners := make([]*identity.AccountID, len(accounts))
	for i := range accounts {
		owners[i] = &accounts[i]
	}
	owned, err := p.q.ListOwnedBy(ctx, owners)
	if err != nil {
		return audience{}, err
	}
	conns := make([]Connection, len(owned))
	for i, row := range owned {
		if conns[i], err = connectionOf(row); err != nil {
			return audience{}, err
		}
		a.owned[*conns[i].Owner] = append(a.owned[*conns[i].Owner], conns[i])
	}
	if err := p.adopt(ctx, conns); err != nil {
		return audience{}, err
	}
	m, err := mail.ReadSettings(ctx, p.tx)
	if err != nil {
		return audience{}, err
	}
	a.mailSetUp = m.Host != ""
	if a.defaults, err = p.s.cfg.Catalog.Turned(p.s.defaults()); err != nil {
		return audience{}, err
	}
	slices.Sort(a.defaults)
	return a, nil
}

// makeEmails inserts the built-in Email of each of accounts, on since
// the Account was created and sending the defaults, and adopts it. The
// read that found none shares this Write, so none can appear between
// them.
func (p *passing) makeEmails(ctx context.Context, accounts []identity.AccountID, a audience) error {
	for _, account := range accounts {
		created, err := identity.CreatedAt(ctx, p.tx, account)
		if err != nil {
			return err
		}
		id := madeID(account)
		err = p.q.InsertBuiltinEmail(ctx, db.InsertBuiltinEmailParams{
			ID: id, OnAt: created, Events: *jsonText(a.defaults), CreatedAt: storage.FromTime(p.now), OwnerID: &account,
		})
		if err != nil {
			return err
		}
		row, err := p.q.GetConnection(ctx, id)
		if err != nil {
			return err
		}
		c, err := connectionOf(row)
		if err != nil {
			return err
		}
		if err := p.adopt(ctx, []Connection{c}); err != nil {
			return err
		}
		a.owned[account] = append(a.owned[account], c)
	}
	return nil
}

// pairing is, for a cleared entry's keys, which targets were told each
// and which connections have a due delivery carrying it.
func pairing(ctx context.Context, q *db.Queries, e event) (told map[string]map[string]bool, carrying map[ConnectionID]map[string]bool, err error) {
	if e.Kind != history.ClearedRow.Kind {
		return nil, nil, nil
	}
	keys := keysOf(e.Items, func(history.Item) bool { return true })
	toldRows, err := q.ListToldFor(ctx, keys)
	if err != nil {
		return nil, nil, err
	}
	told = map[string]map[string]bool{}
	for _, t := range toldRows {
		set(told, t.Target, t.Key)
	}
	carrying = map[ConnectionID]map[string]bool{}
	for _, k := range keys {
		conns, err := q.ConnectionsCarrying(ctx, k)
		if err != nil {
			return nil, nil, err
		}
		for _, c := range conns {
			set(carrying, c, k)
		}
	}
	return told, carrying, nil
}

func set[K comparable](m map[K]map[string]bool, k K, v string) {
	if m[k] == nil {
		m[k] = map[string]bool{}
	}
	m[k][v] = true
}

// write stores r and takes e off the pending rows, its readers with it.
func (p *passing) write(ctx context.Context, e event, r released) error {
	for _, d := range r.Deliveries {
		if err := p.q.InsertDelivery(ctx, db.InsertDeliveryParams{EventID: e.ID, ConnectionID: d.Conn, Kind: e.Kind, At: storage.FromTime(e.At), Items: keysText(d.Items, e.Kind)}); err != nil {
			return fmt.Errorf("release entry %d: %w", e.ID, err)
		}
		p.moved(p.byID[d.Conn])
	}
	for _, a := range r.Listed {
		if err := p.q.InsertMemberShown(ctx, db.InsertMemberShownParams{AccountID: a, EventID: e.ID, Kind: e.Kind, At: storage.FromTime(e.At), ShownAt: storage.FromTime(p.now)}); err != nil {
			return err
		}
		p.tell(a, MyChanged{Feed: true})
	}
	if r.Show {
		if _, err := p.q.InsertShown(ctx, db.InsertShownParams{EventID: e.ID, Kind: e.Kind, At: storage.FromTime(e.At), ShownAt: storage.FromTime(p.now), Items: keysText(r.Shown, e.Kind)}); err != nil {
			return fmt.Errorf("show entry %d: %w", e.ID, err)
		}
		p.pub.feed = true
	}
	for _, it := range r.Tell {
		if err := p.q.UpsertTold(ctx, toldParams(bellTarget, it, p.now)); err != nil {
			return err
		}
	}
	for _, k := range r.Untell {
		if err := p.q.DeleteTold(ctx, db.DeleteToldParams{Target: bellTarget, Key: k}); err != nil {
			return err
		}
	}
	return p.q.DeletePending(ctx, e.ID)
}

func toldParams(target string, it history.Item, now time.Time) db.UpsertToldParams {
	return db.UpsertToldParams{Target: target, Key: it.Key, Subject: it.Subject, SinceAt: storage.FromTime(it.Since), ToldAt: storage.FromTime(now)}
}

// keysText is keys as stored: NULL for a kind that carries no Health
// items.
func keysText(keys []string, k entry.Kind) *string {
	if !history.IsHealth(k) {
		return nil
	}
	return jsonText(slices.Clip(keys))
}

func keysFrom(text *string) ([]string, error) {
	if text == nil {
		return nil, nil
	}
	var keys []string
	if err := json.Unmarshal([]byte(*text), &keys); err != nil {
		return nil, fmt.Errorf("decode Health keys: %w", err)
	}
	return keys, nil
}
