package mail

import (
	"context"
	"crypto/x509"
	"embed"
	"sync/atomic"
	"time"

	"github.com/jatassi/slipstream/internal/mail/internal/db"
	"github.com/jatassi/slipstream/internal/secret"
	"github.com/jatassi/slipstream/internal/storage"
)

//go:embed schema/*.sql
var schemaFiles embed.FS

func Schema() storage.Schema[storage.Library] {
	return storage.NewSchema[storage.Library]("mail", schemaFiles)
}

// Settings is the one SMTP setting every email uses. The password is
// write-only: PasswordSet says whether one is saved.
type Settings struct {
	Host        string
	Port        uint16
	Security    Security
	Username    string
	PasswordSet bool
	From        Address
	// SavedAt is zero for never saved.
	SavedAt time.Time
}

// Patch changes the fields it sets. A Password of "" clears it.
type Patch struct {
	Host, Username, FromAddress, FromName *string
	Port                                  *uint16
	Security                              *Security
	Password                              *string
}

type Config struct {
	Library *storage.DB[storage.Library]
	Sealer  *secret.Sealer
	Timings Timings
	// Roots are the CAs a server's certificate must chain to, nil for the
	// system's.
	Roots *x509.CertPool
	// Saved runs after each committed Update, nil offline, where nothing
	// waits on mail.
	Saved func(ctx context.Context)
}

// Mail is the SMTP setting and the Sender built on it. It reads the
// setting at every Send, so a change applies to the next email.
type Mail struct {
	cfg     Config
	courier atomic.Pointer[Courier]
}

// Courier delivers a message through s from wherever it sends mail.
type Courier interface {
	Deliver(ctx context.Context, s Server, m Message) (Outcome, error)
}

// SetCourier hands every later Send to c. Until it is called, Send goes
// to the server from this process, as `slipstream admin reset` does
// offline.
func (m *Mail) SetCourier(c Courier) { m.courier.Store(&c) }

var _ Sender = (*Mail)(nil)

var passwordColumn = secret.NewColumn("mail_settings.password_sealed")

func New(cfg Config) *Mail { return &Mail{cfg: cfg} }

func (m *Mail) Settings(ctx context.Context) (Settings, error) {
	return ReadSettings(ctx, m.cfg.Library)
}

// ReadSettings is the SMTP setting as r reads it.
func ReadSettings(ctx context.Context, r storage.Reader[storage.Library]) (Settings, error) {
	row, err := db.New(r).GetSettings(ctx)
	if err != nil {
		return Settings{}, err
	}
	return settingsOf(row), nil
}

func (m *Mail) Update(ctx context.Context, p Patch) (Settings, error) {
	var out Settings
	err := m.cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		row, err := db.New(tx).GetSettings(ctx)
		if err != nil {
			return err
		}
		out, err = m.store(ctx, tx, row, p)
		return err
	})
	if err != nil {
		return Settings{}, err
	}
	m.Saved(ctx)
	return out, nil
}

// SetUpIn stores p as Update does, inside the caller's Write, only while
// no host is set, and says whether it stored. Its caller calls Saved once
// tx commits.
func (m *Mail) SetUpIn(ctx context.Context, tx *storage.Tx[storage.Library], p Patch) (bool, error) {
	row, err := db.New(tx).GetSettings(ctx)
	if err != nil || row.Host != "" {
		return false, err
	}
	_, err = m.store(ctx, tx, row, p)
	return err == nil, err
}

// Saved resumes what waits on mail, once a Write that stored the setting
// commits.
func (m *Mail) Saved(ctx context.Context) {
	if m.cfg.Saved != nil {
		m.cfg.Saved(ctx)
	}
}

// store writes p over row, the stored setting, in tx.
func (m *Mail) store(ctx context.Context, tx *storage.Tx[storage.Library], row db.MailSetting, p Patch) (Settings, error) {
	set := func(dst *string, v *string) {
		if v != nil {
			*dst = *v
		}
	}
	set(&row.Host, p.Host)
	set(&row.Username, p.Username)
	set(&row.FromAddress, p.FromAddress)
	set(&row.FromName, p.FromName)
	if p.Port != nil {
		row.Port = int64(*p.Port)
	}
	if p.Security != nil {
		row.Security = string(*p.Security)
	}
	if p.Password != nil {
		row.PasswordSealed = secret.Sealed{}
		if *p.Password != "" {
			row.PasswordSealed = m.cfg.Sealer.Seal([]byte(*p.Password), passwordColumn.Single())
		}
	}
	row.SavedAt = storage.Now()
	return settingsOf(row), db.New(tx).SaveSettings(ctx, db.SaveSettingsParams{
		Host:           row.Host,
		Port:           row.Port,
		Security:       row.Security,
		Username:       row.Username,
		PasswordSealed: row.PasswordSealed,
		FromAddress:    row.FromAddress,
		FromName:       row.FromName,
		SavedAt:        row.SavedAt,
	})
}

func (m *Mail) Send(ctx context.Context, msg Message) (Outcome, error) {
	if storage.InWrite(ctx) {
		panic("mail: Send inside Write; send after the commit")
	}
	server, ok, err := m.Server(ctx)
	if err != nil {
		return Outcome{}, err
	}
	if !ok {
		return Outcome{Kind: NotSetUp}, nil
	}
	if c := m.courier.Load(); c != nil {
		return (*c).Deliver(ctx, server, msg)
	}
	return SMTP{Server: server, Timings: m.cfg.Timings, Roots: m.cfg.Roots}.Send(ctx, msg)
}

// Server is the SMTP server with its password, for a sender that hands it
// to the Node that sends; false while mail isn't set up.
func (m *Mail) Server(ctx context.Context) (Server, bool, error) {
	row, err := db.New(m.cfg.Library).GetSettings(ctx)
	if err != nil {
		return Server{}, false, err
	}
	s := settingsOf(row)
	if s.Host == "" {
		return Server{}, false, nil
	}
	var password []byte
	if row.PasswordSealed.Set() {
		if password, err = m.cfg.Sealer.Open(row.PasswordSealed, passwordColumn.Single()); err != nil {
			return Server{}, false, err
		}
	}
	return Server{Host: s.Host, Port: s.Port, Security: s.Security, Username: s.Username, Password: string(password), From: s.From}, true, nil
}

func settingsOf(row db.MailSetting) Settings {
	return Settings{
		Host:        row.Host,
		Port:        uint16(row.Port), //nolint:gosec // the column's CHECK holds it to 1-65535
		Security:    Security(row.Security),
		Username:    row.Username,
		PasswordSet: row.PasswordSealed.Set(),
		From:        Address{Name: row.FromName, Email: row.FromAddress},
		SavedAt:     row.SavedAt.Time(),
	}
}
