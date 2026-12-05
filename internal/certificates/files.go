package certificates

import (
	"crypto"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
	"slices"
	"time"
)

type FilesErrorKind uint8

const (
	Unreadable FilesErrorKind = iota + 1
	NotPEM
	KeyMismatch
	WrongName
	ExpiredFile
	EncryptedKey
)

var filesWords = map[FilesErrorKind]string{
	Unreadable: "unreadable", NotPEM: "not-pem", KeyMismatch: "key-mismatch",
	WrongName: "wrong-name", ExpiredFile: "expired", EncryptedKey: "encrypted-key",
}

func (k FilesErrorKind) Word() string { return filesWords[k] }

// FilesError is the first check a certificate and key failed.
type FilesError struct {
	Kind FilesErrorKind
	Path string
	// Covers is the names the certificate covers, for WrongName.
	Covers []string
}

func (e *FilesError) Error() string {
	return fmt.Sprintf("%s fails the %s check", e.Path, filesWords[e.Kind])
}

// Leaf is what a certificate file holds that the dialog shows.
type Leaf struct {
	Covers   []string
	NotAfter time.Time
}

// pair is a checked certificate and key.
type pair struct {
	chain [][]byte
	key   crypto.Signer
	leaf  *x509.Certificate
}

// checkPair parses a PEM chain and key, and checks that the key matches,
// the leaf covers name and it hasn't expired. An empty name skips the
// name check.
func checkPair(chainPEM, keyPEM []byte, certPath, keyPath, name string, now time.Time) (pair, error) {
	chain := chainOf(chainPEM)
	if len(chain) == 0 {
		return pair{}, &FilesError{Kind: NotPEM, Path: certPath}
	}
	leaf, err := x509.ParseCertificate(chain[0])
	if err != nil {
		return pair{}, &FilesError{Kind: NotPEM, Path: certPath}
	}
	block, _ := pem.Decode(keyPEM)
	switch {
	case block == nil:
		return pair{}, &FilesError{Kind: NotPEM, Path: keyPath}
	case block.Type == "ENCRYPTED PRIVATE KEY" || block.Headers["Proc-Type"] != "":
		return pair{}, &FilesError{Kind: EncryptedKey, Path: keyPath}
	}
	certificate, err := tls.X509KeyPair(chainPEM, keyPEM)
	if err != nil {
		return pair{}, &FilesError{Kind: KeyMismatch, Path: keyPath}
	}
	if name != "" && leaf.VerifyHostname(name) != nil {
		return pair{}, &FilesError{Kind: WrongName, Path: certPath, Covers: slices.Clone(leaf.DNSNames)}
	}
	if !now.Before(leaf.NotAfter) {
		return pair{}, &FilesError{Kind: ExpiredFile, Path: certPath}
	}
	signer, ok := certificate.PrivateKey.(crypto.Signer)
	if !ok {
		return pair{}, &FilesError{Kind: NotPEM, Path: keyPath}
	}
	return pair{chain: chain, key: signer, leaf: leaf}, nil
}

// CheckFiles reads and checks the two files at now as saving them would.
// It reads no library, so a handover's target checks them with it too.
func CheckFiles(certPath, keyPath, name string, now time.Time) (Leaf, error) {
	p, _, err := readPair(certPath, keyPath, name, now)
	if err != nil {
		return Leaf{}, err
	}
	return Leaf{Covers: slices.Clone(p.leaf.DNSNames), NotAfter: p.leaf.NotAfter}, nil
}

func readPair(certPath, keyPath, name string, now time.Time) (pair, [32]byte, error) {
	chainPEM, err := os.ReadFile(certPath) //nolint:gosec // the Admin's own certificate file
	if err != nil {
		return pair{}, [32]byte{}, &FilesError{Kind: Unreadable, Path: certPath}
	}
	keyPEM, err := os.ReadFile(keyPath) //nolint:gosec // the Admin's own key file
	if err != nil {
		return pair{}, [32]byte{}, &FilesError{Kind: Unreadable, Path: keyPath}
	}
	p, err := checkPair(chainPEM, keyPEM, certPath, keyPath, name, now)
	return p, sha256.Sum256(append(chainPEM, keyPEM...)), err
}

// readFiles is the Files source's step: the files as they are now, or the
// check they fail, which keeps the served certificate.
func readFiles(s Settings, now time.Time) Outcome {
	p, digest, err := readPair(s.CertFile, s.KeyFile, s.Name, now)
	if fe, ok := errors.AsType[*FilesError](err); ok {
		return FailedOut{Cause: Cause{Kind: CauseFiles, Files: fe.Kind, Path: fe.Path}, RetryAt: now}
	}
	return Issued{Served: Served{
		Name: s.Name, From: s.ID(), Chain: p.chain, Key: p.key,
		NotBefore: p.leaf.NotBefore, NotAfter: p.leaf.NotAfter, Files: &digest,
	}}
}
