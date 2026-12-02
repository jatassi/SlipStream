package certificatesapi_test

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"log/slog"
	"math/big"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/jatassi/slipstream/internal/api"
	"github.com/jatassi/slipstream/internal/api/ownertest"
	"github.com/jatassi/slipstream/internal/certificates"
	"github.com/jatassi/slipstream/internal/certificatesapi"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/live"
	"github.com/jatassi/slipstream/internal/secret"
	"github.com/jatassi/slipstream/internal/secret/secrettest"
	"github.com/jatassi/slipstream/internal/setting"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/storage/storagetest"
	"github.com/jatassi/slipstream/internal/tasks"
)

type controller struct{ certs *certificates.Certificates }

func (c controller) Certificates() (*certificates.Certificates, bool) { return c.certs, true }

type noTasks struct{}

func (noTasks) EveryIn(context.Context, storage.Reader[storage.Library], tasks.TaskID) (*int64, error) {
	return nil, nil
}

func (noTasks) SetCadence(context.Context, tasks.TaskID, setting.Stored[int64]) error { return nil }

func (noTasks) Start(context.Context, tasks.Start) (tasks.Started, error) {
	return tasks.Started{}, nil
}

func serve(t *testing.T) *ownertest.Owner {
	t.Helper()
	lib := storagetest.Library(t, secret.Schema(), identity.Schema(), certificates.LibrarySchema())
	certs, err := certificates.Open(t.Context(), certificates.Config{
		Local:     storagetest.Local(t, certificates.LocalSchema()),
		Library:   lib,
		Sealer:    secrettest.Sealer(t),
		HTTP:      http.DefaultClient,
		Endpoints: certificates.DefaultEndpoints(),
		NameReady: func(context.Context, string) (certificates.NameCheck, error) { return certificates.NameCheck{}, nil },
		Shown:     func(context.Context, storage.Reader[storage.Library]) (bool, error) { return true, nil },
		Tasks:     noTasks{},
		Changed:   certificates.ChangedEvent.Bind(live.NewHub([]live.Event{certificates.ChangedEvent})),
		Log:       slog.New(slog.DiscardHandler),
		Now:       time.Now,
	})
	if err != nil {
		t.Fatal(err)
	}
	return ownertest.Serve(t, lib, func(r *api.Router) { certificatesapi.Routes(r, controller{certs}) })
}

