package certificates

import (
	"context"
	"crypto"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"strings"

	"github.com/jatassi/slipstream/internal/certificates/internal/db"
	"github.com/jatassi/slipstream/internal/storage"
)

// load reads the record. No row is the empty record.
func (c *Certificates) load(ctx context.Context) (Record, error) {
	var row db.CertificatesState
	err := c.cfg.Local.Read(ctx, func(ctx context.Context, rd storage.Reader[storage.Local]) error {
		var err error
		row, err = db.New(rd).GetState(ctx)
		return err
	})
	if errors.Is(err, storage.ErrNoRows) {
		return Record{}, nil
	}
	if err != nil {
		return Record{}, err
	}
	return recordOf(row)
}

// commit applies o to the stored record in one Write, then serves the
// result and publishes the change.
func (c *Certificates) commit(ctx context.Context, o Outcome) error {
	var next Record
	err := c.cfg.Local.Write(ctx, func(ctx context.Context, tx *storage.Tx[storage.Local]) error {
		q := db.New(tx)
		row, err := q.GetState(ctx)
		cur := Record{}
		switch {
		case errors.Is(err, storage.ErrNoRows):
		case err != nil:
			return err
		default:
			if cur, err = recordOf(row); err != nil {
				return err
			}
		}
		next = Apply(cur, o, c.now())
		p, err := rowOf(next)
		if err != nil {
			return err
		}
		return q.PutState(ctx, p)
	})
	if err != nil {
		return err
	}
	if err := c.serve(next); err != nil {
		return err
	}
	c.cfg.Changed.Publish(ctx, Changed{})
	return nil
}

// serve swaps in the record's certificate for the next handshake.
func (c *Certificates) serve(r Record) error {
	if r.Served == nil {
		c.served.Store(nil)
		return nil
	}
	leaf, err := x509.ParseCertificate(r.Served.Chain[0])
	if err != nil {
		return fmt.Errorf("parse the served certificate: %w", err)
	}
	c.served.Store(&served{
		name: r.Served.Name, notAfter: r.Served.NotAfter,
		cert: &tls.Certificate{Certificate: r.Served.Chain, PrivateKey: r.Served.Key, Leaf: leaf},
	})
	return nil
}

var attemptWords = map[AttemptKind]string{Idle: "idle", AwaitingTerms: "terms", Failed: "failed"}

var causeWords = map[CauseKind]string{
	CauseUnreachable: "unreachable", CauseCAA: "caa", CauseRateLimited: "rate-limited", CauseRefused: "refused",
	CauseNoTLSALPN: "no-tls-alpn", CauseDirectory: "directory", CauseFiles: "files",
}

func wordOf[K comparable](words map[K]string, w string) (K, error) {
	for k, word := range words {
		if word == w {
			return k, nil
		}
	}
	var zero K
	return zero, fmt.Errorf("unknown stored word %q", w)
}

