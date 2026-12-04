package notifications

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/jatassi/slipstream/internal/history/entry"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/notifications/internal/db"
	"github.com/jatassi/slipstream/internal/notifications/providers"
	"github.com/jatassi/slipstream/internal/storage"
)

// ErrProviderNotOffered is a Member adding Custom Script or Email.
var ErrProviderNotOffered = errors.New("members can't add this provider")

// Mine is a Member's own connections, as Your Account shows them.
type Mine struct {
	MailSetUp bool
	Switches  []entry.Switch
	Email     MyEmail
	// Connections are by name, the built-in Email left out.
	Connections []View
}

// MyEmail is a Member's built-in Email, also before it is made.
type MyEmail struct {
	// On are the switches it has on: the defaults before it is made.
	On []entry.Kind
	// Status is ok before it is made.
	Status Status
}

type MyDraft struct {
	Name     string
	Provider providers.ID
	On       bool
	// Events are switches; nil is every switch that starts on.
	Events   []entry.Kind
	Settings providers.Values
	Secrets  map[string]string
}

type MyEdit struct {
	Name *string
	On   *bool
	// Events are switches.
	Events   *[]entry.Kind
	Settings providers.Values
	Secrets  map[string]*string
}

// MemberProviders is the providers a Member may add: every one but Custom
// Script and Email.
func (s *Service) MemberProviders() []providers.Provider {
	var out []providers.Provider
	for _, p := range s.cfg.Providers {
		if offered(p.ID) {
			out = append(out, p)
		}
	}
	return out
}

func offered(id providers.ID) bool { return id != scriptProvider && id != emailProvider }

// Mine is by's built-in Email and own connections, each with its switches
// on.
func (s *Service) Mine(ctx context.Context, by identity.Account) (Mine, error) {
	views, _, err := s.statuses(ctx, ownedRows(by.Profile().ID))
	if err != nil {
		return Mine{}, err
	}
	_, mailSetUp, err := s.cfg.Mail.Server(ctx)
	if err != nil {
		return Mine{}, err
	}
	m := Mine{
		MailSetUp: mailSetUp, Switches: s.cfg.Catalog.Switches(),
		Email: MyEmail{On: s.defaults(), Status: Status{Shown: ShownOK}}, Connections: []View{},
	}
	for _, v := range views {
		v = s.switched(v)
		if v.Builtin() {
			m.Email = MyEmail{On: v.Events, Status: v.Status}
			continue
		}
		m.Connections = append(m.Connections, v)
	}
	return m, nil
}

// EditMyEmail sets the switches by's built-in Email has on, making it if
// it isn't made yet.
func (s *Service) EditMyEmail(ctx context.Context, by identity.Account, on []entry.Kind) (MyEmail, error) {
	id := by.Profile().ID
	turned, err := s.turned(on)
	if err != nil {
		return MyEmail{}, err
	}
	events, err := eventsColumn(turned)
	if err != nil {
		return MyEmail{}, err
	}
	err = s.cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[file]) error {
		created, err := identity.CreatedAt(ctx, tx, id)
		if err != nil {
			return err
		}
		return db.New(tx).UpsertBuiltinEmail(ctx, db.UpsertBuiltinEmailParams{
			ID: ConnectionID{UUID: storage.NewUUID()}, OnAt: created, Events: events, CreatedAt: storage.FromTime(time.Now()), OwnerID: &id,
		})
	})
	if err != nil {
		return MyEmail{}, err
	}
	s.mineChanged(ctx, id)
	m, err := s.Mine(ctx, by)
	return m.Email, err
}

// TestMyEmail sends the Test to by's built-in Email, as it is or would be
// made.
func (s *Service) TestMyEmail(ctx context.Context, by identity.Account) (TestResult, error) {
	id := by.Profile().ID
	c, err := s.load(ctx, func(ctx context.Context, q *db.Queries) (Connection, error) {
		row, err := q.GetBuiltinEmail(ctx, &id)
		if err != nil {
			return Connection{}, err
		}
		return connectionOf(row)
	})
	if errors.Is(err, storage.ErrNoRows) {
		events, err := s.turned(s.defaults())
		if err != nil {
			return TestResult{}, err
		}
		return s.test(ctx, Connection{Provider: emailProvider, On: true, Events: events, Settings: providers.Values{}, Owner: &id}, providers.Values{}), nil
	}
	if err != nil {
		return TestResult{}, err
	}
	return s.retest(ctx, c, Edit{})
}

func (s *Service) CreateMine(ctx context.Context, by identity.Account, d MyDraft) (View, error) {
	id := by.Profile().ID
	c, secrets, err := s.myDraft(id, d)
	if err != nil {
		return View{}, err
	}
	if err := s.save(ctx, c, secrets); err != nil {
		return View{}, err
	}
	s.mineChanged(ctx, id)
	return s.myView(ctx, id, c.ID)
}