// pemFiles writes a certificate for names and its key, and returns their
// paths.
func pemFiles(t *testing.T, names ...string) (certFile, keyFile string) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(1), DNSNames: names, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(90 * 24 * time.Hour)}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	keyDER, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	certFile, keyFile = filepath.Join(dir, "chain.pem"), filepath.Join(dir, "key.pem")
	for path, block := range map[string]*pem.Block{certFile: {Type: "CERTIFICATE", Bytes: der}, keyFile: {Type: "PRIVATE KEY", Bytes: keyDER}} {
		if err := os.WriteFile(path, pem.EncodeToMemory(block), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return certFile, keyFile
}

type reply struct {
	Code      string   `json:"code"`
	Fact      string   `json:"fact"`
	Path      string   `json:"path"`
	Covers    []string `json:"covers"`
	Name      string   `json:"name"`
	Source    string   `json:"source"`
	Directory string   `json:"directory"`
	EABKeyID  string   `json:"eabKeyId"`
	CertFile  string   `json:"certFile"`
}

// Each operation stores what passes its checks, which GET reads back, and
// refuses what fails them with the check's code and fact.
func TestTheCertificatesSettingsAreCheckedAsTheyAreSaved(t *testing.T) {
	cert, key := pemFiles(t, "slipstream.example.com")
	for _, tc := range []struct {
		name   string
		calls  [][3]string
		status int
		want   reply
	}{
		{
			name:   "a domain name",
			calls:  [][3]string{{http.MethodPut, "/api/v1/certificates/name", `{"name":"SlipStream.Example.com."}`}},
			status: http.StatusOK,
			want:   reply{Name: "slipstream.example.com", Source: "lets-encrypt"},
		},
		{
			name:   "an IP address for the name",
			calls:  [][3]string{{http.MethodPut, "/api/v1/certificates/name", `{"name":"198.51.100.8"}`}},
			status: http.StatusUnprocessableEntity,
			want:   reply{Code: "certificate_name"},
		},
		{
			name:   "another CA with its EAB pair",
			calls:  [][3]string{{http.MethodPut, "/api/v1/certificates/source", `{"source":"other-ca","directory":"https://acme.zerossl.com/v2/DV90","eabKeyId":"kid-1","eabKey":"c2VjcmV0"}`}},
			status: http.StatusOK,
			want:   reply{Source: "other-ca", Directory: "https://acme.zerossl.com/v2/DV90", EABKeyID: "kid-1"},
		},
		{
			name:   "another CA over plain HTTP",
			calls:  [][3]string{{http.MethodPut, "/api/v1/certificates/source", `{"source":"other-ca","directory":"http://acme.example.com/directory"}`}},
			status: http.StatusUnprocessableEntity,
			want:   reply{Code: "directory_not_https"},
		},
		{
			name:   "an EAB key ID without its key",
			calls:  [][3]string{{http.MethodPut, "/api/v1/certificates/source", `{"source":"other-ca","directory":"https://acme.example.com/directory","eabKeyId":"kid-1"}`}},
			status: http.StatusUnprocessableEntity,
			want:   reply{Code: "eab_incomplete"},
		},
		{
			name:   "an EAB key that isn't base64url",
			calls:  [][3]string{{http.MethodPut, "/api/v1/certificates/source", `{"source":"other-ca","directory":"https://acme.example.com/directory","eabKeyId":"kid-1","eabKey":"not base64"}`}},
			status: http.StatusUnprocessableEntity,
			want:   reply{Code: "invalid"},
		},
		{
			name:   "files chosen without their paths",
			calls:  [][3]string{{http.MethodPut, "/api/v1/certificates/source", `{"source":"files"}`}},
			status: http.StatusUnprocessableEntity,
			want:   reply{Code: "invalid"},
		},
		{
			name: "files that cover the name",
			calls: [][3]string{
				{http.MethodPut, "/api/v1/certificates/name", `{"name":"slipstream.example.com"}`},
				{http.MethodPut, "/api/v1/certificates/files", fmt.Sprintf(`{"certFile":%q,"keyFile":%q}`, cert, key)},
			},
			status: http.StatusOK,
			want:   reply{Name: "slipstream.example.com", Source: "files", CertFile: cert},
		},
		{
			name: "files for another name",
			calls: [][3]string{
				{http.MethodPut, "/api/v1/certificates/name", `{"name":"media.example.org"}`},
				{http.MethodPut, "/api/v1/certificates/files", fmt.Sprintf(`{"certFile":%q,"keyFile":%q}`, cert, key)},
			},
			status: http.StatusUnprocessableEntity,
			want:   reply{Code: "certificate_files", Fact: "wrong-name", Path: cert, Covers: []string{"slipstream.example.com"}},
		},
		{
			name:   "a file that isn't there",
			calls:  [][3]string{{http.MethodPut, "/api/v1/certificates/files", fmt.Sprintf(`{"certFile":%q,"keyFile":%q}`, filepath.Join(filepath.Dir(cert), "gone.pem"), key)}},
			status: http.StatusUnprocessableEntity,
			want:   reply{Code: "certificate_files", Fact: "unreadable", Path: filepath.Join(filepath.Dir(cert), "gone.pem")},
		},
		{
			name:   "relative paths",
			calls:  [][3]string{{http.MethodPut, "/api/v1/certificates/files", `{"certFile":"chain.pem","keyFile":"key.pem"}`}},
			status: http.StatusUnprocessableEntity,
			want:   reply{Code: "invalid"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			o := serve(t)
			var status int
			var body string
			for _, c := range tc.calls {
				status, body = o.Call(t, c[0], c[1], c[2])
			}
			if status == http.StatusOK {
				status, body = o.Call(t, http.MethodGet, "/api/v1/certificates", "")
			}
			var got reply
			if err := json.Unmarshal([]byte(body), &got); err != nil {
				t.Fatal(err)
			}
			if status != tc.status || !equal(got, tc.want) {
				t.Errorf("%d %s, want %d %+v", status, body, tc.status, tc.want)
			}
		})
	}
}

func equal(a, b reply) bool {
	covers := slices.Equal(a.Covers, b.Covers)
	a.Covers, b.Covers = nil, nil
	return covers && reflect.DeepEqual(a, b)
}
