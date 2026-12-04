package notifications

import (
	"context"
	"errors"

	"github.com/jatassi/slipstream/internal/history/entry"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/notifications/internal/db"
	"github.com/jatassi/slipstream/internal/notifications/providers"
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
func (s *Service) MemberProviders() []providers.Provider { return nil }

func (s *Service) Mine(context.Context, identity.Account) (Mine, error) { return Mine{}, nil }

// EditMyEmail sets the switches by's built-in Email has on, making it if
// it isn't made yet.
func (s *Service) EditMyEmail(context.Context, identity.Account, []entry.Kind) (MyEmail, error) {
	return MyEmail{}, ErrNotFound
}

func (s *Service) TestMyEmail(context.Context, identity.Account) (TestResult, error) {
	return TestResult{}, nil
}

func (s *Service) CreateMine(context.Context, identity.Account, MyDraft) (View, error) {
	return View{}, ErrNotFound
}

func (s *Service) EditMine(context.Context, identity.Account, ConnectionID, MyEdit) (View, error) {
	return View{}, ErrNotFound
}

func (s *Service) DeleteMine(context.Context, identity.Account, ConnectionID) error {
	return ErrNotFound
}

func (s *Service) TestMyDraft(context.Context, identity.Account, MyDraft) (TestResult, error) {
	return TestResult{}, nil
}

func (s *Service) TestMine(context.Context, identity.Account, ConnectionID, MyEdit) (TestResult, error) {
	return TestResult{}, nil
}

// ownedBy is every Member method's one owner check: ErrNotFound for
// another Account's connection and for the built-in Email's id.
func ownedBy(context.Context, *db.Queries, identity.AccountID, ConnectionID) (Connection, providers.Values, error) { //nolint:unused // NC calls it in wave 1.
	return Connection{}, nil, ErrNotFound
}