// EditMine lays e over by's connection id. Any edit moves its revision,
// which starts its line afresh and so unpauses it.
func (s *Service) EditMine(ctx context.Context, by identity.Account, id ConnectionID, e MyEdit) (View, error) {
	owner := by.Profile().ID
	edit, err := s.myEdit(e)
	if err != nil {
		return View{}, err
	}
	err = s.cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[file]) error {
		q := db.New(tx)
		c, err := ownedBy(ctx, q, owner, id)
		if err != nil {
			return err
		}
		return s.update(ctx, q, c, edit)
	})
	if err != nil {
		return View{}, err
	}
	s.mineChanged(ctx, owner)
	return s.myView(ctx, owner, id)
}

func (s *Service) DeleteMine(ctx context.Context, by identity.Account, id ConnectionID) error {
	owner := by.Profile().ID
	err := s.cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[file]) error {
		q := db.New(tx)
		if _, err := ownedBy(ctx, q, owner, id); err != nil {
			return err
		}
		return remove(ctx, q, id)
	})
	if err != nil {
		return err
	}
	s.mineChanged(ctx, owner)
	return nil
}

func (s *Service) TestMyDraft(ctx context.Context, by identity.Account, d MyDraft) (TestResult, error) {
	c, secrets, err := s.myDraft(by.Profile().ID, d)
	if err != nil {
		return TestResult{}, err
	}
	return s.test(ctx, c, secrets), nil
}

// TestMine lays e over by's connection id and sends the Test. A pass with
// no edits moves the revision, which unpauses it.
func (s *Service) TestMine(ctx context.Context, by identity.Account, id ConnectionID, e MyEdit) (TestResult, error) {
	edit, err := s.myEdit(e)
	if err != nil {
		return TestResult{}, err
	}
	c, err := s.load(ctx, func(ctx context.Context, q *db.Queries) (Connection, error) {
		return ownedBy(ctx, q, by.Profile().ID, id)
	})
	if err != nil {
		return TestResult{}, err
	}
	return s.retest(ctx, c, edit)
}

// ownedBy is every Member method's one owner check: ErrNotFound for
// another Account's connection and for the built-in Email's id.
func ownedBy(ctx context.Context, q *db.Queries, by identity.AccountID, id ConnectionID) (Connection, error) {
	row, err := q.GetOwnedConnection(ctx, db.GetOwnedConnectionParams{ID: id, OwnerID: &by})
	if errors.Is(err, storage.ErrNoRows) {
		return Connection{}, ErrNotFound
	}
	if err != nil {
		return Connection{}, err
	}
	c, err := connectionOf(row)
	if err != nil {
		return Connection{}, err
	}
	if c.Builtin() {
		return Connection{}, ErrNotFound
	}
	return c, nil
}

// myDraft is d as by's connection not yet stored, with its secrets. A
// Member's connection always carries the poster and never warnings.
func (s *Service) myDraft(by identity.AccountID, d MyDraft) (Connection, providers.Values, error) {
	if !offered(d.Provider) {
		return Connection{}, nil, ErrProviderNotOffered
	}
	if d.Events == nil {
		d.Events = s.defaults()
	}
	events, err := s.turned(d.Events)
	if err != nil {
		return Connection{}, nil, err
	}
	c, secrets, err := s.draft(Draft{
		Name: d.Name, Provider: d.Provider, On: d.On, Events: events, Posters: true, Settings: d.Settings, Secrets: d.Secrets,
	}, time.Now())
	c.Owner = &by
	return c, secrets, err
}

func (s *Service) myEdit(e MyEdit) (Edit, error) {
	out := Edit{Name: e.Name, On: e.On, Settings: e.Settings, Secrets: e.Secrets}
	if e.Events != nil {
		events, err := s.turned(*e.Events)
		if err != nil {
			return Edit{}, err
		}
		out.Events = &events
	}
	return out, nil
}

// turned is the kinds the switches on store, never nil, since a nil Draft
// list is the recommended events.
func (s *Service) turned(on []entry.Kind) ([]entry.Kind, error) {
	events, err := s.cfg.Catalog.Turned(on)
	if err != nil {
		return nil, err
	}
	return append([]entry.Kind{}, events...), nil
}

// defaults is the switches a new Email or connection has on.
func (s *Service) defaults() []entry.Kind {
	var out []entry.Kind
	for _, sw := range s.cfg.Catalog.Switches() {
		if sw.On {
			out = append(out, sw.Kind)
		}
	}
	return out
}

func (s *Service) switched(v View) View {
	v.Events = s.cfg.Catalog.SwitchesOf(v.Events)
	return v
}

func (s *Service) myView(ctx context.Context, by identity.AccountID, id ConnectionID) (View, error) {
	views, _, err := s.statuses(ctx, ownedRows(by))
	if err != nil {
		return View{}, err
	}
	i := slices.IndexFunc(views, func(v View) bool { return v.ID == id })
	if i < 0 {
		return View{}, ErrNotFound
	}
	return s.switched(views[i]), nil
}
