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
	"time"

	"github.com/jatassi/slipstream/internal/certificates/internal/library"
	"github.com/jatassi/slipstream/internal/live"
	"github.com/jatassi/slipstream/internal/node/endpoint"
	"github.com/jatassi/slipstream/internal/secret"
	"github.com/jatassi/slipstream/internal/storage"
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
	Shown   func(ctx context.Context, rd storage.Reader[storage.Library]) (bool, error)
	Hub     *live.Hub
	Changed live.AdminPublisher[Changed]
	Log     *slog.Logger
	Now     func() time.Time
}

// Changed is published after each write to the record or the settings.
type Changed struct{}

var ChangedEvent = live.AdminEvent[Changed]("certificates.changed")

type Certificates struct{}

// Open loads the record and serves its certificate.
func Open(_ context.Context, _ Config) (*Certificates, error) { return &Certificates{}, nil }

var errNoCertificate = errors.New("no certificate to serve yet")

// TLSConfig is the TLS end's config.
func (c *Certificates) TLSConfig() *tls.Config {
	return &tls.Config{
		MinVersion:     tls.VersionTLS12,
		NextProtos:     []string{"h2", "http/1.1", "acme-tls/1"},
		GetCertificate: c.getCertificate,
	}
}

func (*Certificates) getCertificate(*tls.ClientHelloInfo) (*tls.Certificate, error) {
	return nil, errNoCertificate
}
