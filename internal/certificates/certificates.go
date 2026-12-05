// Package certificates gets and renews the certificate the Relay Node's TLS
// end serves for the UI and portal, S52 (Relay Node). One record holds the
// served certificate and the last attempt to get one. A decision table
// picks the next step from the record, the settings and fresh facts, and a
// transition table writes each step's outcome back.
package certificates

import (
	"context"
	"crypto/tls"
	"embed"
	"errors"
	"log/slog"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/go-acme/lego/v5/challenge/tlsalpn01"

	"github.com/jatassi/slipstream/internal/certificates/internal/library"
	"github.com/jatassi/slipstream/internal/live"
	"github.com/jatassi/slipstream/internal/node/endpoint"
	"github.com/jatassi/slipstream/internal/secret"
	"github.com/jatassi/slipstream/internal/setting"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/tasks"
)

//go:embed schema/*.sql
var schemaFiles embed.FS

// LocalSchema is the certificates local set: the served certificate, the
// last attempt and the ACME accounts. Only the Controller writes it.
func LocalSchema() storage.Schema[storage.Local] {
	return storage.NewSchema[storage.Local]("certificates", schemaFiles)
}

// LibrarySchema is the certificates library set: the settings.
func LibrarySchema() storage.Schema[storage.Library] { return library.Schema() }

type Endpoints struct {
	LetsEncrypt endpoint.URL `yaml:"lets_encrypt"`
}

func DefaultEndpoints() Endpoints {
	return Endpoints{LetsEncrypt: endpoint.MustParseURL("https://acme-v02.api.letsencrypt.org/directory")}
}

type Config struct {
	Local   *storage.DB[storage.Local]
	Library *storage.DB[storage.Library]
	Sealer  *secret.Sealer
	// HTTP is the Node's client, which the ACME client uses.
	HTTP      *http.Client
	Endpoints Endpoints
	// NameReady is reachability's check that name reaches the Relay Node,
	// wired at the composition root.
	NameReady func(ctx context.Context, name string) (NameCheck, error)
	// Shown: the UI and portal go through the Relay Node.
	Shown func(ctx context.Context, rd storage.Reader[storage.Library]) (bool, error)
	Tasks Tasks
	// Moved wakes when the route to the Relay Node may have changed: its
	// standing, its listeners or its lookup of the name.
	Moved   func(ctx context.Context) <-chan struct{}
	Changed live.AdminPublisher[Changed]
	Log     *slog.Logger
	Now     func() time.Time
}

// Tasks is the task's cadence as tasks stores it, and Run now.
type Tasks interface {
	EveryIn(ctx context.Context, r storage.Reader[storage.Library], id tasks.TaskID) (*int64, error)
	SetCadence(ctx context.Context, id tasks.TaskID, v setting.Stored[int64]) error
	Start(ctx context.Context, st tasks.Start) (tasks.Started, error)
}

// Changed is published after each write to the record or the settings.
type Changed struct{}

var ChangedEvent = live.AdminEvent[Changed]("certificates.changed")

type Certificates struct {
	cfg     Config
	served  atomic.Pointer[served]
	running atomic.Bool

	mu sync.Mutex
	// challenges is each pending tls-alpn-01 certificate by name.
	challenges map[string]*tls.Certificate
}

// served is the certificate the next handshake gets.
type served struct {
	name     string
	notAfter time.Time
	cert     *tls.Certificate
}

// Open loads the record and serves its certificate.
func Open(ctx context.Context, cfg Config) (*Certificates, error) {
	c := &Certificates{cfg: cfg, challenges: map[string]*tls.Certificate{}}
	rec, err := c.load(ctx)
	if err != nil {
		return nil, err
	}
	if err := c.serve(rec); err != nil {
		return nil, err
	}
	return c, nil
}

func (c *Certificates) now() time.Time { return c.cfg.Now() }

var errNoCertificate = errors.New("no certificate to serve yet")

// TLSConfig is the TLS end's config.
func (c *Certificates) TLSConfig() *tls.Config {
	return &tls.Config{
		MinVersion:     tls.VersionTLS12,
		NextProtos:     []string{"h2", "http/1.1", tlsalpn01.ACMETLS1Protocol},
		GetCertificate: c.getCertificate,
	}
}