func rowOf(r Record) (db.PutStateParams, error) {
	p := db.PutStateParams{Attempt: attemptWords[r.Attempt.Kind]}
	if sv := r.Served; sv != nil {
		key, err := x509.MarshalPKCS8PrivateKey(sv.Key)
		if err != nil {
			return p, fmt.Errorf("encode the certificate's key: %w", err)
		}
		var chain strings.Builder
		for _, der := range sv.Chain {
			_ = pem.Encode(&chain, &pem.Block{Type: "CERTIFICATE", Bytes: der})
		}
		p.Name, p.SourceID = &sv.Name, sv.From[:]
		p.ChainPem, p.KeyPem = []byte(chain.String()), pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: key})
		p.NotBefore, p.NotAfter = storage.FromTime(sv.NotBefore), storage.FromTime(sv.NotAfter)
		if sv.CertID != "" {
			p.CertID = &sv.CertID
		}
		if w := sv.Window; w != nil {
			p.WindowStart, p.WindowEnd, p.WindowReadAt = storage.FromTime(w.Start), storage.FromTime(w.End), storage.FromTime(w.ReadAt)
		}
		if sv.Files != nil {
			p.FilesDigest = sv.Files[:]
		}
	}
	a := r.Attempt
	switch a.Kind {
	case Idle:
	case Failed:
		cause := causeWords[a.Cause.Kind]
		if a.Cause.Kind == CauseFiles {
			cause += ":" + filesWords[a.Cause.Files]
			// A files failure keeps its file's path where a CA's names its host.
			a.Cause.Host = a.Cause.Path
		}
		p.Cause, p.FailedAt, p.RetryAt = &cause, storage.FromTime(a.FailedAt), storage.FromTime(a.RetryAt)
		if a.Cause.Host != "" {
			p.CauseHost = &a.Cause.Host
		}
		if a.Cause.Port != 0 {
			port := int64(a.Cause.Port)
			p.CausePort = &port
		}
		if a.Cause.Record != "" {
			p.CauseRecord = &a.Cause.Record
		}
	case AwaitingTerms:
		p.TermsUrl = &a.TermsURL
	}
	return p, nil
}

func recordOf(row db.CertificatesState) (Record, error) {
	var r Record
	kind, err := wordOf(attemptWords, row.Attempt)
	if err != nil {
		return r, err
	}
	r.Attempt.Kind = kind
	switch kind {
	case Idle:
	case Failed:
		if r.Attempt.Cause, err = causeOf(row); err != nil {
			return r, err
		}
		r.Attempt.RetryAt, r.Attempt.FailedAt = row.RetryAt.Time(), row.FailedAt.Time()
	case AwaitingTerms:
		r.Attempt.TermsURL = *row.TermsUrl
	}
	if row.ChainPem == nil {
		return r, nil
	}
	sv := Served{
		Name: *row.Name, Chain: chainOf(row.ChainPem), CertID: deref(row.CertID),
		NotBefore: row.NotBefore.Time(), NotAfter: row.NotAfter.Time(),
	}
	copy(sv.From[:], row.SourceID)
	block, _ := pem.Decode(row.KeyPem)
	if block == nil {
		return r, errors.New("the stored certificate's key isn't PEM")
	}
	key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return r, fmt.Errorf("parse the stored certificate's key: %w", err)
	}
	signer, ok := key.(crypto.Signer)
	if !ok {
		return r, fmt.Errorf("the stored certificate's key is a %T", key)
	}
	sv.Key = signer
	if !row.WindowStart.IsZero() {
		sv.Window = &Window{Start: row.WindowStart.Time(), End: row.WindowEnd.Time(), ReadAt: row.WindowReadAt.Time()}
	}
	if row.FilesDigest != nil {
		var d [32]byte
		copy(d[:], row.FilesDigest)
		sv.Files = &d
	}
	r.Served = &sv
	return r, nil
}

func causeOf(row db.CertificatesState) (Cause, error) {
	word, files, isFiles := strings.Cut(*row.Cause, ":")
	kind, err := wordOf(causeWords, word)
	if err != nil {
		return Cause{}, err
	}
	c := Cause{Kind: kind, Host: deref(row.CauseHost), Record: deref(row.CauseRecord)}
	if row.CausePort != nil {
		c.Port = uint16(*row.CausePort) //nolint:gosec // written from a uint16
	}
	if isFiles {
		if c.Files, err = wordOf(filesWords, files); err != nil {
			return Cause{}, err
		}
		c.Path, c.Host = c.Host, ""
	}
	return c, nil
}

// chainOf is the DER of each CERTIFICATE block in pemBytes, in order.
func chainOf(pemBytes []byte) [][]byte {
	var chain [][]byte
	for {
		var block *pem.Block
		block, pemBytes = pem.Decode(pemBytes)
		if block == nil {
			return chain
		}
		if block.Type == "CERTIFICATE" {
			chain = append(chain, block.Bytes)
		}
	}
}
