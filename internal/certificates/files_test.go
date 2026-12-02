package certificates_test

import (
	"crypto/x509"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/jatassi/slipstream/internal/certificates"
	"github.com/jatassi/slipstream/internal/health"
	"github.com/jatassi/slipstream/internal/identity"
)

func TestCheckFiles(t *testing.T) {
	const name = "slipstream.example.com"
	dir := t.TempDir()
	write := func(file string, b []byte) string {
		path := filepath.Join(dir, file)
		if err := os.WriteFile(path, b, 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	later := time.Now().Add(30 * 24 * time.Hour)
	certPEM, keyPEM := selfSigned(t, later, name)
	_, otherKey := selfSigned(t, later, name)
	wrongPEM, wrongKey := selfSigned(t, later, "*.example.org")
	oldPEM, oldKey := selfSigned(t, time.Now().Add(-time.Hour), name)
	cert, key := write("cert.pem", certPEM), write("key.pem", keyPEM)
	encrypted := write("encrypted.pem", []byte("-----BEGIN ENCRYPTED PRIVATE KEY-----\nAAAA\n-----END ENCRYPTED PRIVATE KEY-----\n"))
	text := write("notes.txt", []byte("not a certificate"))
	missing := filepath.Join(dir, "missing.pem")

	for _, tc := range []struct {
		name      string
		cert, key string
		kind      certificates.FilesErrorKind
		path      string
		covers    []string
	}{
		{"a matching pair", cert, key, 0, "", nil},
		{"no certificate file", missing, key, certificates.Unreadable, missing, nil},
		{"no key file", cert, missing, certificates.Unreadable, missing, nil},
		{"a certificate that isn't PEM", text, key, certificates.NotPEM, text, nil},
		{"a key that isn't PEM", cert, text, certificates.NotPEM, text, nil},
		{"an encrypted key", cert, encrypted, certificates.EncryptedKey, encrypted, nil},
		{"another key", cert, write("other.key", otherKey), certificates.KeyMismatch, filepath.Join(dir, "other.key"), nil},
		{"another name", write("wrong.pem", wrongPEM), write("wrong.key", wrongKey), certificates.WrongName, filepath.Join(dir, "wrong.pem"), []string{"*.example.org"}},
		{"expired", write("old.pem", oldPEM), write("old.key", oldKey), certificates.ExpiredFile, filepath.Join(dir, "old.pem"), nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t, nil, "https://acme.example/dir")
			leaf, err := w.certs.CheckFiles(t.Context(), tc.cert, tc.key, name)
			fe, failed := errors.AsType[*certificates.FilesError](err)
			switch {
			case tc.kind == 0 && err != nil:
				t.Fatalf("CheckFiles: %v", err)
			case tc.kind == 0 && (!slices.Equal(leaf.Covers, []string{name}) || !leaf.NotAfter.Equal(later.Truncate(time.Second))):
				t.Fatalf("CheckFiles = %+v, want %s until %s", leaf, name, later)
			case tc.kind != 0 && (!failed || fe.Kind != tc.kind || fe.Path != tc.path || !reflect.DeepEqual(fe.Covers, tc.covers)):
				t.Fatalf("CheckFiles error = %v, want %v on %s covering %v", err, tc.kind, tc.path, tc.covers)
			}
		})
	}
}

// TestOwnFilesAreReadAgainEachRun: the files source serves the files as
// they are at each run, keeps the last good pair when they break, and
// warns in Health once they expire within WarnWithin.
func TestOwnFilesAreReadAgainEachRun(t *testing.T) {
	const name = "slipstream.example.com"
	dir := t.TempDir()
	cert, key := filepath.Join(dir, "cert.pem"), filepath.Join(dir, "key.pem")
	first := time.Now().Add(60 * 24 * time.Hour).Truncate(time.Second)
	writePair(t, cert, key, name, first)
	w := newWorld(t, nil, "https://acme.example/dir")
	w.setName(name)
	if err := w.certs.SetSource(t.Context(), identity.Admin{}, certificates.SourceInput{Source: certificates.Files, CertFile: cert, KeyFile: key}); err != nil {
		t.Fatal(err)
	}
	ln := listen(t)
	go serveTLS(t.Context(), ln, w.certs)
	servedUntil := func() time.Time {
		roots := x509.NewCertPool()
		b, err := os.ReadFile(cert)
		if err != nil {
			t.Fatal(err)
		}
		roots.AppendCertsFromPEM(b)
		return handshake(t, ln.Addr().String(), name, roots, "h2").NotAfter
	}

	w.mustRun()
	if got := servedUntil(); !got.Equal(first) || w.view().Stage != certificates.Valid || len(w.healthItems()) != 0 {
		t.Fatalf("after the first read: serves until %s, stage %v, Health %v", got, w.view().Stage, w.healthItems())
	}

	soon := time.Now().Add(9 * 24 * time.Hour).Truncate(time.Second)
	writePair(t, cert, key, name, soon)
	w.mustRun()
	if got := servedUntil(); !got.Equal(soon) {
		t.Fatalf("after renewing the files: serves until %s, want %s", got, soon)
	}
	if got := w.healthItems(); len(got) != 1 || got[0].Level != health.Warn {
		t.Fatalf("Health with 9 days left = %+v, want one warning", got)
	}

	if err := os.WriteFile(key, []byte("not a key"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := w.run(); err == nil {
		t.Fatal("a run over a broken key succeeded")
	}
	if got := servedUntil(); !got.Equal(soon) || w.view().Stage != certificates.FailedStage {
		t.Fatalf("after breaking the key: serves until %s, stage %v, want the last good pair and failed", got, w.view().Stage)
	}
}

// writePair writes a self-signed certificate for name until notAfter, and
// its key.
func writePair(t *testing.T, cert, key, name string, notAfter time.Time) {
	t.Helper()
	c, k := selfSigned(t, notAfter, name)
	if err := os.WriteFile(cert, c, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(key, k, 0o600); err != nil {
		t.Fatal(err)
	}
}

func (w *world) healthItems() []health.Item {
	w.t.Helper()
	a, err := w.certs.HealthSource().Answer(w.t.Context())
	if err != nil {
		w.t.Fatal(err)
	}
	return a.Items
}