// getCertificate answers a validator that offers only acme-tls/1 with the
// pending challenge for its name, and everyone else with the served
// certificate.
func (c *Certificates) getCertificate(h *tls.ClientHelloInfo) (*tls.Certificate, error) {
	if len(h.SupportedProtos) == 1 && h.SupportedProtos[0] == tlsalpn01.ACMETLS1Protocol {
		if cert := c.challenge(h.ServerName); cert != nil {
			return cert, nil
		}
	}
	if s := c.served.Load(); s != nil {
		return s.cert, nil
	}
	return nil, errNoCertificate
}

// Serving is the expiry of the certificate served for name, false when
// none is.
func (c *Certificates) Serving(name string) (notAfter time.Time, ok bool) {
	s := c.served.Load()
	if s == nil || s.name != name {
		return time.Time{}, false
	}
	return s.notAfter, true
}

// View is GET /certificates: the settings, the stage and the last try.
type View struct {
	Settings Settings
	Stage    Stage
	// NotAfter is zero before a certificate is served.
	NotAfter time.Time
	// Failed is why the last try failed and what to do, empty unless the
	// stage is failed.
	Failed  string
	RetryAt time.Time
	// Terms is the CA's terms, nil until the task read them.
	Terms         *Terms
	TermsAccepted bool
}

func (c *Certificates) View(ctx context.Context) (View, error) {
	rec, err := c.load(ctx)
	if err != nil {
		return View{}, err
	}
	s, err := c.settings(ctx)
	if err != nil {
		return View{}, err
	}
	var name NameCheck
	if s.Name != "" && s.Source != Files {
		if name, err = c.cfg.NameReady(ctx, s.Name); err != nil {
			return View{}, err
		}
	}
	v := View{Settings: s, Stage: StageOf(rec, s, name, c.running.Load(), c.now())}
	if v.Stage == Ordering && !c.running.Load() {
		c.orderNow(ctx)
	}
	if rec.Served != nil {
		v.NotAfter = rec.Served.NotAfter
	}
	switch a := rec.Attempt; a.Kind {
	case Idle:
	case Failed:
		v.Failed, v.RetryAt = failedWords(a.Cause, s), a.RetryAt
	case AwaitingTerms:
		v.Terms = &Terms{Directory: c.directoryOf(s), URL: a.TermsURL}
		v.TermsAccepted = s.Terms != nil && *s.Terms == *v.Terms
	}
	if v.Terms == nil && s.Terms != nil && s.Source != Files {
		v.Terms, v.TermsAccepted = s.Terms, true
	}
	return v, nil
}

// Run starts the order each time Moved wakes and the certificate waits
// only for its name, which now reaches the Relay Node, so a run skipped at
// the name gate isn't the last until the cadence.
func (c *Certificates) Run(ctx context.Context) error {
	moved := c.cfg.Moved(ctx)
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-moved:
		}
		if err := c.orderIfNamed(ctx); err != nil && ctx.Err() == nil {
			c.cfg.Log.WarnContext(ctx, "read whether the name reaches the Relay Node", "err", err)
		}
	}
}

func (c *Certificates) orderIfNamed(ctx context.Context) error {
	rec, err := c.load(ctx)
	if err != nil {
		return err
	}
	s, err := c.settings(ctx)
	if err != nil || StageOf(rec, s, NameCheck{}, c.running.Load(), c.now()) != WaitingForName {
		return err
	}
	name, err := c.cfg.NameReady(ctx, s.Name)
	if err != nil {
		return err
	}
	if StageOf(rec, s, name, c.running.Load(), c.now()) == Ordering {
		c.orderNow(ctx)
	}
	return nil
}

// orderNow starts the task that a read found ready to order. The name gate
// reads the relay's lookup live, so no event says it passed: the run that
// waited on it is skipped, and the next starts here, when a read or a wake
// of Run finds it passed, or at the cadence.
func (c *Certificates) orderNow(ctx context.Context) {
	_, err := c.cfg.Tasks.Start(ctx, tasks.Start{Task: TaskID, Trigger: tasks.ByEvent})
	if _, running := errors.AsType[*tasks.ErrRunning](err); err != nil && !running && !errors.Is(err, tasks.ErrUnknownTask) {
		c.cfg.Log.WarnContext(ctx, "start the certificate order", "err", err)
	}
}
