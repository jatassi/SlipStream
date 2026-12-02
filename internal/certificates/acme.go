package certificates

import (
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/go-acme/lego/v5/acme"
	"github.com/go-acme/lego/v5/acme/api"
	"github.com/go-acme/lego/v5/certificate"
	"github.com/go-acme/lego/v5/challenge/tlsalpn01"
	"github.com/go-acme/lego/v5/lego"
	"github.com/go-acme/lego/v5/registration"

	"github.com/jatassi/slipstream/internal/certificates/internal/db"
	"github.com/jatassi/slipstream/internal/storage"
)

// profile is the 45-day profile SlipStream requests when the directory
// lists it.
const profile = "tlsserver"

// issuer is one ACME directory with the Controller's account on it. It
// wraps lego's minimal packages and never imports a DNS provider.
type issuer struct {
	client *lego.Client
	user   *account
	dir    Directory
}

// account is lego's registration.User: the stored key and, once
// registered, the account's URL.
type account struct {
	key crypto.Signer
	reg *acme.ExtendedAccount
}

func (a *account) GetEmail() string                       { return "" }
func (a *account) GetRegistration() *acme.ExtendedAccount { return a.reg }
func (a *account) GetPrivateKey() crypto.Signer           { return a.key }

func (c *Certificates) directoryOf(s Settings) string {
	if s.Source == OtherCA {
		return s.Directory.String()
	}
	return c.cfg.Endpoints.LetsEncrypt.String()
}

// issuerFor reads the directory with the account for it, whose key it
// stores first, so a crash before registration reuses the same key.
func (c *Certificates) issuerFor(ctx context.Context, s Settings) (*issuer, error) {
	dir := c.directoryOf(s)
	user, err := c.accountFor(ctx, dir)
	if err != nil {
		return nil, err
	}
	client, err := lego.NewClient(&lego.Config{
		CADirURL: dir, User: user, UserAgent: "SlipStream", HTTPClient: c.cfg.HTTP,
		Certificate: lego.CertificateConfig{Timeout: 30 * time.Second, OverallRequestLimit: certificate.DefaultOverallRequestLimit},
	})
	if err != nil {
		return nil, &directoryError{err}
	}
	if err := client.Challenge.SetTLSALPN01Provider(challenges{c}); err != nil {
		return nil, fmt.Errorf("set the tls-alpn-01 provider: %w", err)
	}
	meta := client.GetServerMetadata()
	d := Directory{URL: dir, Terms: meta.TermsOfService}
	if _, ok := meta.Profiles[profile]; ok {
		d.Profile = profile
	}
	return &issuer{client: client, user: user, dir: d}, nil
}

// directoryError is a directory SlipStream couldn't read.
type directoryError struct{ err error }

func (e *directoryError) Error() string { return "read the ACME directory: " + e.err.Error() }
func (e *directoryError) Unwrap() error { return e.err }

func (c *Certificates) accountFor(ctx context.Context, dir string) (*account, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("make an account key: %w", err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		return nil, fmt.Errorf("encode the account key: %w", err)
	}
	var row db.CertificatesAccount
	err = c.cfg.Local.Write(ctx, func(ctx context.Context, tx *storage.Tx[storage.Local]) error {
		q := db.New(tx)
		if err := q.AddAccount(ctx, db.AddAccountParams{Directory: dir, KeyPem: pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})}); err != nil {
			return err
		}
		row, err = q.GetAccount(ctx, dir)
		return err
	})
	if err != nil {
		return nil, err
	}
	block, _ := pem.Decode(row.KeyPem)
	if block == nil {
		return nil, errors.New("the stored account key isn't PEM")
	}
	stored, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("parse the stored account key: %w", err)
	}
	signer, ok := stored.(crypto.Signer)
	if !ok {
		return nil, fmt.Errorf("the stored account key is a %T", stored)
	}
	user := &account{key: signer}
	if row.Uri != nil {
		user.reg = &acme.ExtendedAccount{Location: *row.Uri}
	}
	return user, nil
}

// register creates the account on the directory, agreeing to the terms
// the Admin accepted, and keeps its URL.
func (c *Certificates) register(ctx context.Context, i *issuer, s Settings) error {
	if i.user.reg != nil {
		return nil
	}
	var (
		reg *acme.ExtendedAccount
		err error
	)
	if s.Source == OtherCA && s.EAB != nil {
		hmac, openErr := c.cfg.Sealer.Open(s.EAB.Key, eabColumn.Single())
		if openErr != nil {
			return fmt.Errorf("open the EAB key: %w", openErr)
		}
		reg, err = i.client.Registration.RegisterWithExternalAccountBinding(ctx, registration.RegisterEABOptions{
			TermsOfServiceAgreed: true, Kid: s.EAB.KeyID, HmacEncoded: base64.RawURLEncoding.EncodeToString(hmac),
		})
	} else {
		reg, err = i.client.Registration.Register(ctx, registration.RegisterOptions{TermsOfServiceAgreed: true})
	}
	if err != nil {
		return fmt.Errorf("register an ACME account: %w", err)
	}
	i.user.reg = reg
	return c.cfg.Local.Write(ctx, func(ctx context.Context, tx *storage.Tx[storage.Local]) error {
		return db.New(tx).SetAccountURI(ctx, db.SetAccountURIParams{Directory: i.dir.URL, Uri: &reg.Location})
	})
}

