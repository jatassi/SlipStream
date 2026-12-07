package notifications

import (
	"context"
	"fmt"
	"time"

	"github.com/jatassi/slipstream/internal/history/entry"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/notifications/internal/db"
	"github.com/jatassi/slipstream/internal/notifications/providers"
	"github.com/jatassi/slipstream/internal/storage"
)

// BringInIn writes d in tx as owner's connection, the Admins' when owner
// is nil, its secrets sealed by its id. A Member's Events are switches,
// as in MyDraft. A name owner already uses gets " (2)", or the next
// number free. Call BroughtIn once the Write commits.
func (s *Service) BringInIn(ctx context.Context, tx *storage.Tx[file], owner *identity.AccountID, d Draft) (ConnectionID, error) {
	var c Connection
	var secrets providers.Values
	var err error
	if owner == nil {
		c, secrets, err = s.draft(d, time.Now())
	} else {
		c, secrets, err = s.myDraft(*owner, MyDraft{Name: d.Name, Provider: d.Provider, On: d.On, Events: d.Events, Settings: d.Settings, Secrets: d.Secrets})
	}
	if err != nil {
		return ConnectionID{}, err
	}
	if c.Sealed, err = s.seal(c.ID, secrets); err != nil {
		return ConnectionID{}, err
	}
	q := db.New(tx)
	name := c.Name
	for n := 2; ; n++ {
		taken, err := q.CountOwnedByName(ctx, db.CountOwnedByNameParams{OwnerID: c.Owner, Name: c.Name, ID: c.ID})
		if err != nil {
			return ConnectionID{}, err
		}
		if taken == 0 {
			break
		}
		c.Name = fmt.Sprintf("%s (%d)", name, n)
	}
	if err := s.check(c, secrets); err != nil {
		return ConnectionID{}, err
	}
	p, err := c.params()
	if err != nil {
		return ConnectionID{}, err
	}
	return c.ID, q.InsertConnection(ctx, p)
}

// BringInEmailIn makes Account a's built-in Email in tx with only the
// switches on on, on since a was created.
func (s *Service) BringInEmailIn(ctx context.Context, tx *storage.Tx[file], a identity.AccountID, on []entry.Kind) error {
	turned, err := s.turned(on)
	if err != nil {
		return err
	}
	events, err := eventsColumn(turned)
	if err != nil {
		return err
	}
	created, err := identity.CreatedAt(ctx, tx, a)
	if err != nil {
		return err
	}
	return db.New(tx).InsertBuiltinEmail(ctx, db.InsertBuiltinEmailParams{
		ID: ConnectionID{UUID: storage.NewUUID()}, OnAt: created, Events: events, CreatedAt: storage.FromTime(time.Now()), OwnerID: &a,
	})
}

// BroughtIn wakes the dispatcher and tells screens after a bring-in's
// Write committed connections.
func (s *Service) BroughtIn(ctx context.Context) { s.changed(ctx) }
