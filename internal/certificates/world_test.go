package certificates_test

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"log/slog"
	"math/big"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/jatassi/slipstream/internal/certificates"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/live"
	"github.com/jatassi/slipstream/internal/node/endpoint"
	"github.com/jatassi/slipstream/internal/secret/secrettest"
	"github.com/jatassi/slipstream/internal/setting"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/storage/storagetest"
	"github.com/jatassi/slipstream/internal/tasks"
)

// world is one Controller's certificates over its own local.db and
// library.db, ordering from directory through client.
type world struct {
	t     *testing.T
	certs *certificates.Certificates
	name  certificates.NameCheck
	tasks *noTasks
	// moved wakes Run.
	moved chan struct{}
}

func newWorld(t *testing.T, client *http.Client, directory string) *world {
	t.Helper()
	w := &world{t: t, name: certificates.NameCheck{Ready: true, Relay: "relay-fra"}, tasks: &noTasks{began: make(chan tasks.Start, 8)}, moved: make(chan struct{})}
	certs, err := certificates.Open(t.Context(), certificates.Config{
		Local:     storagetest.Local(t, certificates.LocalSchema()),
		Library:   storagetest.Library(t, certificates.LibrarySchema()),
		Sealer:    secrettest.Sealer(t),
		HTTP:      client,
		Endpoints: certificates.Endpoints{LetsEncrypt: endpoint.MustParseURL(directory)},
		NameReady: func(context.Context, string) (certificates.NameCheck, error) { return w.name, nil },
		Shown:     func(context.Context, storage.Reader[storage.Library]) (bool, error) { return true, nil },
		Tasks:     w.tasks,
		Moved:     func(context.Context) <-chan struct{} { return w.moved },
		Changed:   certificates.ChangedEvent.Bind(live.NewHub([]live.Event{certificates.ChangedEvent})),
		Log:       slog.New(slog.DiscardHandler),
		Now:       time.Now,
	})
	if err != nil {
		t.Fatal(err)
	}
	w.certs = certs
	return w
}

// run is one run of Certificate renewal's unit, as the scheduler starts it.
func (w *world) run() error {
	return w.certs.Task().Run(w.t.Context(), tasks.Unit{}, nil)
}

func (w *world) mustRun() {
	w.t.Helper()
	if err := w.run(); err != nil {
		w.t.Fatal(err)
	}
}

func (w *world) view() certificates.View {
	w.t.Helper()
	v, err := w.certs.View(w.t.Context())
	if err != nil {
		w.t.Fatal(err)
	}
	return v
}

func (w *world) setName(name string) {
	w.t.Helper()
	if err := w.certs.SetName(w.t.Context(), identity.Admin{}, name); err != nil {
		w.t.Fatal(err)
	}
}

// noTasks keeps the default cadence, keeps the Starts asked for, sends
// each on began while it has room and leaves each run to the test.
type noTasks struct {
	started int
	last    tasks.Start
	began   chan tasks.Start
}

func (*noTasks) EveryIn(context.Context, storage.Reader[storage.Library], tasks.TaskID) (*int64, error) {
	return nil, nil
}

func (*noTasks) SetCadence(context.Context, tasks.TaskID, setting.Stored[int64]) error { return nil }

func (n *noTasks) Start(_ context.Context, st tasks.Start) (tasks.Started, error) {
	n.started++
	n.last = st
	select {
	case n.began <- st:
	default:
	}
	return tasks.Started{}, nil
}

// selfSigned is a PEM certificate for names valid until notAfter, and its
// PEM key.
func selfSigned(t *testing.T, notAfter time.Time, names ...string) (certPEM, keyPEM []byte) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(1), DNSNames: names, NotBefore: notAfter.Add(-90 * 24 * time.Hour), NotAfter: notAfter}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	keyDER, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER})
}

// handshake is the certificate a client offering protos gets for name.
func handshake(t *testing.T, addr, name string, roots *x509.CertPool, protos ...string) *x509.Certificate {
	t.Helper()
	d := tls.Dialer{Config: &tls.Config{ServerName: name, RootCAs: roots, NextProtos: protos, MinVersion: tls.VersionTLS12}}
	conn, err := d.DialContext(t.Context(), "tcp", addr)
	if err != nil {
		t.Fatalf("handshake for %s offering %v: %v", name, protos, err)
	}
	defer func() { _ = conn.Close() }()
	tc, ok := conn.(*tls.Conn)
	if !ok {
		t.Fatalf("tls.Dialer gave a %T", conn)
	}
	return tc.ConnectionState().PeerCertificates[0]
}

// listen is a loopback listener closed when t ends.
func listen(t *testing.T) net.Listener {
	t.Helper()
	ln, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	return ln
}

// serveTLS is the TLS end: every connection on ln gets one handshake with
// the certificates' config.
func serveTLS(ctx context.Context, ln net.Listener, certs *certificates.Certificates) {
	for {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		go func() {
			defer func() { _ = conn.Close() }()
			_ = tls.Server(conn, certs.TLSConfig()).HandshakeContext(ctx)
		}()
	}
}