// order gets a certificate for s.Name with a fresh key.
func (i *issuer) order(ctx context.Context, s Settings, replaces string) (Served, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return Served{}, fmt.Errorf("make a certificate key: %w", err)
	}
	res, err := i.client.Certificate.Obtain(ctx, certificate.ObtainRequest{
		Domains: []string{s.Name}, PrivateKey: key, Bundle: true, Profile: i.dir.Profile, ReplacesCertID: replaces,
	})
	if err != nil {
		return Served{}, fmt.Errorf("order a certificate for %s: %w", s.Name, err)
	}
	chain := chainOf(res.Certificate)
	if len(chain) == 0 {
		return Served{}, errors.New("the CA's certificate isn't PEM")
	}
	leaf, err := x509.ParseCertificate(chain[0])
	if err != nil {
		return Served{}, fmt.Errorf("parse the CA's certificate: %w", err)
	}
	certID, err := api.MakeARICertID(leaf)
	if err != nil {
		return Served{}, fmt.Errorf("make the certificate's ARI id: %w", err)
	}
	return Served{
		Name: s.Name, From: s.ID(), Chain: chain, Key: key,
		NotBefore: leaf.NotBefore, NotAfter: leaf.NotAfter, CertID: certID,
	}, nil
}

// window reads ARI's suggested window for sv, nil when the directory
// lists no renewalInfo.
func (i *issuer) window(ctx context.Context, sv *Served, now time.Time) (*Window, error) {
	if sv == nil || sv.CertID == "" {
		return nil, nil
	}
	leaf, err := x509.ParseCertificate(sv.Chain[0])
	if err != nil {
		return nil, fmt.Errorf("parse the served certificate: %w", err)
	}
	info, err := i.client.Certificate.GetRenewalInfo(ctx, leaf)
	if errors.Is(err, api.ErrNoARI) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read the renewal window: %w", err)
	}
	w := info.SuggestedWindow
	return &Window{Start: w.Start, End: w.End, ReadAt: now}, nil
}

// failure turns an order's error into its outcome: changed terms wait for
// the Admin, and every other failure waits before the next try.
func failure(err error, f Facts, now time.Time) Outcome {
	var (
		cause      = Cause{Kind: CauseRefused, Detail: err.Error()}
		retryAfter time.Time
	)
	pd, isProblem := errors.AsType[*acme.ProblemDetails](err)
	if limited, ok := errors.AsType[*acme.RateLimitedError](err); ok {
		cause.Kind = CauseRateLimited
		retryAfter = now.Add(limited.RetryAfter)
	}
	switch {
	case cause.Kind == CauseRateLimited:
	case strings.Contains(err.Error(), "could not determine solvers"):
		cause.Kind = CauseNoTLSALPN
	case isProblem && pd.Type == acme.UserActionRequiredErrorType:
		url := pd.Instance
		if url == "" && f.Directory != nil {
			url = f.Directory.Terms
		}
		return NeedTerms{URL: url}
	case isProblem && pd.Type == acme.CaaErrorType:
		cause.Kind, cause.Record = CauseCAA, f.Name.Record
	case isProblem && isValidation(pd.Type):
		cause.Kind, cause.Host, cause.Port = CauseUnreachable, f.Name.Relay, 443
	case !isProblem:
		cause.Kind = CauseDirectory
	}
	return FailedOut{Cause: cause, RetryAt: retryAt(cause, now, retryAfter)}
}

func isValidation(t string) bool {
	switch t {
	case acme.ConnectionErrorType, acme.TLSErrorType, acme.UnauthorizedErrorType, acme.IncorrectResponseErrorType, acme.DNSErrorType:
		return true
	}
	return false
}

// challenges is lego's challenge.Provider for tls-alpn-01: it only fills
// and empties the map the TLS end reads.
type challenges struct{ c *Certificates }

func (p challenges) Present(_ context.Context, domain, _, keyAuth string) error {
	cert, err := tlsalpn01.ChallengeCert(domain, keyAuth)
	if err != nil {
		return fmt.Errorf("make the challenge certificate for %s: %w", domain, err)
	}
	p.c.mu.Lock()
	defer p.c.mu.Unlock()
	p.c.challenges[domain] = cert
	return nil
}

func (p challenges) CleanUp(_ context.Context, domain, _, _ string) error {
	p.c.mu.Lock()
	defer p.c.mu.Unlock()
	delete(p.c.challenges, domain)
	return nil
}

func (c *Certificates) challenge(name string) *tls.Certificate {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.challenges[name]
}
